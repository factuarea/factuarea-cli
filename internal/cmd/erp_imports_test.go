package cmd

import (
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/factuarea/factuarea-cli/internal/spec"
)

// Gate de regresión de las cuatro importaciones del ERP: almacenes, stock inicial
// por almacén, pedidos de venta y pedidos de compra.
//
// Cada entidad publica cinco operaciones v1 que el generador convierte en cinco
// comandos, sin ningún override escrito a mano:
//   - `import-template`: descarga la plantilla (binaria, scope de lectura);
//   - `preview-import`: sube el fichero y devuelve la vista previa, sin escribir;
//   - `import`: sube el fichero y ejecuta la importación (irreversible);
//   - `imports show`: consulta el estado de una importación;
//   - `imports errors`: descarga el CSV de filas rechazadas (binario).
//
// La vista previa y la ejecución son `multipart/form-data` con el campo `file`:
// eso vive en el cuerpo del spec embebido (`spec.Raw`), no en el manifiesto, que
// solo publica las opciones tipadas de primer nivel.
//
// Este fichero también aloja los ayudantes que comparten las pruebas de superficie
// del ERP (`erp_integrity_test.go`, `transport_documents_test.go` y
// `purchase_scans_test.go`): el manifiesto completo y la lectura de esquemas del
// spec embebido.

// erpManifestByCommand ejecuta `commands --json` (sin red) y devuelve TODAS las
// entradas del árbol indexadas por comando.
func erpManifestByCommand(t *testing.T) map[string]map[string]any {
	t.Helper()

	stdout, stderr, err := runTasksCLI(t, "commands", "--json")
	if err != nil {
		t.Fatalf("commands --json falló: %v (stderr: %s)", err, stderr)
	}
	var manifest []map[string]any
	if err := json.Unmarshal([]byte(stdout), &manifest); err != nil {
		t.Fatalf("el manifiesto no es JSON: %v", err)
	}
	if len(manifest) == 0 {
		t.Fatal("el manifiesto está vacío")
	}
	got := make(map[string]map[string]any, len(manifest))
	for _, e := range manifest {
		cmd, _ := e["command"].(string)
		got[cmd] = e
	}
	return got
}

var (
	erpSpecOnce sync.Once
	erpSpecDoc  map[string]any
	erpSpecErr  error
)

// erpSpec devuelve el spec embebido decodificado una sola vez.
func erpSpec(t *testing.T) map[string]any {
	t.Helper()
	erpSpecOnce.Do(func() { erpSpecErr = json.Unmarshal(spec.Raw, &erpSpecDoc) })
	if erpSpecErr != nil {
		t.Fatalf("el spec embebido no es JSON: %v", erpSpecErr)
	}
	return erpSpecDoc
}

// erpDeref resuelve los `$ref` locales de un esquema hasta llegar al objeto.
func erpDeref(t *testing.T, node map[string]any) map[string]any {
	t.Helper()
	for i := 0; i < 16; i++ {
		ref, ok := node["$ref"].(string)
		if !ok {
			return node
		}
		cur := any(erpSpec(t))
		for _, part := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
			m, _ := cur.(map[string]any)
			cur = m[part]
		}
		next, ok := cur.(map[string]any)
		if !ok {
			t.Fatalf("el $ref %s no resuelve a un objeto del spec embebido", ref)
		}
		node = next
	}
	t.Fatal("cadena de $ref demasiado larga en el spec embebido")
	return nil
}

// erpOperation devuelve la operación del spec por `operationId` (sin el prefijo
// `public-api.v1.`) junto a su método y path.
func erpOperation(t *testing.T, operationID string) map[string]any {
	t.Helper()
	paths, _ := erpSpec(t)["paths"].(map[string]any)
	for _, rawItem := range paths {
		item, _ := rawItem.(map[string]any)
		for _, rawOp := range item {
			op, ok := rawOp.(map[string]any)
			if !ok {
				continue
			}
			if id, _ := op["operationId"].(string); id == "public-api.v1."+operationID {
				return op
			}
		}
	}
	t.Fatalf("el spec embebido no declara la operación %s", operationID)
	return nil
}

// erpRequestBody devuelve los tipos de contenido del cuerpo de una operación y el
// esquema (con los `$ref` resueltos) del primero.
func erpRequestBody(t *testing.T, operationID string) ([]string, map[string]any) {
	t.Helper()
	op := erpOperation(t, operationID)
	body, _ := op["requestBody"].(map[string]any)
	content, _ := body["content"].(map[string]any)
	if len(content) == 0 {
		t.Fatalf("%s: la operación ya no declara cuerpo", operationID)
	}
	var types []string
	for ct := range content {
		types = append(types, ct)
	}
	slices.Sort(types)
	media, _ := content[types[0]].(map[string]any)
	schema, _ := media["schema"].(map[string]any)
	return types, erpDeref(t, schema)
}

// erpProperty devuelve la propiedad `name` de un esquema objeto, ya resuelta, o
// nil si no la declara.
func erpProperty(t *testing.T, schema map[string]any, name string) map[string]any {
	t.Helper()
	props, _ := schema["properties"].(map[string]any)
	raw, ok := props[name].(map[string]any)
	if !ok {
		return nil
	}
	return erpDeref(t, raw)
}

// erpItemProperties devuelve los nombres de las propiedades de los elementos de
// una propiedad de tipo lista de objetos.
func erpItemProperties(t *testing.T, schema map[string]any, list string) []string {
	t.Helper()
	prop := erpProperty(t, schema, list)
	if prop == nil {
		return nil
	}
	items, _ := prop["items"].(map[string]any)
	item := erpDeref(t, items)
	props, _ := item["properties"].(map[string]any)
	out := make([]string, 0, len(props))
	for k := range props {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// erpImportCommand es una fila de la tabla `operationId → comando` de las
// importaciones.
type erpImportCommand struct {
	command      string
	operationID  string
	scope        string
	args         []string
	mutating     bool
	irreversible bool
	binary       bool
	multipart    bool
}

// erpImportEntity describe una entidad importable: su grupo, el sufijo del
// `operationId`, el scope de escritura y el de lectura.
type erpImportEntity struct {
	group      string
	operation  string
	writeScope string
	readScope  string
}

var erpImportEntities = []erpImportEntity{
	{"warehouses", "warehouses", "warehouses:write", "warehouses:read"},
	{"warehouse-stock", "warehouse_stock", "warehouses:write", "warehouses:read"},
	{"sales-orders", "sales_orders", "sales_orders:write", "sales_orders:read"},
	{"purchase-orders", "purchase_orders", "purchase_orders:write", "purchase_orders:read"},
}

// erpImportsCommandCount es el suelo y el techo: cuatro entidades por cinco
// operaciones.
const erpImportsCommandCount = 20

// erpImportsSurface es la tabla congelada: se deriva de las entidades para no
// repetir veinte filas idénticas salvo el nombre, y se comprueba contra el
// manifiesto en ambas direcciones.
func erpImportsSurface() []erpImportCommand {
	var rows []erpImportCommand
	for _, e := range erpImportEntities {
		prefix := "factuarea " + e.group + " "
		rows = append(rows,
			erpImportCommand{command: prefix + "import-template", operationID: e.operation + ".import_template", scope: e.readScope, binary: true},
			erpImportCommand{command: prefix + "preview-import", operationID: e.operation + ".preview_import", scope: e.writeScope, mutating: true, multipart: true},
			erpImportCommand{command: prefix + "import", operationID: e.operation + ".import", scope: e.writeScope, mutating: true, irreversible: true, multipart: true},
			erpImportCommand{command: prefix + "imports show", operationID: e.operation + ".imports.show", scope: e.readScope, args: []string{"id"}},
			erpImportCommand{command: prefix + "imports errors", operationID: e.operation + ".imports.errors", scope: e.readScope, args: []string{"id"}, binary: true},
		)
	}
	return rows
}

// isERPImportOperation indica si un operation_id del manifiesto es de las cuatro
// importaciones.
func isERPImportOperation(operationID string) bool {
	for _, e := range erpImportEntities {
		prefix := "public-api.v1." + e.operation + "."
		if !strings.HasPrefix(operationID, prefix) {
			continue
		}
		switch rest := strings.TrimPrefix(operationID, prefix); {
		case rest == "import", rest == "preview_import", rest == "import_template", strings.HasPrefix(rest, "imports."):
			return true
		}
	}
	return false
}

// TestERPImportsSurfaceIsExactlyTheFrozenSet — las cuatro importaciones publican
// exactamente las cinco operaciones de la tabla, con su scope fino y sus marcas.
func TestERPImportsSurfaceIsExactlyTheFrozenSet(t *testing.T) {
	got := erpManifestByCommand(t)
	surface := erpImportsSurface()

	if len(surface) != erpImportsCommandCount {
		t.Fatalf("la tabla congelada tiene %d filas, y las importaciones son %d operaciones", len(surface), erpImportsCommandCount)
	}

	want := make(map[string]erpImportCommand, len(surface))
	for _, row := range surface {
		want[row.command] = row
	}

	// Conjunto exacto por operation_id: ni de menos ni de más.
	var extra []string
	var found int
	for _, e := range got {
		opID, _ := e["operation_id"].(string)
		if !isERPImportOperation(opID) {
			continue
		}
		found++
		cmd, _ := e["command"].(string)
		if _, ok := want[cmd]; !ok {
			extra = append(extra, cmd)
		}
	}
	if len(extra) > 0 {
		slices.Sort(extra)
		t.Errorf("comandos de importación que la tabla no congela: %v", extra)
	}
	if found != erpImportsCommandCount {
		t.Errorf("el manifiesto declara %d operaciones de importación, quiero %d", found, erpImportsCommandCount)
	}

	for _, row := range surface {
		e, ok := got[row.command]
		if !ok {
			t.Errorf("%s: no está en el manifiesto (¿la regeneración perdió la importación?)", row.command)
			continue
		}
		if opID, _ := e["operation_id"].(string); opID != "public-api.v1."+row.operationID {
			t.Errorf("%s: operation_id = %q, quiero %q", row.command, opID, "public-api.v1."+row.operationID)
		}
		if scope, _ := e["required_scope"].(string); scope != row.scope {
			t.Errorf("%s: required_scope = %q, quiero %q", row.command, scope, row.scope)
		}
		if irr, _ := e["irreversible"].(bool); irr != row.irreversible {
			t.Errorf("%s: irreversible = %v, quiero %v (solo la ejecución es irreversible)", row.command, irr, row.irreversible)
		}
		if bin, _ := e["binary"].(bool); bin != row.binary {
			t.Errorf("%s: binary = %v, quiero %v (solo la plantilla y los errores son descargas)", row.command, bin, row.binary)
		}
		if mut, _ := e["mutating"].(bool); mut != row.mutating {
			t.Errorf("%s: mutating = %v, quiero %v", row.command, mut, row.mutating)
		}
		if pag, _ := e["paginated"].(bool); pag {
			t.Errorf("%s: no debe ser un listado paginado", row.command)
		}
		for _, arg := range row.args {
			if !slices.Contains(manifestStringList(e, "args"), arg) {
				t.Errorf("%s: falta el argumento posicional %q", row.command, arg)
			}
		}
	}

	// Recuento por marca: cuatro entidades, una ejecución irreversible cada una
	// y dos descargas.
	var irreversible, binary int
	for _, row := range surface {
		e := got[row.command]
		if v, _ := e["irreversible"].(bool); v {
			irreversible++
		}
		if v, _ := e["binary"].(bool); v {
			binary++
		}
	}
	if irreversible != len(erpImportEntities) {
		t.Errorf("irreversibles = %d, quiero %d (la ejecución de cada importación)", irreversible, len(erpImportEntities))
	}
	if binary != 2*len(erpImportEntities) {
		t.Errorf("descargas binarias = %d, quiero %d (plantilla y errores de cada importación)", binary, 2*len(erpImportEntities))
	}
}

// TestERPImportsPreviewAndExecutionUploadMultipart — la vista previa y la
// ejecución suben el fichero como `multipart/form-data` con el campo `file`
// obligatorio, leído del cuerpo del spec embebido. Las otras tres operaciones no
// llevan cuerpo.
func TestERPImportsPreviewAndExecutionUploadMultipart(t *testing.T) {
	for _, row := range erpImportsSurface() {
		op := erpOperation(t, row.operationID)
		if !row.multipart {
			if _, hasBody := op["requestBody"]; hasBody {
				t.Errorf("%s: no debe llevar cuerpo", row.command)
			}
			continue
		}

		types, schema := erpRequestBody(t, row.operationID)
		if len(types) != 1 || types[0] != "multipart/form-data" {
			t.Errorf("%s: tipos de contenido = %v, quiero [multipart/form-data]", row.command, types)
			continue
		}
		file := erpProperty(t, schema, "file")
		if file == nil {
			t.Errorf("%s: el cuerpo ya no declara el campo `file`", row.command)
			continue
		}
		if format, _ := file["format"].(string); format != "binary" {
			t.Errorf("%s: `file` es format %q, quiero binary", row.command, format)
		}
		if !slices.Contains(stringSliceOf(schema["required"]), "file") {
			t.Errorf("%s: `file` debe ser obligatorio", row.command)
		}
	}
}
