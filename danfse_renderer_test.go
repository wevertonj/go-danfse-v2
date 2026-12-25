package danfse_test

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wevertonj/go-danfse-v2"
)

// pdfText renderiza o XML e extrai o texto via pdftotext (pula se ausente).
func pdfText(t *testing.T, xmlData []byte, eventos ...[]byte) string {
	t.Helper()
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext indisponível")
	}
	pdf, err := danfse.NewDanfseRenderer().Render(xmlData, eventos...)
	require.NoError(t, err)
	f, err := os.CreateTemp(t.TempDir(), "danfse-*.pdf")
	require.NoError(t, err)
	_, err = f.Write(pdf)
	require.NoError(t, err)
	require.NoError(t, f.Close())
	out, err := exec.Command("pdftotext", "-layout", f.Name(), "-").Output()
	require.NoError(t, err)
	return string(out)
}

// pdfRawText extrai o texto na ordem do fluxo de conteúdo, sem reconstruir
// linhas. É o que enxerga a marca d'água: o agrupamento de palavras do poppler
// só trata rotações múltiplas de 90°, então o carimbo diagonal sai picotado no
// modo -layout e uma letra por linha no -raw. As quebras são removidas para que
// a busca enxergue a palavra inteira.
func pdfRawText(t *testing.T, xmlData []byte, eventos ...[]byte) string {
	t.Helper()
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext indisponível")
	}
	pdf, err := danfse.NewDanfseRenderer().Render(xmlData, eventos...)
	require.NoError(t, err)
	f, err := os.CreateTemp(t.TempDir(), "danfse-*.pdf")
	require.NoError(t, err)
	_, err = f.Write(pdf)
	require.NoError(t, err)
	require.NoError(t, f.Close())
	out, err := exec.Command("pdftotext", "-raw", f.Name(), "-").Output()
	require.NoError(t, err)
	return strings.ReplaceAll(string(out), "\n", "")
}

// TestRenderer_SemValidadeJuridica_DependeDoTpAmb garante que o aviso
// "SEM VALIDADE JURÍDICA" aparece só em homologação (tpAmb=2), não em produção
// (tpAmb=1) — independentemente do AmbGer (que é 2 = SEFIN Nacional em ambos).
func TestRenderer_SemValidadeJuridica_DependeDoTpAmb(t *testing.T) {
	prod, err := os.ReadFile("testdata/mock_danfse.xml") // mock é produção: tpAmb=1, ambGer=2
	require.NoError(t, err)

	assert.NotContains(t, pdfText(t, prod), "SEM VALIDADE JURÍDICA",
		"produção (tpAmb=1) não deve exibir o aviso")

	homolog := []byte(strings.Replace(string(prod), "<tpAmb>1</tpAmb>", "<tpAmb>2</tpAmb>", 1))
	assert.Contains(t, pdfText(t, homolog), "SEM VALIDADE JURÍDICA",
		"homologação (tpAmb=2) deve exibir o aviso")
}

// TestRenderer_HeaderUF cobre a resolução da UF do cabeçalho (issue #1): vem do
// <UF> do emitente, é derivada do código IBGE quando ausente e vira erro quando
// não é derivável — nunca um valor fixo inventado. O separador município–UF
// segue a NT 008/2026 v1.02, tabela 2.4.5 ("Município: CCCC / CC").
func TestRenderer_HeaderUF(t *testing.T) {
	mock, err := os.ReadFile("testdata/mock_danfse.xml")
	require.NoError(t, err)

	t.Run("should print the emitter UF from the XML separated by a slash", func(t *testing.T) {
		assert.Contains(t, pdfText(t, mock), "Município: São Paulo / SP")
	})

	t.Run("should derive the UF from the IBGE code when the XML omits it", func(t *testing.T) {
		semUF := []byte(strings.Replace(string(mock), "<UF>SP</UF>", "", 1))
		assert.Contains(t, pdfText(t, semUF), "Município: São Paulo / SP",
			"should derive SP from cMun 3550308 instead of falling back to a hardcoded UF")
	})

	t.Run("should fail when the UF is absent and not derivable from cMun", func(t *testing.T) {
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
	mock, err := os.ReadFile("testdata/mock_danfse.xml")
	require.NoError(t, err)

	t.Run("should fail when the access key overflows the QR code capacity", func(t *testing.T) {
		// A URL de consulta leva a chave inteira; acima da capacidade da versão 40
		// (5.596 dígitos em modo numérico, nível M) o encoder falha.
		chaveGigante := "NFS" + strings.Repeat("1", 6000)
		xmlGigante := []byte(strings.Replace(string(mock),
			`Id="NFS355030826048BJSEBRKWX5Z541700000000000459123847291"`,
			`Id="`+chaveGigante+`"`, 1))

		pdfBytes, err := danfse.NewDanfseRenderer().Render(xmlGigante)

		require.Error(t, err, "should not emit a DANFSe without the verification QR code")
		assert.Nil(t, pdfBytes)
		assert.Contains(t, err.Error(), "qrcode")
	})

	t.Run("should render a valid PDF when the QR code succeeds", func(t *testing.T) {
		pdfBytes, err := danfse.NewDanfseRenderer().Render(mock)

		require.NoError(t, err)
		require.NotEmpty(t, pdfBytes)
		assert.Equal(t, "%PDF-", string(pdfBytes[:5]))
	})
}

// palavra é uma palavra do PDF com sua caixa delimitadora em cm.
type palavra struct {
	texto      string
	xMin, xMax float64
	yMin, yMax float64
}

// pdfWords extrai as palavras do PDF com coordenadas via `pdftotext -bbox`.
// Diferente de `-layout`, o bbox revela sobreposição e transbordo: o texto
// invasor sai igual no modo layout, mas com xMax fora da coluna.
func pdfWords(t *testing.T, xmlData []byte, eventos ...[]byte) []palavra {
	t.Helper()
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext indisponível")
	}
	pdf, err := danfse.NewDanfseRenderer().Render(xmlData, eventos...)
	require.NoError(t, err)
	f, err := os.CreateTemp(t.TempDir(), "danfse-*.pdf")
	require.NoError(t, err)
	_, err = f.Write(pdf)
	require.NoError(t, err)
	require.NoError(t, f.Close())
	out, err := exec.Command("pdftotext", "-bbox", f.Name(), "-").Output()
	require.NoError(t, err)

	re := regexp.MustCompile(`<word xMin="([\d.]+)" yMin="([\d.]+)" xMax="([\d.]+)" yMax="([\d.]+)">([^<]*)</word>`)
	const ptPorCm = 28.34645669
	var palavras []palavra
	for _, m := range re.FindAllStringSubmatch(string(out), -1) {
		num := func(s string) float64 {
			v, err := strconv.ParseFloat(s, 64)
			require.NoError(t, err)
			return v / ptPorCm
		}
		palavras = append(palavras, palavra{
			texto: m[5], xMin: num(m[1]), xMax: num(m[3]), yMin: num(m[2]), yMax: num(m[4]),
		})
	}
	require.NotEmpty(t, palavras, "pdftotext -bbox não retornou palavras")
	return palavras
}

// TestRenderer_TextosLongos cobre a issue #2: com todo campo variável preenchido
// acima da capacidade da coluna, nenhum texto pode invadir a coluna vizinha nem
// a borda da página. A NT 008/2026 v1.02 (item 2.1) manda truncar com
// reticências mantendo a fonte, cujos tamanhos do item 2.4 são mínimos.
func TestRenderer_TextosLongos(t *testing.T) {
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
		for _, p := range palavras {
			assert.LessOrEqual(t, p.xMax, 20.70, "palavra %q ultrapassa a borda direita", p.texto)
		}
	})

	t.Run("should not let a left-hand field invade the right-hand columns", func(t *testing.T) {
		// Nome, endereço e e-mail ocupam duas colunas (NT: 10,19 cm); nenhum
		// campo que começa à esquerda pode cruzar a divisória de 10,51 cm.
		// Fora da regra: o cabeçalho e a chave de acesso (y < 2,20), que têm
		// blocos próprios, e os campos de largura total.
		const tol = 0.05 // folga para o arredondamento do pdftotext
		for _, p := range palavras {
			if p.yMin < 2.20 || p.xMin >= 10.51-tol || larguraTotal(p.yMin) {
				continue
			}
			assert.LessOrEqual(t, p.xMax, 10.51+tol, "palavra %q (y=%.2f) invade a coluna da direita", p.texto, p.yMin)
		}
	})

	t.Run("should keep the access key clear of the QR code", func(t *testing.T) {
		for _, p := range palavras {
			if p.yMin < 1.70 || p.yMin > 2.20 {
				continue
			}
			assert.LessOrEqual(t, p.xMax, 17.48, "chave de acesso invade o quadro do QR code")
		}
	})

	t.Run("should mark the truncated fields with the NT ellipsis", func(t *testing.T) {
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
		// O MultiCell descarta as linhas que não cabem na altura do bloco sem
		// deixar sinal: o texto terminaria no meio de uma frase como se fosse
		// esse o conteúdo do XML. A NT (item 2.1) manda marcar com reticências.
		gigante := []byte(strings.Replace(string(longo),
			"<xOutInf>", "<xOutInf>"+strings.Repeat("informacao complementar do emitente ", 300), 1))

		// Faixa do bloco: do início do conteúdo (22,68) à linha do canhoto (28,10).
		var ultima palavra
		for _, p := range pdfWords(t, gigante) {
			if p.yMin > 22.50 && p.yMax <= 28.10 && p.yMin >= ultima.yMin {
				ultima = p
			}
		}

		assert.True(t, strings.HasSuffix(ultima.texto, "..."),
			"o bloco deve terminar com as reticências da NT, terminou em %q", ultima.texto)
		assert.LessOrEqual(t, ultima.yMax, 28.10, "as informações complementares invadem o canhoto")
	})

	t.Run("should keep the neighbouring columns readable", func(t *testing.T) {
		texto := pdfText(t, longo)

		assert.Contains(t, texto, "3550308 / 01.310-200", "código IBGE / CEP do prestador")
		assert.Contains(t, texto, "(11) 99999-9999", "telefone do prestador")
		assert.Contains(t, texto, "459123", "número da NFS-e")
	})
}

// valorAbaixo devolve a primeira palavra da célula logo abaixo do rótulo cujo
// primeiro termo é rotulo e cujo topo está em yRotulo (cm do grid). O DANFSe
// alinha rótulo (6 pt) e valor (7 pt) na mesma coluna, com o valor 0,30–0,34 cm
// abaixo; devolve "" quando não há nada escrito ali — que é justamente o campo
// em branco proibido pela nota 12 da NT.
func valorAbaixo(t *testing.T, palavras []palavra, rotulo string, yRotulo float64) string {
	t.Helper()
	var label palavra
	for _, p := range palavras {
		if p.texto == rotulo && p.yMin > yRotulo-0.15 && p.yMin < yRotulo+0.15 {
			label = p
			break
		}
	}
	require.NotEmpty(t, label.texto, "rótulo %q não encontrado em y=%.2f", rotulo, yRotulo)

	for _, p := range palavras {
		mesmaColuna := p.xMin > label.xMin-0.12 && p.xMin < label.xMin+0.12
		if mesmaColuna && p.yMin > label.yMin+0.20 && p.yMin < label.yMin+0.45 {
			return p.texto
		}
	}
	return ""
}

// linhaEm devolve a linha cujo topo está em y (cm), da esquerda para a direita,
// como sai impressa. Usada nas células do cabeçalho, que juntam rótulo e valor
// no mesmo texto ("Município: CCCC / CC", NT 2.4.5).
func linhaEm(palavras []palavra, y float64) string {
	var linha []palavra
	for _, p := range palavras {
		if p.yMin > y-0.08 && p.yMin < y+0.08 {
			linha = append(linha, p)
		}
	}
	sort.Slice(linha, func(i, j int) bool { return linha[i].xMin < linha[j].xMin })
	textos := make([]string, 0, len(linha))
	for _, p := range linha {
		textos = append(textos, p.texto)
	}
	return strings.Join(textos, " ")
}

// TestRenderer_CamposSemInformacao cobre a nota 12 do item 2.4.5 da NT 008/2026
// v1.02: "os campos sem informações no XML devem ser preenchidos com um traço
// (-)". O repo já fazia isso em 47 campos e deixava ~15 em branco — o campo em
// branco não se distingue de um campo que o emissor esqueceu de renderizar.
//
// Fora do alcance da nota 12, e por isso ausente da tabela: o canhoto (DATA
// CIENTIFICAÇÃO e IDENTIFICAÇÃO E ASSINATURA), em branco de propósito para
// preenchimento à mão.
func TestRenderer_CamposSemInformacao(t *testing.T) {
	minimo, err := os.ReadFile("testdata/mock_danfse_minimo.xml")
	require.NoError(t, err)
	mock, err := os.ReadFile("testdata/mock_danfse.xml")
	require.NoError(t, err)

	t.Run("should fill every field absent from the XML with the NT dash", func(t *testing.T) {
		palavras := pdfWords(t, minimo)

		campos := []struct {
			rotulo string
			y      float64
			campo  string
		}{
			{"NÚMERO", 2.35, "número da NFS-e"},
			{"COMPETÊNCIA", 2.35, "competência da NFS-e"},
			{"DATA", 2.35, "data e hora da emissão da NFS-e"},
			{"NÚMERO", 3.05, "número da DPS"},
			{"SÉRIE", 3.05, "série da DPS"},
			{"DATA", 3.05, "data e hora da emissão da DPS"},
			{"EMITENTE", 3.72, "emitente da NFS-e"},
			{"SITUAÇÃO", 3.72, "situação da NFS-e"},
			{"FINALIDADE", 3.72, "finalidade da emissão"},
			{"CNPJ", 4.41, "CNPJ do prestador"},
			{"Indicador", 4.41, "inscrição municipal do prestador"},
			{"Telefone", 4.41, "telefone do prestador"},
			{"Nome", 5.05, "nome empresarial do prestador"},
			{"Endereço", 5.69, "endereço do prestador"},
			{"E-mail", 5.69, "e-mail do prestador"},
			{"Descrição", 13.86, "descrição do serviço"},
			{"INFORMAÇÕES", 22.34, "informações complementares"},
		}
		for _, c := range campos {
			assert.Equal(t, "-", valorAbaixo(t, palavras, c.rotulo, c.y),
				"%s deve sair com o traço da nota 12", c.campo)
		}
	})

	t.Run("should fill the header cells that inline label and value", func(t *testing.T) {
		palavras := pdfWords(t, minimo)

		assert.Equal(t, "Município: - / SP", linhaEm(palavras, 0.40),
			"o município do emitente sem xLocEmi mantém o formato da NT 2.4.5")
		assert.Equal(t, "Ambiente Gerador: -", linhaEm(palavras, 0.81))

		semTpAmb := []byte(strings.Replace(string(minimo), "<tpAmb>1</tpAmb>", "", 1))
		assert.Equal(t, "Tipo de Ambiente: -", linhaEm(pdfWords(t, semTpAmb), 1.11))
	})

	t.Run("should keep the informed values instead of dashing them out", func(t *testing.T) {
		palavras := pdfWords(t, mock)

		assert.Equal(t, "459123", valorAbaixo(t, palavras, "NÚMERO", 2.35))
		assert.Equal(t, "PRESTADOR", valorAbaixo(t, palavras, "Nome", 5.05))
		assert.Equal(t, "Município: São Paulo / SP", linhaEm(palavras, 0.40))
		assert.Equal(t, "Ambiente Gerador: 2", linhaEm(palavras, 0.81))
	})
}

// TestRenderer_MarcaDagua cobre o item 2.5 da NT 008/2026 v1.02: cancelamento
// (2.5.1) e substituição (2.5.2) carimbam o DANFSe na diagonal, em cinza K35 e
// corpo mínimo de 50 pt. A situação não está no XML da NFS-e — o cStat nunca
// muda depois da emissão — e vem dos documentos de evento vinculados à nota.
func TestRenderer_MarcaDagua(t *testing.T) {
	mock, err := os.ReadFile("testdata/mock_danfse.xml")
	require.NoError(t, err)
	cancelamento, err := os.ReadFile("testdata/evento_cancelamento.xml")
	require.NoError(t, err)
	substituicao, err := os.ReadFile("testdata/evento_substituicao.xml")
	require.NoError(t, err)

	t.Run("should stamp CANCELADA when a cancellation event is attached", func(t *testing.T) {
		assert.Contains(t, pdfRawText(t, mock, cancelamento), "CANCELADA")
	})

	t.Run("should stamp SUBSTITUÍDA when a replacement event is attached", func(t *testing.T) {
		assert.Contains(t, pdfRawText(t, mock, substituicao), "SUBSTITUÍDA")
	})

	t.Run("should leave a note with no events unstamped", func(t *testing.T) {
		texto := pdfRawText(t, mock)

		assert.NotContains(t, texto, "CANCELADA")
		assert.NotContains(t, texto, "SUBSTITUÍDA")
	})

	t.Run("should lay the watermark across the page diagonal", func(t *testing.T) {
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
		// No modelo da NT os campos e os fundos cinza aparecem por cima do
		// carimbo. Como o -raw devolve o texto na ordem do fluxo de conteúdo, e
		// essa é a ordem de desenho, a marca vir antes do primeiro texto do
		// DANFSe prova que ela ficou por baixo. Extrair texto não prova nada
		// sobre cobertura: o pdftotext lê igual o que está soterrado.
		raw := pdfRawText(t, mock, cancelamento)

		marca := strings.Index(raw, "CANCELADA")
		primeiroCampo := strings.Index(raw, "DANFSe v2.0")
		require.NotEqual(t, -1, marca)
		require.NotEqual(t, -1, primeiroCampo)
		assert.Less(t, marca, primeiroCampo,
			"a marca d'água deve ser desenhada antes do conteúdo, para ficar sob ele")
	})

	t.Run("should fail when the event belongs to another NFS-e", func(t *testing.T) {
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
// 008/2026 v1.02 (tabela 2.4.5) liga as três células a tpEmit, cStat e finNFSe
// e manda imprimir a descrição da opção prevista no leiaute.
func TestRenderer_CamposDeStatus(t *testing.T) {
	mock, err := os.ReadFile("testdata/mock_danfse.xml")
	require.NoError(t, err)

	t.Run("should describe the issuer, the status and the purpose from the XML", func(t *testing.T) {
		// O mock traz tpEmit=1 e cStat=100; finNFSe não existe nele, então cai na
		// nota 12 (traço), coberta por TestRenderer_CamposSemInformacao.
		palavras := pdfWords(t, mock)

		assert.Equal(t, "Prestador", valorAbaixo(t, palavras, "EMITENTE", 3.72))
		assert.Equal(t, "NFS-e", valorAbaixo(t, palavras, "SITUAÇÃO", 3.72),
			"primeira palavra de \"NFS-e Gerada\"")
		assert.Contains(t, pdfText(t, mock), "NFS-e Gerada")
	})

	t.Run("should follow the codes the XML declares", func(t *testing.T) {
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

func TestRenderer_Render(t *testing.T) {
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
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext indisponível")
	}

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

// comXDescServ troca a descrição do serviço do XML por desc.
func comXDescServ(xmlData []byte, desc string) []byte {
	re := regexp.MustCompile(`<xDescServ>[^<]*</xDescServ>`)
	return []byte(re.ReplaceAllLiteralString(string(xmlData), "<xDescServ>"+desc+"</xDescServ>"))
}

// descricaoDe monta uma descrição de serviço determinística com n caracteres.
func descricaoDe(n int) string {
	base := "servico de consultoria em tecnologia prestado conforme contrato vigente "
	return strings.Repeat(base, n/len(base)+1)[:n]
}

// TestRenderer_DescricaoServicoElastica cobre a parte elástica da issue #2: a
// descrição do serviço cresce de 1 até 8 linhas — o suficiente para o orçamento
// de 1.297 caracteres que a NT 008/2026 v1.02 (tabela 2.4.5) dá ao xDescServ —
// deslocando os blocos seguintes para baixo (item 2.1: mais de uma linha é
// permitido) e devolvendo o espaço que sobrar às informações complementares.
// O canhoto não desloca: fica fixo na linha de 28,10 cm.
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

	// passoLinha é o avanço de uma linha de 7 pt (0,2313 cm); com a descrição no
	// teto de 8 linhas, os blocos seguintes descem 7 passos.
	const descontoMaximo = 7 * 0.2313

	t.Run("should render the full NT budget of 1297 characters", func(t *testing.T) {
		desc := descricaoDe(1297)

		texto := pdfText(t, comXDescServ(mock, desc))

		assert.Contains(t, compacta(texto), compacta(desc),
			"a descrição dentro do orçamento da NT (1.297 chars) deve aparecer íntegra")
	})

	t.Run("should cap the description at eight lines with the NT ellipsis", func(t *testing.T) {
		palavras := pdfWords(t, comXDescServ(mock, descricaoDe(2600)))

		truncada := false
		yISSQN := 0.0
		for _, p := range palavras {
			if strings.HasSuffix(p.texto, "...") && p.yMin > 14.00 && p.yMin < 16.30 {
				truncada = true
			}
			if p.texto == "(ISSQN)" {
				yISSQN = p.yMin
			}
		}
		assert.True(t, truncada, "o excedente do orçamento deve terminar nas reticências da NT")
		assert.InDelta(t, 14.50+descontoMaximo, yISSQN, 0.12,
			"o bloco ISSQN deve descer exatamente 7 passos de linha")
	})

	// Cenário de estresse dos demais subtestes: descrição acima do teto (8
	// linhas, deslocamento máximo) e informações complementares estouradas.
	xmlMax := comXDescServ(longo, descricaoDe(2600))
	xmlMax = []byte(strings.Replace(string(xmlMax), "<xOutInf>",
		"<xOutInf>"+strings.Repeat("informacao complementar de conferencia fiscal ", 200), 1))
	palavrasMax := pdfWords(t, xmlMax)

	t.Run("should keep at least twelve complementary information lines", func(t *testing.T) {
		yTitulo := 0.0
		for _, p := range palavrasMax {
			if p.texto == "COMPLEMENTARES" {
				yTitulo = p.yMin
			}
		}
		require.Greater(t, yTitulo, 0.0, "título das informações complementares não encontrado")
		assert.InDelta(t, 22.34+descontoMaximo, yTitulo, 0.12,
			"o bloco deve descer junto com a descrição máxima")

		// Conta as linhas do conteúdo (grupos de yMin) entre o título e o canhoto:
		// mesmo cedendo espaço à descrição, o bloco preserva o orçamento da NT
		// para o xOutInf (1.997 chars = 12 linhas).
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
			"as informações complementares nunca ficam com menos de 12 linhas")
	})

	t.Run("should keep the signature strip fixed even with a maximal description", func(t *testing.T) {
		y := 0.0
		for _, p := range palavrasMax {
			if p.texto == "CIENTIFICAÇÃO:" {
				y = p.yMin
			}
		}
		require.Greater(t, y, 0.0, "canhoto não encontrado")
		assert.InDelta(t, 28.17, y, 0.10, "o canhoto não desloca: a linha é fixa em 28,10")
	})

	t.Run("should not overlap any pair of words", func(t *testing.T) {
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
		palavras := pdfWords(t, mock)

		// Âncoras do grid sem deslocamento (Δ=0): topo do bloco ISSQN, das
		// informações complementares e do canhoto, nas posições de hoje.
		ancoras := map[string]float64{
			"(ISSQN)":        14.50,
			"COMPLEMENTARES": 22.34,
			"CIENTIFICAÇÃO:": 28.17,
		}
		for texto, esperado := range ancoras {
			y := 0.0
			for _, p := range palavras {
				if p.texto == texto {
					y = p.yMin
				}
			}
			require.Greater(t, y, 0.0, "palavra %q não encontrada", texto)
			assert.InDelta(t, esperado, y, 0.10, "%q fora do grid original", texto)
		}
	})
}
