package danfse_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wevertonj/go-danfse-v2"
)

var federalBlock = taxBlock{
	title: "TRIBUTAÇÃO FEDERAL (EXCETO CBS)", top: 17.69, end: 18.99, next: "TRIBUTAÇÃO IBS / CBS",
	cells: []taxCell{
		{"vRetIRRF", 5.41, 17.69, 10.51, "IRRF", "R$ 142,50"},
		{"vRetCP", 10.51, 17.69, 15.62, "Contribuição Previdenciária - Retida", "R$ 1.045,00"},
		{"retained", 15.62, 17.69, 20.60, "Contribuições Sociais – Retidas", "R$ 95,00"},
		{"PIS", 0.40, 18.34, 5.41, "PIS - Débito Apuração Própria", "R$ 61,75"},
		{"COFINS", 5.41, 18.34, 10.51, "COFINS - Débito Apuração Própria", "R$ 285,00"},
		{"tpRetPisCofins", 10.51, 18.34, 20.60, "Descrição Contrib. Sociais – Retidas", "PIS/COFINS Não Retidos, CSLL Retido"},
	},
}

// withoutPISCOFINS is the row of PIS and COFINS, by its top, and its height.
var withoutPISCOFINS = map[float64]float64{18.34: 0.65}

func TestFederal_Positions(t *testing.T) {
	t.Parallel()
	pdf := rendered(t, fixture(t, "nfse_v102_padrao.xml"))
	words := wordsOf(t, pdf)

	t.Run("should print the title, the labels and the values as in the model (C3, C16)", func(t *testing.T) {
		federalBlock.assertBlock(t, words, nil, nil)
	})

	t.Run("should print title, labels and values in their styles (C16, C24)", func(t *testing.T) {
		federalBlock.assertStyles(t, pdf)
	})
}

func TestFederal_Retention(t *testing.T) {
	t.Parallel()
	for code, shown := range map[string]string{
		"0": "PIS/COFINS/CSLL Não Retidos", "1": "PIS/COFINS Retido", "2": "PIS/COFINS Não Retido",
		"3": "PIS/COFINS/CSLL Retidos", "4": "PIS/COFINS Retidos, CSLL Não Retido", "5": "PIS Retido, COFINS/CSLL Não Retido",
		"6": "COFINS Retido, PIS/CSLL Não Retido", "7": "PIS Não Retido, COFINS/CSLL Retidos",
		"8": "PIS/COFINS Não Retidos, CSLL Retido", "9": "COFINS Não Retido, PIS/CSLL Retidos", "10": "10", "": "-", "absent": "-",
	} {
		t.Run("should print the amounts and the description of tpRetPisCofins '"+code+"' (C14, C18)", func(t *testing.T) {
			t.Parallel()
			want := map[string]string{"tpRetPisCofins": shown}
			if code == "1" {
				want["retained"], want["PIS"], want["COFINS"] = "R$ 441,75", "R$ 0,00", "R$ 0,00"
			}
			federalBlock.assertBlock(t, pdfWords(t, taxInvoice(t, map[string]string{"tpRetPisCofins": code})), want, nil)
		})
	}
}

func TestFederal_Period(t *testing.T) {
	t.Parallel()
	amounts := []string{"vPis", "vCofins", "tpRetPisCofins"}
	for _, tc := range []struct {
		date string
		gone map[float64]float64
	}{
		{"2026-12-31", nil},
		{"2027-01-01", withoutPISCOFINS},
		{"absent", nil},
		{"", nil},
		{"01/01/2027", nil},
		{"2027-13-01", nil},
	} {
		t.Run("should decide the row of PIS and COFINS, and where the IBS/CBS is, by the period '"+tc.date+"' (C17, C18)", func(t *testing.T) {
			t.Parallel()
			words := pdfWords(t, taxInvoice(t, map[string]string{"dCompet": tc.date}))
			federalBlock.assertBlock(t, words, nil, tc.gone)
			assertNoOverlap(t, words)
		})

		t.Run("should decide it by the period '"+tc.date+"' without any amount either (C11, C18)", func(t *testing.T) {
			t.Parallel()
			texts := without("absent", amounts...)
			texts["dCompet"] = tc.date
			dashes := map[string]string{"PIS": "-", "COFINS": "-", "tpRetPisCofins": "-"}
			federalBlock.assertBlock(t, pdfWords(t, taxInvoice(t, texts)), dashes, tc.gone)
		})
	}

	t.Run("should keep PIS and COFINS in the retained contributions after their row leaves (C18)", func(t *testing.T) {
		t.Parallel()
		words := pdfWords(t, taxInvoice(t, map[string]string{"dCompet": "2027-01-01", "tpRetPisCofins": "1"}))
		federalBlock.assertBlock(t, words, map[string]string{"retained": "R$ 441,75"}, withoutPISCOFINS)
	})
}

func TestFederal_Amounts(t *testing.T) {
	t.Parallel()
	elements := []string{"vRetIRRF", "vRetCP", "vRetCSLL", "vPis", "vCofins"}
	all := func(shown string) map[string]string {
		return map[string]string{"vRetIRRF": shown, "vRetCP": shown, "retained": shown, "PIS": shown, "COFINS": shown}
	}
	for state, text := range valueless {
		t.Run("should print dashes when every amount is "+state+" (C11)", func(t *testing.T) {
			t.Parallel()
			federalBlock.assertBlock(t, pdfWords(t, taxInvoice(t, without(text, elements...))), all("-"), nil)
		})
	}

	t.Run("should print zeros as amounts (C3)", func(t *testing.T) {
		t.Parallel()
		federalBlock.assertBlock(t, pdfWords(t, taxInvoice(t, without("0", elements...))), all("R$ 0,00"), nil)
	})

	t.Run("should zero PIS and COFINS that are retained without an amount (C18)", func(t *testing.T) {
		t.Parallel()
		texts := without("absent", elements...)
		texts["tpRetPisCofins"] = "1"
		shown := all("-")
		shown["PIS"], shown["COFINS"], shown["tpRetPisCofins"] = "R$ 0,00", "R$ 0,00", "PIS/COFINS Retido"
		federalBlock.assertBlock(t, pdfWords(t, taxInvoice(t, texts)), shown, nil)
	})

	t.Run("should add up the largest amounts and refuse a larger one by its name (C3, C10, C18)", func(t *testing.T) {
		t.Parallel()
		texts := without("999999999999999.99", elements...)
		texts["tpRetPisCofins"] = "1"
		shown := all("R$ 999.999.999.999.999,99")
		shown["retained"] = "R$ 2.999.999.999.999.999,97"
		shown["PIS"], shown["COFINS"], shown["tpRetPisCofins"] = "R$ 0,00", "R$ 0,00", "PIS/COFINS Retido"
		federalBlock.assertBlock(t, pdfWords(t, taxInvoice(t, texts)), shown, nil)

		texts["vCofins"] = "1000000000000000.00"
		pdf, err := danfse.NewDanfseRenderer().Render(taxInvoice(t, texts))
		require.EqualError(t, err, "pdf: infNFSe/DPS/infDPS/valores/trib/tribFed/piscofins/vCofins: o valor '1000000000000000.00' "+
			"tem mais de 15 algarismos antes do ponto; informe no máximo 15")
		assert.Nil(t, pdf)
	})
}

func TestFederal_LongTexts(t *testing.T) {
	t.Parallel()
	for name, long := range longTexts {
		t.Run("should cut the description inside its column: "+name+" (C16, C24)", func(t *testing.T) {
			t.Parallel()
			words := pdfWords(t, taxInvoice(t, map[string]string{"tpRetPisCofins": long}))
			federalBlock.assertCut(t, words, long, "...", "tpRetPisCofins")
		})
	}
}
