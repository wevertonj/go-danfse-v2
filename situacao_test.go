package danfse

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// chaveMock é a chave de acesso da NFS-e de testdata/mock_danfse.xml (o Id do
// infNFSe sem o literal "NFS").
const chaveMock = "355030826048BJSEBRKWX5Z541700000000000459123847291"

func eventoFixture(t *testing.T, nome string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + nome)
	require.NoError(t, err)
	return b
}

// trocaEvento devolve o evento com a parte específica substituída, para cobrir
// os códigos que não têm fixture própria (NFS-e nacional, esquema
// tiposEventos_v1.01: a parte específica é um choice de 16 elementos).
func trocaEvento(evento []byte, de, para string) []byte {
	s := strings.ReplaceAll(string(evento), "<"+de+">", "<"+para+">")
	return []byte(strings.ReplaceAll(s, "</"+de+">", "</"+para+">"))
}

// TestSituacaoDosEventos cobre a origem da marca d'água do item 2.5 da NT
// 008/2026 v1.02: ela vem dos documentos de evento vinculados à nota, nunca do
// XML da própria NFS-e.
func TestSituacaoDosEventos(t *testing.T) {
	cancelamento := eventoFixture(t, "evento_cancelamento.xml")
	substituicao := eventoFixture(t, "evento_substituicao.xml")

	t.Run("should report a normal note when there is no event", func(t *testing.T) {
		s, err := situacaoDosEventos(chaveMock, nil)

		require.NoError(t, err)
		assert.Equal(t, situacaoNormal, s)
		assert.Equal(t, "", s.marcaDagua())
	})

	t.Run("should report a cancelled note for the cancellation event", func(t *testing.T) {
		s, err := situacaoDosEventos(chaveMock, [][]byte{cancelamento})

		require.NoError(t, err)
		assert.Equal(t, situacaoCancelada, s)
		assert.Equal(t, "CANCELADA", s.marcaDagua())
	})

	t.Run("should report a cancelled note for the other cancellation events", func(t *testing.T) {
		for _, codigo := range []string{"e105104", "e305101"} {
			s, err := situacaoDosEventos(chaveMock,
				[][]byte{trocaEvento(cancelamento, "e101101", codigo)})

			require.NoError(t, err, codigo)
			assert.Equal(t, situacaoCancelada, s, codigo)
		}
	})

	t.Run("should report a replaced note for the replacement event", func(t *testing.T) {
		s, err := situacaoDosEventos(chaveMock, [][]byte{substituicao})

		require.NoError(t, err)
		assert.Equal(t, situacaoSubstituida, s)
		assert.Equal(t, "SUBSTITUÍDA", s.marcaDagua())
	})

	t.Run("should prefer the replacement over a plain cancellation", func(t *testing.T) {
		// O e105102 é ele próprio um cancelamento; entre os dois carimbos, o mais
		// específico é o que descreve o destino da nota.
		s, err := situacaoDosEventos(chaveMock, [][]byte{substituicao, cancelamento})

		require.NoError(t, err)
		assert.Equal(t, situacaoSubstituida, s)
	})

	t.Run("should ignore events that do not carry a watermark", func(t *testing.T) {
		// e101103 (solicitação de análise fiscal), e105105 (cancelamento
		// indeferido) e e305102 (bloqueio) não cancelam nem substituem a nota.
		for _, codigo := range []string{"e101103", "e105105", "e305102"} {
			s, err := situacaoDosEventos(chaveMock,
				[][]byte{trocaEvento(cancelamento, "e101101", codigo)})

			require.NoError(t, err, codigo)
			assert.Equal(t, situacaoNormal, s, codigo)
		}
	})

	t.Run("should accept the standalone pedRegEvento document", func(t *testing.T) {
		// pedRegEvento_v1.01.xsd declara <pedRegEvento> como elemento raiz, além
		// de <evento>; as duas formas circulam.
		pedido := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<pedRegEvento xmlns="http://www.sped.fazenda.gov.br/nfse" versao="1.01">
  <infPedReg Id="PRE1">
    <chNFSe>` + chaveMock + `</chNFSe>
    <e101101><xDesc>Cancelamento de NFS-e</xDesc></e101101>
  </infPedReg>
</pedRegEvento>`)

		s, err := situacaoDosEventos(chaveMock, [][]byte{pedido})

		require.NoError(t, err)
		assert.Equal(t, situacaoCancelada, s)
	})

	t.Run("should fail when the event belongs to another NFS-e", func(t *testing.T) {
		outra := trocaEvento(cancelamento, "x", "x") // cópia
		outra = []byte(strings.Replace(string(outra),
			"<chNFSe>"+chaveMock+"</chNFSe>",
			"<chNFSe>355030826048BJSEBRKWX5Z541700000000000459999847291</chNFSe>", 1))

		s, err := situacaoDosEventos(chaveMock, [][]byte{outra})

		require.Error(t, err, "should not stamp a DANFSe with another note's event")
		assert.Equal(t, situacaoNormal, s)
		assert.Contains(t, err.Error(), "chave")
	})

	t.Run("should fail when the event has no access key", func(t *testing.T) {
		semChave := []byte(strings.Replace(string(cancelamento),
			"<chNFSe>"+chaveMock+"</chNFSe>", "", 1))

		_, err := situacaoDosEventos(chaveMock, [][]byte{semChave})

		require.Error(t, err, "an event that names no note cannot be trusted to stamp this one")
		assert.Contains(t, err.Error(), "chNFSe")
	})

	t.Run("should fail on a malformed event document", func(t *testing.T) {
		_, err := situacaoDosEventos(chaveMock, [][]byte{[]byte("<evento>")})

		require.Error(t, err, "silently skipping an unreadable event would print a cancelled note as valid")
	})
}

const (
	eventNamespace = `xmlns="http://www.sped.fazenda.gov.br/nfse"`
	eventKey       = "<chNFSe>" + chaveMock + "</chNFSe>"
	eventSiblings  = "<tpAmb>1</tpAmb><verAplic>1.0</verAplic><dhEvento>2026-05-02T10:14:30-03:00</dhEvento><CNPJAutor>08BJSEBRKWX5Z54</CNPJAutor>"
	eventSignature = `<Signature xmlns="http://www.w3.org/2000/09/xmldsig#"><a/><a/></Signature>`
)

// eventForms are the two documents accepted as an event, around the content of
// infPedReg, which starts on line 1 in both.
var eventForms = []struct{ root, head, tail string }{
	{
		"evento",
		`<evento ` + eventNamespace + `><infEvento><verAplic>1.0</verAplic><ambGer>2</ambGer><nSeqEvento>1</nSeqEvento><dhProc>2026-05-02T10:15:00-03:00</dhProc><nDFSe>1</nDFSe><emitRepres><x/></emitRepres><pedRegEvento><infPedReg>`,
		`</infPedReg>` + eventSignature + `</pedRegEvento></infEvento>` + eventSignature + `</evento>`,
	},
	{
		"pedRegEvento",
		`<pedRegEvento ` + eventNamespace + `><infPedReg>`,
		`</infPedReg>` + eventSignature + `</pedRegEvento>`,
	},
}

// assertEventRefused checks that document, sent after a valid cancellation, is
// refused for the cause, which starts after the name of the document.
func assertEventRefused(t *testing.T, document, cause string) {
	t.Helper()
	s, err := situacaoDosEventos(chaveMock, [][]byte{eventoFixture(t, "evento_cancelamento.xml"), []byte(document)})
	require.EqualError(t, err, "XML do evento 2 "+cause)
	assert.Equal(t, situacaoNormal, s)
}

func TestEvents_Types(t *testing.T) {
	statuses := map[string]situacao{
		"e101101": situacaoCancelada, "e105104": situacaoCancelada, "e305101": situacaoCancelada,
		"e105102": situacaoSubstituida,
		"e101103": situacaoNormal, "e105105": situacaoNormal, "e202201": situacaoNormal, "e203202": situacaoNormal,
		"e204203": situacaoNormal, "e205204": situacaoNormal, "e202205": situacaoNormal, "e203206": situacaoNormal,
		"e204207": situacaoNormal, "e205208": situacaoNormal, "e305102": situacaoNormal, "e305103": situacaoNormal,
	}
	require.Len(t, statuses, 16)

	for _, form := range eventForms {
		document := func(types string) string {
			return form.head + eventSiblings + eventKey + types + form.tail
		}

		for eventType, want := range statuses {
			t.Run("should read "+eventType+" in "+form.root+" (C8)", func(t *testing.T) {
				event := []byte(document("<" + eventType + "><xDesc>x</xDesc></" + eventType + ">"))

				s, err := situacaoDosEventos(chaveMock, [][]byte{event})
				require.NoError(t, err)
				assert.Equal(t, want, s)

				// A neutral event does not undo the stamp of another one.
				s, err = situacaoDosEventos(chaveMock, [][]byte{eventoFixture(t, "evento_cancelamento.xml"), event})
				require.NoError(t, err)
				assert.Equal(t, max(want, situacaoCancelada), s)
			})
		}

		t.Run("should ask to update the library for an unknown type in "+form.root+" (C8, C10)", func(t *testing.T) {
			assertEventRefused(t, document("<e999999/>"),
				"do tipo 'e999999', que esta versão da biblioteca não conhece; atualize a biblioteca")
		})

		t.Run("should refuse "+form.root+" without a type (C8, C10)", func(t *testing.T) {
			assertEventRefused(t, document(""),
				"sem o tipo do evento (e101101, por exemplo) em infPedReg; envie o documento completo")
		})

		t.Run("should refuse two types in one "+form.root+" (C8, C10)", func(t *testing.T) {
			for _, second := range []string{"e202201", "e105102", "e999999"} {
				assertEventRefused(t, document("<e101101/><"+second+"/>"),
					"com mais de um tipo de evento, 'e101101' e '"+second+"', no mesmo infPedReg; o leiaute aceita só um: envie um documento por evento")
			}
		})
	}
}

func TestEvents_Precedence(t *testing.T) {
	cancelled := eventoFixture(t, "evento_cancelamento.xml")
	replaced := eventoFixture(t, "evento_substituicao.xml")

	t.Run("should prefer SUBSTITUÍDA in any order (C8)", func(t *testing.T) {
		for _, events := range [][][]byte{{cancelled, replaced}, {replaced, cancelled}, {cancelled, replaced, cancelled}} {
			s, err := situacaoDosEventos(chaveMock, events)
			require.NoError(t, err)
			assert.Equal(t, situacaoSubstituida, s)
		}
	})
}

func TestEvents_Structure(t *testing.T) {
	const unrecognized = "onde esta versão da biblioteca não o reconhece; confira o documento e, se o leiaute dele for mais novo, atualize a biblioteca"

	t.Run("should refuse another root (C8, C10)", func(t *testing.T) {
		assertEventRefused(t, `<x `+eventNamespace+`><infPedReg>`+eventKey+`<e101101/></infPedReg></x>`,
			"com o elemento raiz 'x'; o esperado é evento ou pedRegEvento: confira se o arquivo enviado é o documento certo")
	})

	t.Run("should refuse an empty document (C10)", func(t *testing.T) {
		assertEventRefused(t, "", "vazio, sem elemento raiz; envie o documento completo")
	})

	t.Run("should refuse each document read as the other one (C8, C10)", func(t *testing.T) {
		request := "<infPedReg>" + eventKey + "<e101101/></infPedReg>"
		assertEventRefused(t, "<evento "+eventNamespace+">"+request+"</evento>",
			"com o elemento 'infPedReg' na linha 1, dentro de evento, "+unrecognized)
		assertEventRefused(t, "<pedRegEvento "+eventNamespace+"><infEvento><pedRegEvento>"+request+"</pedRegEvento></infEvento></pedRegEvento>",
			"com o elemento 'infEvento' na linha 1, dentro de pedRegEvento, "+unrecognized)
	})

	t.Run("should refuse a request loose beside the registered one (C8, C10)", func(t *testing.T) {
		document := changed(t, string(eventoFixture(t, "evento_cancelamento.xml")), "</infEvento>\n",
			"</infEvento>\n<infPedReg>"+eventKey+"<e105102/></infPedReg>\n")
		assertEventRefused(t, document, "com o elemento 'infPedReg' na linha 24, dentro de evento, "+unrecognized)
	})

	t.Run("should refuse a document without the request (C10)", func(t *testing.T) {
		const cause = "sem o grupo infPedReg, que traz a chave da NFS-e e o tipo do evento; envie o documento completo"
		for _, content := range []string{"<evento " + eventNamespace + "/>", "<pedRegEvento " + eventNamespace + "/>",
			"<evento " + eventNamespace + "><infEvento><pedRegEvento/></infEvento></evento>"} {
			assertEventRefused(t, content, cause)
		}
	})

	for _, form := range eventForms {
		content := eventSiblings + eventKey + "<e101101/>"
		valid := form.head + content + form.tail

		t.Run("should refuse "+form.root+" outside the namespace (C8, C10)", func(t *testing.T) {
			assertEventRefused(t, changed(t, valid, " "+eventNamespace, ""),
				"com o elemento raiz "+form.root+" sem namespace; declare xmlns=\"http://www.sped.fazenda.gov.br/nfse\"")
			assertEventRefused(t, changed(t, valid, eventNamespace, `xmlns="urn:x"`),
				"com o elemento raiz "+form.root+" no namespace 'urn:x'; o esperado é http://www.sped.fazenda.gov.br/nfse")
		})

		t.Run("should refuse an element of another namespace in "+form.root+" (C8, C10)", func(t *testing.T) {
			for _, tc := range []struct{ name, old, replacement string }{
				{"chNFSe", eventKey, `<chNFSe xmlns="urn:x">` + chaveMock + `</chNFSe>`},
				{"chNFSe", eventKey, eventKey + `<chNFSe xmlns="urn:x">` + chaveMock + `</chNFSe>`},
				{"e101101", "<e101101/>", `<e101101 xmlns="urn:x"/>`},
				{"e101101", "<e101101/>", `<e202201/><a:e101101 xmlns:a="urn:x"/>`},
				{"infPedReg", "<infPedReg>", `<infPedReg xmlns="urn:x"/><infPedReg>`},
			} {
				assertEventRefused(t, changed(t, valid, tc.old, tc.replacement),
					"com o elemento '"+tc.name+"' no namespace 'urn:x' na linha 1; o esperado é http://www.sped.fazenda.gov.br/nfse")
			}
			assertEventRefused(t, changed(t, valid, "<e101101/>", `<e101101 xmlns=""/>`),
				"com o elemento 'e101101' sem namespace na linha 1; o esperado é http://www.sped.fazenda.gov.br/nfse")
			assertEventRefused(t, changed(t, valid, eventSignature, `<Signature/>`),
				"com o elemento 'Signature' no namespace 'http://www.sped.fazenda.gov.br/nfse' na linha 1; o esperado é http://www.w3.org/2000/09/xmldsig#")
		})

		t.Run("should refuse an element it does not recognize in "+form.root+" (C10)", func(t *testing.T) {
			for _, name := range []string{"e99999", "e9999999", "E101101", "e10110a", "cancelamento"} {
				assertEventRefused(t, changed(t, valid, "<e101101/>", "<e202201/>\n<"+name+"/>"),
					"com o elemento '"+name+"' na linha 2, dentro de infPedReg, "+unrecognized)
			}
			assertEventRefused(t, changed(t, valid, "<infPedReg>", "<e101101/><infPedReg>"),
				"com o elemento 'e101101' na linha 1, dentro de pedRegEvento, "+unrecognized)
		})

		t.Run("should refuse a repeated type in "+form.root+" (C10)", func(t *testing.T) {
			assertEventRefused(t, changed(t, valid, "<e101101/>", "<e101101/><e101101/>"),
				"com o elemento 'e101101' repetido na linha 1, dentro de 'infPedReg'; o leiaute aceita só um: remova o excedente")
		})

		t.Run("should not read what is inside the type nor the signature of "+form.root+" (C8)", func(t *testing.T) {
			document := changed(t, valid, "<e101101/>", "<e202201><chNFSe>1</chNFSe><e101101/></e202201>")
			document = changed(t, document, "<a/><a/>", "<infPedReg><e105102/></infPedReg>")

			s, err := situacaoDosEventos(chaveMock, [][]byte{[]byte(document)})
			require.NoError(t, err)
			assert.Equal(t, situacaoNormal, s)
		})
	}
}

func TestEvents_AccessKey(t *testing.T) {
	const sameIssuer = "355030826048BJSEBRKWX5Z541700000000000459999847291"

	for _, form := range eventForms {
		withKey := func(element string) string {
			return form.head + eventSiblings + element + "<e101101/>" + form.tail
		}

		for _, tc := range []struct{ name, element, cause string }{
			{"absent", "", "sem a chave de acesso da NFS-e (chNFSe) em infPedReg; envie o documento completo"},
			{"empty", "<chNFSe/>", "com a chave de acesso da NFS-e (chNFSe) em branco; informe os 50 caracteres da chave"},
			{"blank", "<chNFSe> \n\u200b</chNFSe>", "com a chave de acesso da NFS-e (chNFSe) em branco; informe os 50 caracteres da chave"},
			{
				"padded", "<chNFSe> " + chaveMock + "</chNFSe>",
				"com espaço ou caractere invisível na chave de acesso (chNFSe) '355030826048BJSEBRKWX5Z54170000000000...'; remova-o",
			},
			{
				"with an invisible character", "<chNFSe>" + chaveMock + "\u200b</chNFSe>",
				"com espaço ou caractere invisível na chave de acesso (chNFSe) '355030826048BJSEBRKWX5Z54170000000000...'; remova-o",
			},
			{
				"of another invoice", "<chNFSe>" + sameIssuer + "</chNFSe>",
				"com a chave de acesso (chNFSe) '355030826048BJSEBRKWX5Z54170000000000...', de outra NFS-e: difere da chave desta nota a partir da posição 42; envie só os eventos desta nota",
			},
			{
				"of 400 letters", "<chNFSe>" + strings.Repeat("A", 400) + "</chNFSe>",
				"com a chave de acesso (chNFSe) '" + strings.Repeat("A", 37) + "...' com 400 caracteres; informe exatamente 50",
			},
			{
				"longer than the one of the invoice", "<chNFSe>" + chaveMock + "9</chNFSe>",
				"com a chave de acesso (chNFSe) '355030826048BJSEBRKWX5Z54170000000000...' com 51 caracteres; informe exatamente 50",
			},
			{
				"cut short", "<chNFSe>355</chNFSe>",
				"com a chave de acesso (chNFSe) '355' com 3 caracteres; informe exatamente 50",
			},
		} {
			t.Run("should refuse a key "+tc.name+" in "+form.root+" (C8, C10)", func(t *testing.T) {
				assertEventRefused(t, withKey(tc.element), tc.cause)
			})
		}

		t.Run("should accept the number of the request in "+form.root+" (C8)", func(t *testing.T) {
			s, err := situacaoDosEventos(chaveMock, [][]byte{[]byte(withKey(eventKey + "<nPedRegEvento>001</nPedRegEvento>"))})
			require.NoError(t, err)
			assert.Equal(t, situacaoCancelada, s)
		})

		t.Run("should refuse a key cut short after the prefix of the Id in "+form.root+" (C8, C10)", func(t *testing.T) {
			assertEventRefused(t, withKey("<chNFSe>NFS355</chNFSe>"),
				"com a chave de acesso (chNFSe) '355' com 3 caracteres; informe exatamente 50")
		})

		t.Run("should accept a key in CDATA with a comment in the middle in "+form.root+" (C8)", func(t *testing.T) {
			key := "<chNFSe>" + chaveMock[:20] + "<!-- x --><![CDATA[" + chaveMock[20:] + "]]></chNFSe>"
			s, err := situacaoDosEventos(chaveMock, [][]byte{[]byte(withKey(key))})
			require.NoError(t, err)
			assert.Equal(t, situacaoCancelada, s)
		})

		t.Run("should accept the key with the prefix of the Id in "+form.root+" (C8)", func(t *testing.T) {
			s, err := situacaoDosEventos(chaveMock, [][]byte{[]byte(withKey("<chNFSe>NFS" + chaveMock + "</chNFSe>"))})
			require.NoError(t, err)
			assert.Equal(t, situacaoCancelada, s)
		})
	}
}

func TestEvents_NamespacePrefix(t *testing.T) {
	request := `<n:infPedReg><n:chNFSe>` + chaveMock + `</n:chNFSe><n:e101101/></n:infPedReg>`
	const declaration = ` xmlns:n="http://www.sped.fazenda.gov.br/nfse">`

	for root, document := range map[string]string{
		"evento":       `<n:evento` + declaration + `<n:infEvento><n:pedRegEvento>` + request + `</n:pedRegEvento></n:infEvento></n:evento>`,
		"pedRegEvento": `<n:pedRegEvento` + declaration + request + `</n:pedRegEvento>`,
	} {
		t.Run("should accept "+root+" written with a namespace prefix (C8)", func(t *testing.T) {
			s, err := situacaoDosEventos(chaveMock, [][]byte{[]byte(document)})
			require.NoError(t, err)
			assert.Equal(t, situacaoCancelada, s)
		})
	}
}

func TestEvents_Limits(t *testing.T) {
	cancelled := eventoFixture(t, "evento_cancelamento.xml")

	t.Run("should accept 100 events and refuse 101 before reading any (C5, C10)", func(t *testing.T) {
		s, err := situacaoDosEventos(chaveMock, slices.Repeat([][]byte{cancelled}, 100))
		require.NoError(t, err)
		assert.Equal(t, situacaoCancelada, s)

		s, err = situacaoDosEventos(chaveMock, slices.Repeat([][]byte{[]byte("not xml")}, 101))
		require.EqualError(t, err, "101 eventos para uma só NFS-e, acima do limite de 100; envie só os que cancelam ou substituem a nota")
		assert.Equal(t, situacaoNormal, s)
	})

	for _, form := range eventForms {
		t.Run("should accept 256 KiB and refuse one byte more in "+form.root+" (C5, C10)", func(t *testing.T) {
			document := form.head + eventKey + "<e101101/>" + form.tail
			document += strings.Repeat(" ", 256<<10-len(document))

			s, err := situacaoDosEventos(chaveMock, [][]byte{[]byte(document)})
			require.NoError(t, err)
			assert.Equal(t, situacaoCancelada, s)

			assertEventRefused(t, document+" ",
				"com 262145 bytes, acima do limite de 256 KiB; confira se o arquivo enviado é o documento certo")
		})
	}

	t.Run("should read events of 256 KiB in linear time (C5)", func(t *testing.T) {
		form := eventForms[0]
		document := form.head + eventKey + "<e101101>"
		var filler strings.Builder
		for i := 0; len(document)+filler.Len() < 255<<10; i++ {
			filler.WriteString("<" + letters(i) + "/>")
		}
		document += filler.String() + "</e101101>" + form.tail
		require.LessOrEqual(t, len(document), 256<<10)

		start := time.Now()
		s, err := situacaoDosEventos(chaveMock, slices.Repeat([][]byte{[]byte(document)}, 5))
		elapsed := time.Since(start)
		require.NoError(t, err)
		assert.Equal(t, situacaoCancelada, s)
		assert.Less(t, elapsed, 30*time.Second)
	})
}

func TestRender_Events(t *testing.T) {
	t.Parallel()
	invoice := eventoFixture(t, "mock_danfse.xml")
	cancelled := eventoFixture(t, "evento_cancelamento.xml")

	for _, tc := range []struct {
		name   string
		events [][]byte
		cause  string
	}{
		{
			"an unknown type", [][]byte{cancelled, trocaEvento(cancelled, "e101101", "e999999")},
			"pdf: XML do evento 2 do tipo 'e999999', que esta versão da biblioteca não conhece; atualize a biblioteca",
		},
		{
			"101 events", slices.Repeat([][]byte{cancelled}, 101),
			"pdf: 101 eventos para uma só NFS-e, acima do limite de 100; envie só os que cancelam ou substituem a nota",
		},
	} {
		t.Run("should return no PDF for "+tc.name+" (C8, C10)", func(t *testing.T) {
			t.Parallel()
			pdf, err := NewDanfseRenderer().Render(invoice, tc.events...)
			require.EqualError(t, err, tc.cause)
			assert.Nil(t, pdf)
		})
	}
}

// TestFormatSituacao cobre os três campos de status do bloco EMITENTE /
// SITUAÇÃO / FINALIDADE. A NT 008/2026 v1.02 (tabela 2.4.5) manda imprimir a
// descrição da opção do leiaute — os exemplos dela ("Prestador",
// "NFS-e regular.", "NFS-e de Decisão Judicial ou Administ...") não trazem o
// código junto.
func TestFormatSituacao(t *testing.T) {
	t.Run("should describe the DPS issuer", func(t *testing.T) {
		assert.Equal(t, "Prestador", formatTpEmit("1"))
		assert.Equal(t, "Tomador", formatTpEmit("2"))
		assert.Equal(t, "Intermediário", formatTpEmit("3"))
	})

	t.Run("should describe the NFS-e status", func(t *testing.T) {
		assert.Equal(t, "NFS-e Gerada", formatCStat("100"))
		assert.Equal(t, "NFS-e de Decisão Judicial ou Administrativa", formatCStat("102"))
		assert.Equal(t, "NFS-e Avulsa", formatCStat("103"))
		assert.Equal(t, "NFS-e MEI", formatCStat("107"))
	})

	t.Run("should describe the issuing purpose", func(t *testing.T) {
		assert.Equal(t, "NFS-e regular", formatFinNFSe("0"))
	})

	t.Run("should echo a code the layout does not define instead of inventing one", func(t *testing.T) {
		assert.Equal(t, "9", formatTpEmit("9"))
		assert.Equal(t, "101", formatCStat("101"), "dropped from the layout in v1.01")
		assert.Equal(t, "7", formatFinNFSe("7"))
	})

	t.Run("should leave the empty field to the note 12 dash", func(t *testing.T) {
		// O traço é aplicado pelo fitCell, ponto único da nota 12; devolver "-"
		// aqui duplicaria a regra.
		assert.Equal(t, "", formatTpEmit(""))
		assert.Equal(t, "", formatCStat(""))
		assert.Equal(t, "", formatFinNFSe(""))
	})
}
