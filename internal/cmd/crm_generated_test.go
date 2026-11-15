package cmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/factuarea/factuarea-cli/internal/exit"
	"github.com/factuarea/factuarea-cli/internal/output"
)

// Pruebas del CRM GENERADO (fase 9, task 9.5): se ejecuta el árbol real de la
// CLI (`factuarea crm-leads …`), no un descriptor sintético, contra un servidor
// de pruebas. El CRM no tiene código a mano: lo que se comprueba es que lo
// generado llama al path del eje de empresa y que los errores de módulo y de
// plan del contrato llegan al usuario con su código.

// crmLeadsCompany es el identificador de empresa que usan estas pruebas.
const crmLeadsCompany = "acme_co"

// crmLeadsPath es el path del listado y la alta de leads para una empresa.
func crmLeadsPath(company string) string {
	return "/v1/companies/" + company + "/" + "crm" + "/leads"
}

func crmRoot(t *testing.T, baseURL string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	companyTestEnv(t, baseURL)
	root := NewRootCmd()
	var out, errb strings.Builder
	root.SetOut(&out)
	root.SetErr(&errb)
	root.SetArgs(append(args, "--skip-scope-check"))
	err = root.Execute()
	return out.String(), errb.String(), err
}

func TestCrmGeneratedReadCallsTheCompanyAxisPath(t *testing.T) {
	srv, seen := recordingServer(t, func(w http.ResponseWriter, _ int) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"lead_1","name":"Prospecto"}],"has_more":false,"next_cursor":null}`))
	})
	out, _, err := crmRoot(t, srv.URL, "crm-leads", "index", "--company", crmLeadsCompany, "--json")
	if err != nil {
		t.Fatalf("crm-leads index: %v", err)
	}
	got := seen()
	if len(got) != 1 || got[0].method != "GET" || got[0].path != crmLeadsPath(crmLeadsCompany) {
		t.Fatalf("petición = %+v, quiero GET %s", got, crmLeadsPath(crmLeadsCompany))
	}
	if !strings.Contains(out, "Prospecto") {
		t.Errorf("la respuesta no llegó a la salida: %q", out)
	}
}

// La empresa también se resuelve sola cuando la credencial alcanza un NIF.
func TestCrmGeneratedReadResolvesTheCompanyFromTheScope(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		paths = append(paths, r.URL.Path)
		if r.URL.Path == identityPath() {
			_, _ = w.Write([]byte(scopeOne)) // la credencial alcanza un solo NIF
			return
		}
		_, _ = w.Write([]byte(`{"data":[],"has_more":false,"next_cursor":null}`))
	}))
	t.Cleanup(srv.Close)
	if _, _, err := crmRoot(t, srv.URL, "crm-leads", "index", "--json"); err != nil {
		t.Fatalf("crm-leads index sin --company: %v", err)
	}
	want := crmLeadsPath(scopeFirstID)
	if len(paths) == 0 || paths[len(paths)-1] != want {
		t.Fatalf("rutas = %v, la última debe ser %s", paths, want)
	}
}

func TestCrmGeneratedWriteSendsBodyAndIdempotencyKeyToTheAxisPath(t *testing.T) {
	srv, seen := recordingServer(t, func(w http.ResponseWriter, _ int) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"data":{"id":"lead_1","name":"Ana"}}`))
	})
	_, _, err := crmRoot(t, srv.URL, "crm-leads", "create", "--company", crmLeadsCompany, "--name", "Ana", "--email", "ana@example.com", "--json")
	if err != nil {
		t.Fatalf("crm-leads create: %v", err)
	}
	got := seen()
	if len(got) != 1 || got[0].method != "POST" || got[0].path != crmLeadsPath(crmLeadsCompany) {
		t.Fatalf("petición = %+v, quiero POST %s", got, crmLeadsPath(crmLeadsCompany))
	}
	if got[0].idem == "" {
		t.Error("toda escritura lleva Idempotency-Key")
	}
	var body map[string]any
	if err := json.Unmarshal(got[0].body, &body); err != nil {
		t.Fatalf("cuerpo no JSON %q: %v", got[0].body, err)
	}
	if body["name"] != "Ana" || body["email"] != "ana@example.com" {
		t.Errorf("cuerpo = %v, quiero name y email", body)
	}
}

// Un error de módulo o de plan del contrato (`feature_not_available_in_plan`,
// `module_not_available_in_sandbox`, 404 `unreleased`) se muestra con su código,
// tanto en texto como en JSON, y la salida es la de un error de API.
func TestCrmGeneratedContractErrorsAreShownWithTheirCode(t *testing.T) {
	cases := []struct {
		name, code, subcode string
		http, exit          int
	}{
		{"plan", "feature_not_available_in_plan", "plan", http.StatusForbidden, exit.Perm},
		{"sandbox", "module_not_available_in_sandbox", "sandbox", http.StatusForbidden, exit.Perm},
		{"sin publicar", "resource_not_found", "unreleased", http.StatusNotFound, exit.NotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv, _ := recordingServer(t, func(w http.ResponseWriter, _ int) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(c.http)
				_, _ = w.Write([]byte(`{"error":{"code":"` + c.code +
					`","subcode":"` + c.subcode + `","message":"módulo no disponible"}}`))
			})
			_, _, err := crmRoot(t, srv.URL, "crm-leads", "index", "--company", crmLeadsCompany)
			if err == nil {
				t.Fatal("el error del contrato debe terminar el comando con error")
			}
			if !strings.Contains(err.Error(), c.code) {
				t.Errorf("err = %q, debe citar el código %s", err.Error(), c.code)
			}
			if got := exit.ForError(err); got != c.exit {
				t.Errorf("exit = %d, quiero %d", got, c.exit)
			}
			var text, asJSON strings.Builder
			output.PrintError(&text, err, output.Human)
			output.PrintError(&asJSON, err, output.JSON)
			if !strings.Contains(text.String(), c.code) {
				t.Errorf("salida de texto %q sin el código %s", text.String(), c.code)
			}
			var payload struct {
				Error struct{ Code, Subcode string } `json:"error"`
			}
			if e := json.Unmarshal([]byte(asJSON.String()), &payload); e != nil || payload.Error.Code != c.code || payload.Error.Subcode != c.subcode {
				t.Errorf("salida JSON %q: código=%q subcódigo=%q, quiero %s/%s", asJSON.String(), payload.Error.Code, payload.Error.Subcode, c.code, c.subcode)
			}
		})
	}
}
