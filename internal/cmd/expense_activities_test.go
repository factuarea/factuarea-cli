package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/factuarea/factuarea-cli/internal/exit"
)

const expenseActivityID = "0198aaaa-0000-7000-8000-0000000000a1"

type expenseRequest struct {
	method, path string
	query        url.Values
	body         map[string]any
}

func expenseServer(t *testing.T, status int, response string) (*httptest.Server, *expenseRequest) {
	t.Helper()
	last := &expenseRequest{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		*last = expenseRequest{method: r.Method, path: r.URL.Path, query: r.URL.Query()}
		_ = json.Unmarshal(raw, &last.body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(response))
	}))
	t.Cleanup(srv.Close)
	return srv, last
}

func TestCompanyActivitiesListIsAnUnpaginatedCompanyRead(t *testing.T) {
	e, ok := erpManifestByCommand(t)["factuarea company-activities list"]
	if !ok {
		t.Fatal("factuarea company-activities list: no está en el manifiesto")
	}
	if id, _ := e["operation_id"].(string); id != "public-api.v1.company_activities.list" {
		t.Errorf("operation_id = %q", id)
	}
	if scope, _ := e["required_scope"].(string); scope != "purchase_invoices:read" {
		t.Errorf("required_scope = %q, quiero purchase_invoices:read", scope)
	}
	if args := manifestStringList(e, "args"); !slices.Equal(args, []string{companyPathParam}) {
		t.Errorf("args = %v, quiero solo la empresa", args)
	}
	if e["mutating"] == true || e["paginated"] == true {
		t.Errorf("es una lectura sin paginación: mutating=%v paginated=%v", e["mutating"], e["paginated"])
	}

	srv, last := expenseServer(t, http.StatusOK, `{"data":[{"id":"`+expenseActivityID+`","object":"company_activity",`+
		`"name":"Clases de música","vat_deduction":"none","is_main":false,"archived_at":null}]}`)
	out, err := runCmd(t, srv.URL, "company-activities", "list", "--company", "acme_co", "--skip-scope-check", "--json")
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if last.method != http.MethodGet || last.path != "/v1/companies/acme_co/activities" {
		t.Errorf("petición %s %s", last.method, last.path)
	}
	if !strings.Contains(out, `"vat_deduction":"none"`) {
		t.Errorf("la salida pierde la respuesta: %s", out)
	}
}

func TestPurchaseInvoicesListFiltersByActivity(t *testing.T) {
	for _, tc := range []struct {
		flag, value string
	}{
		{"activity_id", expenseActivityID},
		{"activity_id", "none"},
		{"is_common_expense", "true"},
		{"is_common_expense", "false"},
	} {
		t.Run(tc.flag+"="+tc.value, func(t *testing.T) {
			srv, last := expenseServer(t, http.StatusOK, `{"data":[],"has_more":false,"next_cursor":null}`)
			if out, err := runCmd(t, srv.URL, "purchase-invoices", "list", "--company", "acme_co", "--skip-scope-check",
				"--"+tc.flag, tc.value, "--json"); err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			if got := last.query[tc.flag]; !slices.Equal(got, []string{tc.value}) {
				t.Errorf("%s = %v, quiero %q", tc.flag, got, tc.value)
			}
		})
	}
}

func TestPurchaseInvoiceWritesCarryTheActivity(t *testing.T) {
	update := []string{"update", "0198aaaa-0000-7000-8000-0000000000f1"}
	for _, tc := range []struct {
		name string
		args []string
		want map[string]any
	}{
		{"asignar", append(slices.Clone(update), "--activity-id", expenseActivityID), map[string]any{"activity_id": expenseActivityID}},
		{"quitar la actividad", append(slices.Clone(update), "--null-activity-id"), map[string]any{"activity_id": nil}},
		{"marcar como común", append(slices.Clone(update), "--is-common-expense"), map[string]any{"is_common_expense": true}},
		{"quitar la marca", append(slices.Clone(update), "--is-common-expense=false"), map[string]any{"is_common_expense": false}},
		{"alta con porcentajes", []string{"create", "-d", `{"external_invoice_number":"S-35","issued_on":"2026-10-15",` +
			`"is_common_expense":true,"lines":[{"description":"Gestoría","quantity":1,"unit_price":100,"vat_deductible_percentage":64.5},` +
			`{"description":"Teléfono","quantity":1,"unit_price":40,"vat_deductible_percentage":null}]}`},
			map[string]any{"external_invoice_number": "S-35", "issued_on": "2026-10-15", "is_common_expense": true, "lines": []any{
				map[string]any{"description": "Gestoría", "quantity": 1.0, "unit_price": 100.0, "vat_deductible_percentage": 64.5},
				map[string]any{"description": "Teléfono", "quantity": 1.0, "unit_price": 40.0, "vat_deductible_percentage": nil},
			}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv, last := expenseServer(t, http.StatusOK, `{"data":{}}`)
			args := append([]string{"purchase-invoices"}, tc.args...)
			if out, err := runCmd(t, srv.URL, append(args, "--company", "acme_co", "--skip-scope-check", "--json")...); err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			if !reflect.DeepEqual(last.body, tc.want) {
				t.Errorf("cuerpo = %v, quiero %v", last.body, tc.want)
			}
		})
	}

	got := erpManifestByCommand(t)
	for _, command := range []string{"factuarea purchase-invoices create", "factuarea purchase-invoices update"} {
		for _, field := range []string{"activity-id", "is-common-expense"} {
			if manifestBodyField(got[command], field) == nil {
				t.Errorf("%s: falta --%s", command, field)
			}
		}
	}
}

func TestExpenseActivityErrorsKeepCodeAndParam(t *testing.T) {
	for _, operation := range []string{"purchase_invoices.create", "purchase_invoices.update"} {
		responses, _ := erpOperation(t, operation)["responses"].(map[string]any)
		response, _ := responses["422"].(map[string]any)
		content, _ := erpDeref(t, response)["content"].(map[string]any)
		media, _ := content["application/json"].(map[string]any)
		examples, _ := media["examples"].(map[string]any)
		for _, name := range []string{"common_vat_percentage_required", "vat_deductibility_conflict", "invalid_expense_activity"} {
			example, ok := examples[name].(map[string]any)
			if !ok {
				t.Errorf("%s: el contrato no declara %s", operation, name)
				continue
			}
			want, _ := example["value"].(map[string]any)["error"].(map[string]any)
			response, _ := json.Marshal(example["value"])

			srv, _ := expenseServer(t, http.StatusUnprocessableEntity, string(response))
			out, err := runCmd(t, srv.URL, "purchase-invoices", "update", "0198aaaa-0000-7000-8000-0000000000f1",
				"--company", "acme_co", "--skip-scope-check", "--is-common-expense", "--json")
			if exit.ForError(err) != exit.Validation {
				t.Errorf("%s: código de salida %d (%v)", name, exit.ForError(err), err)
			}
			var got struct{ Error map[string]any }
			if err := json.Unmarshal([]byte(out), &got); err != nil {
				t.Fatalf("%s: la salida no es JSON: %s", name, out)
			}
			for _, key := range []string{"code", "param"} {
				if want[key] == nil || got.Error[key] != want[key] {
					t.Errorf("%s: %s = %v, quiero %v", name, key, got.Error[key], want[key])
				}
			}
			if subcode, ok := want["subcode"]; ok && got.Error["subcode"] != subcode {
				t.Errorf("%s: subcode = %v, quiero %v", name, got.Error["subcode"], subcode)
			}
		}
	}
}

func TestPurchaseInvoiceContractPublishesTheActivityFields(t *testing.T) {
	schema := erpDeref(t, map[string]any{"$ref": "#/components/schemas/PurchaseInvoice"})
	for _, field := range []string{"activity_id", "is_common_expense", "common_vat_percentage"} {
		if erpProperty(t, schema, field) == nil {
			t.Errorf("PurchaseInvoice no declara %s", field)
		}
	}
	if fields := erpItemProperties(t, schema, "lines"); !slices.Contains(fields, "vat_deductible_percentage") {
		t.Errorf("PurchaseInvoice.lines[] no declara vat_deductible_percentage: %v", fields)
	}
	for _, operation := range []string{"purchase_invoices.create", "purchase_invoices.update"} {
		_, body := erpRequestBody(t, operation)
		if fields := erpItemProperties(t, body, "lines"); !slices.Contains(fields, "vat_deductible_percentage") {
			t.Errorf("%s: lines[] no declara vat_deductible_percentage", operation)
		}
	}
}
