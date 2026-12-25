package danfse_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// assertNameCut checks a value that has a place: before and after are whole, the
// name between them is the start of long and the text uses its column up to the
// end.
func assertNameCut(t *testing.T, words []palavra, x, top, limit float64, before, long, after string) {
	t.Helper()
	got, cell := identificationField{x: x, limit: limit}.textAt(words, top)
	require.NotEmpty(t, cell, "nothing at %.2f, %.2f", x, top)
	name, whole := strings.CutPrefix(got, before)
	require.True(t, whole, got)
	name, whole = strings.CutSuffix(name, "..."+after)
	require.True(t, whole, got)
	assert.NotEmpty(t, name, got)
	assert.True(t, strings.HasPrefix(long, name), got)
	assert.InDelta(t, x, cell[0].xMin, 0.05, got)
	end := cell[len(cell)-1].xMax
	assert.LessOrEqual(t, end, limit-0.10, got)
	assert.Greater(t, end, limit-0.60, "%s: the column is not used up to its end", got)
}

func TestPlace_LongNames(t *testing.T) {
	t.Parallel()
	for name, long := range longTexts {
		t.Run("should cut only the name of a place in Brazil: "+name+" (C16)", func(t *testing.T) {
			t.Parallel()
			invoice := withParties(t, "<CNPJ>11222333000181</CNPJ><end><endNac><cMun>4199999</cMun><xMun>"+long+"</xMun></endNac></end>")
			invoice = replaced(t, invoice, placeName, "<xLocPrestacao>"+long+"</xLocPrestacao>")
			invoice = replaced(t, invoice, taxElements["xLocIncid"], "<xLocIncid>"+long+"</xLocIncid>")
			invoice = replaced(t, invoice, taxElements["cPaisResult"], "")
			words := pdfWords(t, []byte(invoice))
			for _, party := range partyBlocks {
				assertNameCut(t, words, 10.51, partyCityTop(t, party), 15.62, "", long, " / PR")
			}
			assertNameCut(t, words, 15.62, 12.75+0.37, 20.60, "", long, " / SP / BR")
			assertNameCut(t, words, 10.51, 15.10+0.37, 20.60, "", long, " / SP / BR")
			assertNoOverlap(t, words)
		})

		t.Run("should cut only the name of a place abroad: "+name+" (C13, C16)", func(t *testing.T) {
			t.Parallel()
			invoice := withParties(t, "<NIF>UY-1</NIF><end><endExt><cPais>UY</cPais><cEndPost>11000-A</cEndPost><xCidade>"+long+
				"</xCidade><xEstProvReg>Centro Sur</xEstProvReg></endExt></end>")
			invoice = replaced(t, invoice, placeName, "<xLocPrestacao>"+long+"</xLocPrestacao>")
			invoice = replaced(t, invoice, placeCode, "<cPaisPrestacao>UY</cPaisPrestacao>")
			invoice = replaced(t, invoice, taxElements["xLocIncid"], "<xLocIncid>"+long+"</xLocIncid>")
			invoice = replaced(t, invoice, taxElements["cLocIncid"], "")
			words := pdfWords(t, []byte(invoice))
			for _, party := range partyBlocks {
				assertNameCut(t, words, 10.51, partyCityTop(t, party), 15.62, "", long, " / Centro Sur / UY")
			}
			assertNameCut(t, words, 15.62, 12.75+0.37, 20.60, "", long, " / UY")
			assertNameCut(t, words, 10.51, 15.10+0.37, 20.60, "", long, " / US")
			assertNoOverlap(t, words)
		})
	}

	region := strings.Repeat("Region ", 30)
	for name, tc := range map[string]struct{ city, country, before, long, after string }{
		"the region and keep the country":                      {"Montevideo", "UY", "Montevideo / ", region, " / UY"},
		"the city and the region and keep the country":         {strings.Repeat("Montevideo ", 30), "UY", "", strings.Repeat("Montevideo ", 30), " / ... / UY"},
		"the region of an address without a city":              {"", "UY", "", region, " / UY"},
		"the region of an address without a country":           {"Montevideo", "", "Montevideo / ", region, ""},
		"the end of the text with a country that does not fit": {"Montevideo", region, "Montevideo / ", region, ""},
	} {
		t.Run("should cut "+name+" when the region is long (C13, C16)", func(t *testing.T) {
			t.Parallel()
			invoice := withParties(t, "<NIF>UY-1</NIF><end><endExt><cPais>"+tc.country+"</cPais><xCidade>"+tc.city+
				"</xCidade><xEstProvReg>"+region+"</xEstProvReg></endExt></end>")
			words := pdfWords(t, []byte(invoice))
			for _, party := range partyBlocks {
				assertNameCut(t, words, 10.51, partyCityTop(t, party), 15.62, tc.before, tc.long, tc.after)
			}
		})
	}
}

// partyCityTop is where the value of the city of a party is on the full page.
func partyCityTop(t *testing.T, party partyBlock) float64 {
	t.Helper()
	for _, field := range party.fields {
		if field.name == "city" {
			return field.top + 0.37
		}
	}
	require.Fail(t, "no city in "+party.group)
	return 0
}
