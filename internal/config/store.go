package config

import (
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/pelletier/go-toml/v2"
	"github.com/zalando/go-keyring"
)

const keyringService = "factuarea-cli"

var ErrNotFound = errors.New("credencial no encontrada")

// ErrNoConfigDir: sin llavero del sistema y sin carpeta de configuración propia
// no hay dónde guardar ni de dónde leer la credencial. No se recurre a un
// directorio compartido como el temporal del sistema, donde otra cuenta de la
// máquina podría leerla o dejar la suya.
var ErrNoConfigDir = errors.New("no hay dónde guardar ni leer la credencial: el llavero del sistema no está disponible y no se encuentra tu carpeta de configuración. Define HOME (o XDG_CONFIG_HOME en Linux), o pasa la key con la variable de entorno FACTUAREA_API_KEY")

// noDirStore responde a todo con ErrNoConfigDir. La key pasada por entorno o
// stdin no llega a consultarlo.
type noDirStore struct{}

func (noDirStore) GetKey(string) (string, error) { return "", ErrNoConfigDir }
func (noDirStore) SetKey(string, string) error   { return ErrNoConfigDir }
func (noDirStore) DeleteKey(string) error        { return ErrNoConfigDir }

type keyringStore struct{}

func (keyringStore) GetKey(profile string) (string, error) {
	k, err := keyring.Get(keyringService, profile)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", ErrNotFound
	}
	return k, err
}
func (keyringStore) SetKey(profile, key string) error {
	return keyring.Set(keyringService, profile, key)
}
func (keyringStore) DeleteKey(profile string) error {
	err := keyring.Delete(keyringService, profile)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}

type fileStore struct {
	path string
	mu   sync.Mutex
}

type fileDoc struct {
	Profiles map[string]profileEntry `toml:"profiles"`
}
type profileEntry struct {
	APIKey string `toml:"api_key"`
}

func NewFileStore(path string) Store { return &fileStore{path: path} }

func (s *fileStore) Path() string { return s.path }

type PathProvider interface {
	Path() string
}

func (s *fileStore) load() (fileDoc, error) {
	var doc fileDoc
	b, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		doc.Profiles = map[string]profileEntry{}
		return doc, nil
	}
	if err != nil {
		return doc, err
	}
	if err := toml.Unmarshal(b, &doc); err != nil {
		return doc, err
	}
	if doc.Profiles == nil {
		doc.Profiles = map[string]profileEntry{}
	}
	return doc, nil
}

func (s *fileStore) save(doc fileDoc) error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return err
	}
	b, err := toml.Marshal(doc)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".config-*.toml.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, s.path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

func (s *fileStore) GetKey(profile string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.load()
	if err != nil {
		return "", err
	}
	e, ok := doc.Profiles[profile]
	if !ok || e.APIKey == "" {
		return "", ErrNotFound
	}
	return e.APIKey, nil
}

func (s *fileStore) SetKey(profile, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.load()
	if err != nil {
		return err
	}
	doc.Profiles[profile] = profileEntry{APIKey: key}
	return s.save(doc)
}

func (s *fileStore) DeleteKey(profile string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.load()
	if err != nil {
		return err
	}
	delete(doc.Profiles, profile)
	return s.save(doc)
}

func NewStore() (Store, bool) {
	const probe = "__factuarea_probe__"
	if err := keyring.Set(keyringService, probe, "1"); err == nil {
		_ = keyring.Delete(keyringService, probe)
		return keyringStore{}, false
	}
	path, err := ConfigFile()
	if err != nil {
		return noDirStore{}, true
	}
	return NewFileStore(path), true
}
