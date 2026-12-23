package cmd

import (
	"bytes"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/factuarea/factuarea-cli/internal/exit"
	"github.com/factuarea/factuarea-cli/internal/output"
)

type bankingUpload struct {
	requests     int
	values       map[string][]string
	files        map[string]string
	contentTypes []string
}

func bankingUploadServer(t *testing.T) (*httptest.Server, *bankingUpload) {
	t.Helper()
	got := &bankingUpload{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.requests++
		got.contentTypes = append(got.contentTypes, r.Header.Get("Content-Type"))
		got.values, got.files = map[string][]string{}, map[string]string{}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("multipart: %v", err)
		} else {
			maps.Copy(got.values, r.MultipartForm.Value)
			for name, headers := range r.MultipartForm.File {
				f, err := headers[0].Open()
				if err != nil {
					t.Error(err)
					continue
				}
				content, _ := io.ReadAll(f)
				got.files[name] = string(content)
				f.Close()
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{}}`))
	}))
	t.Cleanup(srv.Close)
	return srv, got
}

// bankingContent devuelve los tipos de contenido que el contrato declara para el
// cuerpo y para la respuesta 200.
func bankingContent(t *testing.T, id string) (body, response map[string]any) {
	t.Helper()
	op := erpOperation(t, id)
	request, _ := op["requestBody"].(map[string]any)
	body, _ = request["content"].(map[string]any)
	responses, _ := op["responses"].(map[string]any)
	ok, _ := responses["200"].(map[string]any)
	response, _ = ok["content"].(map[string]any)
	return body, response
}

func TestBankingFilesUploads(t *testing.T) {
	sample := bankingSampleFile(t)
	srv, got := bankingUploadServer(t)
	required, optional := 0, 0
	for _, op := range bankingOps() {
		id := strings.TrimPrefix(op.OperationID, "public-api.v1.")
		body, _ := bankingContent(t, id)
		if _, multipart := body["multipart/form-data"]; !multipart {
			if op.Body != nil && op.Body.Kind == "multipart" {
				t.Errorf("%s: subida que el contrato no declara", id)
			}
			continue
		}
		if op.Body == nil || op.Body.Kind != "multipart" {
			t.Errorf("%s: el contrato declara multipart", id)
			continue
		}
		_, schema := erpRequestBody(t, id)
		var files []string
		needsFile := false
		properties, _ := schema["properties"].(map[string]any)
		mandatory, _ := schema["required"].([]any)
		for name := range properties {
			if erpProperty(t, schema, name)["format"] == "binary" {
				files = append(files, name)
				needsFile = needsFile || slices.Contains(mandatory, any(name))
			}
		}
		slices.Sort(files)
		declared := slices.Sorted(slices.Values(op.Body.FileFields))
		if len(files) == 0 || !slices.Equal(declared, files) {
			t.Errorf("%s: ficheros %v, el contrato declara %v", id, declared, files)
		}
		command := buildGeneratedCommand(op)
		for _, field := range files {
			if command.Flags().Lookup("file-"+field) == nil {
				t.Errorf("%s: falta --file-%s", id, field)
			}
		}

		base := append(bankingPathValues(op), "--no-input", "--skip-scope-check")
		if op.Irreversible {
			base = append(base, "--confirm", op.confirmResourceID(bankingPathValues(op)))
		}
		*got = bankingUpload{}
		_, _, err := runOp(t, op, srv.URL, base...)
		if needsFile {
			required++
			if exit.ForError(err) != exit.Usage || got.requests != 0 {
				t.Errorf("%s sin fichero: %v, peticiones %d", id, err, got.requests)
			}
		} else {
			optional++
			if err != nil || got.requests != 1 || len(got.files) != 0 {
				t.Errorf("%s sin el fichero opcional: %v, peticiones %d", id, err, got.requests)
			}
		}

		*got = bankingUpload{}
		withFiles := slices.Clone(base)
		for _, field := range files {
			withFiles = append(withFiles, "--file-"+field, sample)
		}
		if _, _, err := runOp(t, op, srv.URL, withFiles...); err != nil {
			t.Errorf("%s con fichero: %v", id, err)
			continue
		}
		for _, field := range files {
			if got.files[field] != "a;b\n1;2\n" {
				t.Errorf("%s: la parte %s llegó como %q", id, field, got.files[field])
			}
		}
	}
	if required == 0 || optional == 0 {
		t.Errorf("subidas con fichero obligatorio %d y opcional %d: la prueba sería vacua", required, optional)
	}
}

func TestBankingFilesTextFieldsNeedNoSerialization(t *testing.T) {
	sample := bankingSampleFile(t)
	srv, got := bankingUploadServer(t)
	_, _, err := runOp(t, realOp(t, "public-api.v1.bank_statements.import_preview"), srv.URL, bankingCompany,
		"--file-file", sample, "--skip-scope-check",
		"-d", `{"column_mapping":{"Fecha":"operation_date"},"closing_balance":"1000000.50","profile_id":null}`)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{"column_mapping[Fecha]": {"operation_date"}, "closing_balance": {"1000000.50"}}
	if !maps.EqualFunc(got.values, want, slices.Equal[[]string]) {
		t.Errorf("partes de texto %q, quiero %q", got.values, want)
	}

	// Modificar un préstamo no es una subida.
	update := realOp(t, "public-api.v1.bank_loans.update")
	body, _ := bankingContent(t, "bank_loans.update")
	if _, ok := body["application/json"]; !ok || len(body) != 1 || update.Body.Kind != "json" {
		t.Errorf("bank_loans.update debe ser JSON: %v", slices.Collect(maps.Keys(body)))
	}
}

var bankingPayload = []byte("\x00\xff\xfebinario\r\n;no es JSON\x00")

// bankingDownloads deriva del contrato las descargas y el tipo que responden.
func bankingDownloads(t *testing.T) map[string]string {
	t.Helper()
	downloads := map[string]string{}
	manifest := bankingManifest(t)
	for _, op := range bankingOps() {
		id := strings.TrimPrefix(op.OperationID, "public-api.v1.")
		_, response := bankingContent(t, id)
		types := slices.Sorted(maps.Keys(response))
		isDownload := len(types) > 0 && !slices.ContainsFunc(types, isJSONContentType)
		if binary, _ := manifest[id]["binary"].(bool); binary != isDownload {
			t.Errorf("%s: binary = %v y el contrato responde %v", id, binary, types)
		}
		if isDownload {
			downloads[id] = types[0]
		}
	}
	if len(downloads) == 0 {
		t.Fatal("ninguna descarga binaria de banca: la prueba sería vacua")
	}
	return downloads
}

func bankingDownloadServer(t *testing.T, contentType string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		_, _ = w.Write(bankingPayload)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestBankingFilesDownloadsWriteExactBytes(t *testing.T) {
	for id, contentType := range bankingDownloads(t) {
		op := realOp(t, "public-api.v1."+id)
		out := filepath.Join(t.TempDir(), "descarga")
		args := append(bankingPathValues(op), "--skip-scope-check", "-o", out)
		if _, _, err := runOp(t, op, bankingDownloadServer(t, contentType).URL, args...); err != nil {
			t.Errorf("%s: %v", id, err)
			continue
		}
		if written, _ := os.ReadFile(out); !bytes.Equal(written, bankingPayload) {
			t.Errorf("%s: bytes distintos: %q", id, written)
		}
	}
}

// El extremo maestro de un pseudoterminal cuenta como terminal en Linux, no en
// macOS.
func TestBankingFilesDownloadsRefuseATerminal(t *testing.T) {
	terminal, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil || !output.IsTTY(terminal) {
		if runtime.GOOS == "linux" {
			t.Fatalf("sin pseudoterminal en Linux: %v", err)
		}
		t.Skip("sin pseudoterminal que cuente como terminal")
	}
	t.Cleanup(func() { terminal.Close() })

	for id, contentType := range bankingDownloads(t) {
		op := realOp(t, "public-api.v1."+id)
		srv := bankingDownloadServer(t, contentType)
		stdout := os.Stdout
		os.Stdout = terminal
		printed, _, err := runOp(t, op, srv.URL, append(bankingPathValues(op), "--skip-scope-check")...)
		os.Stdout = stdout
		if err == nil || !strings.Contains(err.Error(), "-o <fichero>") || strings.Contains(printed, "binario") {
			t.Errorf("%s en un terminal sin -o: error %v, salida %q", id, err, printed)
		}
	}
}
