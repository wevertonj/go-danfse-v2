package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/format"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	sourceURL        = "https://servicodados.ibge.gov.br/api/v1/localidades/municipios"
	requestTimeout   = 30 * time.Second
	maxResponseBytes = 16 << 20
	minMunicipios    = 5500
)

type Municipio struct {
	ID   int    `json:"id"`
	Nome string `json:"nome"`
}

func main() {
	fmt.Println("Fetching IBGE cities data...")
	count, err := update(newClient(), sourceURL, "ibge.go")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Printf("Successfully updated ibge.go with %d cities.\n", count)
}

func newClient() *http.Client {
	return &http.Client{Timeout: requestTimeout}
}

// update only touches path after the whole response is checked and rendered.
func update(client *http.Client, url, path string) (int, error) {
	body, err := fetch(client, url)
	if err != nil {
		return 0, err
	}
	muns, err := parse(body)
	if err != nil {
		return 0, err
	}
	src, err := generate(muns)
	if err != nil {
		return 0, err
	}
	err = replaceFile(path, func(w io.Writer) error {
		_, err := w.Write(src)
		return err
	})
	if err != nil {
		return 0, err
	}
	return len(muns), nil
}

func fetch(client *http.Client, url string) ([]byte, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("ibge: falha ao consultar a API: %w; confira a conexão e tente de novo", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ibge: a API respondeu com status %d, esperado 200; tente de novo mais tarde", resp.StatusCode)
	}
	// One byte past the limit tells a response at the limit from a larger one.
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("ibge: a resposta foi interrompida: %w; tente de novo", err)
	}
	if len(body) > maxResponseBytes {
		return nil, fmt.Errorf("ibge: a resposta passa de %d bytes; confira se a API mudou de formato", maxResponseBytes)
	}
	return body, nil
}

func parse(body []byte) ([]Municipio, error) {
	var muns []Municipio
	// The decoder error copies the received literal, which can be megabytes long.
	if err := json.Unmarshal(body, &muns); err != nil {
		return nil, errors.New("ibge: a resposta não é a lista JSON de municípios; confira se a API mudou de formato")
	}
	if len(muns) < minMunicipios {
		return nil, fmt.Errorf("ibge: a resposta traz %d municípios, mínimo %d; a lista veio incompleta, tente de novo mais tarde", len(muns), minMunicipios)
	}
	seen := make(map[int]bool, len(muns))
	for _, m := range muns {
		if m.ID < 1000000 || m.ID > 9999999 {
			return nil, fmt.Errorf("ibge: código de município '%d' não tem 7 dígitos; confira se a API mudou de formato", m.ID)
		}
		// A repeated key in a map literal does not compile, and go/format does not catch it.
		if seen[m.ID] {
			return nil, fmt.Errorf("ibge: código de município '%d' repetido na resposta; confira os dados da API", m.ID)
		}
		seen[m.ID] = true
		if strings.TrimSpace(m.Nome) == "" {
			return nil, fmt.Errorf("ibge: município '%d' veio sem nome; confira se a API mudou de formato", m.ID)
		}
	}
	return muns, nil
}

func generate(muns []Municipio) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("package danfse\n\n")
	buf.WriteString("// ibgeCities contains the mapping of 7-digit IBGE codes to City names.\n")
	buf.WriteString("var ibgeCities = map[string]string{\n")
	for _, m := range muns {
		fmt.Fprintf(&buf, "\"%d\": %q,\n", m.ID, m.Nome)
	}
	buf.WriteString("}\n")

	src, err := format.Source(buf.Bytes())
	if err != nil {
		return nil, fmt.Errorf("ibge: o código gerado não é Go válido: %w; corrija o gerador", err)
	}
	return src, nil
}

// replaceFile writes next to path because a rename only works, and is only
// atomic, inside one file system.
func replaceFile(path string, write func(io.Writer) error) error {
	// CreateTemp uses 0600, which would leave the file unreadable to others.
	mode := fs.FileMode(0o644)
	info, err := os.Stat(path)
	if err == nil {
		mode = info.Mode().Perm()
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("ibge: falha ao consultar o arquivo atual: %w; confira a permissão da pasta", err)
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), ".ibge-*.tmp")
	if err != nil {
		return fmt.Errorf("ibge: falha ao criar o arquivo temporário: %w; confira a permissão da pasta", err)
	}
	// After a successful rename there is nothing left to remove.
	defer os.Remove(tmp.Name())

	if err := errors.Join(write(tmp), tmp.Chmod(mode), tmp.Close()); err != nil {
		return fmt.Errorf("ibge: falha ao gravar o arquivo temporário: %w; confira o espaço em disco", err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("ibge: falha ao trocar o arquivo: %w; confira a permissão da pasta", err)
	}
	return nil
}
