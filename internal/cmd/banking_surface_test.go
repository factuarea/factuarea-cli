package cmd

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/factuarea/factuarea-cli/internal/exit"
)

// Superficie de banca, tesorería, remesas y pagos: familia → scope → operaciones
// del contrato público, sin el prefijo `public-api.v1.`.
var bankingSurface = map[string]map[string][]string{
	"cuentas": {
		"bank_accounts:read": {
			"bank_accounts.list", "bank_accounts.show", "collection_account_assignments.list",
		},
		"bank_accounts:write": {
			"bank_accounts.archive", "bank_accounts.create", "bank_accounts.set_default",
			"bank_accounts.update", "collection_account_assignments.invoice_assign",
			"collection_account_assignments.invoice_remove", "collection_account_assignments.series_assign",
			"collection_account_assignments.series_remove",
		},
		"bank_balances:read": {
			"bank_position.show",
		},
	},
	"extractos": {
		"bank_transactions:read": {
			"bank_statements.list", "bank_statements.show",
		},
		"bank_transactions:write": {
			"bank_statements.delete", "bank_statements.import_confirm", "bank_statements.import_preview",
		},
	},
	"movimientos": {
		"bank_transactions:export": {
			"bank_transactions.export",
		},
		"bank_transactions:read": {
			"bank_transaction_attachments.download", "bank_transaction_attachments.list",
			"bank_transactions.list", "bank_transactions.show",
		},
		"bank_transactions:write": {
			"bank_transaction_attachments.delete", "bank_transaction_attachments.upload",
			"bank_transactions.create_manual", "bank_transactions.delete_manual",
			"bank_transactions.ignore", "bank_transactions.restore", "bank_transactions.split",
			"bank_transactions.update",
		},
	},
	"conexiones": {
		"bank_connections:connect": {
			"bank_connection_authorizations.create", "bank_connections.reauthorize",
			"bank_connections.revoke",
		},
		"bank_connections:read": {
			"bank_connection_accounts.list", "bank_connection_authorizations.show", "bank_connections.list",
			"bank_connections.show", "bank_institutions.list",
		},
		"bank_connections:write": {
			"bank_connection_accounts.link", "bank_connection_accounts.unlink", "bank_connections.sync",
		},
	},
	"conciliación": {
		"bank_transactions:read": {
			"bank_reconciliation_batches.show", "bank_reconciliations.preview",
			"bank_transactions.allocations", "bank_transactions.reconciliation_suggestions",
		},
		"bank_transactions:write": {
			"bank_reconciliation_batches.create", "bank_transactions.reconcile",
			"bank_transactions.reconciliation_suggestions_dismiss", "bank_transactions.unreconcile",
		},
	},
	"reglas": {
		"bank_transactions:read": {
			"bank_rule_proposals.list", "bank_rules.list", "bank_rules.show",
			"bank_transactions.suggestions",
		},
		"bank_transactions:write": {
			"bank_rule_proposals.accept", "bank_rule_proposals.dismiss", "bank_rules.create",
			"bank_rules.delete", "bank_rules.reorder", "bank_rules.update", "bank_transactions.categorize",
			"bank_transactions.create_expense", "bank_transactions.suggest_categories",
		},
	},
	"detección": {
		"bank_transactions:read": {
			"bank_detection_findings.list", "bank_detection_findings.show", "bank_internal_transfers.list",
			"bank_internal_transfers.show", "bank_loans.installments.list", "bank_loans.list",
			"bank_loans.schedule_preview", "bank_loans.show", "bank_settlement_groups.list",
			"bank_settlement_groups.show", "tax_report_payments.list", "tax_report_payments.show",
		},
		"bank_transactions:write": {
			"bank_detection_findings.confirm", "bank_detection_findings.dismiss", "bank_loans.archive",
			"bank_loans.create", "bank_loans.early_repayment", "bank_loans.installments.update",
			"bank_loans.update",
		},
	},
	"tesorería": {
		"bank_balances:read": {
			"treasury_reports.position",
		},
		"treasury:read": {
			"treasury_alert_rules.list", "treasury_alert_rules.show", "treasury_budgets.list",
			"treasury_budgets.show", "treasury_detected_recurrences.list", "treasury_forecast.show",
			"treasury_overview.show", "treasury_reports.budget_vs_actual",
			"treasury_reports.real_vs_forecast", "treasury_reports.unreconciled_aging",
			"treasury_scenarios.list", "treasury_scenarios.show", "treasury_scheduled_items.list",
			"treasury_scheduled_items.show",
		},
		"treasury:write": {
			"treasury_alert_rules.create", "treasury_alert_rules.delete", "treasury_alert_rules.update",
			"treasury_budgets.create", "treasury_budgets.delete", "treasury_budgets.update",
			"treasury_detected_recurrences.dismiss", "treasury_detected_recurrences.restore",
			"treasury_scenarios.create", "treasury_scenarios.delete", "treasury_scenarios.update",
			"treasury_scheduled_items.create", "treasury_scheduled_items.delete",
			"treasury_scheduled_items.update",
		},
	},
	"remesas": {
		"sepa_batches:read": {
			"sepa_batches.download_file", "sepa_batches.list", "sepa_batches.show",
		},
		"sepa_batches:write": {
			"sepa_batches.add_items", "sepa_batches.cancel", "sepa_batches.close", "sepa_batches.create",
			"sepa_batches.delete", "sepa_batches.issue", "sepa_batches.mark_sent",
			"sepa_batches.remove_item", "sepa_batches.status_report", "sepa_batches.update_item",
		},
		"sepa_mandates:read": {
			"sepa_creditor_identifiers.list", "sepa_mandates.evidence", "sepa_mandates.list",
			"sepa_mandates.pdf", "sepa_mandates.show", "sepa_mandates.signature_link",
		},
		"sepa_mandates:write": {
			"sepa_creditor_identifiers.archive", "sepa_creditor_identifiers.create",
			"sepa_mandates.confirm_b2b", "sepa_mandates.create", "sepa_mandates.delete",
			"sepa_mandates.record_evidence", "sepa_mandates.revoke",
			"sepa_mandates.signature_link_generate", "sepa_mandates.signature_link_regenerate",
			"sepa_mandates.signature_link_revoke", "sepa_mandates.signature_link_send",
		},
	},
	"pagos": {
		"bank_payments:read": {
			"bank_payments.list", "bank_payments.show", "bank_payments.verify_payees",
		},
		"bank_payments:write": {
			"bank_payments.approve", "bank_payments.cancel", "bank_payments.create",
		},
	},
}

const (
	bankingOperationsCount = 146
	bankingCompany         = "0198bbbb-0000-7000-8000-000000000001"
)

// Campos numéricos admitidos en los cuerpos de banca: ninguno es un importe.
var bankingNumericFields = map[string]string{
	"term_months":     "plazo en meses",
	"prenotice_days":  "días de preaviso",
	"threshold_count": "número de movimientos",
	"min_age_days":    "antigüedad en días",
	"cooldown_hours":  "horas entre avisos",
	"days":            "días de desplazamiento de un escenario",
}

func isBankingOperation(operationID string) bool {
	resource, _, _ := strings.Cut(strings.TrimPrefix(operationID, "public-api.v1."), ".")
	return strings.HasPrefix(resource, "bank_") || strings.HasPrefix(resource, "sepa_") ||
		strings.HasPrefix(resource, "treasury_") || resource == "tax_report_payments" ||
		resource == "collection_account_assignments"
}

func bankingOps() []genOp {
	return slices.DeleteFunc(generatedOps(), func(op genOp) bool { return !isBankingOperation(op.OperationID) })
}

// bankingPathValues rellena los parámetros de ruta con identificadores
// sintéticos.
func bankingPathValues(op genOp) []string {
	values := make([]string, len(op.PathParams))
	for i, p := range op.PathParams {
		values[i] = "0198bbbb-0000-7000-8000-00000000001" + strconv.Itoa(i)
		if p.Name == companyPathParam {
			values[i] = bankingCompany
		}
	}
	return values
}

// bankingManifest indexa por operación las entradas de banca del manifiesto.
func bankingManifest(t *testing.T) map[string]map[string]any {
	t.Helper()
	got := map[string]map[string]any{}
	for _, e := range erpManifestByCommand(t) {
		if id, _ := e["operation_id"].(string); isBankingOperation(id) {
			got[strings.TrimPrefix(id, "public-api.v1.")] = e
		}
	}
	return got
}

// bankingCounter levanta un servidor que cuenta las peticiones y guarda el tipo
// de contenido de la última.
func bankingCounter(t *testing.T) (*httptest.Server, *int, *string) {
	t.Helper()
	requests, contentType := new(int), new(string)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*requests++
		*contentType = r.Header.Get("Content-Type")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{}}`))
	}))
	t.Cleanup(srv.Close)
	return srv, requests, contentType
}

func TestBankingSurfaceIsExactlyTheContractSet(t *testing.T) {
	got := bankingManifest(t)
	want := map[string]string{}
	for family, byScope := range bankingSurface {
		if len(byScope) == 0 {
			t.Errorf("la familia %s no tiene operaciones", family)
		}
		for scope, operations := range byScope {
			for _, id := range operations {
				if _, dup := want[id]; dup {
					t.Errorf("%s aparece dos veces en la tabla", id)
				}
				want[id] = scope
			}
		}
	}
	if len(want) != bankingOperationsCount || len(got) != bankingOperationsCount {
		t.Errorf("tabla %d, manifiesto %d, quiero %d", len(want), len(got), bankingOperationsCount)
	}
	for id := range got {
		if _, ok := want[id]; !ok {
			t.Errorf("%s: está en el manifiesto y no en la tabla", id)
		}
	}
	for id, scope := range want {
		e, ok := got[id]
		if !ok {
			t.Errorf("%s: está en la tabla y no en el manifiesto", id)
			continue
		}
		if e["required_scope"] != scope {
			t.Errorf("%s: required_scope = %v, quiero %s", id, e["required_scope"], scope)
		}
		args := manifestStringList(e, "args")
		if len(args) == 0 || args[0] != companyPathParam {
			t.Errorf("%s: args = %v, quiero que empiecen por la empresa", id, args)
		}
		// Una irreversible sobre la empresa entera exige escribirla.
		want := map[string]any{companyPathParam: "--company"}
		if irreversible, _ := e["irreversible"].(bool); irreversible && len(args) == 1 {
			want = nil
		}
		if optional, _ := e["optional_args"].(map[string]any); !maps.Equal(optional, want) {
			t.Errorf("%s: optional_args = %v, quiero %v", id, optional, want)
		}
		if deprecated, _ := e["deprecated"].(bool); deprecated {
			t.Errorf("%s: marcada como deprecada", id)
		}
	}
}

func TestBankingSurfaceScopesBelongOnlyToBanking(t *testing.T) {
	scopes := []string{
		"bank_accounts:read", "bank_accounts:write", "bank_transactions:read", "bank_transactions:write",
		"bank_transactions:export", "bank_balances:read", "bank_connections:read", "bank_connections:write",
		"bank_connections:connect", "treasury:read", "treasury:write", "sepa_mandates:read", "sepa_mandates:write",
		"sepa_batches:read", "sepa_batches:write", "bank_payments:read", "bank_payments:write",
	}
	used := map[string]bool{}
	for family, byScope := range bankingSurface {
		for scope := range byScope {
			used[scope] = true
			if !slices.Contains(scopes, scope) {
				t.Errorf("%s usa un scope fuera de la lista: %s", family, scope)
			}
		}
	}
	for _, scope := range scopes {
		if !used[scope] {
			t.Errorf("ningún comando usa %s", scope)
		}
	}
	for command, e := range erpManifestByCommand(t) {
		scope, _ := e["required_scope"].(string)
		if id, _ := e["operation_id"].(string); slices.Contains(scopes, scope) && !isBankingOperation(id) {
			t.Errorf("%s usa %s sin ser de banca", command, scope)
		}
	}
}

func TestBankingSurfaceIrreversiblesMatchTheContract(t *testing.T) {
	got := bankingManifest(t)
	for _, id := range []string{
		"bank_transactions.reconcile", "bank_transactions.unreconcile", "bank_connections.revoke",
		"sepa_batches.issue", "sepa_batches.mark_sent", "sepa_batches.close", "sepa_batches.cancel",
		"bank_payments.create", "bank_payments.approve", "bank_statements.delete",
		"bank_transaction_attachments.delete", "bank_accounts.archive",
	} {
		if irreversible, _ := got[id]["irreversible"].(bool); !irreversible {
			t.Errorf("%s debe ser irreversible", id)
		}
	}
	for id, e := range got {
		irreversible, _ := e["irreversible"].(bool)
		declared, _ := erpOperation(t, id)["x-irreversible"].(bool)
		if irreversible != declared {
			t.Errorf("%s: irreversible = %v y el contrato dice %v", id, irreversible, declared)
		}
		if !irreversible {
			continue
		}
		if mutating, _ := e["mutating"].(bool); !mutating {
			t.Errorf("%s: irreversible y no mutadora", id)
		}
		if scope, _ := e["required_scope"].(string); strings.HasSuffix(scope, ":read") || strings.HasSuffix(scope, ":export") {
			t.Errorf("%s: irreversible con scope de lectura %s", id, scope)
		}
	}
}

func TestBankingSurfaceAmountsAreNeverNumeric(t *testing.T) {
	seen := map[string]bool{}
	var walk func(operation, name string, node map[string]any, depth int)
	walk = func(operation, name string, node map[string]any, depth int) {
		if node == nil || depth > 8 {
			return
		}
		node = erpDeref(t, node)
		types, _ := node["type"].([]any)
		if single, ok := node["type"].(string); ok {
			types = []any{single}
		}
		if slices.Contains(types, any("number")) || slices.Contains(types, any("integer")) {
			seen[name] = true
			if _, ok := bankingNumericFields[name]; !ok {
				t.Errorf("%s: el campo %s es numérico; un importe viaja como cadena decimal", operation, name)
			}
		}
		for _, combinator := range []string{"allOf", "anyOf", "oneOf"} {
			members, _ := node[combinator].([]any)
			for _, member := range members {
				child, _ := member.(map[string]any)
				walk(operation, name, child, depth+1)
			}
		}
		properties, _ := node["properties"].(map[string]any)
		for child, schema := range properties {
			next, _ := schema.(map[string]any)
			walk(operation, child, next, depth+1)
		}
		for _, key := range []string{"items", "additionalProperties"} {
			next, _ := node[key].(map[string]any)
			walk(operation, name, next, depth+1)
		}
	}
	for id := range bankingManifest(t) {
		body, _ := erpOperation(t, id)["requestBody"].(map[string]any)
		content, _ := body["content"].(map[string]any)
		for _, media := range content {
			m, _ := media.(map[string]any)
			schema, _ := m["schema"].(map[string]any)
			walk(id, "", schema, 0)
		}
	}
	for name := range bankingNumericFields {
		if !seen[name] {
			t.Errorf("%s ya no es un campo numérico de banca: retíralo de la lista", name)
		}
	}
	for id, e := range bankingManifest(t) {
		fields, _ := e["body_fields"].([]any)
		for _, raw := range fields {
			field, _ := raw.(map[string]any)
			name, _ := field["name"].(string)
			kind, _ := field["type"].(string)
			if kind != "number" && kind != "integer" {
				continue
			}
			if _, ok := bankingNumericFields[strings.ReplaceAll(name, "-", "_")]; !ok {
				t.Errorf("%s: la opción --%s es %s", id, name, kind)
			}
		}
	}
}

func TestBankingSurfaceReadsNeedNoLiveFlag(t *testing.T) {
	got := bankingManifest(t)
	for _, op := range bankingOps() {
		id := strings.TrimPrefix(op.OperationID, "public-api.v1.")
		if mutating, _ := got[id]["mutating"].(bool); op.Method == "GET" && mutating {
			t.Errorf("%s: un GET marcado como mutador", id)
		}
	}
	if mutating, _ := got["bank_transactions.export"]["mutating"].(bool); mutating {
		t.Error("bank-transactions export es una lectura")
	}

	srv, requests, _ := bankingCounter(t)
	t.Setenv("FACTUAREA_API_KEY", "fact_live_bbbbbbbbbbbbbbbbbbbbbbbb")
	t.Setenv("FACTUAREA_BASE_URL", srv.URL)
	run := func(args ...string) error {
		root := NewRootCmd()
		root.SetArgs(append(args, "--skip-scope-check", "--no-input"))
		export, _, err := root.Find([]string{"bank-transactions", "export"})
		if err != nil || export.Flags().Lookup("idempotency-key") != nil {
			t.Fatalf("export no debe ofrecer --idempotency-key (%v)", err)
		}
		return root.Execute()
	}
	out := filepath.Join(t.TempDir(), "movimientos.csv")
	if err := run("bank-transactions", "export", bankingCompany, "-o", out); err != nil || *requests != 1 {
		t.Fatalf("exportar sin --live: error %v, peticiones %d", err, *requests)
	}
	if _, err := os.Stat(out); err != nil {
		t.Error(err)
	}
	err := run("bank-accounts", "create", bankingCompany, "-d", "{}")
	if err == nil || !strings.Contains(err.Error(), "LIVE") || *requests != 1 {
		t.Fatalf("una escritura sin --live no debe salir: error %v, peticiones %d", err, *requests)
	}
}

func TestBankingSurfaceLoanScheduleFileIsOptional(t *testing.T) {
	srv, requests, contentType := bankingCounter(t)
	for i, id := range []string{"bank_loans.create", "bank_loans.schedule_preview"} {
		_, _, err := runOp(t, realOp(t, "public-api.v1."+id), srv.URL, bankingCompany, "-d", `{"name":"Préstamo"}`, "--skip-scope-check")
		if err != nil || exit.ForError(err) != exit.OK {
			t.Fatalf("%s sin --file-schedule_file: %v", id, err)
		}
		if *requests != i+1 || !strings.HasPrefix(*contentType, "multipart/form-data") {
			t.Errorf("%s: peticiones %d, content-type %q", id, *requests, *contentType)
		}
	}
}

// Filtros y campos que usan las pantallas de banca: opciones de cada comando y
// las que el contrato no publica.
func TestBankingSurfaceScreenParameters(t *testing.T) {
	got := bankingManifest(t)
	cases := []struct {
		operation     string
		flags, absent []string
		body, noBody  []string
	}{
		{operation: "bank_transactions.list", flags: []string{"proposal", "status", "booking_status", "direction", "amount_min", "amount_max"}},
		{operation: "bank_payments.list", flags: []string{"status", "expense_id", "remittance_id"}, absent: []string{"stage", "attention"}},
		{operation: "bank_detection_findings.list", flags: []string{"include_summary", "transaction_ids"}, absent: []string{"page", "per_page"}},
		{operation: "bank_loans.list", flags: []string{"include_summary", "page", "per_page"}},
		{operation: "treasury_forecast.show", flags: []string{"compare_scenarios", "all_items"}},
		{operation: "treasury_reports.budget_vs_actual", flags: []string{"history_periods"}},
		{operation: "treasury_reports.real_vs_forecast", flags: []string{"top"}},
		{operation: "treasury_detected_recurrences.list", flags: []string{"state"}},
		{operation: "sepa_batches.list", flags: []string{"kind"}},
		{operation: "sepa_mandates.list", flags: []string{"status"}},
		{operation: "bank_connection_authorizations.create", body: []string{"psu-type"}},
		{operation: "bank_reconciliations.preview", body: []string{"register-difference-as-commission"}, noBody: []string{"confirm-filed-period"}},
		{operation: "bank_transactions.reconcile", body: []string{"register-difference-as-commission", "confirm-filed-period"}},
		{operation: "bank_transactions.create_manual", body: []string{"category-id"}, noBody: []string{"value-date"}},
		{operation: "bank_transactions.create_expense", body: []string{"create-supplier", "counterparty-tax-id", "counterparty-name", "supplier-id"}},
		{operation: "bank_loans.installments.update", body: []string{"kind", "amount", "principal-part", "interest-part", "due-date"}},
		{operation: "treasury_alert_rules.create", body: []string{"type"}},
		{operation: "sepa_batches.create", body: []string{"concept", "creditor-identifier-id"}},
		{operation: "sepa_batches.update_item", body: []string{"vop-decision", "acknowledge-no-match"}},
		{operation: "bank_payments.create", body: []string{"remittance-information"}, noBody: []string{"requested-execution-date"}},
		{operation: "bank_payments.cancel", body: []string{"reason"}},
	}
	for _, tc := range cases {
		e, ok := got[tc.operation]
		if !ok {
			t.Errorf("%s: no está en el manifiesto", tc.operation)
			continue
		}
		flags := manifestFlagNames(e)
		for _, flag := range tc.flags {
			if !slices.Contains(flags, flag) {
				t.Errorf("%s: falta --%s (%v)", tc.operation, flag, flags)
			}
		}
		for _, flag := range tc.absent {
			if slices.Contains(flags, flag) {
				t.Errorf("%s: --%s no está publicado", tc.operation, flag)
			}
		}
		for _, field := range tc.body {
			if manifestBodyField(e, field) == nil {
				t.Errorf("%s: falta --%s", tc.operation, field)
			}
		}
		for _, field := range tc.noBody {
			if manifestBodyField(e, field) != nil {
				t.Errorf("%s: --%s no está publicado", tc.operation, field)
			}
		}
	}
	// Lo que vive en una lista de objetos viaja por -d y se lee en el contrato.
	for _, tc := range []struct{ operation, list, field string }{
		{"bank_reconciliation_batches.create", "items", "suggestion_id"},
		{"sepa_batches.add_items", "items", "purchase_invoice_id"},
	} {
		_, schema := erpRequestBody(t, tc.operation)
		if fields := erpItemProperties(t, schema, tc.list); !slices.Contains(fields, tc.field) {
			t.Errorf("%s: %s[] no declara %s (%v)", tc.operation, tc.list, tc.field, fields)
		}
	}
}
