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

var simplesBlock = taxBlock{
	title: "SIMPLES NACIONAL", top: 21.57, end: 22.87, next: "VALOR TOTAL DA NFS-e",
	cells: []taxCell{
		{"vReceitaBrutaSN", 5.41, 21.57, 10.51, "Receita Bruta no Simples Nacional", "R$ 9.100,00"},
		{"pIBSSN", 0.40, 22.22, 5.41, "Alíq. Total do IBS no Simples Nacional", "0,15%"},
		{"vIBSSN", 5.41, 22.22, 10.51, "Valor Apurado do IBS no Simples Nacional", "R$ 13,65"},
		{"pCBSSN", 10.51, 22.22, 15.62, "Alíq. da CBS no Simples Nacional", "1,20%"},
		{"vCBSSN", 15.62, 22.22, 20.60, "Valor Apurado da CBS no Simples Nacional", "R$ 109,20"},
	},
}

// The whole block and its optional row, by its top.
const (
	simplesHeight                     = 1.30
	simplesRateTop, simplesRateHeight = 22.22, 0.65
)

// simplesElements are the elements of nfse_v102_padrao.xml that the block reads.
var simplesElements = map[string]string{
	"opSimpNac":       "<opSimpNac>3</opSimpNac>",
	"vReceitaBrutaSN": "<vReceitaBrutaSN>9100.00</vReceitaBrutaSN>",
	"pIBSSN":          "<pIBSSN>0.15</pIBSSN>",
	"vIBSSN":          "<vIBSSN>13.65</vIBSSN>",
	"pCBSSN":          "<pCBSSN>1.20</pCBSSN>",
	"vCBSSN":          "<vCBSSN>109.20</vCBSSN>",
}

var simplesRates = []string{"pIBSSN", "vIBSSN", "pCBSSN", "vCBSSN"}

func simplesInvoice(t *testing.T, texts map[string]string) []byte {
	t.Helper()
	return invoiceWith(t, simplesElements, texts)
}

// movedUp is the block on a page where what is above it is lower by height.
func (b taxBlock) movedUp(height float64) taxBlock {
	b.top, b.end, b.cells = b.top-height, b.end-height, slices.Clone(b.cells)
	for i := range b.cells {
		b.cells[i].top -= height
	}
	return b
}

func TestSimples_Positions(t *testing.T) {
	t.Parallel()
	pdf := rendered(t, fixture(t, "nfse_v102_padrao.xml"))
	words := wordsOf(t, pdf)

	t.Run("should print the title, the labels and the values as in the model (C3, C16)", func(t *testing.T) {
		simplesBlock.assertBlock(t, words, nil, nil)
		assertNoOverlap(t, words)
	})

	t.Run("should print title, labels and values in their styles (C16, C24)", func(t *testing.T) {
		simplesBlock.assertStyles(t, pdf)
	})
}

func TestSimples_Option(t *testing.T) {
	t.Parallel()
	for name, code := range map[string]string{
		"2": "2", "3": "3", "4": "4", "absent": "absent", "empty": "", "blank": " \n\u200b",
		"5, which is unknown": "5", "01, which is unknown": "01", "11, which is unknown": "11", "a text": "Optante",
	} {
		t.Run("should print the block with opSimpNac "+name+" (C17)", func(t *testing.T) {
			t.Parallel()
			words := pdfWords(t, simplesInvoice(t, map[string]string{"opSimpNac": code}))
			simplesBlock.assertBlock(t, words, nil, nil)
			totalsBlock.assertBlock(t, words, nil, nil)
		})
	}

	for name, texts := range map[string]map[string]string{
		"every value":            {"opSimpNac": "1"},
		"blanks around the code": {"opSimpNac": " 1 "},
		"no value":               {"opSimpNac": "1", "vReceitaBrutaSN": "", "pIBSSN": "", "vIBSSN": "", "pCBSSN": "", "vCBSSN": ""},
	} {
		t.Run("should leave nothing of the block and move up the totals with opSimpNac 1 and "+name+" (C17)", func(t *testing.T) {
			t.Parallel()
			invoice := simplesInvoice(t, texts)
			words := pdfWords(t, invoice)

			above := ibscbsBlock
			above.next = totalsBlock.title
			above.assertBlock(t, words, nil, nil)
			totalsBlock.movedUp(simplesHeight).assertBlock(t, words, nil, nil)
			var printed []string
			for _, word := range words {
				printed = append(printed, word.texto)
			}
			text := strings.Join(printed, " ")
			assert.NotContains(t, text, simplesBlock.title)
			for _, cell := range simplesBlock.cells {
				assert.NotContains(t, text, cell.label)
				assert.NotContains(t, text, cell.shown)
			}

			drawing := pageDrawing(t, invoice)
			tops, _ := drawnLineTops(t, drawing)
			lines := slices.DeleteFunc(tops, func(y float64) bool { return y < 21.5 })
			assert.InDeltaSlice(t, []float64{21.57, 24.25 - simplesHeight, 28.14, 28.81}, lines, 0.002)
			areas := slices.DeleteFunc(drawnAreas(t, drawing), func(area [4]float64) bool { return area[1] < 21.6 })
			assertAreas(t, [][4]float64{{0.30, 22.26, 5.09, 0.69}, {15.62, 22.95, 5.08, 0.69}, {0.30, 23.35, 20.40, 0.40}}, areas)
		})
	}
}

func TestSimples_Values(t *testing.T) {
	t.Parallel()
	all := slices.Concat([]string{"vReceitaBrutaSN"}, simplesRates)
	dashes := without("-", all...)
	noRates := map[float64]float64{simplesRateTop: simplesRateHeight}

	for state, text := range valueless {
		t.Run("should print a dash and no second row when every value is "+state+" (C11, C17)", func(t *testing.T) {
			t.Parallel()
			words := pdfWords(t, simplesInvoice(t, without(text, all...)))
			simplesBlock.assertBlock(t, words, dashes, noRates)
			totalsBlock.movedUp(simplesRateHeight).assertBlock(t, words, nil, nil)
			assertNoOverlap(t, words)
		})

		t.Run("should take out the second row when all its fields are "+state+" (C17)", func(t *testing.T) {
			t.Parallel()
			simplesBlock.assertBlock(t, pdfWords(t, simplesInvoice(t, without(text, simplesRates...))), nil, noRates)
		})

		t.Run("should print a dash for the revenue and keep the second row when it is "+state+" (C11)", func(t *testing.T) {
			t.Parallel()
			words := pdfWords(t, simplesInvoice(t, map[string]string{"vReceitaBrutaSN": text}))
			simplesBlock.assertBlock(t, words, map[string]string{"vReceitaBrutaSN": "-"}, nil)
		})
	}

	for _, element := range simplesRates {
		for text, shown := range map[string]string{"0.00": "0,00", "1234.5": "1.234,50"} {
			if strings.HasPrefix(element, "p") {
				shown += "%"
			} else {
				shown = "R$ " + shown
			}
			t.Run("should keep the second row with only "+element+" "+text+" (C3, C11, C17)", func(t *testing.T) {
				t.Parallel()
				texts, want := without("absent", all...), maps.Clone(dashes)
				texts[element], want[element] = text, shown
				simplesBlock.assertBlock(t, pdfWords(t, simplesInvoice(t, texts)), want, nil)
			})
		}
	}

	t.Run("should print zeros as values, not as absent ones (C3, C11)", func(t *testing.T) {
		t.Parallel()
		simplesBlock.assertBlock(t, pdfWords(t, simplesInvoice(t, without("0", all...))), map[string]string{
			"vReceitaBrutaSN": "R$ 0,00", "pIBSSN": "0,00%", "vIBSSN": "R$ 0,00", "pCBSSN": "0,00%", "vCBSSN": "R$ 0,00",
		}, nil)
	})

	t.Run("should keep whole the largest values (C3, C16)", func(t *testing.T) {
		t.Parallel()
		const largest = "999.999.999.999.999,99"
		words := pdfWords(t, simplesInvoice(t, without("999999999999999.99", all...)))
		simplesBlock.assertBlock(t, words, map[string]string{
			"vReceitaBrutaSN": "R$ " + largest, "pIBSSN": largest + "%", "vIBSSN": "R$ " + largest, "pCBSSN": largest + "%", "vCBSSN": "R$ " + largest,
		}, nil)
		assertNoOverlap(t, words)
	})
}

// TestSimples_LongTexts has texts in place of the values, which Render refuses.
func TestSimples_LongTexts(t *testing.T) {
	t.Parallel()
	for name, long := range longTexts {
		t.Run("should cut every value inside its column: "+name+" (C16, C24)", func(t *testing.T) {
			t.Parallel()
			pdf, err := danfse.RenderChanged([]byte(fixture(t, "nfse_v102_padrao.xml")), danfse.PageChange{Checked: func(nfse *danfse.NFSe) {
				group := &nfse.InfNFSe.IBSCBS
				rates := &group.TotCIBS.GTribSN
				group.Valores.VReceitaBrutaSN = long
				rates.PIBSSN, rates.VIBSSN, rates.PCBSSN, rates.VCBSSN = long, long, long, long
			}})
			require.NoError(t, err)
			simplesBlock.assertCut(t, wordsOf(t, pdf), long, "...", slices.Concat([]string{"vReceitaBrutaSN"}, simplesRates)...)
		})
	}
}
