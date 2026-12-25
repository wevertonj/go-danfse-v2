package danfse_test

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wevertonj/go-danfse-v2"
)

// TestRenderer_SemValidadeJuridica_DependeDoTpAmb garante que o aviso
// "SEM VALIDADE JURÍDICA" aparece só em homologação (tpAmb=2), não em produção
// (tpAmb=1) — independentemente do AmbGer (que é 2 = SEFIN Nacional em ambos).
func TestRenderer_SemValidadeJuridica_DependeDoTpAmb(t *testing.T) {
	t.Parallel()
	prod, err := os.ReadFile("testdata/mock_danfse.xml") // mock é produção: tpAmb=1, ambGer=2
	require.NoError(t, err)

	assert.NotContains(t, pdfText(t, prod), "SEM VALIDADE JURÍDICA",
		"produção (tpAmb=1) não deve exibir o aviso")

	homolog := []byte(strings.Replace(string(prod), "<tpAmb>1</tpAmb>", "<tpAmb>2</tpAmb>", 1))
	assert.Contains(t, pdfText(t, homolog), "SEM VALIDADE JURÍDICA",
		"homologação (tpAmb=2) deve exibir o aviso")

	t.Run("should print the notice for a padded environment (C9)", func(t *testing.T) {
		t.Parallel()
		padded := strings.Replace(string(prod), "<tpAmb>1</tpAmb>", "<tpAmb> 2 </tpAmb>", 1)
		require.NotEqual(t, string(prod), padded)
		text := pdfText(t, []byte(padded))
		assert.Contains(t, text, "SEM VALIDADE JURÍDICA")
		assert.Contains(t, text, "Tipo de Ambiente: Homologação")
	})
}

// TestRenderer_HeaderUF cobre a resolução da UF do cabeçalho (issue #1): vem do
// <UF> do emitente, é derivada do código IBGE quando ausente e vira erro quando
// não é derivável — nunca um valor fixo inventado. O separador município–UF
// segue a NT 008/2026 v1.03.01, tabela 2.4.5 ("Município: CCCC / CC").
func TestRenderer_HeaderUF(t *testing.T) {
	t.Parallel()
	mock, err := os.ReadFile("testdata/mock_danfse.xml")
	require.NoError(t, err)

	t.Run("should print the emitter UF from the XML separated by a slash", func(t *testing.T) {
		t.Parallel()
		assert.Contains(t, pdfText(t, mock), "Município: São Paulo / SP")
	})

	t.Run("should derive the UF from the IBGE code when the XML omits it", func(t *testing.T) {
		t.Parallel()
		semUF := []byte(strings.Replace(string(mock), "<UF>SP</UF>", "", 1))
		assert.Contains(t, pdfText(t, semUF), "Município: São Paulo / SP",
			"should derive SP from cMun 3550308 instead of falling back to a hardcoded UF")
	})

	t.Run("should fail when the UF is absent and not derivable from cMun", func(t *testing.T) {
		t.Parallel()
		semUF := strings.Replace(string(mock), "<UF>SP</UF>", "", 1)
		cMunInvalido := strings.Replace(semUF, "<cMun>3550308</cMun>", "<cMun>9999999</cMun>", 1)

		pdfBytes, err := danfse.NewDanfseRenderer().Render([]byte(cMunInvalido))

		require.Error(t, err, "should not emit a DANFSe with a fabricated UF")
		assert.Nil(t, pdfBytes)
		assert.Contains(t, err.Error(), "UF")
		assert.Contains(t, err.Error(), "9999999")
	})
}

// TestRenderer_QRCode cobre a geração do código QR de verificação (issue #1):
// nenhuma falha da cadeia (codificação, PNG, holder, desenho) pode ser engolida —
// emitir um DANFSe sem QR tira do documento a verificação de autenticidade.
func TestRenderer_QRCode(t *testing.T) {
	t.Parallel()
	mock, err := os.ReadFile("testdata/mock_danfse.xml")
	require.NoError(t, err)

	t.Run("should refuse an access key that would overflow the QR code before drawing (C6)", func(t *testing.T) {
		t.Parallel()
		// A chave é conferida antes do desenho, então a de 6.000 dígitos é recusada
		// pelo tamanho e não chega ao encoder.
		chaveGigante := "NFS" + strings.Repeat("1", 6000)
		xmlGigante := []byte(strings.Replace(string(mock),
			`Id="NFS355030826048BJSEBRKWX5Z541700000000000459123847291"`,
			`Id="`+chaveGigante+`"`, 1))

		pdfBytes, err := danfse.NewDanfseRenderer().Render(xmlGigante)

		require.Error(t, err, "should not emit a DANFSe without the verification QR code")
		assert.Nil(t, pdfBytes)
		assert.Contains(t, err.Error(), "com 6000 caracteres depois do prefixo NFS; informe exatamente 50")
	})

	t.Run("should render a valid PDF when the QR code succeeds", func(t *testing.T) {
		t.Parallel()
		pdfBytes, err := danfse.NewDanfseRenderer().Render(mock)

		require.NoError(t, err)
		require.NotEmpty(t, pdfBytes)
		assert.Equal(t, "%PDF-", string(pdfBytes[:5]))
	})
}

// TestRenderer_TextosLongos cobre a issue #2: com todo campo variável preenchido
// acima da capacidade da coluna, nenhum texto pode invadir a coluna vizinha nem
// a borda da página. A NT 008/2026 v1.03.01 (item 2.1) manda truncar com
// reticências mantendo a fonte, cujos tamanhos do item 2.4 são mínimos.
func TestRenderer_TextosLongos(t *testing.T) {
	t.Parallel()
	longo, err := os.ReadFile("testdata/mock_danfse_textos_longos.xml")
	require.NoError(t, err)
	palavras := pdfWords(t, longo)

	// Faixas Y (cm) dos campos que a NT dimensiona com a largura da página
	// inteira (20,40 cm) e que, portanto, atravessam legitimamente as colunas:
	// descrição do código de tributação, descrição do serviço e informações
	// complementares. Com a descrição elástica os limites inferiores deslocam
	// junto com os blocos, então saem do próprio PDF: o título do bloco ISSQN
	// fecha a faixa da descrição e o das informações complementares abre a última.
	yISSQN, yInfoCompl := 0.0, 0.0
	for _, p := range palavras {
		switch p.texto {
		case "(ISSQN)":
			yISSQN = p.yMin
		case "COMPLEMENTARES":
			yInfoCompl = p.yMin
		}
	}
	require.Greater(t, yISSQN, 14.0, "título do bloco ISSQN não encontrado")
	require.Greater(t, yInfoCompl, 22.0, "título das informações complementares não encontrado")
	larguraTotal := func(y float64) bool {
		return (y > 13.30 && y < yISSQN-0.03) || y > yInfoCompl-0.03
	}

	t.Run("should keep every word inside the page border", func(t *testing.T) {
		t.Parallel()
		for _, p := range palavras {
			assert.LessOrEqual(t, p.xMax, 20.70, "palavra %q ultrapassa a borda direita", p.texto)
		}
	})

	t.Run("should not let a left-hand field invade the right-hand columns", func(t *testing.T) {
		t.Parallel()
		// Nome, endereço e e-mail ocupam duas colunas (NT: 10,19 cm); nenhum
		// campo que começa à esquerda pode cruzar a divisória de 10,51 cm.
		// Fora da regra: o cabeçalho e a chave de acesso (y < 2,20), que têm
		// blocos próprios, os campos de largura total e o regime de apuração pelo
		// SN, que vai da segunda à terceira coluna.
		const tol = 0.05 // folga para o arredondamento do pdftotext
		for _, p := range palavras {
			if p.yMin < 2.20 || p.xMin >= 10.51-tol || larguraTotal(p.yMin) {
				continue
			}
			if p.xMin >= 5.41-tol && p.yMin > 6.50 && p.yMin < 6.80 {
				assert.LessOrEqual(t, p.xMax, 15.62+tol, "palavra %q (y=%.2f) invade a coluna da direita", p.texto, p.yMin)
				continue
			}
			assert.LessOrEqual(t, p.xMax, 10.51+tol, "palavra %q (y=%.2f) invade a coluna da direita", p.texto, p.yMin)
		}
	})

	t.Run("should keep the access key clear of the QR code", func(t *testing.T) {
		t.Parallel()
		for _, p := range palavras {
			if p.yMin < 1.70 || p.yMin > 2.20 {
				continue
			}
			assert.LessOrEqual(t, p.xMax, 17.48, "chave de acesso invade o quadro do QR code")
		}
	})

	t.Run("should mark the truncated fields with the NT ellipsis", func(t *testing.T) {
		t.Parallel()
		var comReticencias int
		for _, p := range palavras {
			if strings.HasSuffix(p.texto, "...") {
				comReticencias++
			}
		}
		assert.GreaterOrEqual(t, comReticencias, 10,
			"os campos cortados devem terminar com as reticências da NT")
	})

	t.Run("should flag the suppressed complementary information with an ellipsis", func(t *testing.T) {
		t.Parallel()
		// O MultiCell descarta as linhas que não cabem na altura do bloco sem
		// deixar sinal: o texto terminaria no meio de uma frase como se fosse
		// esse o conteúdo do XML. A NT (item 2.1) manda marcar com reticências.
		gigante := []byte(strings.Replace(string(longo),
			"<xOutInf>", "<xOutInf>"+strings.Repeat("informacao complementar do emitente ", 300), 1))

		// Faixa do bloco: do início do conteúdo (22,69) à linha dos totais dos
		// tributos, que vem depois do texto e nunca é cortada.
		palavras := pdfWords(t, gigante)
		totais := slices.IndexFunc(palavras, func(p palavra) bool { return p.texto == "Alíquota" && p.yMin > 24 })
		require.Positive(t, totais, "linha dos totais não encontrada")
		var ultima palavra
		for _, p := range palavras {
			if p.yMin > 22.50 && p.yMin < palavras[totais].yMin-0.05 && p.yMin >= ultima.yMin {
				ultima = p
			}
		}

		assert.True(t, strings.HasSuffix(ultima.texto, "..."),
			"o bloco deve terminar com as reticências da NT, terminou em %q", ultima.texto)
		assert.LessOrEqual(t, palavras[totais].yMax, 28.14, "as informações complementares invadem o canhoto")
	})

	t.Run("should keep the neighbouring columns readable", func(t *testing.T) {
		t.Parallel()
		texto := pdfText(t, longo)

		assert.Contains(t, texto, "3550308 / 01.310-200", "código IBGE / CEP do prestador")
		assert.Contains(t, texto, "(11) 99999-9999", "telefone do prestador")
		assert.Contains(t, texto, "459123", "número da NFS-e")
	})
}

// TestRenderer_CamposSemInformacao cobre a nota 14 do item 2.4.5 da NT 008/2026
// v1.03.01: "os campos sem informações no XML devem ser preenchidos com um traço
// (-)". O repo já fazia isso em 47 campos e deixava ~15 em branco — o campo em
// branco não se distingue de um campo que o emissor esqueceu de renderizar.
//
// Fora do alcance da nota 14, e por isso ausente da tabela: o canhoto (DATA
// CIENTIFICAÇÃO e IDENTIFICAÇÃO E ASSINATURA), em branco de propósito para
// preenchimento à mão.
func TestRenderer_CamposSemInformacao(t *testing.T) {
	t.Parallel()
	minimo, err := os.ReadFile("testdata/mock_danfse_minimo.xml")
	require.NoError(t, err)
	mock, err := os.ReadFile("testdata/mock_danfse.xml")
	require.NoError(t, err)

	t.Run("should fill every field absent from the XML with the NT dash", func(t *testing.T) {
		t.Parallel()
		palavras := pdfWords(t, minimo)

		campos := []struct {
			rotulo string
			y      float64
			campo  string
		}{
			{"NÚMERO", 2.34, "número da NFS-e"},
			{"COMPETÊNCIA", 2.34, "competência da NFS-e"},
			{"DATA", 2.34, "data e hora da emissão da NFS-e"},
			{"NÚMERO", 3.03, "número da DPS"},
			{"SÉRIE", 3.03, "série da DPS"},
			{"DATA", 3.03, "data e hora da emissão da DPS"},
			{"EMITENTE", 3.72, "emitente da NFS-e"},
			{"SITUAÇÃO", 3.72, "situação da NFS-e"},
			{"FINALIDADE", 3.72, "finalidade da emissão"},
			{"CNPJ", 4.41, "CNPJ do prestador"},
			{"Indicador", 4.41, "inscrição municipal do prestador"},
			{"Telefone", 4.41, "telefone do prestador"},
			{"Nome", 5.06, "nome empresarial do prestador"},
			{"Endereço", 5.69, "endereço do prestador"},
			{"E-mail", 5.69, "e-mail do prestador"},
			{"Descrição", 9.01, "descrição do serviço"},
		}
		for _, c := range campos {
			assert.Equal(t, "-", valorAbaixo(t, palavras, c.rotulo, c.y),
				"%s deve sair com o traço da nota 14", c.campo)
		}
		// The total of the taxes is always in this block, which has no dash alone.
		assert.Equal(t, "Totais", valorAbaixo(t, palavras, "INFORMAÇÕES", 16.85))
	})

	t.Run("should fill the header cells that inline label and value", func(t *testing.T) {
		t.Parallel()
		palavras := pdfWords(t, minimo)

		assert.Equal(t, "Município: - / SP", cellAt(palavras, 0.30, 15.62, 21),
			"o município do emitente sem xLocEmi mantém o formato da NT 2.4.5")
		assert.Equal(t, "Ambiente Gerador: -", cellAt(palavras, 0.97, 15.62, 21))

		assert.Equal(t, "Tipo de Ambiente: Produção", cellAt(palavras, 1.22, 15.62, 21))
	})

	t.Run("should keep the informed values instead of dashing them out", func(t *testing.T) {
		t.Parallel()
		palavras := pdfWords(t, mock)

		assert.Equal(t, "459123", valorAbaixo(t, palavras, "NÚMERO", 2.34))
		assert.Equal(t, "PRESTADOR", valorAbaixo(t, palavras, "Nome", 5.06))
		assert.Equal(t, "Município: São Paulo / SP", cellAt(palavras, 0.30, 15.62, 21))
		assert.Equal(t, "Ambiente Gerador: Sefin Nacional NFS-e", cellAt(palavras, 0.97, 15.62, 21))
	})
}

// TestRenderer_MarcaDagua cobre o item 2.5 da NT 008/2026 v1.03.01: cancelamento
// (2.5.1) e substituição (2.5.2) carimbam o DANFSe na diagonal, em cinza K35 e
// corpo mínimo de 50 pt. A situação não está no XML da NFS-e — o cStat nunca
// muda depois da emissão — e vem dos documentos de evento vinculados à nota.
func TestRenderer_MarcaDagua(t *testing.T) {
	t.Parallel()
	mock, err := os.ReadFile("testdata/mock_danfse.xml")
	require.NoError(t, err)
	cancelamento, err := os.ReadFile("testdata/evento_cancelamento.xml")
	require.NoError(t, err)
	substituicao, err := os.ReadFile("testdata/evento_substituicao.xml")
	require.NoError(t, err)

	t.Run("should stamp CANCELADA when a cancellation event is attached", func(t *testing.T) {
		t.Parallel()
		assert.Contains(t, pdfRawText(t, mock, cancelamento), "CANCELADA")
	})

	t.Run("should stamp SUBSTITUÍDA when a replacement event is attached", func(t *testing.T) {
		t.Parallel()
		assert.Contains(t, pdfRawText(t, mock, substituicao), "SUBSTITUÍDA")
	})

	t.Run("should leave a note with no events unstamped", func(t *testing.T) {
		t.Parallel()
		texto := pdfRawText(t, mock)

		assert.NotContains(t, texto, "CANCELADA")
		assert.NotContains(t, texto, "SUBSTITUÍDA")
	})

	t.Run("should lay the watermark across the page diagonal", func(t *testing.T) {
		t.Parallel()
		// Nenhum texto do DANFSe passa de 0,50 cm de altura; o que sobra desse
		// filtro só pode ser o carimbo (picotado pelo poppler, ver pdfRawText).
		var xMin, yMin, xMax, yMax float64
		for _, p := range pdfWords(t, mock, cancelamento) {
			if p.xMax-p.xMin < 2.0 || p.yMax-p.yMin < 1.0 {
				continue
			}
			if xMax == 0 {
				xMin, yMin, xMax, yMax = p.xMin, p.yMin, p.xMax, p.yMax
				continue
			}
			xMin, yMin = math.Min(xMin, p.xMin), math.Min(yMin, p.yMin)
			xMax, yMax = math.Max(xMax, p.xMax), math.Max(yMax, p.yMax)
		}
		require.NotZero(t, xMax, "a marca d'água deve sair no texto extraível do PDF")

		// Texto na diagonal ocupa largura E altura; na horizontal, a altura seria
		// a de uma linha só.
		assert.Greater(t, xMax-xMin, 10.0, "deve atravessar a página na horizontal")
		assert.Greater(t, yMax-yMin, 10.0, "deve atravessar a página na vertical")

		// Centrado na área útil (0,15–20,85 cm × 0,15–29,55 cm).
		assert.InDelta(t, 10.50, (xMin+xMax)/2, 2.0)
		assert.InDelta(t, 14.85, (yMin+yMax)/2, 2.0)
	})

	t.Run("should print the watermark under the content, not over it", func(t *testing.T) {
		t.Parallel()
		// No modelo da NT os campos e os fundos cinza aparecem por cima do
		// carimbo. Como o -raw devolve o texto na ordem do fluxo de conteúdo, e
		// essa é a ordem de desenho, a marca vir antes do primeiro texto do
		// DANFSe prova que ela ficou por baixo. Extrair texto não prova nada
		// sobre cobertura: o pdftotext lê igual o que está soterrado.
		raw := pdfRawText(t, mock, cancelamento)

		marca := strings.Index(raw, "CANCELADA")
		primeiroCampo := strings.Index(raw, "DANFSe v2.1")
		require.NotEqual(t, -1, marca)
		require.NotEqual(t, -1, primeiroCampo)
		assert.Less(t, marca, primeiroCampo,
			"a marca d'água deve ser desenhada antes do conteúdo, para ficar sob ele")
	})

	t.Run("should fail when the event belongs to another NFS-e", func(t *testing.T) {
		t.Parallel()
		outraNota := []byte(strings.Replace(string(cancelamento),
			"<chNFSe>355030826048BJSEBRKWX5Z541700000000000459123847291</chNFSe>",
			"<chNFSe>355030826048BJSEBRKWX5Z541700000000000459999847291</chNFSe>", 1))

		pdfBytes, err := danfse.NewDanfseRenderer().Render(mock, outraNota)

		require.Error(t, err, "should not stamp this DANFSe with another note's event")
		assert.Nil(t, pdfBytes)
		assert.Contains(t, err.Error(), "chave")
	})
}

// TestRenderer_CamposDeStatus cobre o bloco EMITENTE / SITUAÇÃO / FINALIDADE,
// que saía fixo em "1 - Normal" (e sem valor algum na primeira célula). A NT
// 008/2026 v1.03.01 (tabela 2.4.5) liga as três células a tpEmit, cStat e finNFSe
// e manda imprimir a descrição da opção prevista no leiaute.
func TestRenderer_CamposDeStatus(t *testing.T) {
	t.Parallel()
	mock, err := os.ReadFile("testdata/mock_danfse.xml")
	require.NoError(t, err)

	t.Run("should describe the issuer, the status and the purpose from the XML", func(t *testing.T) {
		t.Parallel()
		// O mock traz tpEmit=1 e cStat=100; finNFSe não existe nele, então cai na
		// nota 14 (traço), coberta por TestRenderer_CamposSemInformacao.
		palavras := pdfWords(t, mock)

		assert.Equal(t, "Prestador", valorAbaixo(t, palavras, "EMITENTE", 3.72))
		assert.Equal(t, "NFS-e", valorAbaixo(t, palavras, "SITUAÇÃO", 3.72),
			"primeira palavra de \"NFS-e Gerada\"")
		assert.Contains(t, pdfText(t, mock), "NFS-e Gerada")
	})

	t.Run("should follow the codes the XML declares", func(t *testing.T) {
		t.Parallel()
		outro := strings.Replace(string(mock), "<tpEmit>1</tpEmit>", "<tpEmit>2</tpEmit>", 1)
		outro = strings.Replace(outro, "<cStat>100</cStat>", "<cStat>103</cStat>", 1)
		outro = strings.Replace(outro, "<cLocEmi>3550308</cLocEmi>",
			"<cLocEmi>3550308</cLocEmi><IBSCBS><finNFSe>0</finNFSe></IBSCBS>", 1)

		texto := pdfText(t, []byte(outro))

		assert.Contains(t, texto, "Tomador")
		assert.Contains(t, texto, "NFS-e Avulsa")
		assert.Contains(t, texto, "NFS-e regular")
		assert.NotContains(t, texto, "1 - Normal", "o valor fixo do exemplo deve ter sumido")
	})
}

// A description that does not fit its column ends in an ellipsis before the next
// one.
func TestRenderer_DomainDescriptions(t *testing.T) {
	t.Parallel()
	mock, err := os.ReadFile("testdata/mock_danfse.xml")
	require.NoError(t, err)
	// Every coded field of the page with an empty value, to be filled by case.
	template := string(mock)
	for _, swap := range [][2]string{
		{"<tpEmit>1</tpEmit>", "<tpEmit></tpEmit>"},
		{"<cStat>100</cStat>", "<cStat></cStat>"},
		{"<cLocEmi>3550308</cLocEmi>", "<cLocEmi>3550308</cLocEmi><IBSCBS><finNFSe></finNFSe></IBSCBS>"},
		{"<opSimpNac>3</opSimpNac>", "<opSimpNac></opSimpNac>"},
		{"<regApTribSN>1</regApTribSN>", "<regApTribSN></regApTribSN>"},
		{"<regEspTrib>0</regEspTrib>", "<regEspTrib></regEspTrib>"},
		{"<tribISSQN>1</tribISSQN>", "<tribISSQN></tribISSQN><exigSusp><tpSusp></tpSusp></exigSusp>"},
		{"<tpRetISSQN>1</tpRetISSQN>", "<tpRetISSQN></tpRetISSQN>"},
		{"<CST>00</CST>", "<CST>00</CST><tpRetPisCofins></tpRetPisCofins>"},
		// One value for each optional row of the ISSQN, which would leave without any.
		{"<exigSusp>", "<exigSusp><nProcesso>1</nProcesso>"},
		{"</vServPrest>", "</vServPrest><vDescCondIncond><vDescIncond>1.00</vDescIncond></vDescCondIncond>"},
	} {
		changed := strings.Replace(template, swap[0], swap[1], 1)
		require.NotEqual(t, template, changed, swap[0])
		template = changed
	}

	for _, field := range []struct {
		name        string
		x, y, limit float64
		printed     map[string]string
	}{
		{"tpEmit", 0.40, 4.02, 5.41, map[string]string{"3": "Intermediário", "4": "4", "": "-"}},
		{"cStat", 5.41, 4.02, 10.51, map[string]string{"102": "NFS-e de Decisão Judicial ou Administrativa", "101": "101", "": "-"}},
		{"finNFSe", 10.51, 4.02, 15.62, map[string]string{"1": "NFS-e de crédito", "2": "NFS-e de débito", "3": "3", "": "-"}},
		{"opSimpNac", 0.40, 6.65, 5.41, map[string]string{
			"1": "Não Optante",
			"2": "Optante - Microempreendedor Individual (...",
			"3": "Optante - Microempresa ou Empresa de P...",
			"4": "Optante Pendente",
			"5": "5",
			"":  "-",
		}},
		{"regApTribSN", 5.41, 6.65, 15.62, map[string]string{
			"1": "Regime de apuração dos tributos federais e municipal pelo SN",
			"2": "Regime de apuração dos tributos federais pelo SN e o ISSQN pela NFS-e conforme resp...",
			"3": "Regime de apuração dos tributos federais e municipal pela NFS-e conforme respectivas l...",
			"4": "4",
			"":  "-",
		}},
		{"tribISSQN", 5.41, 11.57, 10.51, map[string]string{
			"1": "Operação tributável", "2": "Imunidade", "3": "Exportação de serviço", "5": "5", "": "-",
		}},
		{"regEspTrib", 0.40, 12.21, 5.41, map[string]string{
			"1": "Ato Cooperado (Cooperativa)", "3": "Microempresa Municipal", "4": "Notário ou Registrador",
			"5": "Profissional Autônomo", "6": "Sociedade de Profissionais", "7": "7", "": "-",
		}},
		{"tpSusp", 10.51, 12.21, 15.62, map[string]string{
			"1": "Exigibilidade Suspensa por Decisão Judicial", "2": "Exigibilidade Suspensa por Processo Admi...", "0": "0", "": "-",
		}},
		{"tpRetISSQN", 10.51, 13.51, 15.62, map[string]string{
			"2": "Retido pelo tomador", "3": "Retido pelo Intermediário", "4": "4", "": "-",
		}},
		{"tpRetPisCofins", 10.51, 14.81, 20.60, map[string]string{
			"0": "PIS/COFINS/CSLL Não Retidos", "1": "PIS/COFINS Retido", "2": "PIS/COFINS Não Retido",
			"4": "PIS/COFINS Retidos, CSLL Não Retido", "10": "10", "": "-",
		}},
	} {
		for code, want := range field.printed {
			t.Run("should print "+field.name+" "+strconv.Quote(code)+" inside its column (C14)", func(t *testing.T) {
				t.Parallel()
				open, closing := "<"+field.name+">", "</"+field.name+">"
				require.Equal(t, 1, strings.Count(template, open+closing))
				document := strings.Replace(template, open+closing, open+code+closing, 1)

				var printed []string
				end := 0.0
				for _, word := range pdfWords(t, []byte(document)) {
					if math.Abs(word.yMin-field.y) < 0.08 && word.xMin > field.x-0.05 && word.xMin < field.limit-0.05 {
						printed = append(printed, word.texto)
						end = max(end, word.xMax)
					}
				}

				assert.Equal(t, want, strings.Join(printed, " "))
				assert.Less(t, end, field.limit)
			})
		}
	}
}

func TestRenderer_Render(t *testing.T) {
	t.Parallel()
	xmlData, err := os.ReadFile("testdata/mock_danfse.xml")
	require.NoError(t, err)

	renderer := danfse.NewDanfseRenderer()

	pdfBytes, err := renderer.Render(xmlData)
	require.NoError(t, err)
	require.NotEmpty(t, pdfBytes)

	assert.True(t, len(pdfBytes) > 100)
	assert.Equal(t, "%PDF-", string(pdfBytes[:5]))
}

// TestRenderer_ServicoPrestado_DescricaoELocal garante que a seção "Serviço
// Prestado" do DANFSe renderiza a descrição do código de tributação nacional
// (infNFSe/xTribNac) e o local da prestação (infNFSe/xLocPrestacao), que vêm do
// nível infNFSe — não do <serv> da DPS.
func TestRenderer_ServicoPrestado_DescricaoELocal(t *testing.T) {
	t.Parallel()
	requirePdftotext(t)

	xmlData, err := os.ReadFile("testdata/mock_danfse.xml")
	require.NoError(t, err)
	pdf, err := danfse.NewDanfseRenderer().Render(xmlData)
	require.NoError(t, err)

	f, err := os.CreateTemp(t.TempDir(), "danfse-*.pdf")
	require.NoError(t, err)
	_, err = f.Write(pdf)
	require.NoError(t, err)
	require.NoError(t, f.Close())

	out, err := exec.Command("pdftotext", "-layout", f.Name(), "-").Output()
	require.NoError(t, err)
	text := string(out)

	assert.Contains(t, text, "Análise e desenvolvimento de sistemas.",
		"a descrição do código de tributação nacional deve aparecer no DANFSe")
	assert.Contains(t, text, "São Paulo / SP",
		"o local da prestação deve aparecer com a UF derivada do código IBGE")
}

// TestRenderer_DescricaoServicoElastica cobre a parte elástica da issue #2: a
// descrição do serviço cresce de 1 até 8 linhas — o suficiente para o orçamento
// de 1.297 caracteres que a NT 008/2026 v1.03.01 (tabela 2.4.5) dá ao xDescServ —
// deslocando os blocos seguintes para baixo (item 2.1: mais de uma linha é
// permitido) e devolvendo o espaço que sobrar às informações complementares.
// O canhoto não desloca: fica fixo na linha de 28,14 cm.
func TestRenderer_DescricaoServicoElastica(t *testing.T) {
	mock, err := os.ReadFile("testdata/mock_danfse.xml")
	require.NoError(t, err)
	longo, err := os.ReadFile("testdata/mock_danfse_textos_longos.xml")
	require.NoError(t, err)

	// compacta remove todo o espaçamento: o campo quebra no meio das palavras e
	// o pdftotext devolve as linhas separadas.
	compacta := func(s string) string {
		return strings.Join(strings.Fields(s), "")
	}

	// 0,2318 cm é o avanço de uma linha de 7 pt (lineStep); com a descrição no
	// teto de 8 linhas, os blocos seguintes descem 7 passos.
	const descontoMaximo = 7 * 0.2318

	t.Run("should render the full NT budget of 1297 characters", func(t *testing.T) {
		t.Parallel()
		desc := descricaoDe(1297)

		texto := pdfText(t, comXDescServ(mock, desc))

		assert.Contains(t, compacta(texto), compacta(desc),
			"a descrição dentro do orçamento da NT (1.297 chars) deve aparecer íntegra")
	})

	// drawnDescription returns the description as printed, without white space.
	drawnDescription := func(t *testing.T, desc string) string {
		text := compacta(pdfText(t, comXDescServ(mock, desc)))
		_, text, found := strings.Cut(text, "DescriçãodoServiço")
		require.True(t, found)
		text, _, found = strings.Cut(text, "TRIBUTAÇÃOMUNICIPAL(ISSQN)")
		require.True(t, found)
		return text
	}

	t.Run("should never lose letters of a description with line breaks (C4)", func(t *testing.T) {
		t.Parallel()
		full := strings.Repeat("x", 162)
		paragraphs := strings.Repeat("item contratado;\n", 60)
		for name, desc := range map[string]string{
			"full lines":            full + "&#10;" + full + "&#10;" + strings.Repeat("x", 159) + "yyy",
			"breaks before text":    strings.Repeat("&#10;", 8) + "servico real",
			"many short paragraphs": paragraphs,
		} {
			whole := compacta(strings.ReplaceAll(desc, "&#10;", "\n"))
			assert.Equal(t, whole, drawnDescription(t, desc), name)
		}

		tooLong := strings.Repeat("item contratado numero;&#13;&#10;", 400)
		drawn := drawnDescription(t, tooLong)
		kept, cut := strings.CutSuffix(drawn, "...")
		require.True(t, cut, "the cut has to be marked: %q", drawn)
		assert.True(t, strings.HasPrefix(compacta(strings.ReplaceAll(tooLong, "&#13;&#10;", " ")), kept))
		assert.Greater(t, len(kept), 1000)
	})

	t.Run("should draw a description of 1 MB in a short time (C4)", func(t *testing.T) {
		start := time.Now()
		drawn := drawnDescription(t, strings.Repeat("servico ", 1<<20/8))
		assert.Less(t, time.Since(start), 15*time.Second)
		assert.True(t, strings.HasSuffix(drawn, "..."), "%q", drawn)
	})

	t.Run("should cap the description at eight lines with the NT ellipsis", func(t *testing.T) {
		t.Parallel()
		palavras := pdfWords(t, comXDescServ(mock, descricaoDe(2600)))

		truncada := false
		yISSQN := 0.0
		for _, p := range palavras {
			if strings.HasSuffix(p.texto, "...") && p.yMin > 10.70 && p.yMin < 13.00 {
				truncada = true
			}
			if p.texto == "(ISSQN)" {
				yISSQN = p.yMin
			}
		}
		assert.True(t, truncada, "o excedente do orçamento deve terminar nas reticências da NT")
		assert.InDelta(t, 11.27+descontoMaximo, yISSQN, 0.05,
			"o bloco ISSQN deve descer exatamente 7 passos de linha")
	})

	// Cenário de estresse dos demais subtestes: descrição acima do teto (8
	// linhas, deslocamento máximo) e informações complementares estouradas.
	xmlMax := comXDescServ(longo, descricaoDe(2600))
	xmlMax = []byte(strings.Replace(string(xmlMax), "<xOutInf>",
		"<xOutInf>"+strings.Repeat("informacao complementar de conferencia fiscal ", 200), 1))
	palavrasMax := pdfWords(t, xmlMax)

	t.Run("should keep at least twelve complementary information lines", func(t *testing.T) {
		t.Parallel()
		yTitulo := 0.0
		for _, p := range palavrasMax {
			if p.texto == "COMPLEMENTARES" {
				yTitulo = p.yMin
			}
		}
		require.Greater(t, yTitulo, 0.0, "título das informações complementares não encontrado")
		// Without the row of the adjustments of the ISSQN, which has no value, and
		// with the first one of the Simples Nacional.
		assert.InDelta(t, 22.36-0.64+0.65+descontoMaximo, yTitulo, 0.05,
			"o bloco deve descer junto com a descrição máxima")

		// Conta as linhas do conteúdo (grupos de yMin) entre o título e o canhoto:
		// mesmo cedendo espaço à descrição, o texto de 2.000 caracteres sai inteiro.
		var linhas []float64
		for _, p := range palavrasMax {
			if p.yMin <= yTitulo+0.20 || p.yMin >= 28.05 {
				continue
			}
			nova := true
			for _, y := range linhas {
				if p.yMin-y < 0.10 && y-p.yMin < 0.10 {
					nova = false
					break
				}
			}
			if nova {
				linhas = append(linhas, p.yMin)
			}
		}
		assert.GreaterOrEqual(t, len(linhas), 12,
			"as informações complementares de 2.000 caracteres ocupam 12 linhas")
	})

	t.Run("should keep the signature strip fixed even with a maximal description", func(t *testing.T) {
		t.Parallel()
		y := 0.0
		for _, p := range palavrasMax {
			if p.texto == "CIENTIFICAÇÃO" {
				y = p.yMin
			}
		}
		require.Greater(t, y, 0.0, "canhoto não encontrado")
		assert.InDelta(t, 28.21, y, 0.05, "o canhoto não desloca: a linha é fixa em 28,14")
	})

	t.Run("should not overlap any pair of words", func(t *testing.T) {
		t.Parallel()
		// Detector par-a-par: um Y esquecido no deslocamento faz um bloco cair
		// por cima do outro — o texto sai igual no -layout, mas os bboxes acusam.
		// As tolerâncias ignoram o vazamento natural entre linhas vizinhas
		// (~0,05 cm entre o yMax de uma linha e o yMin da seguinte).
		var sobrepostas []string
		for i, a := range palavrasMax {
			for _, b := range palavrasMax[i+1:] {
				sobreW := min(a.xMax, b.xMax) - max(a.xMin, b.xMin)
				sobreH := min(a.yMax, b.yMax) - max(a.yMin, b.yMin)
				if sobreW > 0.05 && sobreH > 0.10 {
					sobrepostas = append(sobrepostas, fmt.Sprintf(
						"%q (y=%.2f) sobre %q (y=%.2f)", a.texto, a.yMin, b.texto, b.yMin))
				}
			}
		}
		assert.Empty(t, sobrepostas, "nenhum par de palavras pode se sobrepor")
	})

	t.Run("should keep the original grid when the description fits one line", func(t *testing.T) {
		t.Parallel()
		palavras := pdfWords(t, mock)

		// Âncoras do grid com a descrição em uma linha: topo do bloco ISSQN, das
		// informações complementares e do canhoto. O mock não tem destinatário nem
		// intermediário, então os dois primeiros sobem; a linha dos ajustes do ISSQN,
		// sem nenhum valor, também não sai, nem a das alíquotas do Simples Nacional.
		ancoras := map[string]float64{
			"(ISSQN)":        11.27,
			"COMPLEMENTARES": 19.13,
			"CIENTIFICAÇÃO":  28.21,
		}
		for texto, esperado := range ancoras {
			y := 0.0
			for _, p := range palavras {
				if p.texto == texto {
					y = p.yMin
				}
			}
			require.Greater(t, y, 0.0, "palavra %q não encontrada", texto)
			assert.InDelta(t, esperado, y, 0.05, "%q fora do grid original", texto)
		}
	})
}

// absentPart is a stretch of the full page that the document does not have: the
// rows from top to end give way to what is left of them, and those below move up.
type absentPart struct {
	top, end, left float64
}

var (
	noActivity     = absentPart{13.80, 14.46, 0}
	noRegime       = absentPart{15.74, 16.40, 0}
	noAdjustment   = absentPart{16.40, 17.04, 0}
	noISSQN        = absentPart{15.10, 17.69, 0.32}
	noSimplesRates = absentPart{22.22, 22.87, 0}
	noTaker        = absentPart{6.93, 8.87, 0.32}
	noRecipient    = absentPart{8.87, 10.82, 0.32}
	noIntermediary = absentPart{10.82, 12.75, 0.32}
)

// TestRenderer_RowPositions measures every row of the documents against the
// tables of item 2.4.5 of the NT.
func TestRenderer_RowPositions(t *testing.T) {
	t.Parallel()
	const labelOffset, valueOffset, tolerance = 0.07, 0.37, 0.05
	rows := []struct {
		top    float64
		labels map[float64]string // first word of each label, by its left edge
	}{
		{1.48, map[float64]string{0.40: "CHAVE"}},
		{2.27, map[float64]string{0.40: "NÚMERO", 5.41: "COMPETÊNCIA", 10.51: "DATA"}},
		{2.96, map[float64]string{0.40: "NÚMERO", 5.41: "SÉRIE", 10.51: "DATA"}},
		{3.65, map[float64]string{0.40: "EMITENTE", 5.41: "SITUAÇÃO", 10.51: "FINALIDADE"}},
		{4.34, map[float64]string{0.40: "PRESTADOR", 5.41: "CNPJ", 10.51: "Indicador", 15.62: "Telefone"}},
		{4.99, map[float64]string{0.40: "Nome", 10.51: "Município", 15.62: "Código"}},
		{5.62, map[float64]string{0.40: "Endereço", 10.51: "E-mail"}},
		{6.28, map[float64]string{0.40: "Simples", 5.41: "Regime", 15.62: "Reg."}},
		{6.93, map[float64]string{0.40: "TOMADOR", 5.41: "CNPJ", 10.51: "Indicador", 15.62: "Telefone"}},
		{7.57, map[float64]string{0.40: "Nome", 10.51: "Município", 15.62: "Código"}},
		{8.22, map[float64]string{0.40: "Endereço", 10.51: "E-mail"}},
		{8.87, map[float64]string{0.40: "DESTINATÁRIO", 5.41: "CNPJ", 15.62: "Telefone"}},
		{9.52, map[float64]string{0.40: "Nome", 10.51: "Município", 15.62: "Código"}},
		{10.16, map[float64]string{0.40: "Endereço", 10.51: "E-mail"}},
		{10.82, map[float64]string{0.40: "INTERMEDIÁRIO", 5.41: "CNPJ", 10.51: "Indicador", 15.62: "Telefone"}},
		{11.46, map[float64]string{0.40: "Nome", 10.51: "Município", 15.62: "Código"}},
		{12.11, map[float64]string{0.40: "Endereço", 10.51: "E-mail"}},
		{12.75, map[float64]string{0.40: "SERVIÇO", 5.41: "Código", 10.51: "Código", 15.62: "Local"}},
		{13.80, map[float64]string{0.40: "Código"}},
		{14.46, map[float64]string{0.40: "Descrição"}},
		{15.10, map[float64]string{0.40: "TRIBUTAÇÃO", 5.41: "Tipo", 10.51: "Município"}},
		{15.74, map[float64]string{0.40: "Regime", 5.41: "Tipo", 10.51: "Suspensão", 15.62: "Número"}},
		{16.40, map[float64]string{0.40: "Benefício", 5.41: "Cálculo", 10.51: "Total", 15.62: "Desconto"}},
		{17.04, map[float64]string{0.40: "BC", 5.41: "Alíquota", 10.51: "Retenção", 15.62: "ISSQN"}},
		{17.69, map[float64]string{0.40: "TRIBUTAÇÃO", 5.41: "IRRF", 10.51: "Contribuição", 15.62: "Contribuições"}},
		{18.34, map[float64]string{0.40: "PIS", 5.41: "COFINS", 10.51: "Descrição"}},
		{18.99, map[float64]string{0.40: "TRIBUTAÇÃO", 5.41: "CST", 10.51: "Indicador"}},
		{19.63, map[float64]string{0.40: "Ajustes", 5.41: "Base", 10.51: "Red.", 15.62: "Alíquota"}},
		{20.28, map[float64]string{0.40: "Alíq.", 5.41: "Valor", 10.51: "Alíq.", 15.62: "Valor"}},
		{20.93, map[float64]string{0.40: "Valor", 5.41: "Alíquota", 10.51: "Alíquota", 15.62: "Valor"}},
		{21.57, map[float64]string{0.40: "SIMPLES", 5.41: "Receita"}},
		{22.22, map[float64]string{0.40: "Alíq.", 5.41: "Valor", 10.51: "Alíq.", 15.62: "Valor"}},
		{22.87, map[float64]string{0.40: "VALOR", 5.41: "VALOR", 10.51: "Desconto", 15.62: "Desconto"}},
		{23.56, map[float64]string{0.40: "Total", 5.41: "VALOR", 10.51: "Total", 15.62: "VALOR"}},
		{24.25, map[float64]string{0.40: "INFORMAÇÕES"}},
	}
	titles := []string{"PRESTADOR", "TOMADOR", "DESTINATÁRIO", "INTERMEDIÁRIO", "SERVIÇO", "TRIBUTAÇÃO", "SIMPLES", "VALOR", "INFORMAÇÕES"}
	// textAt returns the words that start at x with their capitals at top.
	textAt := func(words []palavra, x, top float64) []string {
		var found []string
		for _, word := range words {
			if math.Abs(capitalsTop(word)-top) <= tolerance && math.Abs(word.xMin-x) <= tolerance {
				found = append(found, word.texto)
			}
		}
		return found
	}

	for _, tc := range []struct {
		fixture          string
		descriptionLines int
		absent           []absentPart
	}{
		{"nfse_v102_padrao.xml", 1, nil},
		{"nfse_v102_padrao.xml", 1, []absentPart{noISSQN}},
		{"mock_danfse_textos_longos.xml", 5, []absentPart{noActivity, noAdjustment, noSimplesRates}},
		{"mock_danfse.xml", 1, []absentPart{noRecipient, noIntermediary, noActivity, noAdjustment, noSimplesRates}},
		{"mock_danfse_minimo.xml", 1, []absentPart{noTaker, noRecipient, noIntermediary, noActivity, noRegime, noAdjustment, noSimplesRates}},
	} {
		name, subject := tc.fixture, !slices.Contains(tc.absent, noISSQN)
		if !subject {
			name += " without ISSQN"
		}
		t.Run("should print each row of "+name+" at its height (C16, C17)", func(t *testing.T) {
			t.Parallel()
			document := []byte(fixture(t, tc.fixture))
			if !subject {
				document = withoutISSQN(t, tc.fixture)
			}
			words := pdfWords(t, document)
			for _, row := range rows {
				top, printed, collapsed := row.top, true, false
				for _, part := range tc.absent {
					switch {
					case row.top == part.top && part.left > 0:
						collapsed = true
					case row.top >= part.top && row.top < part.end:
						printed = false
					case row.top >= part.end:
						top -= part.end - part.top - part.left
					}
				}
				if !printed {
					continue
				}
				if row.top > 14.46 {
					top += float64(tc.descriptionLines-1) * 0.2318
				}
				if collapsed {
					sentence := row.labels[0.40] + map[bool]string{true: "/ADQUIRENTE"}[row.top == 6.93] + " DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e"
					if row.top == noISSQN.top {
						sentence = issqnSentence
					}
					assertCentered(t, sentence, wordsBetween(words, top, top+0.32))
					assert.Empty(t, textAt(words, 0.40, top+labelOffset), "the title of an absent block")
					continue
				}
				for x, label := range row.labels {
					assert.Contains(t, textAt(words, x, top+labelOffset), label, "row %.2f, column %.2f", row.top, x)
					if x != 0.40 || !slices.Contains(titles, label) {
						assert.NotEmpty(t, textAt(words, x, top+valueOffset), "value of %q, row %.2f", label, row.top)
					}
				}
			}
			assert.Contains(t, textAt(words, 0.40, 28.14+labelOffset), "DATA", "the receipt does not move")
			assert.NotEmpty(t, textAt(words, 10.61, 28.14+valueOffset))
			assert.Contains(t, textAt(words, 15.62, 0.30), "Município:")
			assert.Contains(t, textAt(words, 15.62, 0.97), "Ambiente")
			assert.Contains(t, textAt(words, 15.62, 1.22), "Tipo")
			assert.Contains(t, textAt(words, 15.80, 3.36), "A")
		})
	}
}

// pageDrawing returns the operators that draw the page, uncompressed.
func pageDrawing(t *testing.T, xmlData []byte) string {
	t.Helper()
	pdf, err := danfse.NewDanfseRenderer().Render(xmlData)
	require.NoError(t, err)
	return drawingOf(t, pdf)
}

func drawingOf(t *testing.T, pdf []byte) string {
	t.Helper()
	for _, part := range bytes.Split(pdf, []byte("stream\n"))[1:] {
		reader, err := zlib.NewReader(bytes.NewReader(part))
		if err != nil {
			continue
		}
		content, err := io.ReadAll(reader)
		if err == nil && bytes.Contains(content, []byte(" re S")) {
			return string(content)
		}
	}
	require.Fail(t, "the drawing of the page was not found")
	return ""
}

const pdfPageHeight, ptPerCm = 842.0, 28.34645669

// drawnNumbers returns the four numbers of each match of pattern in cm, the
// second one from the top of the page.
func drawnNumbers(t *testing.T, drawing, pattern string) [][4]float64 {
	t.Helper()
	var all [][4]float64
	for _, match := range regexp.MustCompile(pattern).FindAllStringSubmatch(drawing, -1) {
		var got [4]float64
		for i := range got {
			value, err := strconv.ParseFloat(match[i+1], 64)
			require.NoError(t, err)
			got[i] = value / ptPerCm
		}
		got[1] = pdfPageHeight/ptPerCm - got[1]
		all = append(all, got)
	}
	return all
}

// TestRenderer_BorderAndImages reads the drawing of the page, since no text tells
// where they are.
func TestRenderer_BorderAndImages(t *testing.T) {
	t.Parallel()
	drawing := pageDrawing(t, []byte(fixture(t, "nfse_v102_padrao.xml")))

	t.Run("should draw a border of 1 pt and every other line with 0.5 pt (C16)", func(t *testing.T) {
		border := regexp.MustCompile(`(?s)^1\.00 w\nq\n[\d. ]+ re S\nQ\n0\.50 w\n`)
		assert.Regexp(t, border, drawing)
		assert.Equal(t, 2, strings.Count(drawing, " w\n"), "no other width")
		assertAreas(t, [][4]float64{{0.15, 29.55, 20.70, 29.40}},
			drawnNumbers(t, drawing, drawnNumber+" "+drawnNumber+" "+drawnNumber+" "+drawnNumber+` re S`))
	})

	t.Run("should put the logo and the QR code in their boxes (C16)", func(t *testing.T) {
		images := drawnNumbers(t, drawing, `\s`+drawnNumber+` 0 0\s+`+drawnNumber+` `+drawnNumber+` `+drawnNumber+` cm /I`)
		require.Len(t, images, 2)
		logo, code := images[0], images[1]
		assert.InDelta(t, 4.00, logo[0], 0.002)
		assert.InDelta(t, 0.49, logo[2], 0.002)
		assert.InDelta(t, 1.52, code[0], 0.002)
		assert.InDelta(t, 1.52, pdfPageHeight/ptPerCm-code[1], 0.002)
		assert.InDelta(t, 17.48, code[2], 0.002)
		assert.InDelta(t, 1.67+1.52, pdfPageHeight/ptPerCm-code[3], 0.002)
	})
}
