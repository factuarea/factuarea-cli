package cmd

// El manifiesto de operaciones sale del contrato embebido, igual que el árbol
// congelado sale del binario: `-update-operation-manifest` lo reconstruye.

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"strings"
	"testing"

	"github.com/factuarea/factuarea-cli/internal/spec"
)

var updateOperationManifest = flag.Bool("update-operation-manifest", false,
	"regenera "+frozenOperationManifestPath+" desde el contrato embebido")

// specCommitEnv anota de qué commit del backend sale el contrato.
const specCommitEnv = "FACTUAREA_SPEC_COMMIT"

const operationManifestRecipe = "desde la raiz de factuarea-cli: FACTUAREA_SPEC_COMMIT=<commit del backend> " +
	"go test ./internal/cmd/ -run TestUpdateOperationManifest -update-operation-manifest  -- reconstruye " +
	"operations[] desde internal/spec/openapi.json, que es el contrato publicado. El comando sale de " +
	"spec.CommandName: el operationId canonico `public-api.v1.*` o, si no lo es, `x-route-name`, con el CRM " +
	"bajo `crm` y el rol lead bajo `contacts lead` (internal/spec/crm_names.go). source_digest es el sha256 " +
	"CANONICO del documento (claves ordenadas, sin x-codeSamples ni espacios, numeros como JavaScript). " +
	"NO EDITAR A MANO."

// documentOperations lee las operaciones del contrato en el orden del documento,
// con el comando que les toca, y sus `x-route-name` por operationId.
func documentOperations(t *testing.T, raw []byte) ([]frozenOperation, map[string]string) {
	t.Helper()
	var doc struct {
		Paths json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("contrato ilegible: %v", err)
	}
	dec := json.NewDecoder(bytes.NewReader(doc.Paths))
	if _, err := dec.Token(); err != nil {
		t.Fatalf("contrato sin paths: %v", err)
	}
	var ops []frozenOperation
	routeNames := map[string]string{}
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			t.Fatalf("paths ilegible: %v", err)
		}
		path, _ := token.(string)
		var item map[string]json.RawMessage
		if err := dec.Decode(&item); err != nil {
			t.Fatalf("%s ilegible: %v", path, err)
		}
		for _, method := range []string{"get", "post", "put", "patch", "delete"} {
			body, ok := item[method]
			if !ok {
				continue
			}
			var op struct {
				OperationID string `json:"operationId"`
				RouteName   string `json:"x-route-name"`
				Parameters  []struct{ Name, In string }
			}
			if err := json.Unmarshal(body, &op); err != nil {
				t.Fatalf("%s %s ilegible: %v", method, path, err)
			}
			groups, action, ok := spec.CommandName(op.OperationID, op.RouteName)
			if !ok {
				t.Fatalf("%s no da nombre a ningún comando", op.OperationID)
			}
			params := []string{}
			for _, p := range op.Parameters {
				if p.In == "path" {
					params = append(params, p.Name)
				}
			}
			routeNames[op.OperationID] = op.RouteName
			ops = append(ops, frozenOperation{
				OperationID: op.OperationID,
				Method:      strings.ToUpper(method),
				Path:        path,
				PathParams:  params,
				Command:     strings.Join(append(append([]string{"factuarea"}, groups...), action), " "),
			})
		}
	}
	return ops, routeNames
}

func TestUpdateOperationManifest(t *testing.T) {
	if !*updateOperationManifest {
		t.Skip("solo con -update-operation-manifest")
	}
	m := loadFrozenOperationManifest(t)
	digest, err := specCanonicalDigest(spec.Raw)
	if err != nil {
		t.Fatalf("digest canónico del contrato embebido: %v", err)
	}
	m.Operations, _ = documentOperations(t, spec.Raw)
	paths := map[string]bool{}
	for _, op := range m.Operations {
		paths[op.Path] = true
	}
	m.Meta.SourceDigest = digest
	if commit := os.Getenv(specCommitEnv); commit != "" {
		m.Meta.MeasuredCommit = commit
	}
	m.Meta.GeneratedBy = operationManifestRecipe
	m.Meta.Operations, m.Meta.Paths = len(m.Operations), len(paths)

	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		t.Fatalf("serializando el manifiesto: %v", err)
	}
	if err := os.WriteFile(frozenOperationManifestPath, out.Bytes(), 0o644); err != nil {
		t.Fatalf("escribiendo %s: %v", frozenOperationManifestPath, err)
	}
}
