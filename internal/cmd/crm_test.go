package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/factuarea/factuarea-cli/internal/exit"
)

// Superficie del CRM: grupo de comandos → acciones. Los nombres son públicos:
// cambiar una fila es romper a quien ya usa el comando.
var crmSurface = map[string]string{
	"contacts lead": "assign bulk-update change-stage disqualify erasure-preview export history qualify " +
		"record-consent reopen show stats update",
	"crm access":                 "context credential-context",
	"crm access-policies":        "list set",
	"crm activities":             "change-status comment create create-original list log-email response-sla show stats update",
	"crm activities attachments": "delete show upload",
	"crm capture-forms": "list metrics metrics-summary prepare-save publish reauthorize rotate-access save " +
		"save-original show",
	"crm capture-submissions": "create list replay show",
	"crm configuration": "archive-field-definition enable-contact-lifecycle export-field-values list options " +
		"preview-field-values replace-field-values save-field-definition save-field-option show-field-values",
	"crm contact-people": "archive create duplicates interactions list merge merge-preview normalization-preview " +
		"options set-relationships show update",
	"crm documents": "archive download invoice-original link list rename replace-version restore " +
		"restore-original revoke-share share show upload",
	"crm entity-exports":   "create download show",
	"crm forecast":         "series show",
	"crm imports":          "apply apply-original preview recovery-preview show",
	"crm insights":         "funnel stage-flow stalled",
	"crm insights exports": "create download show",
	"crm make-webhooks":    "attach detach prepare show-delivery",
	"crm opportunities": "bulk-update close create create-original export health list move-stage " +
		"move-stage-original reopen set-participants show timeline trend update",
	"crm opportunities documents": "candidates convert-quote-to-invoice create-quote financial-summary link list unlink",
	"crm opportunities lines": "add add-original quote-preview remove remove-original replace replace-original " +
		"totals update update-original",
	"crm pipelines":              "archive archive-preview create list show update",
	"crm pipelines loss-reasons": "save",
	"crm pipelines stages":       "archive reorder save save-health-configuration",
	"crm sales-goals":            "archive breakdown create drill-through list progress series update",
	"crm sales-teams":            "archive create list set-member show update",
	"crm saved-views": "create create-receipt delete delete-receipt export export-receipt list records show " +
		"show-export update update-receipt",
	"crm stage-playbooks": "create publish show update",
	"crm task-links":      "availability create list unlink update",
}

const crmCommandsCount = 177

func isCRMCommand(command string) bool {
	return strings.HasPrefix(command, "factuarea crm ") || strings.HasPrefix(command, "factuarea contacts lead ")
}

func TestCRMSurfaceIsExactlyTheContractSet(t *testing.T) {
	want := map[string]bool{}
	for group, actions := range crmSurface {
		for _, action := range strings.Fields(actions) {
			want["factuarea "+group+" "+action] = true
		}
	}
	got := map[string]map[string]any{}
	for command, e := range erpManifestByCommand(t) {
		if isCRMCommand(command) {
			got[command] = e
		}
	}
	if len(want) != crmCommandsCount || len(got) != crmCommandsCount {
		t.Errorf("tabla %d, manifiesto %d, quiero %d", len(want), len(got), crmCommandsCount)
	}
	for command := range want {
		if _, ok := got[command]; !ok {
			t.Errorf("%s: está en la tabla y no en el manifiesto", command)
		}
	}
	for command, e := range got {
		if !want[command] {
			t.Errorf("%s: está en el manifiesto y no en la tabla", command)
		}
		args := manifestStringList(e, "args")
		if len(args) == 0 || args[0] != companyPathParam {
			t.Errorf("%s: args = %v, quiero que empiecen por la empresa", command, args)
		}
		if scope, _ := e["required_scope"].(string); scope == "" {
			t.Errorf("%s: sin required_scope", command)
		}
	}
}

func TestCRMNamesNeitherRepeatTheAreaNorCollide(t *testing.T) {
	all := erpManifestByCommand(t)
	for command := range all {
		if !isCRMCommand(command) {
			continue
		}
		words := strings.Fields(command)[1:]
		for _, word := range words[1:] {
			if strings.HasPrefix(word, "crm") {
				t.Errorf("%s: repite el área", command)
			}
		}
		if action := words[len(words)-1]; action == "index" || action == "get" {
			t.Errorf("%s: la acción se llama list o show", command)
		}
		for i := 3; i < len(words)+1; i++ {
			group := strings.Join(append([]string{"factuarea"}, words[:i-1]...), " ")
			if _, clash := all[group]; clash {
				t.Errorf("%s: %q es comando y grupo a la vez", command, group)
			}
		}
	}
}

func TestCRMIrreversiblesNeedConfirmation(t *testing.T) {
	want := []string{
		"factuarea crm capture-forms rotate-access",
		"factuarea crm opportunities documents convert-quote-to-invoice",
		"factuarea crm saved-views delete",
	}
	var got []string
	for command, e := range erpManifestByCommand(t) {
		if irreversible, _ := e["irreversible"].(bool); irreversible && isCRMCommand(command) {
			got = append(got, command)
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("irreversibles = %v, quiero %v", got, want)
	}
	tasksTestServer(t, `"*"`, func(_ http.ResponseWriter, r *http.Request) {
		t.Errorf("sin --confirm no sale ninguna escritura: %s %s", r.Method, r.URL.Path)
	})
	_, _, err := runTasksCLI(t, "crm", "saved-views", "delete", "view-1", "-d", `{"expected_version":1,"confirmed":true}`)
	if exit.ForError(err) != exit.Usage || !strings.Contains(err.Error(), "--confirm") {
		t.Fatalf("esperaba pedir --confirm, got %v", err)
	}
}

type crmRequest struct {
	method, path, query, key, body string
}

// crmServer responde a todo con `data` vacío y apunta lo que recibe, con una
// clave de producción: es el único entorno en el que el CRM responde.
func crmServer(t *testing.T) *[]crmRequest {
	t.Helper()
	got := &[]crmRequest{}
	tasksTestServer(t, `"*"`, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*got = append(*got, crmRequest{r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Get("Idempotency-Key"), string(body)})
		_, _ = w.Write([]byte(`{"data":{}}`))
	})
	t.Setenv("FACTUAREA_API_KEY", "fact_live_aaaaaaaaaaaaaaaaaaaaaaaa")
	return got
}

func TestCRMReadsOfAWriteResultNeedNoLiveFlag(t *testing.T) {
	for _, op := range generatedOps() {
		if op.Method == http.MethodGet && op.isMutating() {
			t.Errorf("%s: un GET no muta", commandPath(op))
		}
	}
	got := crmServer(t)
	hash := strings.Repeat("a", 64)
	if _, _, err := runTasksCLI(t, "crm", "opportunities", "create-original",
		"--idempotency-key", "alta-1", "--original_body_sha256", hash); err != nil {
		t.Fatalf("es una lectura: %v", err)
	}
	want := crmRequest{"GET", "/v1/companies/acme_co/crm/opportunity/create/original", "original_body_sha256=" + hash, "alta-1", ""}
	if len(*got) != 1 || (*got)[0] != want {
		t.Fatalf("peticiones = %+v, quiero %+v", *got, want)
	}
	_, _, err := runTasksCLI(t, "crm", "opportunities", "create-original", "--original_body_sha256", hash)
	if exit.ForError(err) != exit.Usage || !strings.Contains(err.Error(), "--idempotency-key") || len(*got) != 1 {
		t.Fatalf("sin la clave no hay nada que consultar: %v", err)
	}
}

func TestCRMWritesNeedLiveAndSendAKey(t *testing.T) {
	got := crmServer(t)
	args := []string{"crm", "activities", "create", "-d", `{"type":"call","title":"Llamar"}`}
	if _, _, err := runTasksCLI(t, args...); exit.ForError(err) != exit.Usage || len(*got) != 0 {
		t.Fatalf("una escritura sin --live no sale: %v %+v", err, *got)
	}
	if _, _, err := runTasksCLI(t, append(args, "--live")...); err != nil {
		t.Fatalf("con --live: %v", err)
	}
	if r := (*got)[0]; r.method != "POST" || r.path != "/v1/companies/acme_co/crm/crmactivity" || r.key == "" {
		t.Fatalf("petición = %+v", r)
	}
}

// El SHA-256 que piden las lecturas `*-original` es el del cuerpo enviado, y la
// CLI lo reescribe: el README lo saca de `--dry-run`, que ha de coincidir.
func TestCRMDryRunPrintsTheBodyThatIsSent(t *testing.T) {
	got := crmServer(t)
	file := filepath.Join(t.TempDir(), "alta.json")
	if err := os.WriteFile(file, []byte("{\n  \"type\": \"call\",\n  \"title\": \"Llamar <hoy>\"\n}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{"crm", "activities", "create", "--data-file", file, "--live"}
	printed, _, err := runTasksCLI(t, append(args, "--dry-run")...)
	if err != nil || len(*got) != 0 {
		t.Fatalf("--dry-run no llama a la API: %v %+v", err, *got)
	}
	if _, _, err := runTasksCLI(t, args...); err != nil {
		t.Fatal(err)
	}
	if sent := (*got)[0].body; sent+"\n" != printed {
		t.Fatalf("enviado %q, impreso %q", sent, printed)
	}
}

// Las exportaciones no escriben datos, pero se recuperan con la clave que se
// envió al pedirlas.
func TestCRMExportsRunWithoutLiveAndKeepTheirKey(t *testing.T) {
	got := crmServer(t)
	for _, args := range [][]string{
		{"crm", "saved-views", "export", "view-1", "--expected-version", "1", "--format", "csv"},
		{"crm", "entity-exports", "create", "-d", `{"id":"export-1","entity_type":"opportunity","columns":["title"],"confirmed":true}`},
	} {
		if _, _, err := runTasksCLI(t, append(args, "--idempotency-key", "exportacion-1")...); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		if r := (*got)[len(*got)-1]; r.method != "POST" || r.key != "exportacion-1" {
			t.Fatalf("%v: petición = %+v", args, r)
		}
	}
}

// Los filtros `deepObject` viajan con corchetes: `filters[status]=archived`.
func TestCRMDeepObjectFiltersTravelWithBrackets(t *testing.T) {
	for _, c := range []struct {
		args []string
		want url.Values
	}{
		{[]string{"crm", "sales-goals", "list", "--filters", "status=archived", "--filters", "search=Q1, norte"},
			url.Values{"filters[status]": {"archived"}, "filters[search]": {"Q1, norte"}}},
		{[]string{"crm", "sales-goals", "drill-through", "goal-1", "--filters", "opportunity_id=opp-1"},
			url.Values{"filters[opportunity_id]": {"opp-1"}}},
		{[]string{"invoices", "list", "--metadata", "erp=A-1,canal=web"},
			url.Values{"metadata[erp]": {"A-1"}, "metadata[canal]": {"web"}}},
	} {
		got := crmServer(t)
		if _, _, err := runTasksCLI(t, c.args...); err != nil {
			t.Fatalf("%v: %v", c.args, err)
		}
		if query, err := url.ParseQuery((*got)[0].query); err != nil || !reflect.DeepEqual(query, c.want) {
			t.Errorf("%v: query = %v, quiero %v", c.args, query, c.want)
		}
	}
}

// El cuerpo de `capture-submissions create` tiene un campo `idempotency_key`,
// distinto de la cabecera: va en `--body-idempotency-key`.
func TestCRMBodyKeyDoesNotCollideWithTheHeaderFlag(t *testing.T) {
	got := crmServer(t)
	if _, _, err := runTasksCLI(t, "crm", "capture-submissions", "create", "form-1", "--live",
		"--body-idempotency-key", "envio-1", "--idempotency-key", "cabecera-1", "--payload.name", "Ada"); err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal([]byte((*got)[0].body), &body); err != nil {
		t.Fatal(err)
	}
	if body["idempotency_key"] != "envio-1" || (*got)[0].key != "cabecera-1" {
		t.Fatalf("cuerpo = %v, cabecera = %q", body, (*got)[0].key)
	}
}

func TestCRMDocumentsUploadAndDownload(t *testing.T) {
	content := []byte("%PDF-1.7 contrato")
	tasksTestServer(t, `"*"`, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write(content)
			return
		}
		file, _, err := r.FormFile("file")
		if err != nil {
			t.Errorf("sin la parte `file`: %v", err)
			return
		}
		sent, _ := io.ReadAll(file)
		if string(sent) != string(content) || r.FormValue("title") != "Contrato" {
			t.Errorf("fichero = %q, title = %q", sent, r.FormValue("title"))
		}
		_, _ = w.Write([]byte(`{"data":{}}`))
	})
	dir := t.TempDir()
	source, target := filepath.Join(dir, "contrato.pdf"), filepath.Join(dir, "copia.pdf")
	if err := os.WriteFile(source, content, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := runTasksCLI(t, "crm", "documents", "upload", "--file-file", source, "-d", `{"title":"Contrato"}`); err != nil {
		t.Fatalf("subida: %v", err)
	}
	if _, _, err := runTasksCLI(t, "crm", "documents", "download", "document-1", "-o", target); err != nil {
		t.Fatalf("descarga: %v", err)
	}
	if saved, err := os.ReadFile(target); err != nil || string(saved) != string(content) {
		t.Fatalf("descargado = %q, %v", saved, err)
	}
}

func TestCRMOutOfPlanIsAPermissionError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == identityPath() {
			_, _ = w.Write([]byte(`{"data":{"api_key":{"scopes":["*"]}}}`))
			return
		}
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":{"type":"authorization_error","code":"module_not_in_plan","message":"sin CRM"}}`))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("FACTUAREA_API_KEY", "fact_live_aaaaaaaaaaaaaaaaaaaaaaaa")
	t.Setenv("FACTUAREA_BASE_URL", srv.URL)
	_, stderr, err := runTasksCLI(t, "crm", "opportunities", "list", "--json")
	if exit.ForError(err) != exit.Perm || !strings.Contains(stderr, "module_not_in_plan") {
		t.Fatalf("exit = %d, stderr = %s", exit.ForError(err), stderr)
	}
}
