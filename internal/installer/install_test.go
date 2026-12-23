// Package installer prueba install.sh sin red: un `curl` de pega sirve la
// publicación desde un directorio y un `cosign` de pega decide la firma.
package installer

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const tag = "v9.9.9"

const fakeCurl = `#!/bin/sh
dest=""
url=""
while [ $# -gt 0 ]; do
	case "$1" in
		-o) dest="$2"; shift ;;
		http*) url="$1" ;;
	esac
	shift
done
file="$RELEASE_DIR/${url##*/}"
[ -f "$file" ] || exit 22
if [ -n "$dest" ]; then cp "$file" "$dest"; else cat "$file"; fi
`

const fakeCosign = `#!/bin/sh
printf '%s\n' "$*" >"$COSIGN_LOG"
exit "${COSIGN_EXIT:-0}"
`

type release struct {
	dir     string
	bin     string
	install string
	log     string
}

// newRelease prepara una publicación completa: archivo, sumas, firma y
// certificado, más los ejecutables de pega.
func newRelease(t *testing.T, withCosign bool) release {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("install.sh es para Linux y macOS")
	}
	r := release{dir: t.TempDir(), bin: t.TempDir(), install: t.TempDir()}
	r.log = filepath.Join(r.bin, "cosign.log")

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	body := []byte("#!/bin/sh\necho factuarea\n")
	if err := tw.WriteHeader(&tar.Header{Name: "factuarea", Mode: 0o755, Size: int64(len(body))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}

	archive := "factuarea_" + strings.TrimPrefix(tag, "v") + "_" + runtime.GOOS + "_" + runtime.GOARCH + ".tar.gz"
	sum := sha256.Sum256(buf.Bytes())
	write(t, filepath.Join(r.dir, archive), buf.Bytes(), 0o644)
	write(t, filepath.Join(r.dir, "checksums.txt"), []byte(hex.EncodeToString(sum[:])+"  "+archive+"\n"), 0o644)
	write(t, filepath.Join(r.dir, "checksums.txt.sig"), []byte("firma"), 0o644)
	write(t, filepath.Join(r.dir, "checksums.txt.pem"), []byte("certificado"), 0o644)

	write(t, filepath.Join(r.bin, "curl"), []byte(fakeCurl), 0o755)
	if withCosign {
		write(t, filepath.Join(r.bin, "cosign"), []byte(fakeCosign), 0o755)
	}
	return r
}

func write(t *testing.T, path string, content []byte, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, content, mode); err != nil {
		t.Fatal(err)
	}
}

// run ejecuta el instalador y devuelve su salida, si terminó bien y si dejó el
// binario instalado.
func (r release) run(t *testing.T, env ...string) (string, bool, bool) {
	t.Helper()
	script, err := filepath.Abs("../../install.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", script)
	cmd.Env = append([]string{
		"PATH=" + r.bin + ":/usr/bin:/bin",
		"HOME=" + r.install,
		"RELEASE_DIR=" + r.dir,
		"COSIGN_LOG=" + r.log,
		"FACTUAREA_VERSION=" + tag,
		"FACTUAREA_INSTALL_DIR=" + r.install,
	}, env...)
	out, err := cmd.CombinedOutput()
	_, statErr := os.Stat(filepath.Join(r.install, "factuarea"))
	return string(out), err == nil, statErr == nil
}

func TestConCosignSeVerificaLaFirmaDeEsaVersion(t *testing.T) {
	r := newRelease(t, true)

	out, ok, installed := r.run(t)
	if !ok || !installed {
		t.Fatalf("debía instalar:\n%s", out)
	}

	args, err := os.ReadFile(r.log)
	if err != nil {
		t.Fatalf("no se llamó a cosign:\n%s", out)
	}
	for _, want := range []string{
		"verify-blob",
		"--certificate-identity https://github.com/factuarea/factuarea-cli/.github/workflows/release.yml@refs/tags/" + tag,
		"--certificate-oidc-issuer https://token.actions.githubusercontent.com",
		"checksums.txt.sig",
		"checksums.txt.pem",
	} {
		if !strings.Contains(string(args), want) {
			t.Errorf("faltan argumentos %q en: %s", want, args)
		}
	}
}

func TestUnaFirmaQueNoCuadraNoInstala(t *testing.T) {
	r := newRelease(t, true)

	out, ok, installed := r.run(t, "COSIGN_EXIT=1")
	if ok || installed {
		t.Fatalf("no debía instalar:\n%s", out)
	}
}

func TestConCosignUnaPublicacionSinFirmaNoInstala(t *testing.T) {
	for _, missing := range []string{"checksums.txt.sig", "checksums.txt.pem"} {
		r := newRelease(t, true)
		if err := os.Remove(filepath.Join(r.dir, missing)); err != nil {
			t.Fatal(err)
		}

		out, ok, installed := r.run(t)
		if ok || installed {
			t.Fatalf("sin %s no debía instalar:\n%s", missing, out)
		}
	}
}

func TestSinCosignSeInstalaComprobandoLaSumaYSeAvisa(t *testing.T) {
	r := newRelease(t, false)

	out, ok, installed := r.run(t)
	if !ok || !installed {
		t.Fatalf("debía instalar:\n%s", out)
	}
	if !strings.Contains(out, "no se comprueba la firma") {
		t.Fatalf("falta el aviso de que la firma no se ha comprobado:\n%s", out)
	}
}

func TestSinCosignYExigiendoFirmaNoInstala(t *testing.T) {
	r := newRelease(t, false)

	out, ok, installed := r.run(t, "FACTUAREA_REQUIRE_SIGNATURE=1")
	if ok || installed {
		t.Fatalf("no debía instalar:\n%s", out)
	}
}

func TestUnaSumaQueNoCuadraNoInstala(t *testing.T) {
	for _, withCosign := range []bool{true, false} {
		r := newRelease(t, withCosign)
		matches, err := filepath.Glob(filepath.Join(r.dir, "*.tar.gz"))
		if err != nil || len(matches) != 1 {
			t.Fatalf("archivo de la publicación: %v %v", matches, err)
		}
		f, err := os.OpenFile(matches[0], os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.WriteString("x"); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}

		out, ok, installed := r.run(t)
		if ok || installed {
			t.Fatalf("no debía instalar (cosign=%v):\n%s", withCosign, out)
		}
	}
}
