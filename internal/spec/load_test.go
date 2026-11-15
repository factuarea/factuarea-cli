package spec

import (
	"reflect"
	"testing"

	"github.com/pb33f/libopenapi"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/pb33f/libopenapi/orderedmap"
	"go.yaml.in/yaml/v4"
)

func TestLoadParsesRealSpec(t *testing.T) {
	ops, _, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(ops) < 200 {
		t.Fatalf("expected >=200 operations, got %d", len(ops))
	}

	by := map[string]Operation{}
	for _, o := range ops {
		by[o.OperationID] = o
	}

	create := by["public-api.v1.invoices.create"]
	if create.Method != "POST" || create.Body == nil || create.Body.Kind != "json" || create.Body.Example == "" {
		t.Errorf("invoices.create mal parseado: %+v", create)
	}
	if !create.Mutating() {
		t.Error("invoices.create debe ser mutating")
	}

	list := by["public-api.v1.invoices.list"]
	if !list.Paginated() {
		t.Error("invoices.list debe detectarse como paginado (starting_after)")
	}

	// Con el EJE DE EMPRESA, toda operación de un recurso de empresa declara DOS
	// parámetros de ruta: el eje delante (`/companies/{company}/…`) y el recurso
	// detrás. El orden importa: es el que el CLI convierte en posicionales.
	get := by["public-api.v1.invoices.show"]
	if len(get.PathParams) != 2 {
		t.Fatalf("invoices.show debe tener 2 path params (eje + recurso): %+v", get.PathParams)
	}
	if get.PathParams[0].Name != "company" || get.PathParams[1].Name == "" {
		t.Errorf("invoices.show debe declarar company delante: %+v", get.PathParams)
	}

	pdf := by["public-api.v1.invoices.pdf"]
	if pdf.BinaryResponse == nil || pdf.BinaryResponse.ContentType != "application/pdf" {
		t.Errorf("invoices.pdf debe tener BinaryResponse pdf: %+v", pdf.BinaryResponse)
	}

	facturae := by["public-api.v1.invoices.facturae"]
	if facturae.BinaryResponse == nil || facturae.BinaryResponse.ContentType != "application/xml" {
		t.Errorf("invoices.facturae debe tener BinaryResponse application/xml: %+v", facturae.BinaryResponse)
	}

	up := by["public-api.v1.verifactu.certificates.upload"]
	if up.Body == nil || up.Body.Kind != "multipart" || len(up.Body.FileFields) == 0 {
		t.Errorf("certificates.upload debe ser multipart con FileFields: %+v", up.Body)
	}
}

// Las descargas binarias salen del SPEC, no de una lista de correcciones del
// cliente: el backend declara su Content-Type real y aquí solo se comprueba que
// llegan bien. Si una de estas vuelve a `nil`, el spec ha dejado de declararla
// (y el comando generado trataría los bytes como JSON).
func TestBinaryDownloadsComeFromTheSpec(t *testing.T) {
	ops, _, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	by := map[string]Operation{}
	for _, o := range ops {
		by[o.OperationID] = o
	}

	const xlsx = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

	for id, want := range map[string]string{
		"public-api.v1.quotes.pdf":                                "application/pdf",
		"public-api.v1.proformas.pdf":                             "application/pdf",
		"public-api.v1.invoices.pdf_preview":                      "application/pdf",
		"public-api.v1.purchase_invoices.payment_receipt":         "application/pdf",
		"public-api.v1.purchase_invoices.file":                    "application/pdf",
		"public-api.v1.tax_reports.download":                      "text/plain",
		"public-api.v1.invoices.export_excel":                     xlsx,
		"public-api.v1.monthly_time_record_closes.export":         xlsx,
		"public-api.v1.monthly_time_record_closes.payroll_export": xlsx,
	} {
		o := by[id]
		if o.BinaryResponse == nil || o.BinaryResponse.ContentType != want {
			t.Errorf("%s debe tener BinaryResponse %s desde el spec: %+v", id, want, o.BinaryResponse)
		}
	}

	// Un POST binario conserva su cuerpo de petición: el export de facturas
	// recibe los filtros en el body y devuelve la hoja de cálculo.
	if xl := by["public-api.v1.invoices.export_excel"]; xl.Body == nil || xl.Body.Kind != "json" {
		t.Errorf("invoices.export_excel debe conservar su body JSON: %+v", xl.Body)
	}
}

func TestOverridesFixSeriesDefault(t *testing.T) {
	ops, _, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	by := map[string]Operation{}
	for _, o := range ops {
		by[o.OperationID] = o
	}

	sd := by["public-api.v1.series.default"]
	var found *Param
	for i := range sd.QueryParams {
		if sd.QueryParams[i].Name == "document_type" {
			found = &sd.QueryParams[i]
		}
	}
	if found == nil {
		t.Fatalf("series.default debe exponer el query param document_type: %+v", sd.QueryParams)
	}
	if !found.Required {
		t.Errorf("document_type debe marcarse como requerido")
	}
}

func TestNonConformingOperationsAreBaseline(t *testing.T) {
	_, nonConforming, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	var want []string
	if len(nonConforming) != len(want) || (len(want) > 0 && !reflect.DeepEqual(nonConforming, want)) {
		t.Fatalf("baseline de no-conformes cambió: got %v, want %v (¿drift? decide conscientemente)", nonConforming, want)
	}
}

// TestPurchaseScanUploadDeclaresFileArray cubre D5 (`design.md`) para la
// subida del escáner: el nombre de campo congelado en `anchors/contract.md`
// §1.4 es `files[]` en la parte HTTP, pero el checkout YA implementaba el
// array de binarios con una lista separada (`FileArrayFields`, sin el sufijo
// `[]` en el propio nombre) en vez del sufijo `[]` sobre `FileFields` que
// describía `design.md` D5 literal (ver `anchors/factuarea-cli.md` "Hallazgo
// principal"). Este test mide el comportamiento YA shippeado, que sigue
// siendo D5-compatible (multipart de N ficheros bajo el mismo campo): no lo
// reescribe a la forma literal del diseño.
func TestPurchaseScanUploadDeclaresFileArray(t *testing.T) {
	ops, _, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	by := map[string]Operation{}
	for _, o := range ops {
		by[o.OperationID] = o
	}

	create := by["public-api.v1.purchase_scans.create"]
	if create.Body == nil || create.Body.Kind != "multipart" {
		t.Fatalf("purchase_scans.create debe ser multipart: %+v", create.Body)
	}
	if !contains(create.Body.FileArrayFields, "files") {
		t.Errorf("purchase_scans.create debe declarar FileArrayFields con el campo congelado en anchors/contract.md §1.4 (files, sin el sufijo []): %v", create.Body.FileArrayFields)
	}
}

// TestIdempotencyRequiredFromSpec cubre D6 (`design.md`): `IdempotencyRequired`
// se deriva del parámetro `in: header`, `name: Idempotency-Key`, `required:
// true`. Es solo informativo — `internal/client/client.go` ya autogenera la
// cabecera en todo verbo mutador — pero debe reflejar fielmente lo que
// declara el spec, congelado en `anchors/contract.md` §1.5.
func TestIdempotencyRequiredFromSpec(t *testing.T) {
	ops, _, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	by := map[string]Operation{}
	for _, o := range ops {
		by[o.OperationID] = o
	}

	for _, id := range []string{
		"public-api.v1.purchase_scans.archive",
		"public-api.v1.purchase_scans.create",
		"public-api.v1.purchase_scans.retry",
		"public-api.v1.purchase_scans.duplicate_resolution",
		"public-api.v1.purchase_scans.convert",
		"public-api.v1.purchase_scans.restore",
		// DELETE ajeno al escáner: la lista completa vive en anchors/contract.md §1.5.
		"public-api.v1.invoices.delete",
	} {
		if op, ok := by[id]; !ok || !op.IdempotencyRequired {
			t.Errorf("%s debe tener IdempotencyRequired=true", id)
		}
	}

	if op := by["public-api.v1.purchase_scans.list"]; op.IdempotencyRequired {
		t.Error("purchase_scans.list (GET) NO debe tener IdempotencyRequired")
	}
	if op := by["public-api.v1.purchase_scans.review"]; op.IdempotencyRequired {
		t.Error("purchase_scans.review NO debe tener IdempotencyRequired (medido no-requerida en anchors/contract.md §1.5)")
	}
}

// TestPurchaseScanOperationsResolve comprueba que las 13 operaciones del
// escáner resuelven a los grupos y a la acción de la tabla CLI de
// `design.md` (misma regla que `internal/spec/namespace.go`).
func TestPurchaseScanOperationsResolve(t *testing.T) {
	ops, _, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	by := map[string]Operation{}
	for _, o := range ops {
		by[o.OperationID] = o
	}

	cases := []struct {
		id     string
		groups []string
		action string
	}{
		{"public-api.v1.purchase_scans.list", []string{"purchase-scans"}, "list"},
		{"public-api.v1.purchase_scans.create", []string{"purchase-scans"}, "create"},
		{"public-api.v1.purchase_scans.stats", []string{"purchase-scans"}, "stats"},
		{"public-api.v1.purchase_scans.show", []string{"purchase-scans"}, "show"},
		{"public-api.v1.purchase_scans.source", []string{"purchase-scans"}, "source"},
		{"public-api.v1.purchase_scans.retry", []string{"purchase-scans"}, "retry"},
		{"public-api.v1.purchase_scans.review", []string{"purchase-scans"}, "review"},
		{"public-api.v1.purchase_scans.duplicate_resolution", []string{"purchase-scans"}, "duplicate-resolution"},
		{"public-api.v1.purchase_scans.convert", []string{"purchase-scans"}, "convert"},
		{"public-api.v1.purchase_scans.archive", []string{"purchase-scans"}, "archive"},
		{"public-api.v1.purchase_scans.restore", []string{"purchase-scans"}, "restore"},
		{"public-api.v1.purchase_scan_emails.list", []string{"purchase-scan-emails"}, "list"},
		{"public-api.v1.purchase_invoices.expense_categories", []string{"purchase-invoices"}, "expense-categories"},
	}
	if len(cases) != 13 {
		t.Fatalf("tabla de prueba incompleta: %d casos, want 13", len(cases))
	}
	for _, c := range cases {
		op, ok := by[c.id]
		if !ok {
			t.Errorf("%s ausente de Load()", c.id)
			continue
		}
		if !reflect.DeepEqual(op.Groups, c.groups) {
			t.Errorf("%s: Groups = %v, want %v", c.id, op.Groups, c.groups)
		}
		if op.Action != c.action {
			t.Errorf("%s: Action = %q, want %q", c.id, op.Action, c.action)
		}
	}
}

func TestLoadParsesOperationMetadata(t *testing.T) {
	ops, _, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	by := map[string]Operation{}
	for _, o := range ops {
		by[o.OperationID] = o
	}

	del := by["public-api.v1.invoices.delete"]
	if del.RequiredScope != "invoices:delete" {
		t.Errorf("invoices.delete RequiredScope = %q, want invoices:delete", del.RequiredScope)
	}
	if !del.Irreversible {
		t.Error("invoices.delete debe ser Irreversible (x-irreversible: true)")
	}

	show := by["public-api.v1.invoices.show"]
	if show.RequiredScope != "invoices:read" {
		t.Errorf("invoices.show RequiredScope = %q, want invoices:read", show.RequiredScope)
	}
	if show.Irreversible {
		t.Error("invoices.show NO debe ser Irreversible")
	}
}

func TestStringExtAndBoolExt(t *testing.T) {
	ext := orderedmap.New[string, *yaml.Node]()
	ext.Set("x-required-scope", strNode("invoices:read"))
	ext.Set("x-irreversible", boolNode(true))
	ext.Set("x-irreversible-false", boolNode(false))
	ext.Set("x-not-a-bool", strNode("nope"))

	if got := stringExt(ext, "x-required-scope"); got != "invoices:read" {
		t.Errorf("stringExt present = %q, want invoices:read", got)
	}
	if got := stringExt(ext, "x-missing"); got != "" {
		t.Errorf("stringExt missing = %q, want empty", got)
	}
	if got := stringExt(nil, "x-required-scope"); got != "" {
		t.Errorf("stringExt nil map = %q, want empty", got)
	}

	if !boolExt(ext, "x-irreversible") {
		t.Error("boolExt true scalar must be true")
	}
	if boolExt(ext, "x-irreversible-false") {
		t.Error("boolExt false scalar must be false")
	}
	if boolExt(ext, "x-missing") {
		t.Error("boolExt missing must default false")
	}
	if boolExt(ext, "x-not-a-bool") {
		t.Error("boolExt non-bool scalar must default false")
	}
	if boolExt(nil, "x-irreversible") {
		t.Error("boolExt nil map must default false")
	}
}

func TestBodyFieldsScalarEnumNested(t *testing.T) {
	ops, _, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	by := map[string]Operation{}
	for _, o := range ops {
		by[o.OperationID] = o
	}

	create := by["public-api.v1.contacts.create"]
	if create.Body == nil || len(create.Body.Fields) == 0 {
		t.Fatalf("contacts.create debe tener Body.Fields: %+v", create.Body)
	}
	fields := indexFields(create.Body.Fields)

	name := fields["name"]
	if name == nil || name.Kind != "scalar" || name.Type != "string" || !name.Required {
		t.Errorf("name debe ser scalar/string/required: %+v", name)
	}
	if name.Nullable {
		t.Errorf("name no es nullable: %+v", name)
	}

	taxID := fields["tax_id"]
	if taxID == nil || taxID.Kind != "scalar" || taxID.Type != "string" || !taxID.Nullable {
		t.Errorf("tax_id debe ser scalar/string/nullable: %+v", taxID)
	}

	altIDType := fields["alternative_id_type"]
	if altIDType == nil || len(altIDType.Enum) == 0 {
		t.Fatalf("alternative_id_type debe traer enum: %+v", altIDType)
	}
	if !contains(altIDType.Enum, "passport") {
		t.Errorf("alternative_id_type enum debe incluir passport: %v", altIDType.Enum)
	}

	profile := fields["customer_profile"]
	if profile == nil || profile.Kind != "object" {
		t.Fatalf("customer_profile debe ser object: %+v", profile)
	}
	pf := indexFields(profile.Children)

	terms := pf["payment_terms_days"]
	if terms == nil || terms.Kind != "scalar" || terms.Type != "integer" || !terms.Nullable {
		t.Errorf("customer_profile.payment_terms_days debe ser scalar/integer/nullable: %+v", terms)
	}

	pm := pf["payment_method"]
	if pm == nil || len(pm.Enum) == 0 {
		t.Fatalf("customer_profile.payment_method debe traer enum: %+v", pm)
	}
	if !contains(pm.Enum, "direct_debit") {
		t.Errorf("customer_profile.payment_method enum debe incluir direct_debit: %v", pm.Enum)
	}

	addr := fields["address"]
	if addr == nil || addr.Kind != "object" {
		t.Fatalf("address debe ser object: %+v", addr)
	}
	children := indexFields(addr.Children)
	if city := children["city"]; city == nil || city.Kind != "scalar" || city.Type != "string" {
		t.Errorf("address.city debe ser scalar/string: %+v", city)
	}
}

func TestBodyFieldsArraysAndMap(t *testing.T) {
	ops, _, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	by := map[string]Operation{}
	for _, o := range ops {
		by[o.OperationID] = o
	}

	contact := by["public-api.v1.contacts.create"]
	cf := indexFields(contact.Body.Fields)

	emails := cf["billing_emails"]
	if emails == nil || emails.Kind != "scalar_array" || emails.Type != "string" {
		t.Errorf("billing_emails debe ser scalar_array de string: %+v", emails)
	}

	meta := cf["metadata"]
	if meta == nil || meta.Kind != "map" {
		t.Errorf("metadata debe ser map: %+v", meta)
	}

	banks := cf["bank_accounts"]
	if banks == nil || banks.Kind != "object_array" {
		t.Errorf("bank_accounts debe ser object_array: %+v", banks)
	}
	if len(banks.Children) != 0 {
		t.Errorf("object_array NO debe expandir Children: %+v", banks.Children)
	}

	inv := by["public-api.v1.invoices.create"]
	invf := indexFields(inv.Body.Fields)
	lines := invf["lines"]
	if lines == nil || lines.Kind != "object_array" {
		t.Errorf("invoices lines debe ser object_array: %+v", lines)
	}
	if len(lines.Children) != 0 {
		t.Errorf("lines object_array NO debe expandir Children: %+v", lines.Children)
	}
	// `client_id` es opcional desde el cajero desatendido: una F2 sin cliente es
	// un ticket anónimo. Lo que sigue siendo obligatorio son las líneas.
	if cid := invf["client_id"]; cid == nil || cid.Required {
		t.Errorf("client_id debe existir y ser opcional: %+v", cid)
	}
	if lines == nil || !lines.Required {
		t.Errorf("lines debe ser required: %+v", lines)
	}
}

func TestBodyFieldsEmptyForNonTypedBody(t *testing.T) {
	ops, _, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	by := map[string]Operation{}
	for _, o := range ops {
		by[o.OperationID] = o
	}

	show := by["public-api.v1.invoices.show"]
	if show.Body != nil {
		t.Errorf("invoices.show no tiene body: %+v", show.Body)
	}

	up := by["public-api.v1.verifactu.certificates.upload"]
	if up.Body == nil || up.Body.Kind != "multipart" {
		t.Fatalf("certificates.upload debe ser multipart: %+v", up.Body)
	}
	if len(up.Body.Fields) != 0 {
		t.Errorf("multipart no debe poblar Fields: %+v", up.Body.Fields)
	}
}

func indexFields(fields []BodyField) map[string]*BodyField {
	m := map[string]*BodyField{}
	for i := range fields {
		m[fields[i].Name] = &fields[i]
	}
	return m
}

func contains(vals []string, want string) bool {
	for _, v := range vals {
		if v == want {
			return true
		}
	}
	return false
}

func strNode(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
}

func boolNode(value bool) *yaml.Node {
	v := "false"
	if value {
		v = "true"
	}
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: v}
}

// schemaFromJSON construye un esquema real de libopenapi a partir de su JSON, para
// probar la clasificación de campos sin depender del spec embebido.
func schemaFromJSON(t *testing.T, raw string) *base.Schema {
	t.Helper()
	doc, err := libopenapi.NewDocument([]byte(`{"openapi":"3.1.0","info":{"title":"t","version":"1"},"paths":{},"components":{"schemas":{"S":` + raw + `}}}`))
	if err != nil {
		t.Fatalf("documento: %v", err)
	}
	model, err := doc.BuildV3Model()
	if err != nil {
		t.Fatalf("modelo: %v", err)
	}
	proxy, ok := model.Model.Components.Schemas.Get("S")
	if !ok || proxy.Schema() == nil {
		t.Fatalf("esquema S ausente: %s", raw)
	}
	return proxy.Schema()
}

func TestFieldTypeNamesUnions(t *testing.T) {
	cases := []struct {
		name         string
		schema       string
		wantType     string
		wantNullable bool
		wantUnion    bool
	}{
		{"un solo tipo", `{"type":"string"}`, "string", false, false},
		{"tipo nullable", `{"type":["string","null"]}`, "string", true, false},
		{"tipos distintos", `{"type":["string","number"]}`, "string|number", false, true},
		{"tipos distintos y null", `{"type":["string","number","null"]}`, "string|number|null", true, true},
		{"anyOf con cinco miembros",
			`{"anyOf":[{"type":"string"},{"type":"number"},{"type":"boolean"},{"type":"array","items":{"type":"string"}},{"type":"null"}]}`,
			"string|number|boolean|array|null", true, true},
		{"oneOf sin null", `{"oneOf":[{"type":"integer"},{"type":"string"}]}`, "integer|string", false, true},
		{"anyOf de un tipo y null", `{"anyOf":[{"type":"integer"},{"type":"null"}]}`, "integer", true, false},
		{"anyOf con tipos repetidos", `{"anyOf":[{"type":"string"},{"type":"string","enum":["a"]}]}`, "string", false, false},
		{"anyOf anidado", `{"anyOf":[{"type":"string"},{"anyOf":[{"type":"number"},{"type":"null"}]}]}`, "string|number|null", true, true},
		{"sin tipo", `{}`, "", false, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotType, gotNullable, gotUnion := fieldType(schemaFromJSON(t, tc.schema))
			if gotType != tc.wantType || gotNullable != tc.wantNullable || gotUnion != tc.wantUnion {
				t.Errorf("fieldType(%s) = (%q, nullable=%v, union=%v), quiero (%q, %v, %v)",
					tc.schema, gotType, gotNullable, gotUnion, tc.wantType, tc.wantNullable, tc.wantUnion)
			}
		})
	}
}

func TestClassifyFieldUnionIsAFreeTypedScalar(t *testing.T) {
	cases := []struct {
		name   string
		schema string
	}{
		{"con un miembro lista", `{"anyOf":[{"type":"array","items":{"type":"string"}},{"type":"string"}]}`},
		{"con un miembro objeto", `{"oneOf":[{"type":"object"},{"type":"string"}]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var f BodyField
			classifyField(&f, schemaFromJSON(t, tc.schema), 0)
			if f.Kind != "scalar" || f.Children != nil {
				t.Errorf("un tipo unión es un escalar de tipo libre, no una lista ni un objeto: %+v", f)
			}
			if f.Type == "" || !contains([]string{"array|string", "object|string"}, f.Type) {
				t.Errorf("tipo = %q, quiero la unión de sus miembros", f.Type)
			}
		})
	}
}

// TestCustomFieldValuesAreUnionTyped — `value` y `default_value` de los campos
// personalizados admiten texto, número, booleano, lista o null: su tipo no es "".
func TestCustomFieldValuesAreUnionTyped(t *testing.T) {
	ops, _, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	by := map[string]Operation{}
	for _, o := range ops {
		by[o.OperationID] = o
	}

	const union = "string|number|boolean|array|null"
	cases := []struct {
		operation string
		field     string
		required  bool
	}{
		{"public-api.v1.tasks.custom_fields.set", "value", true},
		{"public-api.v1.projects.custom_fields.create", "default_value", false},
		{"public-api.v1.projects.custom_fields.update", "default_value", false},
	}
	for _, tc := range cases {
		op, ok := by[tc.operation]
		if !ok || op.Body == nil {
			t.Errorf("%s: ausente de Load() o sin cuerpo", tc.operation)
			continue
		}
		f := indexFields(op.Body.Fields)[tc.field]
		if f == nil {
			t.Errorf("%s: el cuerpo no declara %s", tc.operation, tc.field)
			continue
		}
		if f.Kind != "scalar" || f.Type != union || !f.Nullable || f.Required != tc.required {
			t.Errorf("%s.%s = %+v, quiero scalar de tipo %q, nullable y required=%v", tc.operation, tc.field, *f, union, tc.required)
		}
	}
}

// TestBodyFieldFollowsRefWithSiblingKeywords fija que un campo `$ref` con
// `description` hermana se clasifica por el esquema referido. Sin eso,
// `remission_mode` de los ajustes de VERI*FACTU salía sin tipo ni valores
// permitidos.
func TestBodyFieldFollowsRefWithSiblingKeywords(t *testing.T) {
	ops, _, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	by := map[string]Operation{}
	for _, o := range ops {
		by[o.OperationID] = o
	}

	op, ok := by["public-api.v1.verifactu.settings.update"]
	if !ok || op.Body == nil {
		t.Fatal("public-api.v1.verifactu.settings.update: ausente de Load() o sin cuerpo")
	}
	f := indexFields(op.Body.Fields)["remission_mode"]
	if f == nil {
		t.Fatal("el cuerpo no declara remission_mode")
	}
	want := []string{"own_certificate", "social_collaborator", "power_of_attorney"}
	if f.Kind != "scalar" || f.Type != "string" || !reflect.DeepEqual(f.Enum, want) {
		t.Errorf("remission_mode = %+v, quiero scalar de tipo string con enum %v", *f, want)
	}
}

// TestBodyFieldTypesAreNeverEmptyExceptUntypedEnums fija que ningún campo de
// cuerpo escalar vuelve a salir sin tipo por ser una unión. La única excepción es
// un `enum` sin `type` (el `confirm` de la baja definitiva de tarifas), que no es
// una unión de tipos.
func TestBodyFieldTypesAreNeverEmptyExceptUntypedEnums(t *testing.T) {
	ops, _, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	var walk func(op string, fields []BodyField)
	walk = func(op string, fields []BodyField) {
		for _, f := range fields {
			if f.Kind == "scalar" && f.Type == "" && len(f.Enum) == 0 {
				t.Errorf("%s: el campo %s es escalar y no tiene tipo", op, f.Name)
			}
			walk(op, f.Children)
		}
	}
	for _, o := range ops {
		if o.Body != nil {
			walk(o.OperationID, o.Body.Fields)
		}
	}
}

// TestNullOnlyBodyFieldIsNotOfferedAsAFlag: un campo declarado `{"type":"null"}`
// (el contrato lo reserva: solo admite null) se trata como uno prohibido, igual
// que el esquema `false`. Ofrecerlo como flag escalar sin tipo conducía a un 422.
func TestNullOnlyBodyFieldIsNotOfferedAsAFlag(t *testing.T) {
	const raw = `{
  "openapi": "3.1.0",
  "info": {"title": "contrato de prueba", "version": "1.0.0"},
  "paths": {
    "/companies/{company}/things": {
      "post": {
        "operationId": "public-api.v1.things.create",
        "summary": "operación de prueba",
        "parameters": [{"name": "company", "in": "path", "required": true, "schema": {"type": "string"}}],
        "requestBody": {"content": {"application/json": {"schema": {
          "type": "object",
          "properties": {
            "name": {"type": "string"},
            "expected_version": {"type": "null"},
            "nested": {"type": "object", "properties": {"escalation": {"type": "null"}, "kept": {"type": "integer"}}}
          }
        }}}},
        "responses": {"200": {"description": "ok", "content": {"application/json": {"schema": {"type": "object"}}}}}
      }
    }
  }
}`
	ops, _, err := LoadFrom([]byte(raw))
	if err != nil || len(ops) != 1 || ops[0].Body == nil {
		t.Fatalf("LoadFrom: ops=%d err=%v", len(ops), err)
	}
	fields := indexFields(ops[0].Body.Fields)
	if fields["name"] == nil {
		t.Fatal("el campo `name` debe seguir presente")
	}
	if fields["expected_version"] != nil {
		t.Errorf("`expected_version` (solo null) no debe ofrecerse: %+v", *fields["expected_version"])
	}
	nested := fields["nested"]
	if nested == nil {
		t.Fatal("falta el objeto `nested`")
	}
	children := indexFields(nested.Children)
	if children["escalation"] != nil || children["kept"] == nil {
		t.Errorf("hijos de nested = %v: `escalation` fuera y `kept` dentro", children)
	}
}
