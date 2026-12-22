package cmd

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/factuarea/factuarea-cli/internal/apierr"
)

const (
	formCompany = "0198aaaa-0000-7000-8000-000000000001"
	formTask    = "0198aaaa-0000-7000-8000-000000000002"
)

// sentForm ejecuta una subida contra un servidor falso y devuelve las partes de
// texto recibidas.
func sentForm(t *testing.T, operationID, data string, args ...string) map[string]string {
	t.Helper()
	got := map[string]string{}
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("multipart: %v", err)
		} else {
			for name, values := range r.MultipartForm.Value {
				if len(values) != 1 {
					t.Errorf("la parte %q llega %d veces", name, len(values))
				}
				got[name] = values[0]
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{}}`))
	}))
	t.Cleanup(srv.Close)
	args = append(args, "--data", data, "--no-input")
	if _, _, err := runWithoutScopeCheck(t, realOp(t, "public-api.v1."+operationID), srv.URL, args...); err != nil {
		t.Fatal(err)
	}
	if requests != 1 {
		t.Fatalf("peticiones = %d, quiero 1", requests)
	}
	return got
}

func formFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "datos.csv")
	if err := os.WriteFile(path, []byte("a;b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func assertForm(t *testing.T, got, want map[string]string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("partes enviadas:\n  %q\nquiero:\n  %q", got, want)
	}
}

func TestMultipartNumbersTravelAsTyped(t *testing.T) {
	file := formFile(t)
	assertForm(t, sentForm(t, "verifactu.certificates.upload", `{"certificate_password":12345678}`,
		formCompany, "--file-certificate_file", file),
		map[string]string{"certificate_password": "12345678"})
	data := `{"power_of_attorney_reference":9007199254740993,"signer_tax_id":900719925474099312.34,` +
		`"signer_name":1000000,"valid_until":1000000.50,"kind":"1e+06","granted_on":"0001"}`
	assertForm(t, sentForm(t, "verifactu.representation.register", data, formCompany, "--file-document", file),
		map[string]string{
			"power_of_attorney_reference": "9007199254740993",
			"signer_tax_id":               "900719925474099312.34",
			"signer_name":                 "1000000",
			"valid_until":                 "1000000.50",
			"kind":                        "1e+06",
			"granted_on":                  "0001",
		})
	assertForm(t, sentForm(t, "tasks.attachments.create", `{"note":-2500.75}`, formCompany, formTask, "--file-file", file),
		map[string]string{"note": "-2500.75"})
}

func TestMultipartOmitsNull(t *testing.T) {
	data := `{"signer_name":"Ada","valid_until":null,"power_of_attorney_reference":""}`
	assertForm(t, sentForm(t, "verifactu.representation.register", data, formCompany, "--file-document", formFile(t)),
		map[string]string{"signer_name": "Ada", "power_of_attorney_reference": ""})
}

func TestMultipartBooleansAreOneOrZero(t *testing.T) {
	file := formFile(t)
	assertForm(t, sentForm(t, "sales_orders.import", `{"auto_create_series":true}`,
		formCompany, "--file-file", file, "--confirm", formCompany),
		map[string]string{"auto_create_series": "1"})
	assertForm(t, sentForm(t, "contacts.import", `{"dry_run":false}`, formCompany, "--file-file", file),
		map[string]string{"dry_run": "0"})
}

func TestMultipartListsAndObjectsUseBrackets(t *testing.T) {
	file := formFile(t)
	data := `{"target_roles":["customer","supplier"],"mapping":{"name":"Razón \"social\"","tax_id":"N.I.F.","email":null}}`
	assertForm(t, sentForm(t, "contacts.import", data, formCompany, "--file-file", file), map[string]string{
		"target_roles[0]": "customer",
		"target_roles[1]": "supplier",
		"mapping[name]":   `Razón "social"`,
		"mapping[tax_id]": "N.I.F.",
	})
	assertForm(t, sentForm(t, "managed_accounts.imports.preview", `{"options":{"send_email":true,"confirm_plan_changes":false}}`,
		"--file-accounts_file", file), map[string]string{
		"options[send_email]":           "1",
		"options[confirm_plan_changes]": "0",
	})
	assertForm(t, sentForm(t, "warehouses.preview_import", `{"mapping":{"Cód. almacén [2024":"code"}}`, formCompany, "--file-file", file),
		map[string]string{"mapping[Cód. almacén [2024]": "code"})
}

// La documentación de la API nombra la lista `target_roles[]`: en `-d` valen los
// dos nombres. `target_roles[][0]` lo descarta el servidor sin error.
func TestMultipartBracketedListNames(t *testing.T) {
	file := formFile(t)
	for _, operation := range []string{"contacts.import", "contacts.preview_import"} {
		for _, name := range []string{"target_roles", "target_roles[]"} {
			assertForm(t, sentForm(t, operation, `{"`+name+`":["customer","supplier"]}`, formCompany, "--file-file", file),
				map[string]string{"target_roles[0]": "customer", "target_roles[1]": "supplier"})
		}
		assertForm(t, sentForm(t, operation, `{"target_roles[]":"customer"}`, formCompany, "--file-file", file),
			map[string]string{"target_roles[]": "customer"})
	}
	_, _, err := runWithoutScopeCheck(t, realOp(t, "public-api.v1.contacts.import"), "http://127.0.0.1:1",
		formCompany, "--file-file", file, "--data", `{"target_roles":["customer"],"target_roles[]":["supplier"]}`)
	var usage *apierr.UsageError
	if !errors.As(err, &usage) {
		t.Errorf("los dos nombres a la vez se pisarían: error = %v, quiero un error de uso", err)
	}
}

func TestMultipartKeysPHPWouldCutTravelAsJSON(t *testing.T) {
	file := formFile(t)
	for header, want := range map[string]string{
		`Importe [EUR]`:    `{"Fecha":"date","Importe [EUR]":"line_price"}`,
		`Precio\nunitario`: `{"Fecha":"date","Precio\nunitario":"line_price"}`,
	} {
		got := sentForm(t, "sales_orders.preview_import",
			`{"mapping":{"`+header+`":"line_price","Fecha":"date"}}`, formCompany, "--file-file", file)
		assertForm(t, got, map[string]string{"mapping": want})
	}
}

func TestMultipartKeepsPreSerializedStrings(t *testing.T) {
	got := sentForm(t, "sales_orders.preview_import",
		`{"mapping":"{\"Fecha\":\"date\"}","auto_create_series":"0"}`, formCompany, "--file-file", formFile(t))
	assertForm(t, got, map[string]string{"mapping": `{"Fecha":"date"}`, "auto_create_series": "0"})
}

func TestMultipartRejectsInvalidData(t *testing.T) {
	file := formFile(t)
	for _, data := range []string{`[1]`, `{"a":1} x`, `null`, `{`} {
		_, _, err := runWithoutScopeCheck(t, realOp(t, "public-api.v1.contacts.import"), "http://127.0.0.1:1",
			formCompany, "--file-file", file, "--data", data)
		var usage *apierr.UsageError
		if !errors.As(err, &usage) {
			t.Errorf("%q: error = %v, quiero un error de uso", data, err)
		}
	}
}

func TestJSONBodyKeepsNumbersAsTyped(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = string(body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{}}`))
	}))
	t.Cleanup(srv.Close)
	op := genOp{
		OperationID: "public-api.v1.widgets.create", Method: "POST", Path: "/widgets",
		Body: &genBody{Kind: "json", Fields: []genBodyField{{Name: "amount", Type: "number", Kind: "scalar"}}},
	}
	literal := `{"amount":1000000.50,"cents":9007199254740993,"negative":-0.10}`
	if _, _, err := runOp(t, op, srv.URL, "--data", literal); err != nil {
		t.Fatal(err)
	}
	if got != literal {
		t.Errorf("cuerpo con --data = %s, quiero %s", got, literal)
	}
	if _, _, err := runOp(t, op, srv.URL, "--amount", "1000000.50"); err != nil {
		t.Fatal(err)
	}
	if got != `{"amount":1000000.5}` {
		t.Errorf("cuerpo con --amount = %s", got)
	}
}
