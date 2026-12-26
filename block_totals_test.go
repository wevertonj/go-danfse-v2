package danfse_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wevertonj/go-danfse-v2"
)

var totalsBlock = taxBlock{
	title: "VALOR TOTAL DA NFS-e", top: 22.87, end: 24.25, next: "INFORMAÇÕES COMPLEMENTARES",
	cells: []taxCell{
		{"vServ", 5.41, 22.87, 10.51, "VALOR DA OPERAÇÃO / SERVIÇO", "R$ 10.000,00"},
		{"vDescIncond", 10.51, 22.87, 15.62, "Desconto Incondicionado", "R$ 500,00"},
		{"vDescCond", 15.62, 22.87, 20.60, "Desconto Condicionado", "R$ 200,00"},
		{"vTotalRet", 0.40, 23.56, 5.41, "Total das Retenções (ISSQN / Federais)", "R$ 1.642,50"},
		{"vLiq", 5.41, 23.56, 10.51, "VALOR LÍQUIDO DA NFS-e", "R$ 7.657,50"},
		{"total", 10.51, 23.56, 15.62, "Total do IBS/CBS", "R$ 65,52"},
		{"net", 15.62, 23.56, 20.60, "VALOR LÍQUIDO DA NFS-e + IBS/CBS", "R$ 7.657,50"},
	},
}

// totalsElements are the elements of nfse_v102_padrao.xml that the block reads.
var totalsElements = map[string]string{
	"vServ":       "<vServ>10000.00</vServ>",
	"vDescIncond": "<vDescIncond>500.00</vDescIncond>",
	"vDescCond":   "<vDescCond>200.00</vDescCond>",
	"vTotalRet":   "<vTotalRet>1642.50</vTotalRet>",
	"vLiq":        "<vLiq>7657.50</vLiq>",
	"vIBSTot":     "<vIBSTot>13.27</vIBSTot>",
	"vCBS":        "<vCBS>52.25</vCBS>",
	"vTotNF":      "<vTotNF>7657.50</vTotNF>",
}

func totalsInvoice(t *testing.T, texts map[string]string) []byte {
	t.Helper()
	return invoiceWith(t, totalsElements, texts)
}

func TestTotals_Positions(t *testing.T) {
	t.Parallel()
	pdf := rendered(t, fixture(t, "nfse_v102_padrao.xml"))
	words := wordsOf(t, pdf)

	t.Run("should print the title, the labels and the values as in the model (C3, C16)", func(t *testing.T) {
		totalsBlock.assertBlock(t, words, nil, nil)
		assertNoOverlap(t, words)
	})

	t.Run("should print title, labels and values in their styles (C16, C24)", func(t *testing.T) {
		totalsBlock.assertStyles(t, pdf)
		// One label is the start of another, so each is looked up whole.
		styles := printedStyles(t, pdf)
		for _, label := range []string{"VALOR DA OPERAÇÃO / SERVIÇO", "VALOR LÍQUIDO DA NFS-e", "VALOR LÍQUIDO DA NFS-e + IBS/CBS"} {
			assert.Equal(t, textStyle{"18", "#000000", true}, styles[label], label)
		}
	})
}

func TestTotals_Values(t *testing.T) {
	t.Parallel()
	for state, text := range valueless {
		for _, element := range []string{"vServ", "vDescIncond", "vDescCond", "vTotalRet", "vLiq"} {
			t.Run("should print a dash when "+element+" is "+state+" (C11)", func(t *testing.T) {
				t.Parallel()
				words := pdfWords(t, totalsInvoice(t, map[string]string{element: text}))
				totalsBlock.assertBlock(t, words, map[string]string{element: "-"}, nil)
			})
		}

		t.Run("should print only dashes when everything is "+state+" (C11, C18)", func(t *testing.T) {
			t.Parallel()
			texts, shown := map[string]string{}, map[string]string{}
			for element := range totalsElements {
				texts[element] = text
			}
			for _, cell := range totalsBlock.cells {
				shown[cell.name] = "-"
			}
			totalsBlock.assertBlock(t, pdfWords(t, totalsInvoice(t, texts)), shown, nil)
		})
	}

	t.Run("should print zeros as values, not as absent ones (C3, C11)", func(t *testing.T) {
		t.Parallel()
		texts, shown := map[string]string{}, map[string]string{}
		for element := range totalsElements {
			texts[element] = "0"
		}
		for _, cell := range totalsBlock.cells {
			shown[cell.name] = "R$ 0,00"
		}
		totalsBlock.assertBlock(t, pdfWords(t, totalsInvoice(t, texts)), shown, nil)
	})

	t.Run("should print each amount in its own field (C3)", func(t *testing.T) {
		t.Parallel()
		words := pdfWords(t, totalsInvoice(t, map[string]string{
			"vServ": "1000000.1", "vDescIncond": "2.02", "vDescCond": "3000.3", "vTotalRet": "4.04", "vLiq": "5000.5",
			"vIBSTot": "6000.06", "vCBS": "0.7", "vTotNF": "8000.08",
		}))
		totalsBlock.assertBlock(t, words, map[string]string{
			"vServ": "R$ 1.000.000,10", "vDescIncond": "R$ 2,02", "vDescCond": "R$ 3.000,30", "vTotalRet": "R$ 4,04", "vLiq": "R$ 5.000,50",
			"total": "R$ 6.000,76", "net": "R$ 8.000,08",
		}, nil)
	})
}

func TestTotals_IBSCBS(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		texts map[string]string
		shown string
	}{
		"both amounts":           {nil, "R$ 65,52"},
		"only the IBS":           {map[string]string{"vCBS": "absent"}, "R$ 13,27"},
		"only the CBS":           {map[string]string{"vIBSTot": "absent"}, "R$ 52,25"},
		"none":                   {without("absent", "vIBSTot", "vCBS"), "-"},
		"both of them empty":     {without("", "vIBSTot", "vCBS"), "-"},
		"a zero and nothing":     {map[string]string{"vIBSTot": "0.00", "vCBS": "absent"}, "R$ 0,00"},
		"cents that carry":       {map[string]string{"vIBSTot": "0.99", "vCBS": "0.01"}, "R$ 1,00"},
		"the largest ones added": {without("999999999999999.99", "vIBSTot", "vCBS"), "R$ 1.999.999.999.999.999,98"},
	} {
		t.Run("should print "+tc.shown+" as the total of the IBS and the CBS with "+name+" (C3, C11, C18)", func(t *testing.T) {
			t.Parallel()
			words := pdfWords(t, totalsInvoice(t, tc.texts))
			totalsBlock.assertBlock(t, words, map[string]string{"total": tc.shown}, nil)
			assertNoOverlap(t, words)
		})
	}

	// No sum of accepted amounts overflows, so what is refused is the amount.
	for element, path := range map[string]string{"vIBSTot": "gIBS/vIBSTot", "vCBS": "gCBS/vCBS"} {
		t.Run("should refuse by its name a "+element+" above the largest one (C3, C10)", func(t *testing.T) {
			t.Parallel()
			pdf, err := danfse.NewDanfseRenderer().Render(totalsInvoice(t, map[string]string{element: "1999999999999999.99"}))
			require.EqualError(t, err, "pdf: infNFSe/IBSCBS/totCIBS/"+path+": o valor '1999999999999999.99' "+
				"tem mais de 15 algarismos antes do ponto; informe no máximo 15")
			assert.Nil(t, pdf)
		})
	}
}

func TestTotals_FinalAmount(t *testing.T) {
	t.Parallel()
	other := map[string]string{"vTotNF": "8000.01"}

	for name, tc := range map[string]struct {
		texts        map[string]string
		withoutGroup bool
		shown        map[string]string
	}{
		"vTotNF with the group in the DPS":          {other, false, map[string]string{"net": "R$ 8.000,01"}},
		"vLiq without the group in the DPS":         {other, true, nil},
		"a dash with the group and no vTotNF":       {map[string]string{"vTotNF": "absent"}, false, map[string]string{"net": "-"}},
		"a dash with the group and a blank vTotNF":  {map[string]string{"vTotNF": " "}, false, map[string]string{"net": "-"}},
		"a dash without the group and without vLiq": {map[string]string{"vTotNF": "8000.01", "vLiq": "absent"}, true, map[string]string{"vLiq": "-", "net": "-"}},
		"vTotNF with the group and without vLiq":    {map[string]string{"vTotNF": "8000.01", "vLiq": "absent"}, false, map[string]string{"vLiq": "-", "net": "R$ 8.000,01"}},
		"vLiq without the group and without vTotNF": {map[string]string{"vTotNF": "absent"}, true, nil},
	} {
		t.Run("should print as the final amount "+name+" (C11, C18)", func(t *testing.T) {
			t.Parallel()
			invoice := string(totalsInvoice(t, tc.texts))
			if tc.withoutGroup {
				invoice = groupReplaced(t, invoice, declaredGroup, "")
			}
			totalsBlock.assertBlock(t, pdfWords(t, []byte(invoice)), tc.shown, nil)
		})
	}

	const older = "<IBSCBS><totCIBS><vTotNF>9000.09</vTotNF><gIBS><vIBSTot>1.01</vIBSTot></gIBS><gCBS><vCBS>2.02</vCBS></gCBS></totCIBS></IBSCBS>"

	t.Run("should print the totals that an older invoice has in the DPS (C18, C19)", func(t *testing.T) {
		t.Parallel()
		invoice := groupReplaced(t, fixture(t, "nfse_v102_padrao.xml"), declaredGroup, older)
		words := pdfWords(t, []byte(groupReplaced(t, invoice, calculatedGroup, "")))
		totalsBlock.movedUp(simplesRateHeight).assertBlock(t, words, map[string]string{"total": "R$ 3,03", "net": "R$ 9.000,09"}, nil)
	})

	t.Run("should prefer the totals of the invoice to the ones in the DPS (C19)", func(t *testing.T) {
		t.Parallel()
		invoice := groupReplaced(t, string(totalsInvoice(t, other)), declaredGroup, older)
		totalsBlock.assertBlock(t, pdfWords(t, []byte(invoice)), map[string]string{"net": "R$ 8.000,01"}, nil)
	})
}

// TestTotals_LongTexts has texts in place of the values, which Render refuses. The
// two fields that are calculated are never texts.
func TestTotals_LongTexts(t *testing.T) {
	t.Parallel()
	for name, long := range longTexts {
		t.Run("should cut every value inside its column: "+name+" (C16, C24)", func(t *testing.T) {
			t.Parallel()
			pdf, err := danfse.RenderChanged([]byte(fixture(t, "nfse_v102_padrao.xml")), danfse.PageChange{Checked: func(nfse *danfse.NFSe) {
				declared := &nfse.InfNFSe.DPS.InfDPS.Valores
				declared.VServPrest.VServ = long
				declared.VDescCondIncond.VDescIncond, declared.VDescCondIncond.VDescCond = long, long
				nfse.InfNFSe.Valores.VTotalRet, nfse.InfNFSe.Valores.VLiq = long, long
			}})
			require.NoError(t, err)
			totalsBlock.assertCut(t, wordsOf(t, pdf), long, "...", "vServ", "vDescIncond", "vDescCond", "vTotalRet", "vLiq")
		})
	}
}
