package danfse

import (
	"os"
	"strings"
	"testing"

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
