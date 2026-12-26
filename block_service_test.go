package danfse_test

import (
	"fmt"
	"maps"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wevertonj/go-danfse-v2"
)

const (
	activityHeight  = 0.66 // of the row of the Simples Nacional
	descriptionStep = 0.2318
	fullLine        = 162 // how many "x" fill a line of the description
)

// serviceCell is a text of the block. The top is the one of its row on the full
// page, and the limit is where the next column starts or the text of the page
// ends (cm).
type serviceCell struct {
	name          string
	x, top, limit float64
	label         string // empty in the description of the code
	shown         string // what nfse_v102_padrao.xml has there
}

func (c serviceCell) valueTop() float64 {
	if c.label == "" {
		return c.top
	}
	return c.top + 0.37
}

var serviceCells = []serviceCell{
	{"code", 5.41, 12.75, 10.51, "Código de Tributação Nacional / Municipal", "07.02.02 / 015"},
	{"NBS", 10.51, 12.75, 15.62, "Código da NBS", "1.0102.11.00"},
	{"place", 15.62, 12.75, 20.60, "Local da Prestação / Sigla UF / País", "Campinas / SP / BR"},
	{"code text", 0.40, 13.40, 20.60, "", "Reforma de edificação não residencial."},
	{"activity", 0.40, 13.80, 20.60, "Código da Atividade do Simples Nacional", constructionActivity + " - Anexo III"},
	{"description", 0.40, 14.46, 20.60, "Descrição do Serviço",
		"Reforma do pavilhão de exposições, com fornecimento de materiais, conforme contrato 58/2026."},
}

const constructionActivity = "Prestação de serviços da área da construção civil relacionados nos subitens 7.02 e 7.05 da lista anexa à LC 116/2003"

// serviceElements are the elements of nfse_v102_padrao.xml that the block reads.
const (
	placeName    = "<xLocPrestacao>Campinas</xLocPrestacao>"
	placeCode    = "<cLocPrestacao>3509502</cLocPrestacao>"
	taxPlace     = "<cLocIncid>3509502</cLocIncid>"
	nationalText = "<xTribNac>Execução, por empreitada, de obras de construção civil.</xTribNac>"
	cityText     = "<xTribMun>Reforma de edificação não residencial.</xTribMun>"
	nationalCode = "<cTribNac>070202</cTribNac>"
	cityCode     = "<cTribMun>015</cTribMun>"
	nbsCode      = "<cNBS>101021100</cNBS>"
	activityCode = "<cAtvSN>12</cAtvSN>"
	description  = "<xDescServ>Reforma do pavilhão de exposições, com fornecimento de materiais, conforme contrato 58/2026.</xDescServ>"
)

// serviceInvoice is the fixture with each given element replaced.
func serviceInvoice(t *testing.T, elements map[string]string) []byte {
	t.Helper()
	invoice := fixture(t, "nfse_v102_padrao.xml")
	for inFixture, element := range elements {
		require.Equal(t, 1, strings.Count(invoice, inFixture), inFixture)
		invoice = strings.Replace(invoice, inFixture, element, 1)
	}
	return []byte(invoice)
}

// assertService checks the title and every cell of the block, with the ones that
// shown does not have as in the fixture, and where the next block starts.
func assertService(t *testing.T, words []palavra, shown map[string]string) {
	t.Helper()
	assertTextAt(t, words, "SERVIÇO PRESTADO", 0.40, 12.75+0.07, 5.41)
	for _, cell := range serviceCells {
		want, given := shown[cell.name]
		if !given {
			want = cell.shown
		}
		if cell.label != "" {
			assertTextAt(t, words, cell.label, cell.x, cell.top+0.07, cell.limit)
		}
		assertTextAt(t, words, want, cell.x, cell.valueTop(), cell.limit)
	}
	assertTextAt(t, words, "TRIBUTAÇÃO MUNICIPAL (ISSQN)", 0.40, 15.10+0.07, 5.41)
}

// absences are the three ways of an element not to have a value.
func absences(element string) map[string]string {
	return map[string]string{
		"absent": "",
		"empty":  "<" + element + "></" + element + ">",
		"blank":  "<" + element + "> \n\u200b</" + element + ">",
	}
}

// assertNoOverlap checks that no word is over another nor out of the border.
func assertNoOverlap(t *testing.T, words []palavra) {
	t.Helper()
	assert.Empty(t, pageFaults(words))
}

// pageFaults tells which words are over another or out of the border. The boxes
// of two lines of the same text already share 0.05 cm of height.
func pageFaults(words []palavra) []string {
	var faults []string
	for i, a := range words {
		if a.xMin < danfse.BorderStart || a.xMax > danfse.BorderRight || a.yMin < danfse.BorderStart || a.yMax > danfse.BorderBottom {
			faults = append(faults, fmt.Sprintf("%q at %.2f, %.2f is out of the border", a.texto, a.xMin, a.yMin))
		}
		for _, b := range words[i+1:] {
			width := min(a.xMax, b.xMax) - max(a.xMin, b.xMin)
			height := min(a.yMax, b.yMax) - max(a.yMin, b.yMin)
			if width > 0.05 && height > 0.10 {
				faults = append(faults, fmt.Sprintf("%q at %.2f is over %q at %.2f", a.texto, a.yMin, b.texto, b.yMin))
			}
		}
	}
	return faults
}

func TestService_Positions(t *testing.T) {
	t.Parallel()
	pdf := rendered(t, fixture(t, "nfse_v102_padrao.xml"))
	words := wordsOf(t, pdf)

	t.Run("should print the title, the labels and the values as in the model (C16)", func(t *testing.T) {
		assertService(t, words, nil)
		assertNoOverlap(t, words)
	})

	t.Run("should print title, labels and values in their styles (C16, C24)", func(t *testing.T) {
		styles := printedStyles(t, pdf)
		assert.Equal(t, textStyle{"21", "#000000", true}, styles["SERVIÇO PRESTADO"])
		for _, cell := range serviceCells {
			if cell.label != "" {
				assert.Equal(t, textStyle{"18", "#000000", true}, styles[cell.label], cell.label)
			}
			assert.Equal(t, textStyle{"21", "#000000", false}, styles[cell.shown], cell.shown)
		}
	})
}

func TestService_Codes(t *testing.T) {
	t.Parallel()
	type codes struct{ name, cell, inFixture, element, shown string }
	cases := []codes{
		{"a national code of another size", "code", nationalCode, "<cTribNac>0702</cTribNac>", "0702 / 015"},
		{"a national code with a letter", "code", nationalCode, "<cTribNac>07020A</cTribNac>", "07020A / 015"},
		{"a short NBS", "NBS", nbsCode, "<cNBS>10102110</cNBS>", "10102110"},
		{"a long NBS", "NBS", nbsCode, "<cNBS>1010211000</cNBS>", "1010211000"},
		{"an NBS with a letter", "NBS", nbsCode, "<cNBS>10102110A</cNBS>", "10102110A"},
		{"an NBS that is already formatted", "NBS", nbsCode, "<cNBS>1.0102.11.00</cNBS>", "1.0102.11.00"},
	}
	for state, element := range absences("cTribNac") {
		cases = append(cases, codes{state + " national code", "code", nationalCode, element, "015"})
	}
	for state, element := range absences("cTribMun") {
		cases = append(cases, codes{state + " municipal code", "code", cityCode, element, "07.02.02"})
	}
	for state, element := range absences("cNBS") {
		cases = append(cases, codes{state + " NBS", "NBS", nbsCode, element, "-"})
	}
	for _, tc := range cases {
		t.Run("should print "+tc.shown+" with "+tc.name+" (C11)", func(t *testing.T) {
			t.Parallel()
			words := pdfWords(t, serviceInvoice(t, map[string]string{tc.inFixture: tc.element}))
			assertService(t, words, map[string]string{tc.cell: tc.shown})
		})
	}

	t.Run("should print a dash without any code (C11)", func(t *testing.T) {
		t.Parallel()
		words := pdfWords(t, serviceInvoice(t, map[string]string{nationalCode: "", cityCode: ""}))
		assertService(t, words, map[string]string{"code": "-"})
	})
}

func TestService_Place(t *testing.T) {
	t.Parallel()
	const abroad = "<cPaisPrestacao>US</cPaisPrestacao>"
	for name, tc := range map[string]struct {
		elements map[string]string
		shown    string
	}{
		"in Brazil, in another state than the tax": {map[string]string{
			placeName: "<xLocPrestacao>Curitiba</xLocPrestacao>", placeCode: "<cLocPrestacao>4106902</cLocPrestacao>",
		}, "Curitiba / PR / BR"},
		"without the place of the tax": {map[string]string{taxPlace: ""}, "Campinas / SP / BR"},
		"abroad": {map[string]string{
			placeName: "<xLocPrestacao>Springfield</xLocPrestacao>", placeCode: abroad,
		}, "Springfield / US"},
		"with the country beside the code":            {map[string]string{placeCode: placeCode + "<cPaisPrestacao>BR</cPaisPrestacao>"}, "Campinas / SP / BR"},
		"with another country beside the code":        {map[string]string{placeCode: placeCode + abroad}, "Campinas / US"},
		"with a code of no state":                     {map[string]string{placeCode: "<cLocPrestacao>9999999</cLocPrestacao>"}, "Campinas"},
		"with an unknown code of a state":             {map[string]string{placeCode: "<cLocPrestacao>3599999</cLocPrestacao>"}, "Campinas"},
		"with a short code":                           {map[string]string{placeCode: "<cLocPrestacao>350950</cLocPrestacao>"}, "Campinas"},
		"without a code":                              {map[string]string{placeCode: ""}, "Campinas"},
		"with the name only in the DPS":               {map[string]string{placeName: "", placeCode: placeCode + "<cMun>3509502</cMun><xMun>Vila Fictícia</xMun>"}, "Vila Fictícia / SP / BR"},
		"with the name only in the DPS and no code":   {map[string]string{placeName: "", placeCode: placeCode + "<xMun>Vila Fictícia</xMun>"}, "Vila Fictícia / SP / BR"},
		"with the name of another code":               {map[string]string{placeName: "", placeCode: placeCode + "<cMun>4106902</cMun><xMun>Curitiba</xMun>"}, "Campinas / SP / BR"},
		"abroad with the name of a code":              {map[string]string{placeName: "", placeCode: abroad + "<cMun>4106902</cMun><xMun>Curitiba</xMun>"}, "Curitiba / US"},
		"with the name only in the table":             {map[string]string{placeName: "", placeCode: placeCode + "<cMun>3509502</cMun>"}, "Campinas / SP / BR"},
		"with an older code that is not in it":        {map[string]string{placeName: "", placeCode: "<cMun>9999999</cMun>"}, "9999999"},
		"with a blank name and nothing else":          {map[string]string{placeName: "<xLocPrestacao> </xLocPrestacao>", placeCode: ""}, "-"},
		"with only the code of the place":             {map[string]string{placeName: ""}, "Campinas / SP / BR"},
		"with the code of the place and an older one": {map[string]string{placeName: "", placeCode: placeCode + "<cMun>3550308</cMun>"}, "Campinas / SP / BR"},
		"with codes of two states":                    {map[string]string{placeName: "", placeCode: placeCode + "<cMun>4106902</cMun>"}, "Campinas / SP / BR"},
		"with an unknown code and an older one":       {map[string]string{placeName: "", placeCode: "<cLocPrestacao>9999999</cLocPrestacao><cMun>4106902</cMun>"}, "9999999"},
		"with only the older code":                    {map[string]string{placeName: "", placeCode: "<cMun>4106902</cMun>"}, "Curitiba / PR / BR"},
		"with the older code and its name":            {map[string]string{placeName: "", placeCode: "<cMun>4106902</cMun><xMun>Vila Fictícia</xMun>"}, "Vila Fictícia / PR / BR"},
		"with a name in the invoice and in the DPS":   {map[string]string{placeCode: placeCode + "<xMun>Vila Fictícia</xMun>"}, "Campinas / SP / BR"},
	} {
		t.Run("should print "+tc.shown+" for a service "+name+" (C11)", func(t *testing.T) {
			t.Parallel()
			assertService(t, pdfWords(t, serviceInvoice(t, tc.elements)), map[string]string{"place": tc.shown})
		})
	}
}

// TestService_CodeText covers both places of each description: the group of the
// authorized invoice and the one of the DPS.
func TestService_CodeText(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name                                 string
		national, city, dpsNational, dpsCity string
		shown                                string
	}{
		{"both", "National", "Municipal", "", "", "Municipal"},
		{"only the municipal one", "", "Municipal", "", "", "Municipal"},
		{"only the national one", "National", "", "", "", "National"},
		{"none", "", "", "", "", "-"},
		{"a blank municipal one", "National", " ", "", " ", "National"},
		{"both in the DPS", "", "", "DPS national", "DPS municipal", "DPS municipal"},
		{"only the national one in the DPS", "", "", "DPS national", "", "DPS national"},
		{"all of them", "National", "Municipal", "DPS national", "DPS municipal", "Municipal"},
		{"the municipal one in the DPS and the national one in the invoice", "National", "", "DPS national", "DPS municipal", "DPS municipal"},
		{"the national one in both", "National", "", "DPS national", "", "National"},
	} {
		t.Run("should print '"+tc.shown+"' with "+tc.name+" (C11)", func(t *testing.T) {
			t.Parallel()
			element := func(name, text string) string {
				if text == "" {
					return ""
				}
				return "<" + name + ">" + text + "</" + name + ">"
			}
			words := pdfWords(t, serviceInvoice(t, map[string]string{
				nationalText: element("xTribNac", tc.national),
				cityText:     element("xTribMun", tc.city),
				description:  element("xTribNac", tc.dpsNational) + element("xTribMun", tc.dpsCity) + description,
			}))
			assertService(t, words, map[string]string{"code text": tc.shown})
		})
	}
}

func TestService_Activity(t *testing.T) {
	t.Parallel()
	const (
		services   = "Prestação de serviços, cessão de direitos, de uso ou de espaço com incidência do ISS, tributados exclusivamente pelo Anexo III"
		accounting = "Prestação de serviços contábeis autorizados a pagar o ISS em valor fixo em guia do Município - Anexo III"
		factorR    = "Prestação de serviços - Sujeitos ao Fator “R” – Anexo III ou V"
	)
	for code, shown := range map[string]string{
		"7": services, "07": services, "8": accounting, "08": accounting, "9": factorR, "09": factorR,
		"10": "Prestação de serviços de transporte municipal rodoviário, metroviário, ferroviário e aquaviário de passageiros relacionados no subitem 16.01 da lista anexa à LC 116/2003 - Anexo III",
		"11": "Locação de bens móveis e operações com serviços, bens imateriais e direitos, inclusive com bens imóveis, sem incidência de ISS - Anexo III",
		"12": constructionActivity + " - Anexo III",
		"13": constructionActivity + " - Anexo IV",
		"14": "Prestação de serviços - Anexo IV",
		"90": "Operações não tributadas", "99": "Operações não tributadas",
		"55": "55",
	} {
		t.Run("should describe the activity "+code+" across the page (C14)", func(t *testing.T) {
			t.Parallel()
			words := pdfWords(t, serviceInvoice(t, map[string]string{activityCode: "<cAtvSN>" + code + "</cAtvSN>"}))
			assertService(t, words, map[string]string{"activity": shown})
		})
	}

	for state, element := range absences("cAtvSN") {
		t.Run("should take the row out and move up what is below when the activity is "+state+" (C17)", func(t *testing.T) {
			t.Parallel()
			words := pdfWords(t, serviceInvoice(t, map[string]string{activityCode: element}))
			for _, cell := range serviceCells {
				switch cell.name {
				case "activity":
					continue
				case "description":
					cell.top -= activityHeight
				}
				if cell.label != "" {
					assertTextAt(t, words, cell.label, cell.x, cell.top+0.07, cell.limit)
				}
				assertTextAt(t, words, cell.shown, cell.x, cell.valueTop(), cell.limit)
			}
			assertTextAt(t, words, "TRIBUTAÇÃO MUNICIPAL (ISSQN)", 0.40, 15.10-activityHeight+0.07, 5.41)
			for _, word := range words {
				assert.NotEqual(t, "Atividade", word.texto)
			}
		})
	}
}

func TestService_Description(t *testing.T) {
	t.Parallel()
	line := strings.Repeat("x", fullLine)
	for _, tc := range []struct {
		name, text string
		lines      []string
	}{
		{"one line", line, []string{line}},
		{"two lines, by one letter", line + "x", []string{line, "x"}},
		{"eight lines", strings.Repeat(line, 8), []string{line, line, line, line, line, line, line, line}},
		{"nine lines, by one letter", strings.Repeat(line, 8) + "x", []string{line, line, line, line, line, line, line, line[3:] + "..."}},
	} {
		t.Run("should print a description of "+tc.name+" and move down the ISSQN by as much (C17)", func(t *testing.T) {
			t.Parallel()
			words := pdfWords(t, serviceInvoice(t, map[string]string{description: "<xDescServ>" + tc.text + "</xDescServ>"}))
			down := float64(len(tc.lines)-1) * descriptionStep
			assertTextAt(t, words, "Descrição do Serviço", 0.40, 14.46+0.07, 20.60)
			for i, want := range tc.lines {
				assertTextAt(t, words, want, 0.40, 14.46+0.37+float64(i)*descriptionStep, 20.60)
			}
			assertTextAt(t, words, "TRIBUTAÇÃO MUNICIPAL (ISSQN)", 0.40, 15.10+down+0.07, 5.41)
			between := wordsBetween(words, 14.46+0.32, 15.10+down)
			assert.Len(t, between, len(tc.lines), "nothing else is between the label and the ISSQN")
			for _, word := range between {
				assert.Less(t, word.yMax, 15.10+down+0.05, "the line reaches the ISSQN")
			}
			assertNoOverlap(t, words)
		})
	}

	t.Run("should print one line of a description of eight when the page lacks space (C17)", func(t *testing.T) {
		t.Parallel()
		invoice := serviceInvoice(t, map[string]string{description: "<xDescServ>" + strings.Repeat(line, 8) + "</xDescServ>"})
		// All that a single line leaves to the complementary information.
		pdf, err := danfse.RenderChanged(invoice, danfse.PageChange{MinComplementaryLines: 15})
		require.NoError(t, err)
		words := wordsOf(t, pdf)
		assertService(t, words, map[string]string{"description": line[3:] + "..."})
		issqnBlock.assertBlock(t, words, nil, nil)
		assert.Len(t, wordsBetween(words, 14.46+0.32, 15.10), 1, "nothing else is between the label and the ISSQN")
		assertNoOverlap(t, words)
	})

	for state, element := range absences("xDescServ") {
		t.Run("should print a dash when the description is "+state+" (C11)", func(t *testing.T) {
			t.Parallel()
			assertService(t, pdfWords(t, serviceInvoice(t, map[string]string{description: element})), map[string]string{"description": "-"})
		})
	}
}

func TestService_LongTexts(t *testing.T) {
	t.Parallel()
	for name, long := range map[string]string{
		"one word": strings.Repeat("W", 300), "narrow letters": strings.Repeat("il", 300), "many words": strings.Repeat("Abc de ", 60),
	} {
		t.Run("should cut every field inside its column: "+name+" (C16, C24)", func(t *testing.T) {
			t.Parallel()
			elements := map[string]string{
				placeName: "<xLocPrestacao>" + long + "</xLocPrestacao>", cityText: "<xTribMun>" + long + "</xTribMun>",
				nationalCode: "<cTribNac>" + long + "</cTribNac>", nbsCode: "<cNBS>" + long + "</cNBS>",
				activityCode: "<cAtvSN>" + long + "</cAtvSN>",
			}
			full := map[string]string{"code": long, "NBS": long, "place": long, "code text": long, "activity": long}
			withCity := maps.Clone(elements)
			withCity[nationalCode], withCity[cityCode] = nationalCode, "<cTribMun>"+long+"</cTribMun>"
			for prefix, invoice := range map[string]map[string]string{"": elements, "07.02.02 / ": withCity} {
				words := pdfWords(t, serviceInvoice(t, invoice))
				full["code"] = prefix + long
				for _, cell := range serviceCells {
					if cell.name == "description" {
						continue
					}
					got, printed := identificationField{x: cell.x, limit: cell.limit}.textAt(words, cell.valueTop())
					require.NotEmpty(t, printed, cell.name)
					end := "..."
					if cell.name == "place" {
						end += " / SP / BR"
					}
					kept, cut := strings.CutSuffix(got, end)
					assert.True(t, cut, "%s: %s", cell.name, got)
					assert.True(t, strings.HasPrefix(full[cell.name], kept), "%s: %s", cell.name, got)
					assert.InDelta(t, cell.x, printed[0].xMin, 0.05, cell.name)
					right := printed[len(printed)-1].xMax
					assert.LessOrEqual(t, right, cell.limit-0.10, cell.name)
					assert.Greater(t, right, cell.limit-0.60, "%s: the column is not used up to its end", cell.name)
				}
				assertNoOverlap(t, words)
			}
		})
	}
}
