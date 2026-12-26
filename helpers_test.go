package danfse_test

import (
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/wevertonj/go-danfse-v2"
)

// requirePdftotext fails the test when pdftotext is missing: skipping would let
// the suite pass without looking at a single document.
func requirePdftotext(t *testing.T) {
	t.Helper()
	_, err := exec.LookPath("pdftotext")
	require.NoError(t, err, "pdftotext is required: install the poppler-utils package")
}

// pdfText renderiza o XML e extrai o texto via pdftotext.
func pdfText(t *testing.T, xmlData []byte, eventos ...[]byte) string {
	t.Helper()
	requirePdftotext(t)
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
	requirePdftotext(t)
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
	pdf, err := danfse.NewDanfseRenderer().Render(xmlData, eventos...)
	require.NoError(t, err)
	return wordsOf(t, pdf)
}

// wordsOf does it for a document already rendered.
func wordsOf(t *testing.T, pdf []byte) []palavra {
	t.Helper()
	requirePdftotext(t)
	f, err := os.CreateTemp(t.TempDir(), "danfse-*.pdf")
	require.NoError(t, err)
	_, err = f.Write(pdf)
	require.NoError(t, err)
	require.NoError(t, f.Close())
	out, err := exec.Command("pdftotext", "-bbox", f.Name(), "-").Output()
	require.NoError(t, err)

	re := regexp.MustCompile(`<word xMin="(-?[\d.]+)" yMin="(-?[\d.]+)" xMax="(-?[\d.]+)" yMax="(-?[\d.]+)">([^<]*)</word>`)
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

// valorAbaixo devolve a primeira palavra da célula logo abaixo do rótulo cujo
// primeiro termo é rotulo e cujo topo está em yRotulo (cm do grid). O DANFSe
// alinha rótulo (6 pt) e valor (7 pt) na mesma coluna, com o valor 0,30–0,34 cm
// abaixo; devolve "" quando não há nada escrito ali — que é justamente o campo
// em branco proibido pela nota 14 da NT.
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
