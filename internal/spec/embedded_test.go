package spec

import (
	"sync"
	"testing"
)

var embeddedSpec = Raw

var (
	embeddedOnce          sync.Once
	embeddedOps           []Operation
	embeddedNonConforming []string
	embeddedErr           error
)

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
