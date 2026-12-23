package cmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/factuarea/factuarea-cli/internal/exit"
)

func bankingSampleFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "muestra.csv")
	if err := os.WriteFile(path, []byte("a;b\n1;2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// bankingInvocation son los argumentos mínimos para llegar a la red: ruta, un
// cuerpo vacío o los ficheros de la subida.
func bankingInvocation(op genOp, sample string) []string {
	args := append(bankingPathValues(op), "--no-input", "--skip-scope-check")
	switch {
	case op.Body == nil:
	case op.Body.Kind == "json":
		args = append(args, "-d", "{}")
	default:
		for _, field := range op.Body.FileFields {
			args = append(args, "--file-"+field, sample)
		}
	}
	return args
}

// goldenBankingIrreversibles cuenta las irreversibles de banca del árbol
// congelado.
func goldenBankingIrreversibles(t *testing.T) int {
	t.Helper()
	raw, err := os.ReadFile(commandTreeGoldenPath)
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		OperationID  string `json:"operation_id"`
		Irreversible bool   `json:"irreversible"`
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, row := range rows {
		if row.Irreversible && isBankingOperation(row.OperationID) {
			count++
		}
	}
	return count
}

func TestBankingIrreversiblesConfirmAndSendAKey(t *testing.T) {
	var keys []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		keys = append(keys, r.Header.Get("Idempotency-Key"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{}}`))
	}))
	t.Cleanup(srv.Close)
	sample := bankingSampleFile(t)

	walked := 0
	for _, op := range bankingOps() {
		if !op.Irreversible {
			continue
		}
		walked++
		args := bankingInvocation(op, sample)
		keys = nil
		_, _, err := runOp(t, op, srv.URL, args...)
		if exit.ForError(err) != exit.Usage || len(keys) != 0 {
			t.Errorf("%s sin --confirm: %v, peticiones %d", op.OperationID, err, len(keys))
		}
		args = append(args, "--confirm", op.confirmResourceID(bankingPathValues(op)))
		for _, extra := range [][]string{nil, {"--idempotency-key", "fija"}, {"--idempotency-key", "fija"}} {
			if _, _, err := runOp(t, op, srv.URL, append(slices.Clone(args), extra...)...); err != nil {
				t.Errorf("%s con --confirm: %v", op.OperationID, err)
			}
		}
		if len(keys) != 3 || keys[0] == "" || keys[1] != "fija" || keys[2] != "fija" {
			t.Errorf("%s: claves enviadas %q", op.OperationID, keys)
		}
	}

	t.Logf("irreversibles de banca recorridas: %d", walked)
	if want := goldenBankingIrreversibles(t); walked == 0 || walked != want {
		t.Errorf("recorridas %d, el árbol congelado declara %d", walked, want)
	}
}
