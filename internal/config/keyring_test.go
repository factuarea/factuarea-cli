package config

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zalando/go-keyring"
)

const storedKey = "fact_test_cccccccccccccccccccccccc"

// fakeKeyring cuenta las llamadas; `hang` hace de llavero que no responde.
type fakeKeyring struct {
	mu     sync.Mutex
	calls  []string
	items  map[string]string
	setErr error
	delay  time.Duration
	hang   func() error
}

func (f *fakeKeyring) enter(call string) error {
	f.mu.Lock()
	f.calls = append(f.calls, call)
	f.mu.Unlock()
	time.Sleep(f.delay)
	if f.hang != nil {
		return f.hang()
	}
	return nil
}

func (f *fakeKeyring) Get(_, user string) (string, error) {
	if err := f.enter("get"); err != nil {
		return "", err
	}
	if key, ok := f.items[user]; ok {
		return key, nil
	}
	return "", keyring.ErrNotFound
}

func (f *fakeKeyring) Set(_, _, _ string) error {
	if err := f.enter("set"); err != nil {
		return err
	}
	return f.setErr
}

func (f *fakeKeyring) Delete(_, _ string) error { return f.enter("delete") }

func (f *fakeKeyring) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

func useKeyring(t *testing.T, fake *fakeKeyring) *bytes.Buffer {
	t.Helper()
	previous, timeout, notice, writer := Keyring, keyringTimeout, keyringNoticeDelay, keyringNotices
	notices := &bytes.Buffer{}
	Keyring, keyringNotices = fake, notices
	t.Cleanup(func() {
		Keyring, keyringTimeout, keyringNoticeDelay, keyringNotices = previous, timeout, notice, writer
	})
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	return notices
}

func noEnv(string) string { return "" }

// hungKeyring no responde hasta que termina la prueba.
func hungKeyring(t *testing.T) *fakeKeyring {
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	return &fakeKeyring{hang: func() error { <-release; return errors.New("cerrado") }}
}

// within falla en vez de quedarse colgada si la orden no vuelve.
func within(t *testing.T, limit time.Duration, call func() error) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- call() }()
	select {
	case err := <-done:
		return err
	case <-time.After(limit):
		t.Fatalf("no ha vuelto en %s", limit)
		return nil
	}
}

func TestKeyringIsUntouchedUntilAStoredKeyIsNeeded(t *testing.T) {
	fake := &fakeKeyring{}
	useKeyring(t, fake)
	env := func(name string) string {
		if name == EnvAPIKey {
			return storedKey
		}
		return ""
	}
	store := NewLazyStore()
	for _, resolve := range []func() (Resolution, error){
		func() (Resolution, error) { return ResolveAPIKey("", "", env, store) },
		func() (Resolution, error) { return ResolveAPIKey(storedKey, "", noEnv, store) },
	} {
		if res, err := resolve(); err != nil || res.APIKey != storedKey {
			t.Fatalf("resolución: %+v %v", res, err)
		}
	}
	if fake.count() != 0 {
		t.Errorf("con la clave en el entorno o por stdin se ha preguntado al llavero: %v", fake.calls)
	}
}

func TestStoredKeyIsStillReadFromTheKeyring(t *testing.T) {
	fake := &fakeKeyring{items: map[string]string{"default": storedKey}}
	useKeyring(t, fake)
	store := NewLazyStore()
	for range 2 {
		res, err := ResolveAPIKey("", "", noEnv, store)
		if err != nil || res.APIKey != storedKey || res.Source != "profile" {
			t.Fatalf("resolución: %+v %v", res, err)
		}
	}
	if got := strings.Join(fake.calls, " "); got != "set delete get get" {
		t.Errorf("llamadas = %q: la sonda se hace una sola vez", got)
	}
}

func TestUnavailableKeyringStillFallsBackToTheFile(t *testing.T) {
	useKeyring(t, &fakeKeyring{setErr: errors.New("sin llavero")})
	store, fallback := NewStore()
	path, err := ConfigFile()
	if err != nil {
		t.Fatal(err)
	}
	provider, ok := store.(PathProvider)
	if !fallback || !ok || provider.Path() != path {
		t.Fatalf("fallback = %v, almacén %T", fallback, store)
	}
	if err := store.SetKey("default", storedKey); err != nil {
		t.Fatal(err)
	}
	if res, err := ResolveAPIKey("", "", noEnv, NewLazyStore()); err != nil || res.APIKey != storedKey {
		t.Fatalf("la clave guardada en el fichero no se lee: %+v %v", res, err)
	}
}

func TestHungKeyringGivesUpAndSaysHowToGoOn(t *testing.T) {
	fake := hungKeyring(t)
	notices := useKeyring(t, fake)
	keyringTimeout, keyringNoticeDelay = 200*time.Millisecond, 20*time.Millisecond

	err := within(t, 5*time.Second, func() error {
		_, err := ResolveAPIKey("", "", noEnv, NewLazyStore())
		return err
	})
	if !errors.Is(err, ErrKeyringTimeout) || !strings.Contains(err.Error(), EnvAPIKey) {
		t.Errorf("error = %v", err)
	}
	if fake.count() != 1 {
		t.Errorf("tras vencer el plazo no se vuelve a llamar: %v", fake.calls)
	}
	if !strings.Contains(notices.String(), "diálogo") {
		t.Errorf("falta el aviso de la espera: %q", notices)
	}
}

func TestHungKeyringFailsSavingAndDeleting(t *testing.T) {
	useKeyring(t, hungKeyring(t))
	keyringTimeout = 100 * time.Millisecond

	for name, operation := range map[string]func(Store) error{
		"guardar": func(s Store) error { return s.SetKey("default", storedKey) },
		"borrar":  func(s Store) error { return s.DeleteKey("default") },
	} {
		err := within(t, 5*time.Second, func() error {
			store, fallback := NewStore()
			if fallback {
				return errors.New("un llavero colgado no autoriza a cambiar de almacén")
			}
			return operation(store)
		})
		if !errors.Is(err, ErrKeyringTimeout) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestSlowKeyringAnswerIsNotCutShort(t *testing.T) {
	fake := &fakeKeyring{items: map[string]string{"default": storedKey}, delay: 60 * time.Millisecond}
	notices := useKeyring(t, fake)
	keyringNoticeDelay = 10 * time.Millisecond

	res, err := ResolveAPIKey("", "", noEnv, NewLazyStore())
	if err != nil || res.APIKey != storedKey {
		t.Fatalf("resolución: %+v %v", res, err)
	}
	if notices.Len() == 0 {
		t.Error("una respuesta lenta avisa de que se está esperando")
	}
}

// TestMain hace de `security` colgado cuando la copia del binario se llama así.
func TestMain(m *testing.M) {
	if filepath.Base(os.Args[0]) == "security" {
		time.Sleep(time.Minute)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestHungKeyringLeavesNoSecurityProcess(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("solo macOS lanza un proceso para hablar con el llavero")
	}
	binary, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	fakeSecurity := filepath.Join(t.TempDir(), "security")
	if err := os.WriteFile(fakeSecurity, binary, 0o700); err != nil {
		t.Fatal(err)
	}

	exited := make(chan error, 1)
	var child *exec.Cmd
	useKeyring(t, &fakeKeyring{hang: func() error {
		child = exec.Command(fakeSecurity)
		err := child.Run()
		exited <- err
		return err
	}})
	keyringTimeout = 500 * time.Millisecond

	if err := within(t, 10*time.Second, func() error {
		_, err := ResolveAPIKey("", "", noEnv, NewLazyStore())
		return err
	}); !errors.Is(err, ErrKeyringTimeout) {
		t.Fatalf("error = %v", err)
	}
	select {
	case <-exited:
	case <-time.After(5 * time.Second):
		_ = child.Process.Kill()
		t.Fatal("el proceso `security` sigue vivo al vencer el plazo")
	}
}
