package danfse_test

import (
	"fmt"
	"sort"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wevertonj/go-danfse-v2"
)

const (
	infoTitle = "INFORMAÇÕES COMPLEMENTARES"
	infoStep  = 0.2318
	fullRoom  = 15 // lines of the block on the full page
	noLimit   = 1000

	substitutedKey = "42054072298765432000198000000000119826120001240960"
	noTotals       = "Totais Aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: - ; Estaduais: - ; Municipais: -"
)

// info has what each group of the invoice brings to the block.
type info struct {
	issuer    string // <xInfComp>
	infoCompl string
	serv      string // <obra> and <atvEvento>
	subst     string
	units     string // <gUnidImob>
	outside   string // of <infNFSe>
	totals    string // <totTrib>
}

// invoice is nfse_v102_padrao.xml with these groups instead of its own.
func (i info) invoice(t *testing.T) string {
	t.Helper()
	invoice := fixture(t, "nfse_v102_padrao.xml")
	for _, group := range []string{"obra", "atvEvento", "infoCompl", "subst", "imovel", "totTrib"} {
		invoice = withoutGroup(t, invoice, group)
	}
	invoice = replaced(t, invoice, "<xOutInf>Nota sujeita à fiscalização do município de incidência.</xOutInf>", i.outside+" ")
	invoice = replaced(t, invoice, "</serv>", i.serv+"<infoCompl><xInfComp>"+i.issuer+"</xInfComp>"+i.infoCompl+"</infoCompl></serv>")
	invoice = replaced(t, invoice, "</toma>", "</toma><subst>"+i.subst+"</subst>")
	invoice = replaced(t, invoice, "<cIndOp>", "<imovel>"+i.units+"</imovel><cIndOp>")
	return replaced(t, invoice, "</trib>", "<totTrib>"+i.totals+"</totTrib></trib>")
}

func (i info) composed(t *testing.T, lines int) danfse.ComposedInfo {
	t.Helper()
	composed, err := danfse.ComposeInfo([]byte(i.invoice(t)), lines)
	require.NoError(t, err)
	return composed
}

// everyItem has all the items but the text of the issuer, and othersText is how
// they are printed.
var everyItem = info{
	infoCompl: "<idDocTec>ART-5501</idDocTec><docRef>Contrato 58</docRef><xPed>PED-7710</xPed><gItemPed><xItemPed>10</xItemPed><xItemPed>20</xItemPed></gItemPed>",
	serv: "<obra><inscImobFisc>IMOB-42</inscImobFisc><cObra>900175</cObra><cCIB>OBRA0001</cCIB><end><CEP>13010001</CEP><endExt><cEndPost>US 62704</cEndPost></endExt></end></obra>" +
		"<atvEvento><idAtvEvt>EVT-031</idAtvEvt></atvEvento>",
	subst: "<chSubstda>" + substitutedKey + "</chSubstda>",
	units: "<gUnidImob><inscImobFisc>IMOB-58</inscImobFisc><cCIB>FICT0058</cCIB></gUnidImob><gUnidImob><end><CEP>13010002</CEP></end></gUnidImob>",

	outside: "<xOutInf>Nota sujeita à fiscalização.</xOutInf>",
}

const othersText = "NFS-e Subst.: " + substitutedKey + " | Doc. Ref.: Contrato 58 | Inf. Obra - Cód. Obra: 900175 | Inf. Obra - CIB: OBRA0001" +
	" | Inf. Obra - CEP: 13.010-001 | Inf. Obra - CEP Ext.: US 62704 | Inf. Imóvel - CIB: FICT0058 | Inf. Imóvel - CEP: 13.010-002" +
	" | Insc. Imob.: IMOB-42, IMOB-58 | Cod. Evt.: EVT-031 | Doc. Tec.: ART-5501 | Núm. Ped.: PED-7710 | Item Ped.: 10, 20" +
	" | Inf. A. T. Mun.: Nota sujeita à fiscalização."

func (i info) with(issuer, totals string) info {
	i.issuer, i.totals = issuer, totals
	return i
}

func TestComplementary_Items(t *testing.T) {
	t.Parallel()
	unit := func(content string) string { return "<gUnidImob>" + content + "</gUnidImob>" }
	for _, tc := range []struct {
		name string
		info info
		want string
	}{
		{"the text of the issuer", info{issuer: "Medição única"}, "Inf. Cont.: Medição única"},
		{"the replaced invoice", info{subst: "<chSubstda>" + substitutedKey + "</chSubstda>"}, "NFS-e Subst.: " + substitutedKey},
		{"the referenced document", info{infoCompl: "<docRef>Contrato 58</docRef>"}, "Doc. Ref.: Contrato 58"},
		{"the code of the work", info{serv: "<obra><cObra>900175</cObra></obra>"}, "Inf. Obra - Cód. Obra: 900175"},
		{"the CIB of the work", info{serv: "<obra><cCIB>OBRA0001</cCIB></obra>"}, "Inf. Obra - CIB: OBRA0001"},
		{"the CEP of the work", info{serv: "<obra><end><CEP>13010001</CEP></end></obra>"}, "Inf. Obra - CEP: 13.010-001"},
		{"the foreign postal code of the work", info{serv: "<obra><end><endExt><cEndPost>13010001</cEndPost></endExt></end></obra>"}, "Inf. Obra - CEP Ext.: 13010001"},
		{"the registration of the work", info{serv: "<obra><inscImobFisc>IMOB-42</inscImobFisc></obra>"}, "Insc. Imob.: IMOB-42"},
		{"the CIB of one unit", info{units: unit("<cCIB>FICT0001</cCIB>")}, "Inf. Imóvel - CIB: FICT0001"},
		{"the CEP of one unit", info{units: unit("<end><CEP>13010002</CEP></end>")}, "Inf. Imóvel - CEP: 13.010-002"},
		{"three units", info{units: unit("<cCIB>FICT0001</cCIB>") + unit("<cCIB>FICT0002</cCIB>") + unit("<cCIB>FICT0003</cCIB>")},
			"Inf. Imóvel - CIB: FICT0001, FICT0002, FICT0003"},
		{"three units of all kinds", info{units: unit("<inscImobFisc>IMOB-1</inscImobFisc><end><CEP>13010002</CEP></end>") +
			unit("<cCIB>FICT0002</cCIB>") + unit("<inscImobFisc>IMOB-3</inscImobFisc><end><CEP>13010003</CEP></end>")},
			"Inf. Imóvel - CIB: FICT0002 | Inf. Imóvel - CEP: 13.010-002, 13.010-003 | Insc. Imob.: IMOB-1, IMOB-3"},
		{"the event", info{serv: "<atvEvento><idAtvEvt>EVT-031</idAtvEvt></atvEvento>"}, "Cod. Evt.: EVT-031"},
		{"the technical document", info{infoCompl: "<idDocTec>ART-5501</idDocTec>"}, "Doc. Tec.: ART-5501"},
		{"the order", info{infoCompl: "<xPed>PED-7710</xPed>"}, "Núm. Ped.: PED-7710"},
		{"the items of the order", info{infoCompl: "<gItemPed><xItemPed>10</xItemPed><xItemPed> </xItemPed><xItemPed>20</xItemPed></gItemPed>"}, "Item Ped.: 10, 20"},
		{"the text of the city", info{outside: "<xOutInf>Nova</xOutInf>"}, "Inf. A. T. Mun.: Nova"},
		{"the text of the city in the older place", info{infoCompl: "<xOutInf>Antiga</xOutInf>"}, "Inf. A. T. Mun.: Antiga"},
		{"the text of the city in both places", info{outside: "<xOutInf>Nova</xOutInf>", infoCompl: "<xOutInf>Antiga</xOutInf>"}, "Inf. A. T. Mun.: Nova"},
		{"the text of the city in the older place and a blank one", info{outside: "<xOutInf> </xOutInf>", infoCompl: "<xOutInf>Antiga</xOutInf>"}, "Inf. A. T. Mun.: Antiga"},
		{"the first and the last items", info{issuer: "Medição", outside: "<xOutInf>Nova</xOutInf>"}, "Inf. Cont.: Medição | Inf. A. T. Mun.: Nova"},
		{"every item", everyItem.with("Medição única", ""), "Inf. Cont.: Medição única | " + othersText},
		{"no item", info{}, ""},
		{"blank items", info{issuer: " \n", subst: "<chSubstda> </chSubstda>", serv: "<obra><cObra> </cObra></obra>", units: unit("<cCIB> </cCIB>"),
			infoCompl: "<docRef>\u200b</docRef><gItemPed><xItemPed> </xItemPed></gItemPed>"}, ""},
	} {
		t.Run("should compose "+tc.name+" (C11, C20)", func(t *testing.T) {
			t.Parallel()
			got := tc.info.composed(t, noLimit)
			assert.Equal(t, tc.want, got.Text)
			assert.Equal(t, noTotals, got.Totals)
		})
	}
}

func TestComplementary_ApproximateTaxes(t *testing.T) {
	t.Parallel()
	const (
		label       = "Totais Aproximados dos Tributos cfe. Lei nº 12.741/2012: "
		amounts     = "<vTotTrib><vTotTribFed>1345.60</vTotTribFed><vTotTribEst>0</vTotTribEst><vTotTribMun>368.29</vTotTribMun></vTotTrib>"
		percentages = "<pTotTrib><pTotTribFed>13.45</pTotTribFed><pTotTribEst>0.5</pTotTribEst><pTotTribMun>2</pTotTribMun></pTotTrib>"
		simples     = "<pTotTribSN>6</pTotTribSN>"
		none        = "<indTotTrib>0</indTotTrib>"

		inAmounts     = label + "Federais: R$ 1.345,60 ; Estaduais: R$ 0,00 ; Municipais: R$ 368,29"
		inPercentages = label + "Federais: 13,45% ; Estaduais: 0,50% ; Municipais: 2,00%"
	)
	for name, tc := range map[string]struct{ totals, want string }{
		"amounts":                       {amounts, inAmounts},
		"percentages":                   {percentages, inPercentages},
		"the rate of the Simples":       {simples, "Alíquota no Simples Nacional: 6,00%"},
		"the choice of not informing":   {none, noTotals},
		"nothing":                       {"", noTotals},
		"every form":                    {none + simples + percentages + amounts, inAmounts},
		"percentages and the Simples":   {simples + percentages, inPercentages},
		"the Simples and not informing": {none + simples, "Alíquota no Simples Nacional: 6,00%"},
		"empty amounts and percentages": {"<vTotTrib><vTotTribFed> </vTotTribFed></vTotTrib>" + percentages, inPercentages},
		"an amount without one sphere":  {"<vTotTrib><vTotTribFed>1.5</vTotTribFed><vTotTribMun>2</vTotTribMun></vTotTrib>", label + "Federais: R$ 1,50 ; Estaduais: - ; Municipais: R$ 2,00"},
		"a percentage of one sphere":    {"<pTotTrib><pTotTribMun>2</pTotTribMun></pTotTrib>", label + "Federais: - ; Estaduais: - ; Municipais: 2,00%"},
	} {
		t.Run("should compose the line of the taxes from "+name+" (C3, C11, C20)", func(t *testing.T) {
			t.Parallel()
			got := info{totals: tc.totals}.composed(t, noLimit)
			assert.Equal(t, tc.want, got.Totals)
			assert.Equal(t, 1, got.TotalsLines)
			assert.Empty(t, got.Text)
		})
	}

	t.Run("should take the invoice without the group (C20)", func(t *testing.T) {
		t.Parallel()
		got, err := danfse.ComposeInfo([]byte(withoutGroup(t, info{}.invoice(t), "totTrib")), noLimit)
		require.NoError(t, err)
		assert.Equal(t, noTotals, got.Totals)
	})
}

const (
	largestTotals = "<vTotTrib><vTotTribFed>999999999999999.99</vTotTribFed><vTotTribEst>999999999999999.99</vTotTribEst><vTotTribMun>999999999999999.99</vTotTribMun></vTotTrib>"
	largestText   = "Totais Aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: R$ 999.999.999.999.999,99 ; Estaduais: R$ 999.999.999.999.999,99 ; Municipais: R$ 999.999.999.999.999,99"
)

func TestComplementary_Cuts(t *testing.T) {
	t.Parallel()
	const label = "Inf. Cont.: "
	chars := utf8.RuneCountInString
	long := strings.Repeat("Medição", 300)
	// ofChars has no blank, so that every cut has a single right place.
	ofChars := func(n int) string { return string([]rune(long)[:n]) }

	t.Run("should keep whole a text of 2,000 characters and cut one of 2,001 (C4, C20)", func(t *testing.T) {
		t.Parallel()
		most := 2000 - chars(label+" | "+othersText)
		whole := everyItem.with(ofChars(most), "").composed(t, noLimit)
		assert.Equal(t, label+ofChars(most)+" | "+othersText, whole.Text)
		assert.Equal(t, 2000, chars(whole.Text))

		cut := everyItem.with(ofChars(most+1), "").composed(t, noLimit)
		assert.Equal(t, label+ofChars(most-3)+"... | "+othersText, cut.Text)
		assert.Equal(t, 2000, chars(cut.Text))
	})

	for _, lines := range []int{8, fullRoom, noLimit} {
		for name, totals := range map[string][2]string{"no": {"", noTotals}, "the largest": {largestTotals, largestText}} {
			t.Run(fmt.Sprintf("should cut only the text of the issuer, of 2,000 characters, in %d lines with %s amounts of taxes (C3, C20)", lines, name), func(t *testing.T) {
				t.Parallel()
				got := everyItem.with(ofChars(2000), totals[0]).composed(t, lines)
				kept, whole := strings.CutSuffix(got.Text, "... | "+othersText)
				require.True(t, whole, got.Text)
				kept, whole = strings.CutPrefix(kept, label)
				require.True(t, whole, got.Text)
				assert.True(t, strings.HasPrefix(long, kept))
				assert.LessOrEqual(t, got.TextLines+got.TotalsLines, lines)
				assert.Equal(t, totals[1], got.Totals)
				assert.Equal(t, 1, got.TotalsLines, "the largest amounts of the layout still take one line")

				// What was kept is all that fits: one more character is cut again.
				issuer := func(n int) string { return ofChars(n) + "..." }
				n := chars(kept)
				assert.Equal(t, got.Text, everyItem.with(issuer(n), totals[0]).composed(t, lines).Text)
				assert.NotContains(t, everyItem.with(issuer(n+1), totals[0]).composed(t, lines).Text, issuer(n+1))
			})
		}
	}

	t.Run("should not leave a blank before the ellipsis (C20)", func(t *testing.T) {
		t.Parallel()
		// The cut falls on the blank, after what fits with the ellipsis.
		text := ofChars(2000-chars(label)-4) + " " + strings.Repeat("z", 50)
		assert.Equal(t, label+ofChars(2000-chars(label)-4)+"...", info{issuer: text}.composed(t, noLimit).Text)
	})

	t.Run("should still fit when a longer text of the issuer would take fewer lines", func(t *testing.T) {
		t.Parallel()
		// Digits that fit in a line go whole to the one after the label. With a few
		// more they are broken instead, start beside the label and take fewer lines.
		const lines = 3
		digits := strings.Repeat("8", 280)
		got := info{issuer: digits, infoCompl: "<docRef>5</docRef>"}.composed(t, lines)
		assert.LessOrEqual(t, got.TextLines+got.TotalsLines, lines)
		assert.Equal(t, 1, got.TotalsLines)
		assert.Equal(t, noTotals, got.Totals)

		kept, whole := strings.CutSuffix(got.Text, "... | Doc. Ref.: 5")
		require.True(t, whole, got.Text)
		kept, whole = strings.CutPrefix(kept, label)
		require.True(t, whole, got.Text)
		assert.NotEmpty(t, kept)
		assert.True(t, strings.HasPrefix(digits, kept), got.Text)
	})

	orderItems := func(size int) (string, string) {
		var group, shown []string
		for i := range 99 {
			item := fmt.Sprintf("%0*d", size, i+1)
			group, shown = append(group, "<xItemPed>"+item+"</xItemPed>"), append(shown, item)
		}
		return "<gItemPed>" + strings.Join(group, "") + "</gItemPed>", "Item Ped.: " + strings.Join(shown, ", ")
	}
	t.Run("should print 99 items of the order, with and without the text of the issuer (C20)", func(t *testing.T) {
		t.Parallel()
		group, shown := orderItems(6)
		assert.Equal(t, shown, info{infoCompl: group}.composed(t, fullRoom).Text)
		assert.Equal(t, label+"Medição | "+shown, info{infoCompl: group, issuer: "Medição"}.composed(t, fullRoom).Text)
		got := info{infoCompl: group, issuer: ofChars(1900)}.composed(t, fullRoom)
		assert.True(t, strings.HasSuffix(got.Text, "... | "+shown), got.Text)
		assert.Equal(t, 2000, chars(got.Text))
	})

	t.Run("should leave the text of the issuer out and cut the end when the other items do not fit (C17, C20)", func(t *testing.T) {
		t.Parallel()
		group, shown := orderItems(60)
		for _, lines := range []int{8, fullRoom} {
			for _, issuer := range []string{"", "Medição"} {
				got := info{infoCompl: group, issuer: issuer, totals: largestTotals}.composed(t, lines)
				kept, cut := strings.CutSuffix(got.Text, "...")
				require.True(t, cut, got.Text)
				assert.True(t, strings.HasPrefix(shown, kept), got.Text)
				assert.LessOrEqual(t, chars(got.Text), 2000)
				assert.LessOrEqual(t, got.TextLines+1, lines)
				assert.Equal(t, largestText, got.Totals)
			}
		}
		got := info{infoCompl: group}.composed(t, noLimit)
		assert.Equal(t, shown[:1997]+"...", got.Text)
	})

	const order = "Núm. Ped.: "
	// ordered has only the order, which prints as a text of n characters.
	ordered := func(n int, issuer string) info {
		return info{infoCompl: "<xPed>" + ofChars(n-chars(order)) + "</xPed>", issuer: issuer}
	}
	printed := func(n int) string { return order + ofChars(n-chars(order)) }

	for _, tc := range []struct {
		others        int // characters of the other items
		with, without string
	}{
		{1981, label + "M... | " + printed(1981), printed(1981)},
		{1982, label + "... | " + printed(1982), printed(1982)},
		{1983, printed(1983) + "...", printed(1983)},
		{1997, printed(1997) + "...", printed(1997)},
		{1998, printed(1997) + "...", printed(1998)},
		{2000, printed(1997) + "...", printed(2000)},
		{2001, printed(1997) + "...", printed(1997) + "..."},
	} {
		t.Run(fmt.Sprintf("should tell that the text of the issuer was cut beside other items of %d characters (C20)", tc.others), func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.with, ordered(tc.others, "Medição").composed(t, noLimit).Text)
			assert.Equal(t, tc.without, ordered(tc.others, "").composed(t, noLimit).Text, "nothing was cut from an invoice without that text")
		})
	}

	// The room is of 3 lines, far from the 2,000 characters.
	const room = 3
	t.Run("should keep the label of the issuer when only the ellipsis fits in the last line (C17, C20)", func(t *testing.T) {
		t.Parallel()
		most := mostThatFits(t, room, func(n int) info { return ordered(n, "...") })
		got := ordered(most, "Medição").composed(t, room+1)
		assert.Equal(t, label+"... | "+printed(most), got.Text)
		assert.Equal(t, room, got.TextLines)
	})

	t.Run("should end with the ellipsis the other items that fill the last line (C17, C20)", func(t *testing.T) {
		t.Parallel()
		most := mostThatFits(t, room, func(n int) info { return ordered(n, "") })
		require.Less(t, most, 1000)

		// Any three letters of the text are wider than the ellipsis.
		assert.Equal(t, printed(most-3)+"...", ordered(most-3, "Medição").composed(t, room+1).Text, "nothing else to cut")

		got := ordered(most, "Medição").composed(t, room+1)
		kept, cut := strings.CutSuffix(got.Text, "...")
		require.True(t, cut, got.Text)
		assert.Equal(t, printed(chars(kept)), kept)
		assert.Less(t, chars(kept), most)
		assert.Equal(t, room, got.TextLines)
		oneMore := info{infoCompl: "<xPed>" + ofChars(chars(kept)-chars(order)+1) + "...</xPed>"}
		assert.Equal(t, room+1, oneMore.composed(t, noLimit).TextLines, "one more character does not fit")

		assert.Equal(t, printed(most), ordered(most, "").composed(t, room+1).Text, "nothing was cut from an invoice without that text")
	})
}

// mostThatFits returns the most characters whose text takes the given lines.
func mostThatFits(t *testing.T, lines int, of func(chars int) info) int {
	t.Helper()
	const least = 100
	most := least + sort.Search(1900, func(n int) bool { return of(least+n+1).composed(t, noLimit).TextLines > lines })
	require.Equal(t, lines, of(most).composed(t, noLimit).TextLines)
	return most
}

func TestComplementary_NoRoom(t *testing.T) {
	t.Parallel()
	const reference = "Doc. Ref.: Contrato 58"
	for _, issuer := range []string{"", "Medição"} {
		of := info{infoCompl: "<docRef>Contrato 58</docRef>", issuer: issuer}
		for lines := range 2 {
			t.Run(fmt.Sprintf("should leave only the taxes in %d lines, with %q from the issuer (C17, C20)", lines, issuer), func(t *testing.T) {
				t.Parallel()
				assert.Equal(t, danfse.ComposedInfo{Totals: noTotals, TotalsLines: 1}, of.composed(t, lines))
			})
		}
		t.Run(fmt.Sprintf("should print the items in the line above the taxes in 2 lines, with %q from the issuer (C17, C20)", issuer), func(t *testing.T) {
			t.Parallel()
			want := reference
			if issuer != "" {
				want = "Inf. Cont.: " + issuer + " | " + reference
			}
			assert.Equal(t, danfse.ComposedInfo{Text: want, TextLines: 1, Totals: noTotals, TotalsLines: 1}, of.composed(t, 2))
		})
	}
}

// infoLines returns the lines printed from top on, without the white space, for a
// text to compare the same wherever its lines end.
func infoLines(t *testing.T, words []palavra, top, end float64) []string {
	t.Helper()
	return textLines(t, words, top, end, 20.40+0.01)
}

// textLines does it for a text whose lines end before limit. Every line starts
// where the paragraph does, with no blank before its first word.
func textLines(t *testing.T, words []palavra, top, end, limit float64) []string {
	t.Helper()
	var lines []string
	for y := top; y+infoStep <= end+0.01; y += infoStep {
		line := wordsBetween(words, y-infoStep/2, y+infoStep/2)
		if len(line) == 0 {
			break
		}
		text := ""
		for _, word := range line {
			assert.InDelta(t, y, capitalsTop(word), 0.05, word.texto)
			text += word.texto
		}
		assert.InDelta(t, 0.40, line[0].xMin, 0.05, text)
		assert.LessOrEqual(t, line[len(line)-1].xMax, limit, text)
		lines = append(lines, text)
	}
	return lines
}

// assertWholeWords checks that text is printed whole in that many lines from top on,
// none of its words broken between two of them.
func assertWholeWords(t *testing.T, words []palavra, top float64, lines int, text string) {
	t.Helper()
	var printed []string
	for i := range lines {
		y := top + float64(i)*infoStep
		line := texts(wordsBetween(words, y-infoStep/2, y+infoStep/2))
		require.NotEmpty(t, line, "line %d", i+1)
		printed = append(printed, line...)
	}
	assert.Equal(t, strings.Fields(text), printed)
}

func withoutBlanks(text string) string { return strings.Join(strings.Fields(text), "") }

func TestComplementary_Page(t *testing.T) {
	t.Parallel()
	const titleTop, textTop, receiptTop = 24.25, 24.65, 28.14

	t.Run("should print the title, the items and under them the taxes, all where the model has them (C16, C20)", func(t *testing.T) {
		t.Parallel()
		pdf := rendered(t, everyItem.with("Medição única", "").invoice(t))
		words := wordsOf(t, pdf)
		assertTextAt(t, words, infoTitle, 0.40, titleTop+0.07, 20.70)
		lines := infoLines(t, words, textTop, receiptTop)
		require.Greater(t, len(lines), 2)
		assert.Equal(t, withoutBlanks("Inf. Cont.: Medição única | "+othersText), strings.Join(lines[:len(lines)-1], ""))
		assert.Equal(t, withoutBlanks(noTotals), lines[len(lines)-1])
		assertNoOverlap(t, words)

		styles := printedStyles(t, pdf)
		assert.Equal(t, textStyle{"21", "#000000", true}, styles[infoTitle])
		assert.Equal(t, textStyle{"21", "#000000", false}, styles[noTotals])
	})

	t.Run("should print the taxes in the first line without any item (C20)", func(t *testing.T) {
		t.Parallel()
		words := pdfWords(t, []byte(info{}.invoice(t)))
		assert.Equal(t, []string{withoutBlanks(noTotals)}, infoLines(t, words, textTop, receiptTop))
	})

	// No accepted amount makes the line of the taxes break, so the one of two lines
	// has a text in the place of an amount.
	const wide = "um texto no lugar do valor que ocupa a maior parte da linha dos totais e a faz quebrar"
	for name, totals := range map[string]struct {
		change func(*danfse.NFSe)
		text   string
		lines  int
	}{
		"one line": {nil, largestText, 1},
		"two lines": {func(nfse *danfse.NFSe) { nfse.InfNFSe.DPS.InfDPS.Valores.Trib.TotTrib.VTotTrib.VTotTribEst = wide },
			strings.Replace(largestText, "Estaduais: R$ 999.999.999.999.999,99", "Estaduais: "+wide, 1), 2},
	} {
		t.Run("should keep "+name+" of taxes whole above the receipt on the fullest page (C17, C20)", func(t *testing.T) {
			t.Parallel()
			long := strings.Repeat("medição da obra aceita ", 100)
			invoice := comXDescServ([]byte(everyItem.with(long, largestTotals).invoice(t)), strings.Repeat("Reforma do pavilhão ", 90))
			pdf, err := danfse.RenderChanged(invoice, danfse.PageChange{Checked: totals.change})
			require.NoError(t, err)
			words := wordsOf(t, pdf)
			const down = 7 * infoStep
			assertTextAt(t, words, infoTitle, 0.40, titleTop+down+0.07, 20.70)
			lines := infoLines(t, words, textTop+down, receiptTop)
			require.Len(t, lines, 8, "every line of the block")
			text := strings.Join(lines[:8-totals.lines], "")
			assert.True(t, strings.HasPrefix(text, "Inf.Cont.:mediçãodaobra"), text)
			assert.True(t, strings.HasSuffix(text, "...|"+withoutBlanks(othersText)), text)
			assert.Equal(t, withoutBlanks(totals.text), strings.Join(lines[8-totals.lines:], ""))
			for _, word := range wordsBetween(words, textTop+down, receiptTop) {
				assert.LessOrEqual(t, word.yMax, receiptTop+0.02, "%q is on the receipt", word.texto)
			}
			assertTextAt(t, words, "DATA CIENTIFICAÇÃO", 0.40, receiptTop+0.07, 5.41)
			assertNoOverlap(t, words)
		})
	}

	t.Run("should print the ellipsis at the end of the last line when the other items fill the block (C17, C20)", func(t *testing.T) {
		t.Parallel()
		order := func(n int) info {
			return info{infoCompl: "<xPed>" + string([]rune(strings.Repeat("Medição", 300))[:n]) + "</xPed>"}
		}
		full := order(mostThatFits(t, 7, order))
		full.issuer = "Medição"
		words := pdfWords(t, comXDescServ([]byte(full.invoice(t)), strings.Repeat("Reforma do pavilhão ", 90)))
		lines := infoLines(t, words, textTop+7*infoStep, receiptTop)
		require.Len(t, lines, 8, "every line of the block")
		assert.True(t, strings.HasPrefix(lines[0], "Núm.Ped.:Medição"), lines[0])
		assert.True(t, strings.HasSuffix(lines[6], "..."), lines[6])
		assert.Equal(t, withoutBlanks(noTotals), lines[7])
		assertNoOverlap(t, words)
	})

	t.Run("should use the room of the receipt when it leaves (C17, C20)", func(t *testing.T) {
		t.Parallel()
		// Only the widest letters fill the 26 lines left before 2,000 characters.
		invoice := info{issuer: strings.Repeat("W", 1990), totals: largestTotals}.invoice(t)
		pdf, err := danfse.RenderChanged([]byte(invoice), danfse.PageChange{MinComplementaryLines: 100})
		require.NoError(t, err)
		words := wordsOf(t, pdf)
		const up = 0.65 + 0.66 + 0.64 // the addresses of three parties
		lines := infoLines(t, words, textTop-up, danfse.BorderBottom)
		require.Greater(t, len(lines), 2)
		assert.Equal(t, withoutBlanks(largestText), lines[len(lines)-1])
		text := strings.Join(lines[:len(lines)-1], "")
		assert.Equal(t, "Inf.Cont.:"+strings.Repeat("W", 1985)+"...", text)
		for _, word := range words {
			assert.LessOrEqual(t, word.yMax, receiptTop+0.67+0.02, word.texto)
			assert.NotEqual(t, "CIENTIFICAÇÃO", word.texto)
		}
		assertNoOverlap(t, words)
	})
}

func TestReceipt(t *testing.T) {
	t.Parallel()
	const top, fixtureKey = 28.14, "42054072298765432000198000000000120726120001273510"
	labels := map[string][2]float64{
		"DATA CIENTIFICAÇÃO": {0.40, 5.41}, "IDENTIFICAÇÃO E ASSINATURA": {5.51, 10.51}, "Nº NFS-e / CHAVE NFS-e": {10.61, 20.70},
	}

	t.Run("should print the labels of the model and the number with the key (C16, C24)", func(t *testing.T) {
		t.Parallel()
		pdf := rendered(t, fixture(t, "nfse_v102_padrao.xml"))
		words, styles := wordsOf(t, pdf), printedStyles(t, pdf)
		for label, x := range labels {
			assertTextAt(t, words, label, x[0], top+0.07, x[1])
			assert.Equal(t, textStyle{"18", "#000000", true}, styles[label], label)
		}
		value := "1207 / " + fixtureKey
		assertTextAt(t, words, value, 10.61, top+0.37, 20.70)
		assert.Equal(t, textStyle{"21", "#000000", false}, styles[value])
		assert.Len(t, wordsBetween(words, top, danfse.BorderBottom), 13, "nothing else is in the receipt")
	})

	for name, tc := range map[string]struct{ number, key, shown string }{
		"of digits": {"8888888888888", fixtureKey, "8888888888888 / " + fixtureKey},
		"of the widest CNPJ": {"8888888888888", "420540722WWWWWWWWWWWW98000000000120726120001273510",
			"8888888888888 / 420540722WWWWWWWWWWWW98000000000120726120001273510"},
	} {
		t.Run("should print whole a number of 13 digits and a key "+name+" (C24)", func(t *testing.T) {
			t.Parallel()
			invoice := strings.Replace(fixture(t, "nfse_v102_padrao.xml"), "NFS"+fixtureKey, "NFS"+tc.key, 1)
			require.Contains(t, invoice, tc.key)
			invoice = replaced(t, invoice, "<nNFSe>1207</nNFSe>", "<nNFSe>"+tc.number+"</nNFSe>")
			words := pdfWords(t, []byte(invoice))
			assertTextAt(t, words, tc.shown, 10.61, top+0.37, 20.70)
		})
	}

	t.Run("should keep in the box a key whose other letters are also the widest (C16)", func(t *testing.T) {
		t.Parallel()
		key := "420540722WWWWWWWWWWWW980000000001207261200012WWWW0"
		require.Len(t, key, 50)
		invoice := replaced(t, fixture(t, "nfse_v102_padrao.xml"), "NFS"+fixtureKey, "NFS"+key)
		invoice = replaced(t, invoice, "<nNFSe>1207</nNFSe>", "<nNFSe>8888888888888</nNFSe>")
		words := pdfWords(t, []byte(invoice))
		got, cell := identificationField{x: 10.61, limit: 20.70}.textAt(words, top+0.37)
		require.NotEmpty(t, cell)
		kept, cut := strings.CutSuffix(got, "...")
		require.True(t, cut, got)
		assert.True(t, strings.HasPrefix("8888888888888 / "+key, kept), got)
		assert.LessOrEqual(t, cell[len(cell)-1].xMax, 20.70, got)
	})
}
