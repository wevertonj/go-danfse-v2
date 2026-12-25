package danfse_test

import (
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var ibscbsBlock = taxBlock{
	title: "TRIBUTAÇÃO IBS / CBS", top: 18.99, end: 21.57, next: "VALOR TOTAL DA NFS-E",
	cells: []taxCell{
		{"class", 5.41, 18.99, 10.51, "CST / cClassTrib", "200 / 200052"},
		{"indicator", 10.51, 18.99, 20.60, "Indicador de Operação / Código IBGE Incidência / Município Incidência / Sigla UF", "020201 / 3509502 / Campinas / SP"},
		{"adjustments", 0.40, 19.63, 5.41, "Ajustes da Base de Cálculo", "R$ 1.506,75"},
		{"vBC", 5.41, 19.63, 10.51, "Base de Cálculo Após Ajustes", "R$ 8.293,25"},
		{"reductions", 10.51, 19.63, 15.62, "Red. Alíquota IBS / Red. Alíquota CBS", "40,00% / 50,00% / 30,00%"},
		{"rates", 15.62, 19.63, 20.60, "Alíquota – IBS UF / IBS Mun", "0,10% / 0,20%"},
		{"pAliqEfetMun", 0.40, 20.28, 5.41, "Alíq. Efetiva Municipal – IBS", "0,10%"},
		{"vIBSMun", 5.41, 20.28, 10.51, "Valor Apurado Municipal – IBS", "R$ 8,29"},
		{"pAliqEfetUF", 10.51, 20.28, 15.62, "Alíq. Efetiva Estadual – IBS", "0,06%"},
		{"vIBSUF", 15.62, 20.28, 20.60, "Valor Apurado Estadual – IBS", "R$ 4,98"},
		{"vIBSTot", 0.40, 20.93, 5.41, "Valor Total Apurado – IBS", "R$ 13,27"},
		{"pCBS", 5.41, 20.93, 10.51, "Alíquota - CBS", "0,90%"},
		{"pAliqEfetCBS", 10.51, 20.93, 15.62, "Alíquota Efetiva – CBS", "0,63%"},
		{"vCBS", 15.62, 20.93, 20.60, "Valor Total Apurado – CBS", "R$ 52,25"},
	},
}

// ibscbsElements are the elements of nfse_v102_padrao.xml that the block reads.
var ibscbsElements = map[string]string{
	"CST":                   "<CST>200</CST>",
	"cClassTrib":            "<cClassTrib>200052</cClassTrib>",
	"cIndOp":                "<cIndOp>020201</cIndOp>",
	"cLocalidadeIncid":      "<cLocalidadeIncid>3509502</cLocalidadeIncid>",
	"xLocalidadeIncid":      "<xLocalidadeIncid>Campinas</xLocalidadeIncid>",
	"vDescIncond":           "<vDescIncond>500.00</vDescIncond>",
	"vCalcAjusteBCIBSCBS":   "<vCalcAjusteBCIBSCBS>400.00</vCalcAjusteBCIBSCBS>",
	"vISSQN":                "<vISSQN>360.00</vISSQN>",
	"vPis":                  "<vPis>61.75</vPis>",
	"vCofins":               "<vCofins>285.00</vCofins>",
	"vAjusteBCIBSCBSComExt": "<vAjusteBCIBSCBSComExt>-100.00</vAjusteBCIBSCBSComExt>",
	"vBC":                   "<vBC>8293.25</vBC>",
	"pRedAliqUF":            "<pRedAliqUF>40.00</pRedAliqUF>",
	"pRedAliqMun":           "<pRedAliqMun>50.00</pRedAliqMun>",
	"pRedAliqCBS":           "<pRedAliqCBS>30.00</pRedAliqCBS>",
	"pIBSUF":                "<pIBSUF>0.10</pIBSUF>",
	"pIBSMun":               "<pIBSMun>0.20</pIBSMun>",
	"pAliqEfetMun":          "<pAliqEfetMun>0.10</pAliqEfetMun>",
	"vIBSMun":               "<vIBSMun>8.29</vIBSMun>",
	"pAliqEfetUF":           "<pAliqEfetUF>0.06</pAliqEfetUF>",
	"vIBSUF":                "<vIBSUF>4.98</vIBSUF>",
	"vIBSTot":               "<vIBSTot>13.27</vIBSTot>",
	"pCBS":                  "<pCBS>0.90</pCBS>",
	"pAliqEfetCBS":          "<pAliqEfetCBS>0.63</pAliqEfetCBS>",
	"vCBS":                  "<vCBS>52.25</vCBS>",
}

// baseTerms are the elements that the adjustments of the base add up.
var baseTerms = []string{"vDescIncond", "vCalcAjusteBCIBSCBS", "vISSQN", "vPis", "vCofins", "vAjusteBCIBSCBSComExt"}

func ibscbsInvoice(t *testing.T, texts map[string]string) []byte {
	t.Helper()
	return invoiceWith(t, ibscbsElements, texts)
}

func TestIBSCBS_Positions(t *testing.T) {
	t.Parallel()
	pdf := rendered(t, fixture(t, "nfse_v102_padrao.xml"))
	words := wordsOf(t, pdf)

	t.Run("should print the title, the labels and the values as in the model (C3, C16)", func(t *testing.T) {
		ibscbsBlock.assertBlock(t, words, nil, nil)
		assertNoOverlap(t, words)
	})

	t.Run("should print title, labels and values in their styles (C16, C24)", func(t *testing.T) {
		ibscbsBlock.assertStyles(t, pdf)
	})
}

func TestIBSCBS_Rates(t *testing.T) {
	t.Parallel()
	type percentage struct{ element, shown string }
	for cell, percentages := range map[string][]percentage{
		"reductions": {{"pRedAliqUF", "40,00%"}, {"pRedAliqMun", "50,00%"}, {"pRedAliqCBS", "30,00%"}},
		"rates":      {{"pIBSUF", "0,10%"}, {"pIBSMun", "0,20%"}},
	} {
		for combination := 1; combination < 1<<len(percentages); combination++ {
			var missing, shown []string
			for i, one := range percentages {
				if combination&(1<<i) == 0 {
					shown = append(shown, one.shown)
					continue
				}
				missing = append(missing, one.element)
				shown = append(shown, "-")
			}
			want := strings.Join(shown, " / ")
			if len(missing) == len(percentages) {
				want = "-"
			}
			for state, text := range valueless {
				t.Run("should print "+want+" when "+state+": "+strings.Join(missing, ", ")+" (C11)", func(t *testing.T) {
					t.Parallel()
					words := pdfWords(t, ibscbsInvoice(t, without(text, missing...)))
					ibscbsBlock.assertBlock(t, words, map[string]string{cell: want}, nil)
				})
			}
		}
	}

	t.Run("should print a zero as a percentage, not as an absent one (C3, C11)", func(t *testing.T) {
		t.Parallel()
		words := pdfWords(t, ibscbsInvoice(t, map[string]string{
			"pRedAliqUF": "0", "pRedAliqMun": "0.0", "pRedAliqCBS": "0.00", "pIBSUF": "0", "pIBSMun": "12.3",
		}))
		ibscbsBlock.assertBlock(t, words, map[string]string{"reductions": "0,00% / 0,00% / 0,00%", "rates": "0,00% / 12,30%"}, nil)
	})
}

func TestIBSCBS_Values(t *testing.T) {
	t.Parallel()
	amounts := []string{"vBC", "vIBSMun", "vIBSUF", "vIBSTot", "vCBS"}
	percentages := []string{"pAliqEfetMun", "pAliqEfetUF", "pCBS", "pAliqEfetCBS"}
	all := slices.Concat(amounts, percentages)
	shownAs := func(amount, percentage string) map[string]string {
		shown := without(amount, amounts...)
		maps.Copy(shown, without(percentage, percentages...))
		return shown
	}
	for text, shown := range map[string]map[string]string{
		"0":       shownAs("R$ 0,00", "0,00%"),
		"1234.5":  shownAs("R$ 1.234,50", "1.234,50%"),
		"0.01":    shownAs("R$ 0,01", "0,01%"),
		"":        shownAs("-", "-"),
		" \n":     shownAs("-", "-"),
		"absent":  shownAs("-", "-"),
		"7000000": shownAs("R$ 7.000.000,00", "7.000.000,00%"),
	} {
		t.Run("should print the amounts and the percentages of '"+text+"' (C3, C11)", func(t *testing.T) {
			t.Parallel()
			ibscbsBlock.assertBlock(t, pdfWords(t, ibscbsInvoice(t, without(text, all...))), shown, nil)
		})
	}

	for _, element := range all {
		t.Run("should print a dash only for an absent "+element+" (C11)", func(t *testing.T) {
			t.Parallel()
			words := pdfWords(t, ibscbsInvoice(t, without("absent", element)))
			ibscbsBlock.assertBlock(t, words, map[string]string{element: "-"}, nil)
		})
	}

	for name, tc := range map[string]struct{ code, class, shown string }{
		"both codes":     {"000", "000001", "000 / 000001"},
		"only the CST":   {"200", "absent", "200"},
		"only the class": {"", "200052", "200052"},
		"none of them":   {" ", "absent", "-"},
	} {
		t.Run("should print "+tc.shown+" for "+name+" (C11)", func(t *testing.T) {
			t.Parallel()
			words := pdfWords(t, ibscbsInvoice(t, map[string]string{"CST": tc.code, "cClassTrib": tc.class}))
			ibscbsBlock.assertBlock(t, words, map[string]string{"class": tc.shown}, nil)
		})
	}
}

func TestIBSCBS_Adjustments(t *testing.T) {
	t.Parallel()
	assertAdjustments := func(t *testing.T, invoice []byte, want string) {
		t.Helper()
		words := pdfWords(t, invoice)
		got, _ := identificationField{x: 0.40, limit: 5.41}.textAt(words, 19.63+0.37)
		assert.Equal(t, want, got)
		assertTextAt(t, words, want, 0.40, 19.63+0.37, 5.41)
	}
	for i, shown := range []string{"R$ 500,00", "R$ 400,00", "R$ 360,00", "R$ 61,75", "R$ 285,00", "R$ 100,00"} {
		t.Run("should print "+shown+" with only "+baseTerms[i]+" (C18)", func(t *testing.T) {
			t.Parallel()
			others := slices.DeleteFunc(slices.Clone(baseTerms), func(term string) bool { return term == baseTerms[i] })
			assertAdjustments(t, ibscbsInvoice(t, without("absent", others...)), shown)
		})
	}

	for state, text := range valueless {
		t.Run("should print a dash when every term is "+state+" (C11, C18)", func(t *testing.T) {
			t.Parallel()
			assertAdjustments(t, ibscbsInvoice(t, without(text, baseTerms...)), "-")
		})
	}

	for name, tc := range map[string]struct {
		texts map[string]string
		shown string
	}{
		"a negative result without the sign": {map[string]string{"vAjusteBCIBSCBSComExt": "-5000.00"}, "R$ 3.393,25"},
		"a positive foreign trade":           {map[string]string{"vAjusteBCIBSCBSComExt": "100.00"}, "R$ 1.706,75"},
		"zeros":                              {without("0", baseTerms...), "R$ 0,00"},
	} {
		t.Run("should print "+tc.shown+" for "+name+" (C18)", func(t *testing.T) {
			t.Parallel()
			ibscbsBlock.assertBlock(t, pdfWords(t, ibscbsInvoice(t, tc.texts)), map[string]string{"adjustments": tc.shown}, nil)
		})
	}

	t.Run("should not count the rent of real estate, which is of the other model (C18)", func(t *testing.T) {
		t.Parallel()
		base := ibscbsElements["vCalcAjusteBCIBSCBS"]
		invoice := replaced(t, fixture(t, "nfse_v102_padrao.xml"), base, "<vCalcAjusteBCLocImoveis>1000.00</vCalcAjusteBCLocImoveis>"+base)
		ibscbsBlock.assertBlock(t, pdfWords(t, []byte(invoice)), nil, nil)
	})
}

func TestIBSCBS_Place(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		texts map[string]string
		shown string
	}{
		"in a state that no other field has": {map[string]string{"cLocalidadeIncid": "4314902", "xLocalidadeIncid": "Porto Alegre"},
			"020201 / 4314902 / Porto Alegre / RS"},
		"without a name":            {without("absent", "xLocalidadeIncid"), "020201 / 3509502 / Campinas / SP"},
		"with a blank name":         {without(" ", "xLocalidadeIncid"), "020201 / 3509502 / Campinas / SP"},
		"with another name":         {map[string]string{"xLocalidadeIncid": "Vila Fictícia"}, "020201 / 3509502 / Vila Fictícia / SP"},
		"with an unknown code":      {map[string]string{"cLocalidadeIncid": "3599999"}, "020201 / 3599999 / Campinas"},
		"with only an unknown code": {map[string]string{"cLocalidadeIncid": "9999999", "xLocalidadeIncid": "absent"}, "020201 / 9999999"},
		"with a short code":         {map[string]string{"cLocalidadeIncid": "350950"}, "020201 / 350950 / Campinas"},
		"without a code":            {without("absent", "cLocalidadeIncid"), "020201 / Campinas"},
		"without the place":         {without("absent", "cLocalidadeIncid", "xLocalidadeIncid"), "020201"},
		"without the indicator":     {without("absent", "cIndOp"), "3509502 / Campinas / SP"},
		"with nothing":              {without("absent", "cIndOp", "cLocalidadeIncid", "xLocalidadeIncid"), "-"},
		"with only blanks":          {without(" ", "cIndOp", "cLocalidadeIncid", "xLocalidadeIncid"), "-"},
	} {
		t.Run("should print "+tc.shown+" for an operation "+name+" (C11)", func(t *testing.T) {
			t.Parallel()
			ibscbsBlock.assertBlock(t, pdfWords(t, ibscbsInvoice(t, tc.texts)), map[string]string{"indicator": tc.shown}, nil)
		})
	}
}

var (
	calculatedGroup = regexp.MustCompile(`(?s)<IBSCBS>\s*<cLocalidadeIncid>.*?</IBSCBS>`)
	declaredGroup   = regexp.MustCompile(`(?s)<IBSCBS>\s*<indFinal>.*?</IBSCBS>`)
)

// groupReplaced changes one of the two IBSCBS groups of the fixture.
func groupReplaced(t *testing.T, invoice string, group *regexp.Regexp, replacement string) string {
	t.Helper()
	require.Len(t, group.FindAllString(invoice, -1), 1)
	return group.ReplaceAllLiteralString(invoice, replacement)
}

func TestIBSCBS_Groups(t *testing.T) {
	t.Parallel()
	invoice := fixture(t, "nfse_v102_padrao.xml")
	dashes := map[string]string{}
	for _, cell := range ibscbsBlock.cells {
		dashes[cell.name] = "-"
	}
	shownAs := func(changes map[string]string) map[string]string {
		shown := maps.Clone(dashes)
		maps.Copy(shown, changes)
		return shown
	}

	t.Run("should print what the invoice calculated without the group of the DPS (C11)", func(t *testing.T) {
		t.Parallel()
		words := pdfWords(t, []byte(groupReplaced(t, invoice, declaredGroup, "")))
		ibscbsBlock.assertBlock(t, words, map[string]string{"class": "-", "indicator": "3509502 / Campinas / SP"}, nil)
	})

	t.Run("should print only what the DPS has without the group of the invoice (C11, C18)", func(t *testing.T) {
		t.Parallel()
		words := pdfWords(t, []byte(groupReplaced(t, invoice, calculatedGroup, "")))
		ibscbsBlock.assertBlock(t, words, shownAs(map[string]string{
			"class": "200 / 200052", "indicator": "020201", "adjustments": "R$ 1.106,75",
		}), nil)
	})

	t.Run("should print only dashes without any of the groups and of the terms (C11)", func(t *testing.T) {
		t.Parallel()
		texts := without("absent", baseTerms...)
		bare := groupReplaced(t, string(ibscbsInvoice(t, texts)), calculatedGroup, "")
		words := pdfWords(t, []byte(groupReplaced(t, bare, declaredGroup, "")))
		ibscbsBlock.assertBlock(t, words, dashes, nil)
	})

	// older has the whole group in the DPS, as the documents before v1.02 do.
	older := func(place, amounts, totals string) string {
		return "<IBSCBS><cIndOp>020201</cIndOp>" + place + "<valores>" + amounts +
			"<trib><gIBSCBS><CST>200</CST><cClassTrib>200052</cClassTrib></gIBSCBS></trib></valores>" + totals + "</IBSCBS>"
	}
	const (
		olderPlace   = "<cLocalidadeIncid>4314902</cLocalidadeIncid><xLocalidadeIncid>Porto Alegre</xLocalidadeIncid>"
		olderAmounts = "<vCalcReeRepRes>10.00</vCalcReeRepRes><vBC>1000.01</vBC>" +
			"<uf><pIBSUF>1.01</pIBSUF><pRedAliqUF>2.02</pRedAliqUF><pAliqEfetUF>3.03</pAliqEfetUF></uf>" +
			"<mun><pIBSMun>4.04</pIBSMun><pRedAliqMun>5.05</pRedAliqMun><pAliqEfetMun>6.06</pAliqEfetMun></mun>" +
			"<fed><pCBS>7.07</pCBS><pRedAliqCBS>8.08</pRedAliqCBS><pAliqEfetCBS>9.09</pAliqEfetCBS></fed>"
		olderTotals = "<totCIBS><gIBS><vIBSTot>10.10</vIBSTot><gIBSUFTot><vIBSUF>11.11</vIBSUF></gIBSUFTot>" +
			"<gIBSMunTot><vIBSMun>12.12</vIBSMun></gIBSMunTot></gIBS><gCBS><vCBS>13.13</vCBS></gCBS></totCIBS>"
	)

	t.Run("should print an older invoice with everything in the DPS (C19)", func(t *testing.T) {
		t.Parallel()
		document := groupReplaced(t, invoice, declaredGroup, older(olderPlace, olderAmounts, olderTotals))
		words := pdfWords(t, []byte(groupReplaced(t, document, calculatedGroup, "")))
		ibscbsBlock.assertBlock(t, words, map[string]string{
			"indicator": "020201 / 4314902 / Porto Alegre / RS", "adjustments": "R$ 1.116,75", "vBC": "R$ 1.000,01",
			"reductions": "2,02% / 5,05% / 8,08%", "rates": "1,01% / 4,04%",
			"pAliqEfetMun": "6,06%", "vIBSMun": "R$ 12,12", "pAliqEfetUF": "3,03%", "vIBSUF": "R$ 11,11",
			"vIBSTot": "R$ 10,10", "pCBS": "7,07%", "pAliqEfetCBS": "9,09%", "vCBS": "R$ 13,13",
		}, nil)
	})

	t.Run("should print the current group and nothing of the older one (C19)", func(t *testing.T) {
		t.Parallel()
		document := groupReplaced(t, invoice, declaredGroup, older(olderPlace, olderAmounts, olderTotals))
		ibscbsBlock.assertBlock(t, pdfWords(t, []byte(document)), nil, nil)
	})
}

func TestIBSCBS_LongTexts(t *testing.T) {
	t.Parallel()
	for name, long := range longTexts {
		t.Run("should cut the codes and only the name of the place: "+name+" (C16, C24)", func(t *testing.T) {
			t.Parallel()
			words := pdfWords(t, ibscbsInvoice(t, map[string]string{"CST": long, "xLocalidadeIncid": long}))
			ibscbsBlock.assertCut(t, words, long, "...", "class")
			assertNameCut(t, words, 10.51, 18.99+0.37, 20.60, "020201 / 3509502 / ", long, " / SP")
		})

		t.Run("should cut at the end an indicator that leaves no room: "+name+" (C16, C24)", func(t *testing.T) {
			t.Parallel()
			words := pdfWords(t, ibscbsInvoice(t, map[string]string{"cIndOp": long}))
			ibscbsBlock.assertCut(t, words, long, "...", "indicator")
		})
	}

	t.Run("should keep the largest percentages inside their columns (C3, C16)", func(t *testing.T) {
		t.Parallel()
		const shown = "999.999.999.999.999,99%"
		words := pdfWords(t, ibscbsInvoice(t, without("999999999999999.99", "pRedAliqUF", "pRedAliqMun", "pRedAliqCBS", "pIBSUF", "pIBSMun")))
		assertNameCut(t, words, 10.51, 19.63+0.37, 15.62, shown+" / ", shown+" / "+shown, "")
		assertNameCut(t, words, 15.62, 19.63+0.37, 20.60, shown+" / ", shown, "")
		assertNoOverlap(t, words)
	})
}
