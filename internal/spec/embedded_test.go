package spec

import (
	"sync"
	"testing"
)

// Parsear el contrato embebido es lo más caro que hace este paquete: con 1028
// operaciones, `Load()` tarda ~11 s bajo `-race` en un Mac de desarrollo (y
// varias veces eso en un runner de CI). Una veintena de pruebas solo necesitan
// LEER sus operaciones, así que el contrato se parsea UNA vez por proceso de
// test y todas comparten el resultado.
//
// Quedan fuera, a propósito, las pruebas que necesitan su propio `Load()`:
//   - `TestLoadDoesNotRetainParserGraphs`, que mide justo el coste de cargar;
//   - las de `namespace_test.go`, que sustituyen `Raw` por un contrato mínimo.

// embeddedSpec es el contrato embebido tal como se compiló. Se captura al
// inicializar el paquete para que una prueba que sustituya `Raw` (y lo restaure
// al terminar) no pueda cambiar lo que ve el resultado compartido.
var embeddedSpec = Raw

var (
	embeddedOnce          sync.Once
	embeddedOps           []Operation
	embeddedNonConforming []string
	embeddedErr           error
)

// loadEmbedded devuelve las operaciones del contrato embebido, parseado una sola
// vez. Los datos son COMPARTIDOS: quien llama no debe modificarlos.
func loadEmbedded(t *testing.T) ([]Operation, []string) {
	t.Helper()
	embeddedOnce.Do(func() {
		embeddedOps, embeddedNonConforming, embeddedErr = LoadFrom(embeddedSpec)
	})
	if embeddedErr != nil {
		t.Fatalf("Load() del spec embebido falló: %v", embeddedErr)
	}
	return embeddedOps, embeddedNonConforming
}
