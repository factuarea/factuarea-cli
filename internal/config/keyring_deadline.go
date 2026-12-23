package config

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"sync"
	"time"
)

// El llavero puede no responder nunca: bloqueado o ausente, abre un diálogo del
// sistema y espera; en Linux el desbloqueo espera una señal que quizá no llegue.
// Desde aquí no se distingue quien está respondiendo de quien no, así que el
// plazo deja margen para responder y a los pocos segundos se dice qué pasa.
var (
	keyringTimeout               = 2 * time.Minute
	keyringNoticeDelay           = 5 * time.Second
	keyringNotices     io.Writer = os.Stderr
)

var ErrKeyringTimeout = errors.New("el llavero del sistema no ha respondido: define FACTUAREA_API_KEY para no usarlo, o desbloquéalo y repite la orden")

func withKeyringDeadline(call func() error) error {
	done := make(chan error, 1)
	go func() { done <- call() }()
	notice := time.NewTimer(keyringNoticeDelay)
	defer notice.Stop()
	deadline := time.NewTimer(keyringTimeout)
	defer deadline.Stop()
	for {
		select {
		case err := <-done:
			return err
		case <-notice.C:
			fmt.Fprintln(keyringNotices, "Esperando al llavero del sistema: si ha aparecido un diálogo, respóndelo. Para no usar el llavero, define FACTUAREA_API_KEY.")
		case <-deadline.C:
			killKeyringProcesses()
			// Con el proceso muerto la llamada vuelve enseguida; por D-Bus no hay
			// proceso que matar y no se la espera.
			select {
			case <-done:
			case <-time.After(time.Second):
			}
			return ErrKeyringTimeout
		}
	}
}

// En macOS la librería lanza `security` y no admite cancelarlo: se matan los que
// cuelgan de este proceso, y con ellos se cierra su diálogo.
func killKeyringProcesses() {
	if runtime.GOOS == "darwin" {
		_ = exec.Command("/usr/bin/pkill", "-x", "-P", strconv.Itoa(os.Getpid()), "security").Run()
	}
}

// unavailableStore es el almacén de un llavero que no responde. No se cambia al
// fichero: podría guardar una clave antigua, quizá de otro entorno.
type unavailableStore struct{ err error }

func (s unavailableStore) GetKey(string) (string, error) { return "", s.err }
func (s unavailableStore) SetKey(string, string) error   { return s.err }
func (s unavailableStore) DeleteKey(string) error        { return s.err }

// NewLazyStore no toca el llavero hasta que se pide una credencial guardada.
func NewLazyStore() Store { return &lazyStore{} }

type lazyStore struct {
	once  sync.Once
	store Store
}

func (s *lazyStore) open() Store {
	s.once.Do(func() { s.store, _ = NewStore() })
	return s.store
}

func (s *lazyStore) GetKey(profile string) (string, error) { return s.open().GetKey(profile) }
func (s *lazyStore) SetKey(profile, key string) error      { return s.open().SetKey(profile, key) }
func (s *lazyStore) DeleteKey(profile string) error        { return s.open().DeleteKey(profile) }
