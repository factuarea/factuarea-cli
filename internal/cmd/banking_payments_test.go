package cmd

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/factuarea/factuarea-cli/internal/exit"
)

const (
	paymentCompany = "acme_co"
	paymentID      = "0198bbbb-0000-7000-8000-0000000000f1"
	paymentBody    = `{"debtor_account_id":"0198bbbb-0000-7000-8000-0000000000a1","creditor_iban":"ES9121000418450200051332","amount":"10.00","remittance_information":"Prueba"}`
)

type paymentRequest struct{ method, path, key string }

// paymentsServer registra lo que llega, salvo la comprobación de scopes.
func paymentsServer(t *testing.T, scopes string) *[]paymentRequest {
	t.Helper()
	seen := &[]paymentRequest{}
	tasksTestServer(t, scopes, func(w http.ResponseWriter, r *http.Request) {
		*seen = append(*seen, paymentRequest{r.Method, r.URL.Path, r.Header.Get("Idempotency-Key")})
		_, _ = w.Write([]byte(`{"data":{}}`))
	})
	return seen
}

func paymentCommands() map[string][]string {
	return map[string][]string{
		"create":  {"bank-payments", "create", paymentCompany, "-d", paymentBody},
		"approve": {"bank-payments", "approve", paymentCompany, paymentID},
	}
}

func paymentConfirm(action string) string {
	if action == "approve" {
		return paymentID
	}
	return paymentCompany
}

func paymentFlag(t *testing.T, action, flag string) bool {
	t.Helper()
	cmd, _, err := NewRootCmd().Find([]string{"bank-payments", action})
	if err != nil {
		t.Fatal(err)
	}
	return cmd.Flags().Lookup(flag) != nil
}

func TestBankingPaymentsGroupPublishesSixOperations(t *testing.T) {
	want := map[string]string{
		"verify-payees": "bank_payments:read", "list": "bank_payments:read", "show": "bank_payments:read",
		"create": "bank_payments:write", "approve": "bank_payments:write", "cancel": "bank_payments:write",
	}
	got := map[string]string{}
	for command, e := range erpManifestByCommand(t) {
		if action, ok := strings.CutPrefix(command, "factuarea bank-payments "); ok {
			got[action], _ = e["required_scope"].(string)
		}
	}
	if len(got) != len(want) {
		t.Errorf("el grupo publica %v", got)
	}
	for action, scope := range want {
		if got[action] != scope {
			t.Errorf("%s: scope %q, quiero %q", action, got[action], scope)
		}
	}

	verify := realOp(t, "public-api.v1.bank_payments.verify_payees")
	if verify.Method != "POST" || verify.isMutating() || verify.Irreversible {
		t.Errorf("verify-payees es un POST de lectura: %s mutador=%v irreversible=%v", verify.Method, verify.isMutating(), verify.Irreversible)
	}
	for _, flag := range []string{"idempotency-key", "confirm"} {
		if paymentFlag(t, "verify-payees", flag) {
			t.Errorf("verify-payees no debe ofrecer --%s", flag)
		}
	}
	for action := range paymentCommands() {
		op := realOp(t, "public-api.v1.bank_payments."+action)
		if !op.IdempotencyRequired || !op.Irreversible || !paymentFlag(t, action, "idempotency-key") {
			t.Errorf("%s: exige clave, es irreversible y ofrece --idempotency-key", action)
		}
	}
}

func TestBankingPaymentsAlwaysSendAnIdempotencyKey(t *testing.T) {
	seen := paymentsServer(t, `"bank_payments:write"`)
	for action, args := range paymentCommands() {
		*seen = nil
		args = append(args, "--confirm", paymentConfirm(action))
		for _, extra := range [][]string{nil, nil, {"--idempotency-key", "k1"}, {"--idempotency-key", "k1"}} {
			if _, stderr, err := runTasksCLI(t, append(slices.Clone(args), extra...)...); err != nil {
				t.Fatalf("%s: %v (%s)", action, err, stderr)
			}
		}
		keys := []string{}
		for _, r := range *seen {
			keys = append(keys, r.key)
		}
		if len(keys) != 4 || keys[0] == "" || keys[1] == "" || keys[0] == keys[1] || keys[2] != "k1" || keys[3] != "k1" {
			t.Errorf("%s: claves enviadas %q", action, keys)
		}
	}
}

func TestBankingPaymentsNeedConfirmation(t *testing.T) {
	seen := paymentsServer(t, `"bank_payments:write"`)
	for action, args := range paymentCommands() {
		*seen = nil
		_, _, err := runTasksCLI(t, args...)
		if exit.ForError(err) != exit.Usage || len(*seen) != 0 {
			t.Errorf("%s sin --confirm: %v, peticiones %d", action, err, len(*seen))
		}
		if _, _, err := runTasksCLI(t, append(args, "--confirm", paymentConfirm(action))...); err != nil || len(*seen) != 1 {
			t.Errorf("%s con --confirm: %v, peticiones %d", action, err, len(*seen))
		}
	}

	// Crear actúa sobre la empresa entera: --company no la rellena.
	create := realOp(t, "public-api.v1.bank_payments.create")
	if len(create.PathParams) != 1 || create.PathParams[0].Name != companyPathParam {
		t.Fatalf("la ruta de crear cambió: %+v", create.PathParams)
	}
	*seen = nil
	_, _, err := runTasksCLI(t, "bank-payments", "create", "--company", paymentCompany, "-d", paymentBody, "--confirm", paymentCompany)
	if exit.ForError(err) != exit.Usage || len(*seen) != 0 {
		t.Errorf("--company no debe rellenar la empresa: %v, peticiones %d", err, len(*seen))
	}
}

func TestBankingPaymentsRequireTheWriteScope(t *testing.T) {
	seen := paymentsServer(t, `"bank_payments:read"`)
	for action, args := range paymentCommands() {
		*seen = nil
		args = append(args, "--confirm", paymentConfirm(action))
		_, _, err := runTasksCLI(t, args...)
		if exit.ForError(err) != exit.Perm || len(*seen) != 0 {
			t.Errorf("%s sin el scope: %v (código %d), peticiones %d", action, err, exit.ForError(err), len(*seen))
		}
		if _, _, err := runTasksCLI(t, append(args, "--skip-scope-check")...); err != nil || len(*seen) != 1 {
			t.Errorf("%s con --skip-scope-check decide el servidor: %v, peticiones %d", action, err, len(*seen))
		}
	}
}

func TestBankingPaymentsDoNotRunInProductionWithoutLive(t *testing.T) {
	seen := paymentsServer(t, `"bank_payments:write"`)
	t.Setenv("FACTUAREA_API_KEY", "fact_live_bbbbbbbbbbbbbbbbbbbbbbbb")
	for action, args := range paymentCommands() {
		_, _, err := runTasksCLI(t, append(args, "--confirm", paymentConfirm(action))...)
		if err == nil || !strings.Contains(err.Error(), "LIVE") || len(*seen) != 0 {
			t.Errorf("%s sin --live: %v, peticiones %d", action, err, len(*seen))
		}
	}
}
