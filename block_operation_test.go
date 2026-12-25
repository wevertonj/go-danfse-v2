package danfse_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wevertonj/go-danfse-v2"
)

const (
	operationNBSText = "<xNBS>Serviços de construção de edificações não residenciais.</xNBS>"
	operationEnd     = 15.10 // of the block in the full page
)

// operationCells are the ones of nfse_v102_padrao.xml with the national code
// 990101. The model has two descriptions side by side.
var operationCells = []serviceCell{
	{"code", 5.41, 12.75, 10.51, "Código de Tributação Nacional", "99.01.01"},
	{"NBS", 10.51, 12.75, 15.62, "Código da NBS", "1.0102.11.00"},
	{"place", 15.62, 12.75, 20.60, "Local da Operação / Sigla UF / País", "Campinas / SP / BR"},
	{"code text", 0.40, 13.40, 10.51, "", "Execução, por empreitada, de obras de construção civil."},
	{"NBS text", 10.51, 13.40, 20.60, "", "Serviços de construção de edificações não residenciais."},
	{"activity", 0.40, 13.80, 20.60, "Código da Atividade do Simples Nacional", constructionActivity + " - Anexo III"},
	{"description", 0.40, 14.46, 20.60, "Descrição da Operação",
		"Reforma do pavilhão de exposições, com fornecimento de materiais, conforme contrato 58/2026."},
}

// operationInvoice is serviceInvoice with a national code of the DANFSe Especial
// and without the real estate, which has a block right below this one.
func operationInvoice(t *testing.T, elements map[string]string) []byte {
	t.Helper()
	invoice := withoutGroup(t, string(serviceInvoice(t, elements)), "imovel")
	if _, given := elements[nationalCode]; given {
		return []byte(invoice)
	}
	return []byte(replaced(t, invoice, nationalCode, "<cTribNac>990101</cTribNac>"))
}

// assertOperation checks every cell of the block, that it has nothing else, and
// where the next one starts.
func assertOperation(t *testing.T, words []palavra, shown map[string]string) {
	t.Helper()
	const title = "OPERAÇÃO / FORNECIMENTO"
	assertTextAt(t, words, title, 0.40, 12.75+0.07, 5.41)
	count := len(strings.Fields(title))
	for _, cell := range operationCells {
		want, given := shown[cell.name]
		if !given {
			want = cell.shown
		}
		if cell.label != "" {
			assertTextAt(t, words, cell.label, cell.x, cell.top+0.07, cell.limit)
		}
		assertTextAt(t, words, want, cell.x, cell.valueTop(), cell.limit)
		count += len(strings.Fields(cell.label)) + len(strings.Fields(want))
	}
	assert.Len(t, wordsBetween(words, 12.75, operationEnd), count, "nothing else is in the block")
	assertTextAt(t, words, "TRIBUTAÇÃO FEDERAL (EXCETO CBS)", 0.40, operationEnd+0.07, 5.41)
}

func TestOperation_Positions(t *testing.T) {
	t.Parallel()
	pdf := rendered(t, string(operationInvoice(t, nil)))
	words := wordsOf(t, pdf)

	t.Run("should print the title, the labels and the values as in the model (C16, C22)", func(t *testing.T) {
		assertOperation(t, words, nil)
		assertNoOverlap(t, words)
	})

	t.Run("should print neither the municipal code nor its description (C22)", func(t *testing.T) {
		page := joined(words)
		assert.NotContains(t, page, "/ 015")
		assert.NotContains(t, page, "Reforma de edificação não residencial.")
		assert.NotContains(t, page, "SERVIÇO PRESTADO")
	})

	t.Run("should print title, labels and values in their styles (C16, C24)", func(t *testing.T) {
		styles := printedStyles(t, pdf)
		assert.Equal(t, textStyle{"21", "#000000", true}, styles["OPERAÇÃO / FORNECIMENTO"])
		for _, cell := range operationCells {
			if cell.label != "" {
				assert.Equal(t, textStyle{"18", "#000000", true}, styles[cell.label], cell.label)
			}
			assert.Equal(t, textStyle{"21", "#000000", false}, styles[cell.shown], cell.shown)
		}
	})
}

func TestOperation_Values(t *testing.T) {
	t.Parallel()
	type values struct {
		name     string
		elements map[string]string
		shown    map[string]string
	}
	cases := []values{
		{"a national code of another size", map[string]string{nationalCode: "<cTribNac>9901</cTribNac>"}, map[string]string{"code": "9901"}},
		{"an NBS of another size", map[string]string{nbsCode: "<cNBS>10102110</cNBS>"}, map[string]string{"NBS": "10102110"}},
		{"an operation abroad", map[string]string{
			placeName: "<xLocPrestacao>Springfield</xLocPrestacao>", placeCode: "<cPaisPrestacao>US</cPaisPrestacao>",
		}, map[string]string{"place": "Springfield / US"}},
		{"no place", map[string]string{placeName: "", placeCode: ""}, map[string]string{"place": "-"}},
		{"the national description in both places", map[string]string{
			description: "<xTribNac>DPS national</xTribNac><xTribMun>DPS municipal</xTribMun>" + description,
		}, nil},
		{"the national description only in the DPS", map[string]string{
			nationalText: "", description: "<xTribNac>DPS national</xTribNac><xTribMun>DPS municipal</xTribMun>" + description,
		}, map[string]string{"code text": "DPS national"}},
	}
	for state, element := range absences("xTribNac") {
		cases = append(cases, values{state + " national description beside a municipal one",
			map[string]string{nationalText: element}, map[string]string{"code text": "-"}})
	}
	for state, element := range absences("cNBS") {
		cases = append(cases, values{state + " NBS", map[string]string{nbsCode: element}, map[string]string{"NBS": "-"}})
	}
	for state, element := range absences("xNBS") {
		cases = append(cases, values{state + " description of the NBS", map[string]string{operationNBSText: element}, map[string]string{"NBS text": "-"}})
	}
	for state, element := range absences("xDescServ") {
		cases = append(cases, values{state + " description", map[string]string{description: element}, map[string]string{"description": "-"}})
	}
	for _, tc := range cases {
		t.Run("should print what the invoice has with "+tc.name+" (C11)", func(t *testing.T) {
			t.Parallel()
			assertOperation(t, pdfWords(t, operationInvoice(t, tc.elements)), tc.shown)
		})
	}
}

func TestOperation_Activity(t *testing.T) {
	t.Parallel()
	for state, element := range absences("cAtvSN") {
		t.Run("should take the row out and move up what is below when the activity is "+state+" (C17)", func(t *testing.T) {
			t.Parallel()
			words := pdfWords(t, operationInvoice(t, map[string]string{activityCode: element}))
			assertTextAt(t, words, "Descrição da Operação", 0.40, 14.46-activityHeight+0.07, 20.60)
			assertTextAt(t, words, operationCells[6].shown, 0.40, 14.46-activityHeight+0.37, 20.60)
			assertTextAt(t, words, "TRIBUTAÇÃO FEDERAL (EXCETO CBS)", 0.40, operationEnd-activityHeight+0.07, 5.41)
			assert.NotContains(t, joined(words), "Código da Atividade")
		})
	}
}

func TestOperation_Description(t *testing.T) {
	t.Parallel()
	line := strings.Repeat("x", fullLine)
	eight := strings.Repeat(line, 8)
	for name, tc := range map[string]struct{ text, last string }{
		"two lines": {line + "x", "x"}, "eight lines": {eight, line}, "nine lines": {eight + "x", line[3:] + "..."},
	} {
		t.Run("should print a description of "+name+", at most eight (C17)", func(t *testing.T) {
			t.Parallel()
			lines := min((len(tc.text)+fullLine-1)/fullLine, 8)
			words := pdfWords(t, operationInvoice(t, map[string]string{description: "<xDescServ>" + tc.text + "</xDescServ>"}))
			down := float64(lines-1) * descriptionStep
			for i := range lines {
				want := line
				if i == lines-1 {
					want = tc.last
				}
				assertTextAt(t, words, want, 0.40, 14.46+0.37+float64(i)*descriptionStep, 20.60)
			}
			assert.Len(t, wordsBetween(words, 14.46+0.32, operationEnd+down), lines)
			assertTextAt(t, words, "TRIBUTAÇÃO FEDERAL (EXCETO CBS)", 0.40, operationEnd+down+0.07, 5.41)
			assertNoOverlap(t, words)
		})
	}

	t.Run("should print one line of a description of eight when the page lacks space (C17)", func(t *testing.T) {
		t.Parallel()
		invoice := operationInvoice(t, map[string]string{description: "<xDescServ>" + eight + "</xDescServ>"})
		room := (28.14 - 27.25) + (20.28 - 15.10) // of the text, with the three blocks of its own absent
		pdf, err := danfse.RenderChanged(invoice, danfse.PageChange{MinComplementaryLines: int(room / descriptionStep)})
		require.NoError(t, err)
		assertOperation(t, wordsOf(t, pdf), map[string]string{"description": line[3:] + "..."})
	})
}

func TestOperation_LongTexts(t *testing.T) {
	t.Parallel()
	for name, long := range map[string]string{
		"one word": strings.Repeat("W", 300), "narrow letters": strings.Repeat("il", 300), "many words": strings.Repeat("Abc de ", 60),
	} {
		t.Run("should cut every field inside its columns: "+name+" (C16, C24)", func(t *testing.T) {
			t.Parallel()
			words := pdfWords(t, operationInvoice(t, map[string]string{
				placeName: "<xLocPrestacao>" + long + "</xLocPrestacao>", nationalText: "<xTribNac>" + long + "</xTribNac>",
				nationalCode: "<cTribNac>99" + long + "</cTribNac>", nbsCode: "<cNBS>" + long + "</cNBS>",
				operationNBSText: "<xNBS>" + long + "</xNBS>", activityCode: "<cAtvSN>" + long + "</cAtvSN>",
			}))
			endings := map[string]string{"place": "... / SP / BR"}
			for _, cell := range slices.DeleteFunc(slices.Clone(operationCells), func(c serviceCell) bool { return c.name == "description" }) {
				got, printed := identificationField{x: cell.x, limit: cell.limit}.textAt(words, cell.valueTop())
				require.NotEmpty(t, printed, cell.name)
				ending, given := endings[cell.name]
				if !given {
					ending = "..."
				}
				kept, cut := strings.CutSuffix(got, ending)
				assert.True(t, cut, "%s: %s", cell.name, got)
				assert.True(t, strings.HasPrefix("99"+long, kept) || strings.HasPrefix(long, kept), "%s: %s", cell.name, got)
				right := printed[len(printed)-1].xMax
				assert.LessOrEqual(t, right, cell.limit-0.10, cell.name)
				assert.Greater(t, right, cell.limit-0.60, "%s: the column is not used up to its end", cell.name)
			}
			assertNoOverlap(t, words)
		})
	}
}
