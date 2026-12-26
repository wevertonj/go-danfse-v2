package danfse_test

import (
	"image"
	"math"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wevertonj/go-danfse-v2"
)

// The heights and the columns of this file come from the table of item 2.4.5 of
// NT 008/2026 v1.03.01, with its typing errors corrected, and the texts from the
// picture of annex I.
//
// The table gives the frame of each field, and not where the text is inside it.
// The distances from the frame to the text are a choice of this project, the same
// as in layout.go: 0.07 down to a label, 0.37 down to a value and 0.10 to the right
// in the first column and in the boxes of the receipt.

const (
	labelInset = 0.07 // from the top of a row to its label
	valueInset = 0.37 // from the top of a row to its value
	textEnd    = 20.60
	textGutter = 0.15 // between a value and the next column

	descriptionTop = 14.46
	issqnTop       = 15.10
	infoTextTop    = 24.65
	receiptRowTop  = 28.14

	fixtureKey = "42054072298765432000198000000000120726120001273510"
	fullAmount = "R$ 999.999.999.999.999,99"
)

// noField marks a column that is empty because the block does not have the field.
// The other empty ones belong to the field before them.
const noField = "-"

// modelColumns are where the texts of the columns start: the first one is 0.10
// inside the frame, off its border.
var modelColumns = [4]float64{0.40, 5.41, 10.51, 15.62}

// modelRow has the texts in bold of a row, by column. A row that has a title
// brings it in the first column, with no value under it.
type modelRow struct {
	top    float64
	title  bool
	labels [4]string
	limit  float64 // of the last column in use, when it is not the end of the page
}

var modelRows = []modelRow{
	{top: 1.48, labels: [4]string{"CHAVE DE ACESSO DA NFS-e"}, limit: 15.62},
	{top: 2.27, labels: [4]string{"NÚMERO DA NFS-e", "COMPETÊNCIA DA NFS-e", "DATA E HORA DA EMISSÃO DA NFS-e"}, limit: 15.62},
	{top: 2.96, labels: [4]string{"NÚMERO DA DPS", "SÉRIE DA DPS", "DATA E HORA DA EMISSÃO DA DPS"}, limit: 15.62},
	{top: 3.65, labels: [4]string{"EMITENTE DA NFS-e", "SITUAÇÃO DA NFS-e", "FINALIDADE"}, limit: 15.62},

	{top: 4.34, title: true, labels: [4]string{"PRESTADOR / FORNECEDOR", "CNPJ / CPF / NIF", "Indicador Municipal (Inscrição)", "Telefone"}},
	{top: 4.99, labels: [4]string{"Nome / Nome Empresarial", "", "Município / Sigla UF", "Código IBGE / CEP"}},
	{top: 5.62, labels: [4]string{"Endereço", "", "E-mail"}},
	{top: 6.28, labels: [4]string{"Simples Nacional na Data de Competência", "Regime de Apuração Tributária pelo SN", "", "Reg. Apur. Tributária pelo SN para IBS/CBS"}},

	{top: 6.93, title: true, labels: [4]string{"TOMADOR / ADQUIRENTE", "CNPJ / CPF / NIF", "Indicador Municipal (Inscrição)", "Telefone"}},
	{top: 7.57, labels: [4]string{"Nome / Nome Empresarial", "", "Município / Sigla UF", "Código IBGE / CEP"}},
	{top: 8.22, labels: [4]string{"Endereço", "", "E-mail"}},

	{top: 8.87, title: true, labels: [4]string{"DESTINATÁRIO DA OPERAÇÃO", "CNPJ / CPF / NIF", noField, "Telefone"}},
	{top: 9.52, labels: [4]string{"Nome / Nome Empresarial", "", "Município / Sigla UF", "Código IBGE / CEP"}},
	{top: 10.16, labels: [4]string{"Endereço", "", "E-mail"}},

	{top: 10.82, title: true, labels: [4]string{"INTERMEDIÁRIO DA OPERAÇÃO", "CNPJ / CPF / NIF", "Indicador Municipal (Inscrição)", "Telefone"}},
	{top: 11.46, labels: [4]string{"Nome / Nome Empresarial", "", "Município / Sigla UF", "Código IBGE / CEP"}},
	{top: 12.11, labels: [4]string{"Endereço", "", "E-mail"}},

	{top: 12.75, title: true, labels: [4]string{"SERVIÇO PRESTADO", "Código de Tributação Nacional / Municipal", "Código da NBS", "Local da Prestação / Sigla UF / País"}},
	{top: 13.80, labels: [4]string{"Código da Atividade do Simples Nacional"}},
	{top: descriptionTop, labels: [4]string{"Descrição do Serviço"}},

	{top: issqnTop, title: true, labels: [4]string{"TRIBUTAÇÃO MUNICIPAL (ISSQN)", "Tipo de Tributação do ISSQN", "Município / Sigla UF / País de Incidência do ISSQN"}},
	{top: 15.74, labels: [4]string{"Regime Especial de Tributação do ISSQN", "Tipo de Imunidade do ISSQN", "Suspensão da Exigibilidade do ISSQN", "Número Processo Suspensão"}},
	{top: 16.40, labels: [4]string{"Benefício Municipal", "Cálculo do BM", "Total de Ajustes (Deduções/Reduções)", "Desconto Incondicionado"}},
	{top: 17.04, labels: [4]string{"BC ISSQN", "Alíquota Aplicada", "Retenção do ISSQN", "ISSQN Apurado"}},

	{top: 17.69, title: true, labels: [4]string{"TRIBUTAÇÃO FEDERAL (EXCETO CBS)", "IRRF", "Contribuição Previdenciária - Retida", "Contribuições Sociais – Retidas"}},
	{top: 18.34, labels: [4]string{"PIS - Débito Apuração Própria", "COFINS - Débito Apuração Própria", "Descrição Contrib. Sociais – Retidas"}},

	{top: 18.99, title: true, labels: [4]string{"TRIBUTAÇÃO IBS / CBS", "CST / cClassTrib", "Indicador de Operação / Código IBGE Incidência / Município Incidência / Sigla UF"}},
	{top: 19.63, labels: [4]string{"Ajustes da Base de Cálculo", "Base de Cálculo Após Ajustes", "Red. Alíquota IBS / Red. Alíquota CBS", "Alíquota – IBS UF / IBS Mun"}},
	{top: 20.28, labels: [4]string{"Alíq. Efetiva Municipal – IBS", "Valor Apurado Municipal – IBS", "Alíq. Efetiva Estadual – IBS", "Valor Apurado Estadual – IBS"}},
	{top: 20.93, labels: [4]string{"Valor Total Apurado – IBS", "Alíquota - CBS", "Alíquota Efetiva – CBS", "Valor Total Apurado – CBS"}},

	{top: 21.57, title: true, labels: [4]string{"SIMPLES NACIONAL", "Receita Bruta no Simples Nacional"}},
	{top: 22.22, labels: [4]string{"Alíq. Total do IBS no Simples Nacional", "Valor Apurado do IBS no Simples Nacional", "Alíq. da CBS no Simples Nacional", "Valor Apurado da CBS no Simples Nacional"}},

	{top: 22.87, title: true, labels: [4]string{"VALOR TOTAL DA NFS-e", "VALOR DA OPERAÇÃO / SERVIÇO", "Desconto Incondicionado", "Desconto Condicionado"}},
	{top: 23.56, labels: [4]string{"Total das Retenções (ISSQN / Federais)", "VALOR LÍQUIDO DA NFS-e", "Total do IBS/CBS", "VALOR LÍQUIDO DA NFS-e + IBS/CBS"}},

	{top: 24.25, title: true, labels: [4]string{"INFORMAÇÕES COMPLEMENTARES"}},
}

// modelText is a text that the model places without a label.
type modelText struct {
	text          string
	x, top, limit float64
}

// fixedTexts are the ones that no content moves: the three lines beside the QR
// code and the labels of the receipt, whose text is 0.10 inside its boxes.
var fixedTexts = []modelText{
	{"A autenticidade desta NFS-e pode ser verificada", 15.80, 3.36, 20.70},
	{"pela leitura deste código QR ou pela consulta da", 15.80, 3.56, 20.70},
	{"chave de acesso no portal nacional da NFS-e", 15.80, 3.76, 20.70},
	{"DATA CIENTIFICAÇÃO", 0.40, receiptRowTop + labelInset, 5.41},
	{"IDENTIFICAÇÃO E ASSINATURA", 5.51, receiptRowTop + labelInset, 10.51},
	{"Nº NFS-e / CHAVE NFS-e", 10.61, receiptRowTop + labelInset, 20.70},
}

// headerTitles are the two lines in the middle of the header, by height.
var headerTitles = map[float64]string{0.35: "DANFSe v2.1", 0.65: "Documento Auxiliar da NFS-e"}

// unlabeledTexts are the values of the fixture that have no label.
var unlabeledTexts = []modelText{
	{"Município: Florianópolis / SC", 15.62, 0.30, textEnd},
	{"Ambiente Gerador: Sefin Nacional NFS-e", 15.62, 0.97, textEnd},
	{"Tipo de Ambiente: Produção", 15.62, 1.22, textEnd},
	{"Reforma de edificação não residencial.", 0.40, 13.40, textEnd},
}

// cells calls visit with each text in bold of the row, its value included when it
// has one, up to where the next column in use starts.
func (r modelRow) cells(visit func(label string, x, limit float64, hasValue bool)) {
	limit := r.limit
	if limit == 0 {
		limit = textEnd
	}
	for column := 3; column >= 0; column-- {
		label := r.labels[column]
		if label == "" {
			continue
		}
		if label != noField {
			visit(label, modelColumns[column], limit, column > 0 || !r.title)
		}
		limit = modelColumns[column]
	}
}

// pageModel is what a model of DANFSe has in bold on every page.
type pageModel struct {
	rows   []modelRow
	titles map[float64]string // of the header, by height
	fixed  []modelText
}

func assertModel(t *testing.T, words []palavra, newTop func(top float64) (float64, bool)) {
	t.Helper()
	pageModel{modelRows, headerTitles, fixedTexts}.assertOn(t, words, newTop)
}

// assertOn checks that every label of the model is where newTop puts its row. The
// rows that newTop does not have are the ones the page leaves out, with every label
// that no printed row has.
func (m pageModel) assertOn(t *testing.T, words []palavra, newTop func(top float64) (float64, bool)) {
	t.Helper()
	for _, text := range m.fixed {
		assertTextAt(t, words, text.text, text.x, text.top, text.limit)
	}
	for top, title := range m.titles {
		var line []palavra
		for _, word := range wordsBetween(words, top-0.05, top+0.05) {
			if word.xMin > 5.41 && word.xMax < 15.60 {
				line = append(line, word)
			}
		}
		if assert.NotEmpty(t, line, title) {
			assert.Equal(t, title, strings.Join(texts(line), " "))
			assert.InDelta(t, 5.41+10.19/2, (line[0].xMin+line[len(line)-1].xMax)/2, 0.05, title)
		}
	}
	var present, leftOut []string
	for _, row := range m.rows {
		top, printed := newTop(row.top)
		row.cells(func(label string, x, limit float64, _ bool) {
			if !printed {
				leftOut = append(leftOut, label)
				return
			}
			present = append(present, label)
			assertTextAt(t, words, label, x, top+labelInset, limit)
		})
	}
	assertLeftOut(t, words, present, leftOut)
}

// assertLeftOut checks that the page has none of the labels left out, wherever
// they could be, except the ones that are in a printed label too.
func assertLeftOut(t *testing.T, words []palavra, present, leftOut []string) {
	t.Helper()
	page := strings.Join(texts(words), " ")
	for _, label := range present {
		assert.Contains(t, page, label, "the search does not see a printed label")
	}
	// The sentence of an absent block has its title in it.
	for _, sentence := range []string{takerSentence, recipientSentence, intermediarySentence, issqnSentence} {
		page = strings.ReplaceAll(page, sentence, "")
	}
	printed := strings.Join(present, "\n")
	searched := 0
	for _, label := range leftOut {
		if strings.Contains(printed, label) {
			continue
		}
		searched++
		assert.NotContains(t, page, label, "it is of a row that the page leaves out")
	}
	if len(leftOut) > 0 {
		assert.Positive(t, searched, "no label tells the rows left out")
	}
}

func texts(words []palavra) []string {
	var all []string
	for _, word := range words {
		all = append(all, word.texto)
	}
	return all
}

// fullTops keeps each row where the full page has it.
func fullTops(top float64) (float64, bool) { return top, true }

// belowLongDescription moves down what is under a description of 8 lines.
func belowLongDescription(top float64) (float64, bool) {
	if top > descriptionTop {
		top += 7 * infoStep
	}
	return top, true
}

func assertSinglePage(t *testing.T, pdf []byte) {
	t.Helper()
	out, err := exec.Command("pdfinfo", pdfFile(t, pdf)).Output()
	require.NoError(t, err, "pdfinfo is required: install the poppler-utils package")
	assert.Regexp(t, `(?m)^Pages: +1$`, string(out))
	assert.Regexp(t, `(?m)^Page size: .*\(A4\)$`, string(out))
}

func TestRenderV21_EveryField(t *testing.T) {
	t.Parallel()
	pdf := rendered(t, fixture(t, "nfse_v102_padrao.xml"))
	words := wordsOf(t, pdf)

	t.Run("should have every field of the technical note in the tables of this test", func(t *testing.T) {
		labels := 0
		for _, row := range modelRows {
			row.cells(func(string, float64, float64, bool) { labels++ })
		}
		// The two titles of the header are one field, and so are the three lines
		// beside the QR code.
		const joinedTitles, joinedLines = 1, 2
		const information, logo, qrCode = 1, 1, 1 // they are in no table
		assert.Equal(t, 118, labels+len(fixedTexts)-joinedLines+len(headerTitles)-joinedTitles+
			len(unlabeledTexts)+information+logo+qrCode)
	})

	t.Run("should print every label of the model in its column and at its height, in a single page (C16, C17)", func(t *testing.T) {
		assertSinglePage(t, pdf)
		assertModel(t, words, fullTops)
		assertNoOverlap(t, words)
	})

	t.Run("should print in their places the texts that have no label (C16)", func(t *testing.T) {
		for _, text := range unlabeledTexts {
			assertTextAt(t, words, text.text, text.x, text.top, text.limit)
		}
		assertTextAt(t, words, "1207 / "+fixtureKey, 10.61, receiptRowTop+valueInset, 20.70)
		lines := infoLines(t, words, infoTextTop, receiptRowTop)
		require.NotEmpty(t, lines)
		assert.True(t, strings.HasPrefix(lines[0], "Inf.Cont.:Mediçãoúnicadaobra"), lines[0])
	})

	t.Run("should keep the logo inside its box, from top to bottom too (C16)", func(t *testing.T) {
		images := drawnNumbers(t, drawingOf(t, pdf), `\s`+drawnNumber+` 0 0\s+`+drawnNumber+` `+drawnNumber+` `+drawnNumber+` cm /I`)
		require.NotEmpty(t, images)
		logo, page := images[0], pdfPageHeight/ptPerCm
		height, bottom := page-logo[1], page-logo[3]
		assert.GreaterOrEqual(t, bottom-height, 0.44-0.002)
		assert.LessOrEqual(t, bottom, 0.44+0.85+0.002)
		assert.InDelta(t, 0.44+0.85/2, bottom-height/2, 0.002)
	})
}

// assertBorderMargin measures in the PDF how far the outer faces of the border are
// from the edges of the paper: from 0.15 to 0.20 cm on every side (item 2.2.2).
func assertBorderMargin(t *testing.T, pdf []byte) {
	t.Helper()
	number := func(text string) float64 {
		value, err := strconv.ParseFloat(text, 64)
		require.NoError(t, err)
		return value
	}
	paper := regexp.MustCompile(`/MediaBox \[\s*0 0 ` + drawnNumber + ` ` + drawnNumber + `\s*\]`).FindSubmatch(pdf)
	require.NotNil(t, paper)
	border := regexp.MustCompile(`(?s)` + drawnNumber + ` w\nq\n` + drawnNumber + ` ` + drawnNumber + ` ` +
		drawnNumber + ` ` + drawnNumber + ` re S`).FindStringSubmatch(drawingOf(t, pdf))
	require.NotNil(t, border)

	half := number(border[1]) / 2
	left, bottom := number(border[2])-half, number(border[3])-half
	for side, margin := range map[string]float64{
		"left":   left,
		"bottom": bottom,
		"right":  number(string(paper[1])) - left - number(border[4]) - 2*half,
		"top":    number(string(paper[2])) - bottom - number(border[5]) - 2*half,
	} {
		assert.GreaterOrEqual(t, margin/ptPerCm, 0.15, side)
		assert.LessOrEqual(t, margin/ptPerCm, 0.20, side)
	}
}

func TestRenderV21_Border(t *testing.T) {
	t.Parallel()
	pdf := rendered(t, fixture(t, "nfse_v102_padrao.xml"))

	t.Run("should leave from 0.15 to 0.20 cm between the border and each edge of the paper (C16)", func(t *testing.T) {
		assertBorderMargin(t, pdf)
	})

	t.Run("should keep every word off the border (C16)", func(t *testing.T) {
		for _, word := range wordsOf(t, pdf) {
			assert.Greater(t, word.xMin, 0.25, word.texto)
			assert.Greater(t, word.yMin, 0.25, word.texto)
			assert.Less(t, word.xMax, 20.75, word.texto)
			assert.Less(t, word.yMax, 29.45, word.texto)
		}
	})
}

// longDescription takes more than one line in either model.
const longDescription = "Reforma de edificação não residencial com substituição de esquadrias, impermeabilização da cobertura, " +
	"recuperação estrutural dos pilares do pavimento térreo e readequação das instalações elétricas e hidrossanitárias, " +
	"conforme especificações técnicas do contrato e cronograma aprovado pela fiscalização."

func TestRenderV21_WholeWords(t *testing.T) {
	t.Parallel()
	const information = "Inf. Cont.: Medição única da obra, aceita em 08/12/2026. | NFS-e Subst.: " + substitutedKey +
		" | Doc. Ref.: Contrato 58/2026 | Inf. Obra - Cód. Obra: 900000000175 | Inf. Imóvel - CIB: FICT0058" +
		" | Insc. Imob.: IMOB-0042-7, IMOB-0058-3 | Cod. Evt.: EVT-2026-031 | Doc. Tec.: ART-2026-5501 | Núm. Ped.: PED-7710" +
		" | Item Ped.: 10, 20 | Inf. A. T. Mun.: Nota sujeita à fiscalização do município de incidência."

	t.Run("should break no word of the complementary information (C16)", func(t *testing.T) {
		t.Parallel()
		words := pdfWords(t, []byte(fixture(t, "nfse_v102_padrao.xml")))
		assertWholeWords(t, words, infoTextTop, 3, information)
	})

	t.Run("should break no word of a description of many lines (C16)", func(t *testing.T) {
		t.Parallel()
		words := pdfWords(t, comXDescServ([]byte(fixture(t, "nfse_v102_padrao.xml")), longDescription))
		assertWholeWords(t, words, descriptionTop+valueInset, 2, longDescription)
	})
}

func TestRenderV21_EverythingAbsent(t *testing.T) {
	t.Parallel()
	type sentence struct {
		text string
		top  float64
	}
	bare := func(t *testing.T) string {
		invoice := info{}.invoice(t)
		invoice = replaced(t, invoice, "<cAtvSN>12</cAtvSN>", "")
		return replaced(t, invoice, "<dCompet>2026-12-09</dCompet>", "<dCompet>2027-01-04</dCompet>") // no PIS nor COFINS
	}

	for name, tc := range map[string]struct {
		invoice   func(t *testing.T) string
		sentences []sentence
		codeTop   float64
		textTop   float64
		// tops has the new top of each row left, by the one on the full page.
		tops map[float64]float64
	}{
		"block": {
			invoice: func(t *testing.T) string {
				invoice := bare(t)
				for _, party := range []string{"toma", "dest", "interm"} {
					invoice = withoutGroup(t, invoice, party)
				}
				invoice = replaced(t, invoice, "<tribISSQN>1<", "<tribISSQN>4<")
				return replaced(t, invoice, "<opSimpNac>3<", "<opSimpNac>1<")
			},
			sentences: []sentence{{takerSentence, 6.93}, {recipientSentence, 7.25}, {intermediarySentence, 7.57}, {issqnSentence, 9.58}},
			codeTop:   8.54,
			textTop:   14.91,
			tops: map[float64]float64{
				1.48: 1.48, 2.27: 2.27, 2.96: 2.96, 3.65: 3.65, 4.34: 4.34, 4.99: 4.99, 5.62: 5.62, 6.28: 6.28,
				12.75: 7.89, 14.46: 8.94, 17.69: 9.90,
				18.99: 10.55, 19.63: 11.19, 20.28: 11.84, 20.93: 12.49,
				22.87: 13.13, 23.56: 13.82, 24.25: 14.51,
			},
		},
		"row of the blocks that stay": {
			invoice: func(t *testing.T) string {
				invoice := bare(t)
				for _, group := range []string{"exigSusp", "gTribSN"} {
					invoice = withoutGroup(t, invoice, group)
				}
				for _, element := range []string{
					"<regEspTrib>2</regEspTrib>", "<tpImunidade>1</tpImunidade>", "<tpBM>2</tpBM>", "<vCalcBM>800.00</vCalcBM>",
					"<vCalcAjusteBCISSQN>1200.00</vCalcAjusteBCISSQN>", "<vAjusteBCISSQN>300.00</vAjusteBCISSQN>",
					"<vDescIncond>500.00</vDescIncond>",
				} {
					invoice = replaced(t, invoice, element, "")
				}
				return invoice
			},
			codeTop: 13.40,
			textTop: 21.39,
			tops: map[float64]float64{
				1.48: 1.48, 2.27: 2.27, 2.96: 2.96, 3.65: 3.65, 4.34: 4.34, 4.99: 4.99, 5.62: 5.62, 6.28: 6.28,
				6.93: 6.93, 7.57: 7.57, 8.22: 8.22, 8.87: 8.87, 9.52: 9.52, 10.16: 10.16, 10.82: 10.82, 11.46: 11.46, 12.11: 12.11,
				12.75: 12.75, 14.46: 13.80, 15.10: 14.44, 17.04: 15.08, 17.69: 15.73,
				18.99: 16.38, 19.63: 17.02, 20.28: 17.67, 20.93: 18.32,
				21.57: 18.96, 22.87: 19.61, 23.56: 20.30, 24.25: 20.99,
			},
		},
	} {
		t.Run("should move up what is left in a single page without any optional "+name+" (C16, C17)", func(t *testing.T) {
			t.Parallel()
			pdf := rendered(t, tc.invoice(t))
			words := wordsOf(t, pdf)

			assertSinglePage(t, pdf)
			assertModel(t, words, func(top float64) (float64, bool) {
				moved, printed := tc.tops[top]
				return moved, printed
			})
			for _, sentence := range tc.sentences {
				line := wordsBetween(words, sentence.top, sentence.top+0.32)
				assertCentered(t, sentence.text, line)
				assert.InDelta(t, sentence.top+labelInset, capitalsTop(line[0]), 0.05, sentence.text)
			}
			assertTextAt(t, words, "Reforma de edificação não residencial.", 0.40, tc.codeTop, textEnd)
			assert.Equal(t, []string{withoutBlanks(noTotals)}, infoLines(t, words, tc.textTop, receiptRowTop))
			assertNoOverlap(t, words)
		})
	}
}

// widestInvoice fills every element of the fixture up to its limit: the amounts
// with 15 digits before the point, the percentages with the 2 of the layout and
// the texts with 2,000 of the widest letter. Only what decides whether there is a
// page, or has a fixed size, is kept.
func widestInvoice(t *testing.T) string {
	t.Helper()
	fixed := map[string]string{
		"tpAmb": "1", "nNFSe": "8888888888888", "UF": "WW", "cPais": "WW", "cPaisResult": "WW",
		// Their states have to be in the cells, beside the names.
		"cLocPrestacao": "3509502", "cLocIncid": "3509502", "cLocalidadeIncid": "3509502",
	}
	return widest(t, fixture(t, "nfse_v102_padrao.xml"), fixed)
}

// widest does it to any invoice, with these elements as they are given.
func widest(t *testing.T, invoice string, fixed map[string]string) string {
	t.Helper()
	invoice, signature, found := strings.Cut(invoice, "<Signature")
	require.True(t, found)
	element := regexp.MustCompile(`<(\w+)>[^<>]+</\w+>`)
	amount, percentage := regexp.MustCompile(`^v[A-Z]`), regexp.MustCompile(`^p[A-Z]`)
	changed := 0
	invoice = element.ReplaceAllStringFunc(invoice, func(old string) string {
		name := element.FindStringSubmatch(old)[1]
		text, isFixed := fixed[name]
		switch {
		case isFixed:
		case amount.MatchString(name):
			text = "999999999999999.99"
		case percentage.MatchString(name):
			text = "99.99"
		default:
			text = strings.Repeat("W", 2000)
		}
		changed++
		return "<" + name + ">" + text + "</" + name + ">"
	})
	require.Greater(t, changed, 150)
	return invoice + "<Signature" + signature
}

// wholeAtLimit are the values that fit even at their limit, by label. All the
// others are cut.
var wholeAtLimit = map[string]string{
	"CHAVE DE ACESSO DA NFS-e": fixtureKey,
	"NÚMERO DA NFS-e":          "8888888888888",

	"Cálculo do BM": fullAmount,
	"Total de Ajustes (Deduções/Reduções)": "R$ 1.999.999.999.999.999,98",
	"Desconto Incondicionado":              fullAmount,
	"BC ISSQN":                             fullAmount,
	"Alíquota Aplicada":                    "99,99%",
	"ISSQN Apurado":                        fullAmount,

	"IRRF": fullAmount,
	"Contribuição Previdenciária - Retida": fullAmount,
	"Contribuições Sociais – Retidas":      fullAmount,
	"PIS - Débito Apuração Própria":        fullAmount,
	"COFINS - Débito Apuração Própria":     fullAmount,

	"Ajustes da Base de Cálculo":            "R$ 5.999.999.999.999.999,94",
	"Base de Cálculo Após Ajustes":          fullAmount,
	"Red. Alíquota IBS / Red. Alíquota CBS": "99,99% / 99,99% / 99,99%",
	"Alíquota – IBS UF / IBS Mun":           "99,99% / 99,99%",
	"Alíq. Efetiva Municipal – IBS":         "99,99%",
	"Valor Apurado Municipal – IBS":         fullAmount,
	"Alíq. Efetiva Estadual – IBS":          "99,99%",
	"Valor Apurado Estadual – IBS":          fullAmount,
	"Valor Total Apurado – IBS":             fullAmount,
	"Alíquota - CBS":                        "99,99%",
	"Alíquota Efetiva – CBS":                "99,99%",
	"Valor Total Apurado – CBS":             fullAmount,

	"Receita Bruta no Simples Nacional":        fullAmount,
	"Alíq. Total do IBS no Simples Nacional":   "99,99%",
	"Valor Apurado do IBS no Simples Nacional": fullAmount,
	"Alíq. da CBS no Simples Nacional":         "99,99%",
	"Valor Apurado da CBS no Simples Nacional": fullAmount,

	"VALOR DA OPERAÇÃO / SERVIÇO":            fullAmount,
	"Desconto Condicionado":                  fullAmount,
	"Total das Retenções (ISSQN / Federais)": fullAmount,
	"VALOR LÍQUIDO DA NFS-e":                 fullAmount,
	"Total do IBS/CBS":                       "R$ 1.999.999.999.999.999,98",
	"VALOR LÍQUIDO DA NFS-e + IBS/CBS":       fullAmount,
}

// assertLongTexts checks the two texts that grow on the page that has every row:
// 8 lines of description, then 8 of information, the last one being taxes, and
// nothing of them on the receipt. It returns both, without the white space.
func assertLongTexts(t *testing.T, words []palavra, taxes string) (description, information string) {
	t.Helper()
	const down = 7 * infoStep
	lines := textLines(t, words, descriptionTop+valueInset, issqnTop+down, textEnd)
	require.Len(t, lines, 8)
	description = strings.Join(lines, "")
	assert.True(t, strings.HasSuffix(description, "..."), description)

	lines = infoLines(t, words, infoTextTop+down, receiptRowTop)
	require.Len(t, lines, 8)
	assert.Equal(t, withoutBlanks(taxes), lines[7])
	for _, word := range wordsBetween(words, infoTextTop+down-0.05, receiptRowTop) {
		assert.LessOrEqual(t, word.yMax, receiptRowTop+0.02, "%q is on the receipt", word.texto)
	}
	return description, strings.Join(lines[:7], "")
}

func TestRenderV21_TextsAtTheLimit(t *testing.T) {
	t.Parallel()
	pdf := rendered(t, widestInvoice(t))
	words := wordsOf(t, pdf)

	t.Run("should keep the page of the model with every field at its limit (C16, C17)", func(t *testing.T) {
		assertSinglePage(t, pdf)
		assertModel(t, words, belowLongDescription)
		assertNoOverlap(t, words)
		description, information := assertLongTexts(t, words, largestText)
		assert.Regexp(t, `^W+\.\.\.$`, description)
		assert.Regexp(t, `^NFS-eSubst\.:W+\.\.\.$`, information)
	})

	t.Run("should cut each text at the end of its column and keep the largest amounts whole (C3, C24)", func(t *testing.T) {
		cut := regexp.MustCompile(`^W+\.\.\.( / (\.\.\.|WW|SP|BR))*$`)
		whole := map[string]bool{}
		for _, row := range modelRows {
			top, _ := belowLongDescription(row.top)
			if row.top == descriptionTop {
				continue // it has 8 lines
			}
			row.cells(func(label string, x, limit float64, hasValue bool) {
				if !hasValue {
					return
				}
				if want, fits := wholeAtLimit[label]; fits {
					whole[label] = true
					assertTextAt(t, words, want, x, top+valueInset, limit-textGutter+0.01)
					return
				}
				got, cell := identificationField{x: x, limit: limit}.textAt(words, top+valueInset)
				if !assert.Regexp(t, cut, got, "%s at %.2f", label, row.top) {
					return
				}
				assert.InDelta(t, x, cell[0].xMin, 0.05, label)
				end := cell[len(cell)-1].xMax
				assert.LessOrEqual(t, end, limit-textGutter+0.01, label)
				assert.Greater(t, end, limit-textGutter-0.30, "%s does not use its column up", label)
			})
		}
		assert.Len(t, whole, len(wholeAtLimit), "a label of wholeAtLimit is not in the model")
		assertTextAt(t, words, "8888888888888 / "+fixtureKey, 10.61, receiptRowTop+valueInset, 20.70)
	})
}

func TestRenderV21_TightestPage(t *testing.T) {
	t.Parallel()
	invoice := everyItem.with(strings.Repeat("medição da obra aceita ", 100), largestTotals).invoice(t)
	pdf := rendered(t, string(comXDescServ([]byte(invoice), strings.Repeat("Reforma do pavilhão ", 90))))
	words := wordsOf(t, pdf)

	t.Run("should keep every block and row, 8 lines of description and 8 of information, above the receipt (C16, C17)", func(t *testing.T) {
		assertSinglePage(t, pdf)
		assertModel(t, words, belowLongDescription)
		assertNoOverlap(t, words)
		description, information := assertLongTexts(t, words, largestText)
		assert.True(t, strings.HasPrefix(description, "ReformadopavilhãoReforma"), description)
		assert.True(t, strings.HasPrefix(information, "Inf.Cont.:mediçãodaobra"), information)
		assert.True(t, strings.HasSuffix(information, "...|"+withoutBlanks(othersText)), information)
	})
}

// TestPageFaults proves that what looks for faults in the pages finds them.
func TestPageFaults(t *testing.T) {
	t.Parallel()
	words := pdfWords(t, []byte(fixture(t, "nfse_v102_padrao.xml")))
	require.Empty(t, pageFaults(words))
	moved := func(right, down float64) []palavra {
		word := words[len(words)/2]
		word.xMin, word.xMax, word.yMin, word.yMax = word.xMin+right, word.xMax+right, word.yMin+down, word.yMax+down
		return append(append([]palavra{}, words...), word)
	}
	for name, page := range map[string][]palavra{
		"over another":            moved(0, 0),
		"partly over another":     moved(0.05, 0.12),
		"beyond the left border":  moved(-21, 0),
		"beyond the right border": moved(21, 0),
		"above the top border":    moved(0, -29.7),
		"below the bottom border": moved(0, 29.7),
	} {
		t.Run("should find a word "+name, func(t *testing.T) {
			assert.Len(t, pageFaults(page), 1)
		})
	}
}

// pagePicture is the page as it is seen, with 100 pixels an inch.
func pagePicture(t *testing.T, pdf []byte) image.Image {
	t.Helper()
	file := pdfFile(t, pdf)
	name := strings.TrimSuffix(file, ".pdf")
	out, err := exec.Command("pdftoppm", "-r", "100", "-png", "-singlefile", file, name).CombinedOutput()
	require.NoError(t, err, "pdftoppm is required: install the poppler-utils package\n%s", out)
	return readPNG(t, name+".png")
}

// isShade tells whether the pixel is in the 5% grey of the titles, and not at the
// edge of a letter that has the same tone.
func isShade(picture image.Image, x, y int) bool {
	for _, side := range [][2]int{{0, 0}, {-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		if tone, _, _, _ := picture.At(x+side[0], y+side[1]).RGBA(); tone != 0xf2f2 {
			return false
		}
	}
	return true
}

func TestRenderV21_Watermark(t *testing.T) {
	t.Parallel()
	invoice := fixture(t, "nfse_v102_padrao.xml")
	require.Contains(t, invoice, "<chSubstda>"+substitutedKey+"</chSubstda>")
	const cmPerPixel = 2.54 / 100
	fontSize := regexp.MustCompile(`/F\d+ (\d+(?:\.\d+)?) Tf`)
	// The colour comes between the font of a text and its letters.
	stampColor := regexp.MustCompile(`/F\d+ \d{2,}(?:\.\d+)? Tf[^\n]*\n([^\n]*)\n\[<`)
	largestFont := func(t *testing.T, pdf []byte) float64 {
		largest := 0.0
		for _, match := range fontSize.FindAllStringSubmatch(drawingOf(t, pdf), -1) {
			size, err := strconv.ParseFloat(match[1], 64)
			require.NoError(t, err)
			largest = max(largest, size)
		}
		return largest
	}
	plain := rendered(t, invoice)
	plainPicture := pagePicture(t, plain)

	t.Run("should stamp nothing without an event, even on an invoice that replaces another (C23)", func(t *testing.T) {
		text := pdfRawText(t, []byte(invoice))
		assert.NotContains(t, text, "CANCELADA")
		assert.NotContains(t, text, "SUBSTITUÍDA")
		assert.Equal(t, 9.0, largestFont(t, plain), "the one of the titles")
	})

	for file, stamp := range map[string]string{"evento_cancelamento.xml": "CANCELADA", "evento_substituicao.xml": "SUBSTITUÍDA"} {
		t.Run("should stamp "+stamp+" up the diagonal, inside the page and under the content (C23)", func(t *testing.T) {
			t.Parallel()
			event := strings.ReplaceAll(fixture(t, file), invoiceKey, fixtureKey)
			require.Contains(t, event, fixtureKey)
			pdf, err := danfse.NewDanfseRenderer().Render([]byte(invoice), []byte(event))
			require.NoError(t, err)
			assertSinglePage(t, pdf)
			assert.Contains(t, pdfRawText(t, []byte(invoice), []byte(event)), stamp)
			assert.GreaterOrEqual(t, largestFont(t, pdf), 50.0)
			colors := stampColor.FindAllStringSubmatch(drawingOf(t, pdf), -1)
			require.Len(t, colors, 1, "the stamp is the only text of 10 pt or more")
			assert.Equal(t, "0.00 0.00 0.00 0.35 k", colors[0][1], "the K35 grey, in CMYK")

			stamped := pagePicture(t, pdf)
			require.Equal(t, plainPicture.Bounds(), stamped.Bounds())
			left, right, top, bottom := math.Inf(1), 0.0, math.Inf(1), 0.0
			alongMin, alongMax, acrossMin, acrossMax := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
			covered := 0
			for py := range stamped.Bounds().Dy() {
				for px := range stamped.Bounds().Dx() {
					before, _, _, _ := plainPicture.At(px, py).RGBA()
					after, _, _, _ := stamped.At(px, py).RGBA()
					if before == after {
						continue
					}
					// A stamp drawn over the content makes its black lighter and
					// darkens the 5% grey of the titles.
					if isDark(plainPicture, px, py) && !isDark(stamped, px, py) || isShade(plainPicture, px, py) {
						covered++
					}
					x, y := float64(px)*cmPerPixel, float64(py)*cmPerPixel
					left, right, top, bottom = min(left, x), max(right, x), min(top, y), max(bottom, y)
					along, across := (x-y)/math.Sqrt2, (x+y)/math.Sqrt2
					alongMin, alongMax = min(alongMin, along), max(alongMax, along)
					acrossMin, acrossMax = min(acrossMin, across), max(acrossMax, across)
				}
			}
			assert.Zero(t, covered, "pixels of the content under the stamp")
			assert.True(t, left > danfse.BorderStart && right < danfse.BorderRight && top > danfse.BorderStart && bottom < danfse.BorderBottom,
				"from %.2f, %.2f to %.2f, %.2f", left, top, right, bottom)
			assert.Greater(t, alongMax-alongMin, 5*(acrossMax-acrossMin), "it goes up the diagonal")
			assert.InDelta(t, (10.50+14.85)/math.Sqrt2, (acrossMin+acrossMax)/2, 1, "through the middle of the page")
			// The capitals of the font are 0.729 of its size.
			assert.Greater(t, acrossMax-acrossMin, 0.72*50/ptPerCm)
		})
	}
}
