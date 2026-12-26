package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const oldContent = "package danfse\n\n// previous content\n"

func fakeMunicipios(n int) []Municipio {
	muns := make([]Municipio, n)
	for i := range muns {
		muns[i] = Municipio{ID: 1100000 + i, Nome: fmt.Sprintf("Cidade Fictícia %d", i)}
	}
	return muns
}

func toJSON(t *testing.T, muns []Municipio) []byte {
	t.Helper()
	body, err := json.Marshal(muns)
	require.NoError(t, err)
	return body
}

// padded keeps the JSON valid, so only the size limit can refuse it.
func padded(t *testing.T, body []byte, size int) []byte {
	t.Helper()
	require.Less(t, len(body), size)
	return append(body, strings.Repeat(" ", size-len(body))...)
}

func serve(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

func serveBody(t *testing.T, status int, body []byte) *httptest.Server {
	t.Helper()
	return serve(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write(body)
	})
}

func oldFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "ibge.go")
	require.NoError(t, os.WriteFile(path, []byte(oldContent), 0o644))
	return path
}

func assertUntouched(t *testing.T, path string) {
	t.Helper()
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, oldContent, string(content))
	assertOnlyFile(t, path)
}

func assertOnlyFile(t *testing.T, path string) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(path))
	require.NoError(t, err)
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	assert.Equal(t, []string{filepath.Base(path)}, names)
}

// mapEntries reads the generated source back the way the compiler would.
func mapEntries(t *testing.T, src []byte) map[string]string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "ibge.go", src, 0)
	require.NoError(t, err)
	require.Len(t, file.Decls, 1)
	got := map[string]string{}
	ast.Inspect(file, func(node ast.Node) bool {
		pair, ok := node.(*ast.KeyValueExpr)
		if !ok {
			return true
		}
		key, err := strconv.Unquote(pair.Key.(*ast.BasicLit).Value)
		require.NoError(t, err)
		value, err := strconv.Unquote(pair.Value.(*ast.BasicLit).Value)
		require.NoError(t, err)
		got[key] = value
		return true
	})
	return got
}

func TestUpdate(t *testing.T) {
	t.Run("should replace the file with every municipality (C27)", func(t *testing.T) {
		path := oldFile(t)
		server := serveBody(t, http.StatusOK, toJSON(t, fakeMunicipios(5500)))

		count, err := update(newClient(), server.URL, path)

		require.NoError(t, err)
		assert.Equal(t, 5500, count)
		content, err := os.ReadFile(path)
		require.NoError(t, err)
		entries := mapEntries(t, content)
		assert.Len(t, entries, 5500)
		assert.Equal(t, "Cidade Fictícia 5499", entries["1105499"])
		assertOnlyFile(t, path)
	})

	t.Run("should accept a response of exactly 16 MiB (C27)", func(t *testing.T) {
		path := oldFile(t)
		server := serveBody(t, http.StatusOK, padded(t, toJSON(t, fakeMunicipios(5500)), 16<<20))

		_, err := update(newClient(), server.URL, path)

		require.NoError(t, err)
	})

	sixDigits := fakeMunicipios(5500)
	sixDigits[10].ID = 110001
	eightDigits := fakeMunicipios(5500)
	eightDigits[10].ID = 11000100
	repeated := fakeMunicipios(5500)
	repeated[10].ID = repeated[9].ID

	emptyName := fakeMunicipios(5500)
	emptyName[10].Nome = ""
	blankName := fakeMunicipios(5500)
	blankName[10].Nome = " \t\n "

	refusals := []struct {
		name   string
		status int
		body   []byte
		want   string
	}{
		{"should refuse status 500 even with a valid body (C27)", 500, toJSON(t, fakeMunicipios(5500)),
			"ibge: a API respondeu com status 500, esperado 200; tente de novo mais tarde"},
		{"should refuse a 2xx status other than 200 (C27)", 203, toJSON(t, fakeMunicipios(5500)),
			"ibge: a API respondeu com status 203, esperado 200; tente de novo mais tarde"},
		{"should refuse a short list (C27)", 200, toJSON(t, fakeMunicipios(5499)),
			"ibge: a resposta traz 5499 municípios, mínimo 5500; a lista veio incompleta, tente de novo mais tarde"},
		{"should refuse a response above 16 MiB (C27)", 200, padded(t, toJSON(t, fakeMunicipios(5500)), 16<<20+1),
			"ibge: a resposta passa de 16777216 bytes; confira se a API mudou de formato"},
		{"should refuse a 6-digit code (C27)", 200, toJSON(t, sixDigits),
			"ibge: código de município '110001' não tem 7 dígitos; confira se a API mudou de formato"},
		{"should refuse an 8-digit code (C27)", 200, toJSON(t, eightDigits),
			"ibge: código de município '11000100' não tem 7 dígitos; confira se a API mudou de formato"},
		{"should refuse a repeated code (C27)", 200, toJSON(t, repeated),
			"ibge: código de município '1100009' repetido na resposta; confira os dados da API"},
		{"should refuse an empty name (C27)", 200, toJSON(t, emptyName),
			"ibge: município '1100010' veio sem nome; confira se a API mudou de formato"},
		{"should refuse a name made only of spaces (C27)", 200, toJSON(t, blankName),
			"ibge: município '1100010' veio sem nome; confira se a API mudou de formato"},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			path := oldFile(t)
			server := serveBody(t, tt.status, tt.body)

			_, err := update(newClient(), server.URL, path)

			assert.EqualError(t, err, tt.want)
			assertUntouched(t, path)
		})
	}

	undecodable := []struct {
		name string
		body []byte
	}{
		{"should refuse a body that is not JSON", []byte("<html></html>")},
		{"should not echo a huge received literal in the error", []byte(`[{"id":` + strings.Repeat("9", 100_000) + `}]`)},
	}
	for _, tt := range undecodable {
		t.Run(tt.name, func(t *testing.T) {
			path := oldFile(t)
			server := serveBody(t, http.StatusOK, tt.body)

			_, err := update(newClient(), server.URL, path)

			assert.EqualError(t, err, "ibge: a resposta não é a lista JSON de municípios; confira se a API mudou de formato")
			assertUntouched(t, path)
		})
	}

	t.Run("should keep the old file when the connection drops halfway (C27)", func(t *testing.T) {
		path := oldFile(t)
		body := toJSON(t, fakeMunicipios(5500))
		server := serve(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Length", strconv.Itoa(len(body)))
			_, _ = w.Write(body[:len(body)/2])
		})

		_, err := update(newClient(), server.URL, path)

		require.ErrorIs(t, err, io.ErrUnexpectedEOF)
		assert.ErrorContains(t, err, "ibge: a resposta foi interrompida")
		assertUntouched(t, path)
	})

	t.Run("should give up when the server does not answer in time (C27)", func(t *testing.T) {
		path := oldFile(t)
		server := serve(t, func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
		client := newClient()
		require.Equal(t, 30*time.Second, client.Timeout)
		client.Timeout = 50 * time.Millisecond

		_, err := update(client, server.URL, path)

		assert.ErrorContains(t, err, "ibge: falha ao consultar a API")
		assert.ErrorContains(t, err, "Client.Timeout exceeded")
		assertUntouched(t, path)
	})
}

func TestGenerate(t *testing.T) {
	t.Run("should keep the current layout of ibge.go", func(t *testing.T) {
		want := `package danfse

// ibgeCities contains the mapping of 7-digit IBGE codes to City names.
var ibgeCities = map[string]string{
	"1100015": "Alta Floresta D'Oeste",
	"1100098": "Espigão D'Oeste",
	"1100106": "Guajará-Mirim",
	"5300108": "Brasília",
}
`
		got, err := generate([]Municipio{
			{ID: 1100015, Nome: "Alta Floresta D'Oeste"},
			{ID: 1100098, Nome: "Espigão D'Oeste"},
			{ID: 1100106, Nome: "Guajará-Mirim"},
			{ID: 5300108, Nome: "Brasília"},
		})

		require.NoError(t, err)
		assert.Equal(t, want, string(got))
		formatted, err := format.Source(got)
		require.NoError(t, err)
		assert.Equal(t, string(formatted), string(got))
	})

	names := []struct{ name, city string }{
		{"should escape quotes that would add an entry (C27)", `A", "9999999": "B`},
		{"should escape quotes and line breaks (C27)", "A\"\n}\nfunc init() { panic(1) }\n//"},
		{"should escape a backslash (C27)", `A\`},
	}
	for _, tt := range names {
		t.Run(tt.name, func(t *testing.T) {
			got, err := generate([]Municipio{{ID: 1100015, Nome: tt.city}})

			require.NoError(t, err)
			assert.Equal(t, map[string]string{"1100015": tt.city}, mapEntries(t, got))
		})
	}
}

func TestReplaceFile(t *testing.T) {
	t.Run("should keep the old file when writing fails halfway (C27)", func(t *testing.T) {
		path := oldFile(t)
		failure := errors.New("disco cheio")

		err := replaceFile(path, func(w io.Writer) error {
			_, writeErr := io.WriteString(w, "package dan")
			require.NoError(t, writeErr)
			return failure
		})

		require.ErrorIs(t, err, failure)
		assert.EqualError(t, err, "ibge: falha ao gravar o arquivo temporário: disco cheio; confira o espaço em disco")
		assertUntouched(t, path)
	})

	t.Run("should leave no temporary file when the rename fails (C27)", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "ibge.go")
		require.NoError(t, os.Mkdir(path, 0o755))

		err := replaceFile(path, func(io.Writer) error { return nil })

		assert.ErrorContains(t, err, "ibge: falha ao trocar o arquivo")
		assertOnlyFile(t, path)
	})

	t.Run("should write the temporary file next to the target (C27)", func(t *testing.T) {
		path := oldFile(t)

		err := replaceFile(path, func(io.Writer) error {
			entries, readErr := os.ReadDir(filepath.Dir(path))
			require.NoError(t, readErr)
			assert.Len(t, entries, 2)
			return nil
		})

		require.NoError(t, err)
		assertOnlyFile(t, path)
	})

	for _, mode := range []os.FileMode{0o644, 0o664} {
		t.Run(fmt.Sprintf("should keep permission %o", mode), func(t *testing.T) {
			path := oldFile(t)
			require.NoError(t, os.Chmod(path, mode))

			require.NoError(t, replaceFile(path, func(io.Writer) error { return nil }))

			info, err := os.Stat(path)
			require.NoError(t, err)
			assert.Equal(t, mode, info.Mode().Perm())
		})
	}

	t.Run("should create a missing file with permission 644", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "ibge.go")

		require.NoError(t, replaceFile(path, func(io.Writer) error { return nil }))

		info, err := os.Stat(path)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o644), info.Mode().Perm())
	})
}
