package danfse_test

import (
	"bytes"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wevertonj/go-danfse-v2"
)

const invoiceKey = "355030826048BJSEBRKWX5Z541700000000000459123847291"

func fixture(t testing.TB, name string) string {
	t.Helper()
	content, err := os.ReadFile("testdata/" + name)
	require.NoError(t, err)
	return string(content)
}

// replaced changes the first old of document and fails when there is none.
func replaced(t *testing.T, document, old, replacement string) string {
	t.Helper()
	result := strings.Replace(document, old, replacement, 1)
	require.NotEqual(t, document, result, "the mutation did not match")
	return result
}

// retyped changes the type of the cancellation event.
func retyped(t *testing.T, event, eventType string) string {
	t.Helper()
	return replaced(t, replaced(t, event, "<e101101>", "<"+eventType+">"), "</e101101>", "</"+eventType+">")
}

// assertRenderRefused checks that Render tells the cause and returns no document.
func assertRenderRefused(t *testing.T, cause, invoice string, events ...[]byte) {
	t.Helper()
	pdf, err := danfse.NewDanfseRenderer().Render([]byte(invoice), events...)
	require.EqualError(t, err, cause)
	assert.Nil(t, pdf)
}

func TestAbuse_RefusedInvoice(t *testing.T) {
	t.Parallel()
	mock := fixture(t, "mock_danfse.xml")
	const amount = "<vLiq>14500.50<"
	withoutUF := replaced(t, mock, "<UF>SP</UF>", "")

	for _, tc := range []struct{ name, document, cause string }{
		{
			"an amount after 300 spaces (C3, C10)",
			replaced(t, mock, amount, "<vLiq>"+strings.Repeat(" ", 300)+"100.00<"),
			"pdf: infNFSe/valores/vLiq: o valor '100.00' tem espaço ou caractere invisível; remova-o",
		},
		{
			"a negative amount with thousands to group (C3, C10)",
			replaced(t, mock, amount, "<vLiq>-100.00<"),
			"pdf: infNFSe/valores/vLiq: o valor '-100.00' é negativo, e este campo não aceita sinal; informe o valor sem o sinal",
		},
		{
			"a document without any Id (C6, C10)",
			regexp.MustCompile(` Id="[^"]*"`).ReplaceAllString(mock, ""),
			"pdf: chave de acesso (infNFSe/@Id) ausente ou vazia; informe NFS seguido dos 50 caracteres da chave",
		},
		{
			"an issuer without UF whose city code has 14 digits (C10)",
			replaced(t, withoutUF, "<cMun>3550308<", "<cMun>35503083550308<"),
			"pdf: infNFSe/emit/enderNac/UF: UF do emitente ausente ou vazia, e o cMun '35503083550308' não corresponde a nenhuma UF; informe a UF ou um cMun com os 7 dígitos do IBGE",
		},
		{
			"an issuer without UF whose city code has 400 letters (C10)",
			replaced(t, withoutUF, "<cMun>3550308<", "<cMun>"+strings.Repeat("a", 400)+"<"),
			"pdf: infNFSe/emit/enderNac/UF: UF do emitente ausente ou vazia, e o cMun '" + strings.Repeat("a", 37) + "...' não corresponde a nenhuma UF; informe a UF ou um cMun com os 7 dígitos do IBGE",
		},
		{
			"an issuer without UF whose city code is empty (C10)",
			replaced(t, withoutUF, "<cMun>3550308<", "<cMun><"),
			"pdf: infNFSe/emit/enderNac/UF: UF do emitente ausente ou vazia, e o cMun '' não corresponde a nenhuma UF; informe a UF ou um cMun com os 7 dígitos do IBGE",
		},
	} {
		t.Run("should refuse "+tc.name, func(t *testing.T) {
			t.Parallel()
			require.NotEqual(t, mock, tc.document)
			assertRenderRefused(t, tc.cause, tc.document)
		})
	}
}

func TestAbuse_RefusedEvents(t *testing.T) {
	t.Parallel()
	mock := fixture(t, "mock_danfse.xml")
	cancelled := fixture(t, "evento_cancelamento.xml")
	const key = "<chNFSe>" + invoiceKey + "</chNFSe>"

	for _, tc := range []struct {
		name   string
		events [][]byte
		cause  string
	}{
		{
			"a single event of unknown type (C8, C10)",
			[][]byte{[]byte(retyped(t, cancelled, "e999999"))},
			"pdf: XML do evento 1 do tipo 'e999999', que esta versão da biblioteca não conhece; atualize a biblioteca",
		},
		{
			"an event under another root (C8, C10)",
			[][]byte{[]byte(`<x xmlns="http://www.sped.fazenda.gov.br/nfse"><infPedReg>` + key + `<e101101/></infPedReg></x>`)},
			"pdf: XML do evento 1 com o elemento raiz 'x'; o esperado é evento: confira se o arquivo enviado é o documento certo",
		},
		{
			"an event with a key of 5,000 letters, quoting only its start (C8, C10)",
			[][]byte{[]byte(replaced(t, cancelled, key, "<chNFSe>"+strings.Repeat("A", 5000)+"</chNFSe>"))},
			"pdf: XML do evento 1 com a chave de acesso (chNFSe) '" + strings.Repeat("A", 37) + "...' com 5000 caracteres; informe exatamente 50",
		},
		{
			"20,000 events (C5, C10)",
			slices.Repeat([][]byte{[]byte(cancelled)}, 20_000),
			"pdf: 20000 eventos para uma só NFS-e, acima do limite de 100; envie só os que cancelam ou substituem a nota",
		},
	} {
		t.Run("should refuse "+tc.name, func(t *testing.T) {
			t.Parallel()
			assertRenderRefused(t, tc.cause, mock, tc.events...)
		})
	}
}

func TestAbuse_DrawnRight(t *testing.T) {
	t.Parallel()
	mock := fixture(t, "mock_danfse.xml")
	const issuer = "<xNome>PRESTADOR DE TESTE LTDA<"
	const issuerName, issuerNameY = "Nome", 5.05

	t.Run("should print one substitute for each character the font lacks (C31)", func(t *testing.T) {
		t.Parallel()
		words := pdfWords(t, []byte(replaced(t, mock, issuer, "<xNome>中文公司<")))
		assert.Equal(t, "□□□□", valorAbaixo(t, words, issuerName, issuerNameY))
	})

	t.Run("should print the name that comes after 500 blanks (C4)", func(t *testing.T) {
		t.Parallel()
		for _, blank := range []string{" ", "\u200b"} {
			words := pdfWords(t, []byte(replaced(t, mock, issuer, "<xNome>"+strings.Repeat(blank, 500)+"EMPRESA<")))
			assert.Equal(t, "EMPRESA", valorAbaixo(t, words, issuerName, issuerNameY), "blank %q", blank)
		}
	})

	t.Run("should print a dash for a name made only of invisible characters (C4, C11)", func(t *testing.T) {
		t.Parallel()
		words := pdfWords(t, []byte(replaced(t, mock, issuer, "<xNome>\u200b\u202e<")))
		assert.Equal(t, "-", valorAbaixo(t, words, issuerName, issuerNameY))
	})

	t.Run("should print whole an accented text in place of the CNPJ (C12)", func(t *testing.T) {
		t.Parallel()
		const accented = "São José 123"
		require.Len(t, accented, len("58APBW6N000109"), "it has to have the byte length of a CNPJ")
		text := pdfText(t, []byte(replaced(t, mock, "<CNPJ>58APBW6N000109<", "<CNPJ>"+accented+"<")))
		assert.Contains(t, text, accented)
		assert.NotContains(t, text, "\uFFFD")
	})

	t.Run("should not derive a state from a city code of 14 digits", func(t *testing.T) {
		t.Parallel()
		taker := replaced(t, mock, "<cMun>3550308</cMun>\n              <CEP>", "<cMun>35503083550308</cMun>\n              <CEP>")
		text := pdfText(t, []byte(taker))
		assert.Contains(t, text, "35503083550308 / 04.538-133")
		assert.NotContains(t, text, "35503083550308 / SP")
	})

	t.Run("should print the CPF of a taker that has no CNPJ (C12)", func(t *testing.T) {
		t.Parallel()
		text := pdfText(t, []byte(replaced(t, mock, "<CNPJ>58APBW6N000109</CNPJ>", "<CPF>12345678909</CPF>")))
		assert.Contains(t, text, "TOMADOR DE TESTE LTDA")
		assert.Contains(t, text, "123.456.789-09")
		assert.NotContains(t, text, "TOMADOR/ADQUIRENTE DA OPERAÇÃO NÃO IDENTIFICADO")
	})
}

// TestAbuse_InvisibleDescription measures time, so it does not run in parallel.
func TestAbuse_InvisibleDescription(t *testing.T) {
	mock := fixture(t, "mock_danfse.xml")
	for _, count := range []int{2000, 5000, 10_000, 20_000} {
		document := comXDescServ([]byte(mock), strings.Repeat("\u200b", count))

		start := time.Now()
		words := pdfWords(t, document)
		elapsed := time.Since(start)

		assert.Equal(t, "-", valorAbaixo(t, words, "Descrição", 13.86), "%d characters (C4, C11)", count)
		assert.Less(t, elapsed, 10*time.Second, "%d characters (C4)", count)
	}
}

func TestAbuse_Limits(t *testing.T) {
	t.Parallel()
	mock := fixture(t, "mock_danfse.xml")
	cancelled := fixture(t, "evento_cancelamento.xml")
	nested := func(levels int) string {
		return strings.Repeat("<a>", levels) + strings.Repeat("</a>", levels)
	}

	t.Run("should draw an invoice of 64 levels and refuse 65 (C5, C10)", func(t *testing.T) {
		t.Parallel()
		// NFSe and infNFSe are the first two levels.
		invoice := func(levels int) string { return replaced(t, mock, "</infNFSe>", nested(levels-2)+"</infNFSe>") }

		assert.Contains(t, pdfText(t, []byte(invoice(64))), "459123")
		assertRenderRefused(t,
			"pdf: XML da NFS-e com mais de 64 níveis de elementos, um dentro do outro; confira se o arquivo segue o leiaute nacional",
			invoice(65))
	})

	t.Run("should stamp for an event of 64 levels and refuse 65 (C5, C10)", func(t *testing.T) {
		t.Parallel()
		// evento, infEvento, pedRegEvento, infPedReg and e101101 are the first five levels.
		event := func(levels int) []byte {
			return []byte(replaced(t, cancelled, "</e101101>", nested(levels-5)+"</e101101>"))
		}

		assert.Contains(t, pdfRawText(t, []byte(mock), event(64)), "CANCELADA")
		assertRenderRefused(t,
			"pdf: XML do evento 1 com mais de 64 níveis de elementos, um dentro do outro; confira se o arquivo segue o leiaute nacional",
			mock, event(65))
	})

	t.Run("should stamp for an event of 256 KiB and refuse one byte more (C5, C10)", func(t *testing.T) {
		t.Parallel()
		event := cancelled + strings.Repeat(" ", 256<<10-len(cancelled))

		assert.Contains(t, pdfRawText(t, []byte(mock), []byte(event)), "CANCELADA")
		assertRenderRefused(t,
			"pdf: XML do evento 1 com 262145 bytes, acima do limite de 256 KiB; confira se o arquivo enviado é o documento certo",
			mock, []byte(event+" "))
	})

	t.Run("should read the last of 100 events (C5)", func(t *testing.T) {
		t.Parallel()
		neutral := []byte(retyped(t, cancelled, "e101103"))
		events := append(slices.Repeat([][]byte{neutral}, 99), []byte(cancelled))

		assert.Contains(t, pdfRawText(t, []byte(mock), events...), "CANCELADA")
	})
}

// FuzzRender takes an empty event for an invoice without events.
func FuzzRender(f *testing.F) {
	for _, invoice := range []string{
		"mock_danfse.xml", "mock_danfse_minimo.xml", "mock_danfse_textos_longos.xml",
		"nfse_v102_padrao.xml", "nfse_v102_especial.xml",
	} {
		f.Add([]byte(fixture(f, invoice)), []byte(nil))
	}
	for _, event := range []string{"evento_cancelamento.xml", "evento_substituicao.xml"} {
		f.Add([]byte(fixture(f, "mock_danfse.xml")), []byte(fixture(f, event)))
	}

	f.Fuzz(func(t *testing.T, invoice, event []byte) {
		t.Parallel()
		var events [][]byte
		if len(event) > 0 {
			events = append(events, event)
		}

		pdf, err := danfse.NewDanfseRenderer().Render(invoice, events...)

		if err != nil {
			assert.Empty(t, pdf, "a refusal returns no document (C30)")
			return
		}
		assert.True(t, bytes.HasPrefix(pdf, []byte("%PDF")), "a success returns a PDF")
	})
}
