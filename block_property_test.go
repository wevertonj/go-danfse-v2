package danfse_test

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wevertonj/go-danfse-v2"
)

// The recipient of nfse_v102_especial.xml is the acquirer, which leaves one line
// in the place of its block and moves up everything below by 1.63 cm.
const (
	propertyTop    = 15.10 - 1.63
	leaseTop       = 15.75 - 1.63
	unitsTop       = 16.40 - 1.63
	leaseRowHeight = 0.65
	unitsRowHeight = 0.65
	propertyTitle  = "IMÓVEIS OBJETO DA OPERAÇÃO"
)

type propertyCell struct {
	x, limit float64
	label    string
	shown    string // what nfse_v102_especial.xml has there
}

var (
	propertyCells = []propertyCell{
		{5.41, 15.62, "Código IBGE / Município / Sigla UF", "4113700 / Londrina / PR"},
		{15.62, 20.60, "Data de Vencimento Original", "20/12/2026"},
	}
	leaseCells = []propertyCell{
		{0.40, 5.41, "Percentual de Copropriedade", "50,00%"},
		{5.41, 10.51, "Valor Total da Operação com Bem Imóvel", "R$ 12.000,00"},
		{10.51, 15.62, "Valor Total do Desconto Incondicionado", "R$ 400,00"},
		{15.62, 20.60, "Valor Total do Desconto Condicionado", "R$ 200,00"},
	}
)

const (
	leaseCode  = "<cMun>4113700</cMun>"
	leaseShare = "<pCopropriedade>50.00</pCopropriedade>"
	leaseTotal = "<vTotOper>12000.00</vTotOper>"
	leaseDate  = "<dVencOrig>2026-12-20</dVencOrig>"
	fullLease  = "<gLocacao>" + leaseShare + leaseTotal + "<vDescIncondTot>400.00</vDescIncondTot><vDescCondTot>200.00</vDescCondTot>" + leaseDate + "</gLocacao>"
	oneUnit    = "<gUnidImob><inscImobFisc>IMOB-1</inscImobFisc><cCIB>FICT0001</cCIB></gUnidImob>"
)

// propertyInvoice is the fixture with another content in the real estate group,
// and without the other lists, which would take the room of a long one.
func propertyInvoice(t *testing.T, content string) string {
	t.Helper()
	invoice := withGroup(t, fixture(t, "nfse_v102_especial.xml"), "imovel", content)
	return withoutGroup(t, withoutGroup(t, invoice, "bensMoveis"), "condominios")
}

// propertyShown is what the block has to print. The rows without values are out.
type propertyShown struct {
	place, date string
	lease       []string
	units       [][2]string // location and registration of each line
}

// assertProperty checks every text of the block, that it has nothing else, and
// that the next one starts right below it.
func assertProperty(t *testing.T, pdf []byte, want propertyShown) {
	t.Helper()
	words := wordsOf(t, pdf)
	assertTextAt(t, words, propertyTitle, 0.40, propertyTop+0.07, 5.41)
	count := len(strings.Fields(propertyTitle))
	assertCells := func(top float64, cells []propertyCell, values []string) {
		require.Len(t, values, len(cells))
		for i, cell := range cells {
			assertTextAt(t, words, cell.label, cell.x, top+0.07, cell.limit)
			assertTextAt(t, words, values[i], cell.x, top+0.37, cell.limit)
			count += len(strings.Fields(cell.label)) + len(strings.Fields(values[i]))
		}
	}
	assertCells(propertyTop, propertyCells, []string{want.place, want.date})
	end := leaseTop
	if want.lease != nil {
		assertCells(end, leaseCells, want.lease)
		end += leaseRowHeight
	}
	if want.units != nil {
		for column, cell := range []propertyCell{
			{0.40, 15.62, "CIB(s) / Endereço(s)", ""}, {15.62, 20.60, "Inscrição(ões) Imobiliária(s)", ""},
		} {
			assertTextAt(t, words, cell.label, cell.x, end+0.07, cell.limit)
			count += len(strings.Fields(cell.label))
			for line, unit := range want.units {
				assertTextAt(t, words, unit[column], cell.x, end+0.37+float64(line)*descriptionStep, cell.limit)
				count += len(strings.Fields(unit[column]))
			}
		}
		end += unitsRowHeight + float64(len(want.units)-1)*descriptionStep
	}
	assert.Len(t, wordsBetween(words, propertyTop, end), count, "nothing else is in the block")
	assertNoOverlap(t, words)

	lines, _ := drawnLineTops(t, drawingOf(t, pdf))
	for _, top := range []float64{propertyTop, end} {
		assert.True(t, slices.ContainsFunc(lines, func(line float64) bool { return math.Abs(line-top) < 0.01 }), "no line at %.2f in %v", top, lines)
	}
	assertSinglePage(t, pdf)
}

var fixtureLease = []string{"50,00%", "R$ 12.000,00", "R$ 400,00", "R$ 200,00"}

// numberedUnits returns units with a CIB in the odd positions and an address in
// the even ones, and what each of them prints.
func numberedUnits(count int) (elements string, shown [][2]string) {
	var out strings.Builder
	for i := 1; i <= count; i++ {
		location := fmt.Sprintf("<cCIB>FICT%04d</cCIB>", i)
		text := fmt.Sprintf("FICT%04d", i)
		if i%2 == 0 {
			location = fmt.Sprintf("<end><CEP>86010000</CEP><xLgr>Rua Inventada</xLgr><nro>%d</nro><xBairro>Centro</xBairro></end>", i)
			text = fmt.Sprintf("Rua Inventada, %d, Centro, CEP 86.010-000", i)
		}
		fmt.Fprintf(&out, "<gUnidImob><inscImobFisc>IMOB-%d</inscImobFisc>%s</gUnidImob>", i, location)
		shown = append(shown, [2]string{text, fmt.Sprintf("IMOB-%d", i)})
	}
	return out.String(), shown
}

var more = [2]string{"(...)", "(...)"}

func TestProperty_Positions(t *testing.T) {
	t.Parallel()
	pdf := rendered(t, fixture(t, "nfse_v102_especial.xml"))

	t.Run("should print every field of the fixture as in the model (C16, C22)", func(t *testing.T) {
		assertProperty(t, pdf, propertyShown{
			place: propertyCells[0].shown, date: propertyCells[1].shown, lease: fixtureLease,
			units: [][2]string{
				{"FICT0301", "IMOB-0301-9"},
				{"AVENIDA DOS CAFEZAIS IMAGINARIOS, 2050, SALA 302, CENTRO HISTORICO FICTICIO, CEP 86.010-000", "-"},
			},
		})
	})

	t.Run("should print title, labels and values in their styles (C16, C24)", func(t *testing.T) {
		styles := printedStyles(t, pdf)
		assert.Equal(t, textStyle{"21", "#000000", true}, styles[propertyTitle])
		for _, cell := range append(slices.Clone(propertyCells), leaseCells...) {
			assert.Equal(t, textStyle{"18", "#000000", true}, styles[cell.label], cell.label)
			assert.Equal(t, textStyle{"21", "#000000", false}, styles[cell.shown], cell.shown)
		}
		for text, style := range map[string]textStyle{
			"CIB(s) / Endereço(s)": {"18", "#000000", true}, "Inscrição(ões) Imobiliária(s)": {"18", "#000000", true},
			"FICT0301": {"21", "#000000", false}, "IMOB-0301-9": {"21", "#000000", false},
		} {
			assert.Equal(t, style, styles[text], text)
		}
	})

	t.Run("should shade the title alone (C16)", func(t *testing.T) {
		end := unitsTop + unitsRowHeight + descriptionStep
		var found [][4]float64
		for _, area := range drawnAreas(t, drawingOf(t, pdf)) {
			if bottom := area[1]; bottom > propertyTop+0.01 && bottom < end+0.01 {
				found = append(found, area)
			}
		}
		assertAreas(t, [][4]float64{{0.30, leaseTop, 5.09, 0.65}}, found)
	})
}

func TestProperty_Units(t *testing.T) {
	t.Parallel()
	for _, count := range []int{1, 2, 4, 5, 6, 7, 99} {
		elements, shown := numberedUnits(count)
		if count > 5 {
			shown = append(shown[:5:5], more)
		}
		t.Run(fmt.Sprintf("should print a line for each of %d units, five at most (C22)", count), func(t *testing.T) {
			t.Parallel()
			assertProperty(t, rendered(t, propertyInvoice(t, leaseCode+fullLease+elements)),
				propertyShown{"4113700 / Londrina / PR", "20/12/2026", fixtureLease, shown})
		})
	}

	const address = "<end><CEP>86010000</CEP><xLgr>Rua A</xLgr><nro>1</nro><xCpl>Sala 2</xCpl><xBairro>Centro</xBairro></end>"
	const full = "Rua A, 1, Sala 2, Centro, CEP 86.010-000"
	unit := func(content string) string { return "<gUnidImob>" + content + "</gUnidImob>" }
	first := unit("<inscImobFisc>IMOB-1</inscImobFisc><cCIB>FICT0001</cCIB>")
	last := unit("<inscImobFisc>IMOB-3</inscImobFisc><cCIB>FICT0003</cCIB>")
	for name, tc := range map[string]struct {
		content string
		shown   [2]string
	}{
		"no registration":              {"<cCIB>FICT0002</cCIB>", [2]string{"FICT0002", "-"}},
		"a blank registration":         {"<inscImobFisc> \u200b</inscImobFisc><cCIB>FICT0002</cCIB>", [2]string{"FICT0002", "-"}},
		"an address alone":             {address, [2]string{full, "-"}},
		"a CIB and an address":         {"<inscImobFisc>IMOB-2</inscImobFisc><cCIB>FICT0002</cCIB>" + address, [2]string{"FICT0002", "IMOB-2"}},
		"a blank CIB and an address":   {"<cCIB> \n</cCIB>" + address, [2]string{full, "-"}},
		"a registration alone":         {"<inscImobFisc>IMOB-2</inscImobFisc>", [2]string{"-", "IMOB-2"}},
		"an empty address":             {"<inscImobFisc>IMOB-2</inscImobFisc><end/>", [2]string{"-", "IMOB-2"}},
		"nothing":                      {"", [2]string{"-", "-"}},
		"an address without the rest":  {"<end><CEP>86010000</CEP></end>", [2]string{"CEP 86.010-000", "-"}},
		"an address without its CEP":   {"<end><xLgr>Rua A</xLgr><xBairro>Centro</xBairro></end>", [2]string{"Rua A, Centro", "-"}},
		"a CEP that is not of a place": {"<end><CEP>8601</CEP><xLgr>Rua A</xLgr></end>", [2]string{"Rua A, CEP 8601", "-"}},
	} {
		t.Run("should keep each registration beside its unit when the second one has "+name+" (C11, C22)", func(t *testing.T) {
			t.Parallel()
			assertProperty(t, rendered(t, propertyInvoice(t, leaseCode+fullLease+first+unit(tc.content)+last)),
				propertyShown{"4113700 / Londrina / PR", "20/12/2026", fixtureLease,
					[][2]string{{"FICT0001", "IMOB-1"}, tc.shown, {"FICT0003", "IMOB-3"}}})
		})
	}
}

func TestProperty_Rows(t *testing.T) {
	t.Parallel()
	const city = "4113700 / Londrina / PR"
	unit := [][2]string{{"FICT0001", "IMOB-1"}}
	dashes := func(count int) (lines [][2]string) { return slices.Repeat([][2]string{{"-", "-"}}, count) }
	blank := "<gUnidImob><inscImobFisc> </inscImobFisc><end><nro>\u200b</nro></end></gUnidImob>"
	for name, tc := range map[string]struct {
		content string
		shown   propertyShown
	}{
		"no lease":                     {leaseCode + oneUnit, propertyShown{city, "-", nil, unit}},
		"an empty lease":               {leaseCode + "<gLocacao/>" + oneUnit, propertyShown{city, "-", nil, unit}},
		"a lease of blanks":            {leaseCode + "<gLocacao><vTotOper> </vTotOper></gLocacao>" + oneUnit, propertyShown{city, "-", nil, unit}},
		"a lease with only its date":   {leaseCode + "<gLocacao>" + leaseDate + "</gLocacao>" + oneUnit, propertyShown{city, "20/12/2026", nil, unit}},
		"a lease with only its share":  {leaseCode + "<gLocacao>" + leaseShare + "</gLocacao>" + oneUnit, propertyShown{city, "-", []string{"50,00%", "-", "-", "-"}, unit}},
		"a lease with only its total":  {leaseCode + "<gLocacao>" + leaseTotal + "</gLocacao>" + oneUnit, propertyShown{city, "-", []string{"-", "R$ 12.000,00", "-", "-"}, unit}},
		"a lease with only a zero":     {leaseCode + "<gLocacao><vDescIncondTot>0.00</vDescIncondTot></gLocacao>" + oneUnit, propertyShown{city, "-", []string{"-", "-", "R$ 0,00", "-"}, unit}},
		"a lease with only a discount": {leaseCode + "<gLocacao><vDescCondTot>1.5</vDescCondTot></gLocacao>" + oneUnit, propertyShown{city, "-", []string{"-", "-", "-", "R$ 1,50"}, unit}},
		"a date in another format":     {leaseCode + "<gLocacao><dVencOrig>20/12/26</dVencOrig></gLocacao>" + oneUnit, propertyShown{city, "20/12/26", nil, unit}},
		"no units":                     {leaseCode + fullLease, propertyShown{city, "20/12/2026", fixtureLease, nil}},
		"units of blanks":              {leaseCode + fullLease + blank + blank, propertyShown{city, "20/12/2026", fixtureLease, nil}},
		"seven units of blanks":        {leaseCode + strings.Repeat(blank, 7), propertyShown{city, "-", nil, nil}},
		"only the sixth unit filled":   {leaseCode + strings.Repeat(blank, 5) + oneUnit, propertyShown{city, "-", nil, append(dashes(5), more)}},
		"only the city":                {leaseCode, propertyShown{city, "-", nil, nil}},
		"only the date":                {"<gLocacao>" + leaseDate + "</gLocacao>", propertyShown{"-", "20/12/2026", nil, nil}},
		"only the lease":               {"<gLocacao>" + leaseShare + "</gLocacao>", propertyShown{"-", "-", []string{"50,00%", "-", "-", "-"}, nil}},
		"only the units":               {oneUnit, propertyShown{"-", "-", nil, unit}},
		"an unknown city of a state":   {"<cMun>4199999</cMun>", propertyShown{"4199999 / PR", "-", nil, nil}},
		"an unknown city":              {"<cMun>9999999</cMun>", propertyShown{"9999999", "-", nil, nil}},
		"a short code of a city":       {"<cMun>411370</cMun>", propertyShown{"411370", "-", nil, nil}},
	} {
		t.Run("should print only the rows that have something with "+name+" (C11, C22)", func(t *testing.T) {
			t.Parallel()
			assertProperty(t, rendered(t, propertyInvoice(t, tc.content)), tc.shown)
		})
	}

	for name, content := range map[string]string{
		"no group": "", "an empty group": "<imovel/>", "nothing but blanks": "<imovel><cMun> </cMun><gLocacao/>" + blank + "</imovel>",
	} {
		t.Run("should leave nothing in the place of the block with "+name+" (C17, C22)", func(t *testing.T) {
			t.Parallel()
			invoice := replaced(t, propertyInvoice(t, ""), "<imovel></imovel>", content)
			pdf := rendered(t, invoice)
			words := wordsOf(t, pdf)
			assert.NotContains(t, joined(words), "IMÓVEIS")
			assert.NotContains(t, joined(words), "Data de Vencimento Original")
			assert.NotContains(t, joined(words), "CIB(s)")
			title, _ := identificationField{x: 0.40, limit: 5.41}.textAt(words, propertyTop+0.07)
			assert.NotEmpty(t, title, "the next block takes its place")
			assertNoOverlap(t, words)
		})
	}
}

func TestProperty_LongTexts(t *testing.T) {
	t.Parallel()
	for name, long := range map[string]string{
		"one word": strings.Repeat("W", 300), "narrow letters": strings.Repeat("il", 300), "many words": strings.Repeat("Abc de ", 60),
	} {
		content := "<cMun>" + long + "</cMun><gLocacao><dVencOrig>" + long + "</dVencOrig></gLocacao>" + oneUnit +
			"<gUnidImob><inscImobFisc>" + long + "</inscImobFisc><end><CEP>86010000</CEP><xLgr>" + long + "</xLgr></end></gUnidImob>" +
			"<gUnidImob><inscImobFisc>IMOB-3</inscImobFisc><end><xLgr>" + long + "</xLgr></end></gUnidImob>"
		t.Run("should cut every text before the next column: "+name+" (C16, C24)", func(t *testing.T) {
			t.Parallel()
			words := wordsOf(t, rendered(t, propertyInvoice(t, content)))
			units := leaseTop + 0.37 // without the row of the lease
			for _, cell := range []struct{ x, top, limit float64 }{
				{5.41, propertyTop + 0.37, 15.62}, {15.62, propertyTop + 0.37, 20.60},
				{0.40, units + descriptionStep, 15.62}, {15.62, units + descriptionStep, 20.60},
				{0.40, units + 2*descriptionStep, 15.62},
			} {
				got, printed := identificationField{x: cell.x, limit: cell.limit}.textAt(words, cell.top)
				require.NotEmpty(t, printed)
				kept, cut := strings.CutSuffix(got, "...")
				assert.True(t, cut, got)
				assert.True(t, strings.HasPrefix(long, kept), got)
				right := printed[len(printed)-1].xMax
				assert.LessOrEqual(t, right, cell.limit-0.10)
				assert.Greater(t, right, cell.limit-0.60, "the column is not used up to its end")
			}
			assertTextAt(t, words, "FICT0001", 0.40, units, 15.62)
			assertTextAt(t, words, "IMOB-3", 15.62, units+2*descriptionStep, 20.60)
			assertNoOverlap(t, words)
		})
	}
}

func TestProperty_RefusedAmounts(t *testing.T) {
	t.Parallel()
	const format = "não é um número decimal; use só algarismos de 0 a 9, com ponto antes das casas decimais (ex.: 1234.56)"
	for name, value := range map[string]string{
		"pCopropriedade": "50,00", "vTotOper": "1e5", "vDescIncondTot": "NaN", "vDescCondTot": "R$ 1",
	} {
		t.Run("should refuse an invalid "+name+" (C10)", func(t *testing.T) {
			t.Parallel()
			cause := format
			if name == "vDescCondTot" {
				cause = "tem espaço ou caractere invisível; remova-o"
			}
			assertRenderRefused(t,
				"pdf: infNFSe/DPS/infDPS/IBSCBS/imovel/gLocacao/"+name+": o valor '"+value+"' "+cause,
				propertyInvoice(t, leaseCode+"<gLocacao><"+name+">"+value+"</"+name+"></gLocacao>"))
		})
	}
}

func TestProperty_LackOfLines(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ units, lines, records int }{
		{6, 6, 5}, {6, 5, 4}, {6, 3, 2}, {6, 2, 1}, {5, 5, 5}, {5, 4, 3}, {2, 2, 2}, {3, 2, 1}, {1, 1, 1}, {99, 4, 3}, {2, 1, 0},
	} {
		t.Run(fmt.Sprintf("should print %d of %d units in %d lines (C17)", tc.records, tc.units, tc.lines), func(t *testing.T) {
			t.Parallel()
			elements, shown := numberedUnits(tc.units)
			shown = shown[:tc.records:tc.records]
			if tc.records < tc.units {
				shown = append(shown, more)
			}
			pdf, err := danfse.RenderChanged([]byte(propertyInvoice(t, leaseCode+elements)), danfse.PageChange{ListLines: tc.lines})
			require.NoError(t, err)
			assertProperty(t, pdf, propertyShown{"4113700 / Londrina / PR", "-", nil, shown})
		})
	}
}

func TestProperty_HugeList(t *testing.T) {
	t.Parallel()
	t.Run("should draw the first five of 10,000 units (C5, C22)", func(t *testing.T) {
		t.Parallel()
		elements, shown := numberedUnits(10_000)
		start := time.Now()
		pdf := rendered(t, propertyInvoice(t, leaseCode+elements))
		assert.Less(t, time.Since(start), 60*time.Second)
		assertProperty(t, pdf, propertyShown{"4113700 / Londrina / PR", "-", nil, append(shown[:5:5], more)})
	})
}
