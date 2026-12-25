package danfse_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wevertonj/go-danfse-v2"
)

// taxCell is a field of a tax block. The top is the one of its row on the full
// page, and the limit is where the next column in use starts (cm).
type taxCell struct {
	name          string
	x, top, limit float64
	label         string
	shown         string // what nfse_v102_padrao.xml has there
}

// taxBlock goes from top to end on the full page, where the block next starts.
type taxBlock struct {
	title    string
	top, end float64
	next     string
	cells    []taxCell
}

const issqnSentence = "TRIBUTAÇÃO MUNICIPAL (ISSQN) - OPERAÇÃO NÃO SUJEITA AO ISSQN"

var issqnBlock = taxBlock{
	title: "TRIBUTAÇÃO MUNICIPAL (ISSQN)", top: 15.10, end: 17.69, next: "TRIBUTAÇÃO FEDERAL (EXCETO CBS)",
	cells: []taxCell{
		{"tribISSQN", 5.41, 15.10, 10.51, "Tipo de Tributação do ISSQN", "Operação tributável"},
		{"place", 10.51, 15.10, 20.60, "Município / Sigla UF / País de Incidência do ISSQN", "Campinas / SP / US"},
		{"regEspTrib", 0.40, 15.74, 5.41, "Regime Especial de Tributação do ISSQN", "Estimativa"},
		{"tpImunidade", 5.41, 15.74, 10.51, "Tipo de Imunidade do ISSQN", "Patrimônio, renda ou serviços, uns dos out..."},
		{"tpSusp", 10.51, 15.74, 15.62, "Suspensão da Exigibilidade do ISSQN", "Exigibilidade Suspensa por Decisão Judicial"},
		{"nProcesso", 15.62, 15.74, 20.60, "Número Processo Suspensão", "000000050012026826011400000001"},
		{"tpBM", 0.40, 16.40, 5.41, "Benefício Municipal", "Redução da BC em %"},
		{"benefit", 5.41, 16.40, 10.51, "Cálculo do BM", "R$ 800,00"},
		{"adjustments", 10.51, 16.40, 15.62, "Total de Ajustes (Deduções/Reduções)", "R$ 1.500,00"},
		{"vDescIncond", 15.62, 16.40, 20.60, "Desconto Incondicionado", "R$ 500,00"},
		{"vBC", 0.40, 17.04, 5.41, "BC ISSQN", "R$ 7.200,00"},
		{"pAliqAplic", 5.41, 17.04, 10.51, "Alíquota Aplicada", "5,00%"},
		{"tpRetISSQN", 10.51, 17.04, 15.62, "Retenção do ISSQN", "Retido pelo tomador"},
		{"vISSQN", 15.62, 17.04, 20.60, "ISSQN Apurado", "R$ 360,00"},
	},
}

// The optional rows, by their tops, and their heights.
const (
	regimeTop, regimeHeight         = 15.74, 0.66
	adjustmentTop, adjustmentHeight = 16.40, 0.64
)

// taxElements are the elements of nfse_v102_padrao.xml that both blocks read.
var taxElements = map[string]string{
	"dCompet":            "<dCompet>2026-12-09</dCompet>",
	"tribISSQN":          "<tribISSQN>1</tribISSQN>",
	"cLocIncid":          "<cLocIncid>3509502</cLocIncid>",
	"xLocIncid":          "<xLocIncid>Campinas</xLocIncid>",
	"cPaisResult":        "<cPaisResult>US</cPaisResult>",
	"regEspTrib":         "<regEspTrib>2</regEspTrib>",
	"tpImunidade":        "<tpImunidade>1</tpImunidade>",
	"tpSusp":             "<tpSusp>1</tpSusp>",
	"nProcesso":          "<nProcesso>000000050012026826011400000001</nProcesso>",
	"tpBM":               "<tpBM>2</tpBM>",
	"vCalcBM":            "<vCalcBM>800.00</vCalcBM>",
	"vCalcAjusteBCISSQN": "<vCalcAjusteBCISSQN>1200.00</vCalcAjusteBCISSQN>",
	"vAjusteBCISSQN":     "<vAjusteBCISSQN>300.00</vAjusteBCISSQN>",
	"vDescIncond":        "<vDescIncond>500.00</vDescIncond>",
	"vBC":                "<vBC>7200.00</vBC>",
	"pAliqAplic":         "<pAliqAplic>5.00</pAliqAplic>",
	"tpRetISSQN":         "<tpRetISSQN>2</tpRetISSQN>",
	"vISSQN":             "<vISSQN>360.00</vISSQN>",
	"vRetIRRF":           "<vRetIRRF>142.50</vRetIRRF>",
	"vRetCP":             "<vRetCP>1045.00</vRetCP>",
	"vRetCSLL":           "<vRetCSLL>95.00</vRetCSLL>",
	"vPis":               "<vPis>61.75</vPis>",
	"vCofins":            "<vCofins>285.00</vCofins>",
	"tpRetPisCofins":     "<tpRetPisCofins>8</tpRetPisCofins>",
}

// taxInvoice is the fixture with other texts in the given elements. The text
// "absent" takes the element out.
func taxInvoice(t *testing.T, texts map[string]string) []byte {
	t.Helper()
	return invoiceWith(t, taxElements, texts)
}

// invoiceWith does it for the elements of any block.
func invoiceWith(t *testing.T, elements, texts map[string]string) []byte {
	t.Helper()
	invoice := fixture(t, "nfse_v102_padrao.xml")
	for name, text := range texts {
		inFixture, known := elements[name]
		require.True(t, known, name)
		require.Equal(t, 1, strings.Count(invoice, inFixture), inFixture)
		element := "<" + name + ">" + text + "</" + name + ">"
		if text == "absent" {
			element = ""
		}
		invoice = strings.Replace(invoice, inFixture, element, 1)
	}
	return []byte(invoice)
}

// valueless are the texts of an element that has no value.
var valueless = map[string]string{"absent": "absent", "empty": "", "blank": " \n\u200b"}

// without gives the same text to all the elements.
func without(text string, elements ...string) map[string]string {
	texts := map[string]string{}
	for _, element := range elements {
		texts[element] = text
	}
	return texts
}

// assertBlock checks every cell of the block, that it has nothing else, and where
// the next one starts. The values that shown does not have are the ones of the
// fixture, and gone has the height of each row that left, by its top.
func (b taxBlock) assertBlock(t *testing.T, words []palavra, shown map[string]string, gone map[float64]float64) {
	t.Helper()
	assertTextAt(t, words, b.title, 0.40, b.top+0.07, 5.41)
	count := len(strings.Fields(b.title))
	for _, cell := range b.cells {
		if gone[cell.top] > 0 {
			continue
		}
		top := cell.top
		for row, height := range gone {
			if row < cell.top {
				top -= height
			}
		}
		want, given := shown[cell.name]
		if !given {
			want = cell.shown
		}
		assertTextAt(t, words, cell.label, cell.x, top+0.07, cell.limit)
		assertTextAt(t, words, want, cell.x, top+0.37, cell.limit)
		count += len(strings.Fields(cell.label)) + len(strings.Fields(want))
	}
	end := b.end
	for _, height := range gone {
		end -= height
	}
	assert.Len(t, wordsBetween(words, b.top, end), count, "words of the block")
	assertTextAt(t, words, b.next, 0.40, end+0.07, 5.41)
}

// assertStyles checks the font of the title, the labels and the values.
func (b taxBlock) assertStyles(t *testing.T, pdf []byte) {
	t.Helper()
	styles := printedStyles(t, pdf)
	assert.Equal(t, textStyle{"21", "#000000", true}, styles[b.title])
	// pdftohtml joins cells of the same style that are close to each other.
	assertStyle := func(want textStyle, text string) {
		for printed, style := range styles {
			if strings.Contains(printed, text) && style == want {
				return
			}
		}
		assert.Fail(t, "no such text in the style", "%s: %v", text, want)
	}
	for _, cell := range b.cells {
		assertStyle(textStyle{"18", "#000000", true}, cell.label)
		assertStyle(textStyle{"21", "#000000", false}, cell.shown)
	}
}

func TestISSQN_Positions(t *testing.T) {
	t.Parallel()
	pdf := rendered(t, fixture(t, "nfse_v102_padrao.xml"))
	words := wordsOf(t, pdf)

	t.Run("should print the title, the labels and the values as in the model (C3, C16)", func(t *testing.T) {
		issqnBlock.assertBlock(t, words, nil, nil)
		assertNoOverlap(t, words)
	})

	t.Run("should print title, labels and values in their styles (C16, C24)", func(t *testing.T) {
		issqnBlock.assertStyles(t, pdf)
	})
}

func TestISSQN_Taxation(t *testing.T) {
	t.Parallel()
	for code, shown := range map[string]string{
		"1": "Operação tributável", "2": "Imunidade", "3": "Exportação de serviço", "5": "5", "04": "04", "": "-", "absent": "-",
	} {
		t.Run("should print the whole block with tribISSQN '"+code+"' (C14, C21)", func(t *testing.T) {
			t.Parallel()
			words := pdfWords(t, taxInvoice(t, map[string]string{"tribISSQN": code}))
			issqnBlock.assertBlock(t, words, map[string]string{"tribISSQN": shown}, nil)
		})
	}

	for name, texts := range map[string]map[string]string{
		"every other field":        {"tribISSQN": "4"},
		"blanks around the code":   {"tribISSQN": " 4 "},
		"no field of the optional": {"tribISSQN": "4", "regEspTrib": "", "tpImunidade": "", "tpSusp": "", "nProcesso": ""},
	} {
		t.Run("should leave a single line and move up the federal block with tribISSQN 4 and "+name+" (C17, C21)", func(t *testing.T) {
			t.Parallel()
			words := pdfWords(t, taxInvoice(t, texts))
			line := wordsBetween(words, 15.10, 15.42)
			assertCentered(t, issqnSentence, line)
			for _, word := range line {
				assert.InDelta(t, 15.17, capitalsTop(word), 0.05, word.texto)
			}
			up := 17.69 - 15.42
			assertTextAt(t, words, issqnBlock.next, 0.40, 17.69-up+0.07, 5.41)
			assertTextAt(t, words, federalBlock.next, 0.40, 18.99-up+0.07, 5.41)
			assertNoOverlap(t, words)
		})
	}
}

func TestISSQN_OptionalRows(t *testing.T) {
	t.Parallel()
	regime := []string{"regEspTrib", "tpImunidade", "tpSusp", "nProcesso"}
	adjustment := []string{"tpBM", "vCalcBM", "vCalcAjusteBCISSQN", "vAjusteBCISSQN", "vDescIncond"}
	dashes := map[string]string{
		"regEspTrib": "-", "tpImunidade": "-", "tpSusp": "-", "nProcesso": "-",
		"tpBM": "-", "benefit": "-", "adjustments": "-", "vDescIncond": "-",
	}

	for _, tc := range []struct{ row, element, text, cell, shown string }{
		{"regime", "regEspTrib", "0", "regEspTrib", "Nenhum"},
		{"regime", "tpImunidade", "0", "tpImunidade", "Imunidade (tipo não informado na nota de..."},
		{"regime", "tpSusp", "2", "tpSusp", "Exigibilidade Suspensa por Processo Admi..."},
		{"regime", "nProcesso", "0", "nProcesso", "0"},
		{"adjustment", "tpBM", "1", "tpBM", "Isenção"},
		{"adjustment", "vCalcBM", "0.00", "benefit", "R$ 0,00"},
		{"adjustment", "vCalcAjusteBCISSQN", "0", "adjustments", "R$ 0,00"},
		{"adjustment", "vAjusteBCISSQN", "0.0", "adjustments", "R$ 0,00"},
		{"adjustment", "vDescIncond", "0.00", "vDescIncond", "R$ 0,00"},
	} {
		t.Run("should keep the row of the "+tc.row+" with only "+tc.element+" (C11, C17)", func(t *testing.T) {
			t.Parallel()
			row, others, cells := regime, adjustment, []string{"regEspTrib", "tpImunidade", "tpSusp", "nProcesso"}
			otherTop, otherHeight := adjustmentTop, adjustmentHeight
			if tc.row == "adjustment" {
				row, others, cells = adjustment, regime, []string{"tpBM", "benefit", "adjustments", "vDescIncond"}
				otherTop, otherHeight = regimeTop, regimeHeight
			}
			// The other optional row leaves, so that it cannot be what keeps this one.
			texts := without("absent", slices.Concat(row, others)...)
			texts[tc.element] = tc.text
			shown := map[string]string{}
			for _, cell := range cells {
				shown[cell] = dashes[cell]
			}
			shown[tc.cell] = tc.shown
			issqnBlock.assertBlock(t, pdfWords(t, taxInvoice(t, texts)), shown, map[float64]float64{otherTop: otherHeight})
		})
	}

	t.Run("should keep the row of the adjustment with only the declared benefit (C11, C17)", func(t *testing.T) {
		t.Parallel()
		invoice := replaced(t, string(taxInvoice(t, without("absent", adjustment...))), "<BM>", "<BM><vRedBCBM>1234.5</vRedBCBM>")
		shown := map[string]string{"tpBM": "-", "benefit": "R$ 1.234,50", "adjustments": "-", "vDescIncond": "-"}
		issqnBlock.assertBlock(t, pdfWords(t, []byte(invoice)), shown, nil)
	})

	for state, text := range valueless {
		for name, tc := range map[string]struct {
			elements []string
			gone     map[float64]float64
		}{
			"the regime":     {regime, map[float64]float64{regimeTop: regimeHeight}},
			"the adjustment": {adjustment, map[float64]float64{adjustmentTop: adjustmentHeight}},
			"both":           {slices.Concat(regime, adjustment), map[float64]float64{regimeTop: regimeHeight, adjustmentTop: adjustmentHeight}},
		} {
			t.Run("should take out the row of "+name+" when all its fields are "+state+" (C17)", func(t *testing.T) {
				t.Parallel()
				issqnBlock.assertBlock(t, pdfWords(t, taxInvoice(t, without(text, tc.elements...))), nil, tc.gone)
			})
		}

		t.Run("should keep the last row when all its fields are "+state+" (C11)", func(t *testing.T) {
			t.Parallel()
			words := pdfWords(t, taxInvoice(t, without(text, "vBC", "pAliqAplic", "tpRetISSQN", "vISSQN")))
			issqnBlock.assertBlock(t, words, map[string]string{"vBC": "-", "pAliqAplic": "-", "tpRetISSQN": "-", "vISSQN": "-"}, nil)
		})
	}
}

func TestISSQN_Descriptions(t *testing.T) {
	t.Parallel()
	for element, codes := range map[string]map[string]string{
		"regEspTrib": {
			"0": "Nenhum", "1": "Ato Cooperado (Cooperativa)", "2": "Estimativa", "3": "Microempresa Municipal",
			"4": "Notário ou Registrador", "5": "Profissional Autônomo", "6": "Sociedade de Profissionais", "9": "Outros", "7": "7", "": "-",
		},
		"tpImunidade": {
			"0": "Imunidade (tipo não informado na nota de...",
			"1": "Patrimônio, renda ou serviços, uns dos out...",
			"2": "Entidades religiosas e templos de qualquer...",
			"3": "Patrimônio, renda ou serviços dos partidos...",
			"4": "Livros, jornais, periódicos e o papel destina...",
			"5": "Fonogramas e videofonogramas musicais...",
			"6": "6", "": "-",
		},
		"tpSusp": {
			"1": "Exigibilidade Suspensa por Decisão Judicial", "2": "Exigibilidade Suspensa por Processo Admi...", "3": "3", "": "-",
		},
		"tpBM": {
			"1": "Isenção", "2": "Redução da BC em %", "3": "Redução da BC em R$", "4": "Alíquota Diferenciada", "5": "5", "": "-",
		},
		"tpRetISSQN": {
			"1": "Não Retido", "2": "Retido pelo tomador", "3": "Retido pelo Intermediário", "4": "4", "": "-",
		},
	} {
		for code, shown := range codes {
			t.Run("should print "+element+" '"+code+"' as "+shown+" (C11, C14)", func(t *testing.T) {
				t.Parallel()
				words := pdfWords(t, taxInvoice(t, map[string]string{element: code}))
				issqnBlock.assertBlock(t, words, map[string]string{element: shown}, nil)
			})
		}
	}
}

func TestISSQN_Place(t *testing.T) {
	t.Parallel()
	const older = "<cLocIncid>4314902</cLocIncid><xLocIncid>Porto Alegre</xLocIncid>"
	for name, tc := range map[string]struct {
		texts map[string]string
		older string
		shown string
	}{
		"in a state that no other field has": {
			map[string]string{"xLocIncid": "Porto Alegre", "cLocIncid": "4314902", "cPaisResult": "absent"}, "", "Porto Alegre / RS / BR"},
		"with the country of the result":     {nil, "", "Campinas / SP / US"},
		"with Brazil as the country":         {map[string]string{"cPaisResult": "BR"}, "", "Campinas / SP / BR"},
		"with a blank country":               {map[string]string{"cPaisResult": " "}, "", "Campinas / SP / BR"},
		"with only the country":              {map[string]string{"xLocIncid": "absent", "cLocIncid": "absent"}, "", "US"},
		"with an unknown code":               {map[string]string{"cLocIncid": "3599999", "cPaisResult": "absent"}, "", "Campinas"},
		"with an unknown code and a country": {map[string]string{"cLocIncid": "3599999"}, "", "Campinas / US"},
		"without a code":                     {map[string]string{"cLocIncid": "absent", "cPaisResult": "absent"}, "", "Campinas"},
		"without a name":                     {map[string]string{"xLocIncid": "absent"}, "", "Campinas / SP / US"},
		"with only an unknown code":          {map[string]string{"xLocIncid": "absent", "cLocIncid": "9999999", "cPaisResult": "absent"}, "", "9999999"},
		"with nothing":                       {without("absent", "xLocIncid", "cLocIncid", "cPaisResult"), "", "-"},
		"with only the older fields":         {without("absent", "xLocIncid", "cLocIncid", "cPaisResult"), older, "Porto Alegre / RS / BR"},
		"with the current ones blank":        {without(" ", "xLocIncid", "cLocIncid", "cPaisResult"), older, "Porto Alegre / RS / BR"},
		"with the older and the current":     {map[string]string{"cPaisResult": "absent"}, older, "Campinas / SP / BR"},
		"with a current name and an older code": {
			map[string]string{"cLocIncid": "absent", "cPaisResult": "absent"}, older, "Campinas"},
		"with a current code and an older name": {
			map[string]string{"xLocIncid": "absent", "cPaisResult": "absent"}, older, "Campinas / SP / BR"},
	} {
		t.Run("should print "+tc.shown+" for the ISSQN of a place "+name+" (C11, C19)", func(t *testing.T) {
			t.Parallel()
			invoice := string(taxInvoice(t, tc.texts))
			invoice = replaced(t, invoice, taxElements["tribISSQN"], taxElements["tribISSQN"]+tc.older+" ")
			issqnBlock.assertBlock(t, pdfWords(t, []byte(invoice)), map[string]string{"place": tc.shown}, nil)
		})
	}

	t.Run("should print the country of the result of an exported service (C14)", func(t *testing.T) {
		t.Parallel()
		words := pdfWords(t, taxInvoice(t, map[string]string{"tribISSQN": "3", "cPaisResult": "US"}))
		issqnBlock.assertBlock(t, words, map[string]string{"tribISSQN": "Exportação de serviço", "place": "Campinas / SP / US"}, nil)
	})
}

func TestISSQN_Amounts(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		texts map[string]string
		shown map[string]string
	}{
		"only the declared adjustment":   {map[string]string{"vCalcAjusteBCISSQN": "absent"}, map[string]string{"adjustments": "R$ 300,00"}},
		"only the calculated adjustment": {map[string]string{"vAjusteBCISSQN": "absent"}, map[string]string{"adjustments": "R$ 1.200,00"}},
		"both adjustments":               {nil, map[string]string{"adjustments": "R$ 1.500,00"}},
		"no adjustment":                  {without("absent", "vAjusteBCISSQN", "vCalcAjusteBCISSQN"), map[string]string{"adjustments": "-"}},
		"no amount": {without("absent", "vCalcBM", "vDescIncond", "vBC", "pAliqAplic", "vISSQN"),
			map[string]string{"benefit": "-", "vDescIncond": "-", "vBC": "-", "pAliqAplic": "-", "vISSQN": "-"}},
		"zeros": {without("0", "vCalcBM", "vAjusteBCISSQN", "vCalcAjusteBCISSQN", "vDescIncond", "vBC", "pAliqAplic", "vISSQN"),
			map[string]string{"benefit": "R$ 0,00", "adjustments": "R$ 0,00", "vDescIncond": "R$ 0,00", "vBC": "R$ 0,00", "pAliqAplic": "0,00%", "vISSQN": "R$ 0,00"}},
		"other amounts": {map[string]string{"vCalcBM": "1000.1", "vDescIncond": "2000.02", "vBC": "3000000.3", "pAliqAplic": "4.4", "vISSQN": "5000.05"},
			map[string]string{"benefit": "R$ 1.000,10", "vDescIncond": "R$ 2.000,02", "vBC": "R$ 3.000.000,30", "pAliqAplic": "4,40%", "vISSQN": "R$ 5.000,05"}},
	} {
		t.Run("should print "+name+" (C3, C11, C18)", func(t *testing.T) {
			t.Parallel()
			issqnBlock.assertBlock(t, pdfWords(t, taxInvoice(t, tc.texts)), tc.shown, nil)
		})
	}

	t.Run("should prefer the calculated benefit to the declared one", func(t *testing.T) {
		t.Parallel()
		invoice := replaced(t, fixture(t, "nfse_v102_padrao.xml"), "<BM>", "<BM><vRedBCBM>1.00</vRedBCBM>")
		issqnBlock.assertBlock(t, pdfWords(t, []byte(invoice)), nil, nil)
	})

	for name, tc := range map[string]struct{ declared, calculated, shown string }{
		"both, which are alternatives": {"<vDR>70.00</vDR>", "<vCalcDR>90.00</vCalcDR>", "R$ 90,00"},
		"only the declared one":        {"<vDR>70.00</vDR>", "", "R$ 70,00"},
		"only the calculated one":      {"", "<vCalcDR>90.00</vCalcDR>", "R$ 90,00"},
	} {
		t.Run("should print the deduction of an older invoice with "+name+" (C18, C19)", func(t *testing.T) {
			t.Parallel()
			invoice := withoutGroup(t, fixture(t, "nfse_v102_padrao.xml"), "vAjusteBC")
			invoice = replaced(t, invoice, "</vDescCondIncond>", "</vDescCondIncond><vDedRed>"+tc.declared+"</vDedRed>")
			invoice = replaced(t, invoice, taxElements["vCalcAjusteBCISSQN"], tc.calculated)
			issqnBlock.assertBlock(t, pdfWords(t, []byte(invoice)), map[string]string{"adjustments": tc.shown}, nil)
		})
	}

	// Below the largest amounts of the layout no sum overflows: what is above them
	// is refused before it is added.
	t.Run("should add up the largest amounts and refuse a larger one by its name (C3, C10, C18)", func(t *testing.T) {
		t.Parallel()
		const largest = "999999999999999.99"
		texts := without(largest, "vAjusteBCISSQN", "vCalcAjusteBCISSQN")
		issqnBlock.assertBlock(t, pdfWords(t, taxInvoice(t, texts)), map[string]string{"adjustments": "R$ 1.999.999.999.999.999,98"}, nil)

		texts["vAjusteBCISSQN"] = "1" + largest
		pdf, err := danfse.NewDanfseRenderer().Render(taxInvoice(t, texts))
		require.EqualError(t, err, "pdf: infNFSe/DPS/infDPS/valores/vAjusteBC/vAjusteBCISSQN: o valor '1999999999999999.99' "+
			"tem mais de 15 algarismos antes do ponto; informe no máximo 15")
		assert.Nil(t, pdf)
	})
}

// assertCut checks that the cells have the start of long, then the ending, and use
// their column up to the end.
func (b taxBlock) assertCut(t *testing.T, words []palavra, long, ending string, names ...string) {
	t.Helper()
	for _, name := range names {
		i := slices.IndexFunc(b.cells, func(cell taxCell) bool { return cell.name == name })
		require.NotEqual(t, -1, i, name)
		cell := b.cells[i]
		got, printed := identificationField{x: cell.x, limit: cell.limit}.textAt(words, cell.top+0.37)
		require.NotEmpty(t, printed, name)
		kept, cut := strings.CutSuffix(got, ending)
		assert.True(t, cut, "%s: %s", name, got)
		assert.True(t, strings.HasPrefix(long, kept), "%s: %s", name, got)
		assert.InDelta(t, cell.x, printed[0].xMin, 0.05, name)
		end := printed[len(printed)-1].xMax
		assert.LessOrEqual(t, end, cell.limit-0.10, name)
		assert.Greater(t, end, cell.limit-0.60, "%s: the column is not used up to its end", name)
	}
	assertNoOverlap(t, words)
}

// longTexts are texts that no column takes whole.
var longTexts = map[string]string{
	"one word": strings.Repeat("W", 300), "narrow letters": strings.Repeat("il", 300), "many words": strings.Repeat("Abc de ", 60),
}

func TestISSQN_LongTexts(t *testing.T) {
	t.Parallel()
	texts := []string{"tribISSQN", "regEspTrib", "tpImunidade", "tpSusp", "nProcesso", "tpBM", "tpRetISSQN"}
	for name, long := range longTexts {
		t.Run("should cut every text inside its column: "+name+" (C16, C24)", func(t *testing.T) {
			t.Parallel()
			invoice := maps.Clone(without(long, texts...))
			invoice["xLocIncid"] = long
			words := pdfWords(t, taxInvoice(t, invoice))
			issqnBlock.assertCut(t, words, long, "...", texts...)
			issqnBlock.assertCut(t, words, long, "... / SP / US", "place")
		})
	}
}
