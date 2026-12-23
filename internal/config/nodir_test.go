package config

import (
	"errors"
	"os"
	"testing"

	"github.com/zalando/go-keyring"
)

// sinLlaveroNiCarpeta deja la máquina sin llavero y sin carpeta de
// configuración propia, y devuelve el directorio temporal compartido que se
// usaría si la CLI recurriera a él.
func sinLlaveroNiCarpeta(t *testing.T) string {
	t.Helper()
	keyring.MockInitWithError(errors.New("sin llavero"))
	t.Cleanup(keyring.MockInit)

	compartido := t.TempDir()
	t.Setenv("TMPDIR", compartido)
	t.Setenv("HOME", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	return compartido
}

func TestSinLlaveroNiCarpetaNoSeUsaUnDirectorioCompartido(t *testing.T) {
	compartido := sinLlaveroNiCarpeta(t)

	store, _ := NewStore()

	if _, err := store.GetKey("default"); !errors.Is(err, ErrNoConfigDir) {
		t.Fatalf("GetKey: se esperaba ErrNoConfigDir, got %v", err)
	}
	if err := store.SetKey("default", "fact_test_aaaaaaaaaaaaaaaaaaaaaaaa"); !errors.Is(err, ErrNoConfigDir) {
		t.Fatalf("SetKey: se esperaba ErrNoConfigDir, got %v", err)
	}
	if err := store.DeleteKey("default"); !errors.Is(err, ErrNoConfigDir) {
		t.Fatalf("DeleteKey: se esperaba ErrNoConfigDir, got %v", err)
	}

	entries, err := os.ReadDir(compartido)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("no se debe escribir nada en el directorio compartido: %v", entries)
	}
}

func TestUnaCredencialDejadaEnElDirectorioCompartidoNoSeLee(t *testing.T) {
	compartido := sinLlaveroNiCarpeta(t)
	ajena := "[profiles.default]\napi_key = 'fact_live_bbbbbbbbbbbbbbbbbbbbbbbb'\n"
	if err := os.WriteFile(compartido+"/factuarea-config.toml", []byte(ajena), 0o644); err != nil {
		t.Fatal(err)
	}

	store, _ := NewStore()
	res, err := ResolveAPIKey("", "", func(string) string { return "" }, store)

	if !errors.Is(err, ErrNoConfigDir) {
		t.Fatalf("se esperaba ErrNoConfigDir, got %v", err)
	}
	if res.APIKey != "" {
		t.Fatal("se ha leído la credencial del directorio compartido")
	}
}

func TestSinCarpetaLaKeyPorEntornoOStdinSigueValiendo(t *testing.T) {
	sinLlaveroNiCarpeta(t)
	store, _ := NewStore()

	res, err := ResolveAPIKey("", "", func(k string) string {
		if k == EnvAPIKey {
			return "fact_test_cccccccccccccccccccccccc"
		}
		return ""
	}, store)
	if err != nil || res.Source != "env" {
		t.Fatalf("env: %v %q", err, res.Source)
	}

	res, err = ResolveAPIKey("fact_test_dddddddddddddddddddddddd", "", func(string) string { return "" }, store)
	if err != nil || res.Source != "stdin" {
		t.Fatalf("stdin: %v %q", err, res.Source)
	}
}
