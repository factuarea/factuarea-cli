package cmd

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/factuarea/factuarea-cli/internal/config"
	"github.com/zalando/go-keyring"
)

type countingKeyring struct {
	calls int
	key   string
}

func (k *countingKeyring) Get(_, _ string) (string, error) {
	k.calls++
	if k.key == "" {
		return "", keyring.ErrNotFound
	}
	return k.key, nil
}
func (k *countingKeyring) Set(_, _, _ string) error { k.calls++; return nil }
func (k *countingKeyring) Delete(_, _ string) error { k.calls++; return nil }

func countKeyring(t *testing.T, key string) *countingKeyring {
	t.Helper()
	counter := &countingKeyring{key: key}
	previous := config.Keyring
	config.Keyring = counter
	t.Cleanup(func() { config.Keyring = previous })
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	return counter
}

func runRootArgs(t *testing.T, args ...string) error {
	t.Helper()
	root := NewRootCmd()
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	root.SetArgs(args)
	resetCompanyResolution()
	t.Cleanup(resetCompanyResolution)
	return root.Execute()
}

func authServer(t *testing.T) *[]string {
	t.Helper()
	seen := &[]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*seen = append(*seen, r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{}}`))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("FACTUAREA_BASE_URL", srv.URL)
	return seen
}

func TestCommandsWithAnEnvKeyNeverAskTheKeyring(t *testing.T) {
	counter := countKeyring(t, "")
	seen := authServer(t)
	t.Setenv("FACTUAREA_API_KEY", "fact_test_aaaaaaaaaaaaaaaaaaaaaaaa")

	for _, args := range [][]string{
		{"whoami"},
		{"api", "GET", "/v1/me"},
		{"invoices", "list", "--company", "acme_co", "--skip-scope-check"},
	} {
		if err := runRootArgs(t, args...); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
	if counter.calls != 0 || len(*seen) == 0 {
		t.Errorf("con FACTUAREA_API_KEY se ha preguntado %d veces al llavero (%d peticiones)", counter.calls, len(*seen))
	}
}

func TestLocalCommandsNeverAskTheKeyring(t *testing.T) {
	counter := countKeyring(t, "")
	t.Setenv("FACTUAREA_API_KEY", "")

	for _, args := range [][]string{
		{"version"}, {"commands", "--json"}, {"completion", "bash"}, {"--help"}, {"invoices", "list", "--help"},
		{"invoices", "create", "--dry-run", "-d", `{}`},
	} {
		if err := runRootArgs(t, args...); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
	if counter.calls != 0 {
		t.Errorf("un comando que no llama a la API ha preguntado %d veces al llavero", counter.calls)
	}
}

func TestStoredProfileKeyStillAuthenticates(t *testing.T) {
	const key = "fact_test_dddddddddddddddddddddddd"
	counter := countKeyring(t, key)
	seen := authServer(t)
	t.Setenv("FACTUAREA_API_KEY", "")

	if err := runRootArgs(t, "whoami"); err != nil {
		t.Fatal(err)
	}
	if counter.calls == 0 || len(*seen) == 0 || (*seen)[0] != "Bearer "+key {
		t.Errorf("llamadas al llavero %d, cabeceras %v", counter.calls, *seen)
	}
}
