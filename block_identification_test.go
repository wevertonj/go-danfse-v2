package danfse_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// identificationField is a cell of the block. The top is the one of its row, and
// the limit is where the next column starts (cm).
type identificationField struct {
	element       string
	x, top, limit float64
	label         string
	inFixture     string // the element of nfse_v102_padrao.xml
	shown         string // what it prints
}

var identificationFields = []identificationField{
	{"nNFSe", 0.40, 2.27, 5.41, "NÚMERO DA NFS-e", "<nNFSe>1207</nNFSe>", "1207"},
	{"dCompet", 5.41, 2.27, 10.51, "COMPETÊNCIA DA NFS-e", "<dCompet>2026-12-09</dCompet>", "09/12/2026"},
	{"dhProc", 10.51, 2.27, 15.62, "DATA E HORA DA EMISSÃO DA NFS-e", "<dhProc>2026-12-10T09:15:42-03:00</dhProc>", "10/12/2026 09:15:42"},
	{"nDPS", 0.40, 2.96, 5.41, "NÚMERO DA DPS", "<nDPS>3045</nDPS>", "3045"},
	{"serie", 5.41, 2.96, 10.51, "SÉRIE DA DPS", "<serie>12</serie>", "12"},
	{"dhEmi", 10.51, 2.96, 15.62, "DATA E HORA DA EMISSÃO DA DPS", "<dhEmi>2026-12-10T09:15:30-03:00</dhEmi>", "10/12/2026 09:15:30"},
	{"tpEmit", 0.40, 3.65, 5.41, "EMITENTE DA NFS-e", "<tpEmit>1</tpEmit>", "Prestador"},
	{"cStat", 5.41, 3.65, 10.51, "SITUAÇÃO DA NFS-e", "<cStat>100</cStat>", "NFS-e Gerada"},
	{"finNFSe", 10.51, 3.65, 15.62, "FINALIDADE", "<finNFSe>0</finNFSe>", "NFS-e regular"},
}

// identificationInvoice is the fixture with other texts in the fields of the
// block, by element.
func identificationInvoice(t *testing.T, texts map[string]string) []byte {
	t.Helper()
	invoice, changed := fixture(t, "nfse_v102_padrao.xml"), 0
	for _, field := range identificationFields {
		text, given := texts[field.element]
		if !given {
			continue
		}
		element := "<" + field.element + ">" + text + "</" + field.element + ">"
		require.Contains(t, invoice, field.inFixture)
		invoice = strings.Replace(invoice, field.inFixture, element, 1)
		changed++
	}
	require.Len(t, texts, changed, "there is an unknown element")
	return []byte(invoice)
}

// textAt returns the words of a column that start at a height, in one text.
func (f identificationField) textAt(words []palavra, top float64) (string, []palavra) {
	var cell []palavra
	var texts []string
	for _, word := range wordsBetween(words, top-0.05, top+0.05) {
		if word.xMin > f.x-0.05 && word.xMin < f.limit-0.05 {
			cell = append(cell, word)
			texts = append(texts, word.texto)
		}
	}
	return strings.Join(texts, " "), cell
}

func (f identificationField) value(words []palavra) string {
	text, _ := f.textAt(words, f.top+0.37)
	return text
}

func TestIdentification_Positions(t *testing.T) {
	t.Parallel()
	words := pdfWords(t, []byte(fixture(t, "nfse_v102_padrao.xml")))
	for _, field := range identificationFields {
		for _, text := range []struct {
			name, want string
			top        float64
		}{{"label", field.label, field.top + 0.07}, {"value", field.shown, field.top + 0.37}} {
			t.Run("should print the "+text.name+" of "+field.element+" in its place (C16)", func(t *testing.T) {
				got, cell := field.textAt(words, text.top)
				require.Equal(t, text.want, got)
				assert.InDelta(t, field.x, cell[0].xMin, 0.05)
				assert.InDelta(t, text.top, capitalsTop(cell[0]), 0.05)
				assert.Less(t, cell[len(cell)-1].xMax, field.limit)
			})
		}
	}
}

func TestIdentification_Styles(t *testing.T) {
	t.Parallel()
	t.Run("should print labels in bold and values in regular, both with 7 pt (C16, C24)", func(t *testing.T) {
		styles := printedStyles(t, rendered(t, fixture(t, "nfse_v102_padrao.xml")))
		for _, field := range identificationFields {
			assert.Equal(t, textStyle{"21", "#000000", true}, styles[field.label], field.label)
			assert.Equal(t, textStyle{"21", "#000000", false}, styles[field.shown], field.shown)
		}
	})
}

func TestIdentification_IssuerShading(t *testing.T) {
	t.Parallel()
	t.Run("should shade the cell of the issuer and no other of the block (C16)", func(t *testing.T) {
		var inBlock [][4]float64
		for _, area := range drawnAreas(t, pageDrawing(t, []byte(fixture(t, "nfse_v102_padrao.xml")))) {
			if top := area[1] - area[3]; top > 1.47 && top < 4.33 {
				inBlock = append(inBlock, area)
			}
		}
		assertAreas(t, [][4]float64{{0.30, 4.34, 5.09, 0.69}}, inBlock)
	})
}

func TestIdentification_AbsentFields(t *testing.T) {
	t.Parallel()
	for _, absent := range identificationFields {
		for name, element := range map[string]string{
			"absent": "",
			"empty":  "<" + absent.element + "></" + absent.element + ">",
			"blank":  "<" + absent.element + "> </" + absent.element + ">",
		} {
			t.Run("should print a dash for "+absent.element+" when it is "+name+" and keep the others (C11)", func(t *testing.T) {
				t.Parallel()
				words := pdfWords(t, []byte(replaced(t, fixture(t, "nfse_v102_padrao.xml"), absent.inFixture, element)))
				for _, field := range identificationFields {
					want := field.shown
					if field.element == absent.element {
						want = "-"
					}
					assert.Equal(t, want, field.value(words), field.element)
				}
			})
		}
	}
}

func assertIdentification(t *testing.T, texts, want map[string]string) {
	t.Helper()
	words := pdfWords(t, identificationInvoice(t, texts))
	for _, field := range identificationFields {
		if shown, expected := want[field.element]; expected {
			assert.Equal(t, shown, field.value(words), field.element)
		}
	}
}

func TestIdentification_Dates(t *testing.T) {
	t.Parallel()
	for _, zone := range []string{"-03:00", "+00:00", "-00:00", "Z", "-11:00", "+12:00"} {
		t.Run("should print the time as the invoice has it with the time zone "+zone, func(t *testing.T) {
			t.Parallel()
			assertIdentification(t,
				map[string]string{"dhProc": "2026-12-31T23:59:58" + zone, "dhEmi": "2027-01-01T00:00:01" + zone},
				map[string]string{"dhProc": "31/12/2026 23:59:58", "dhEmi": "01/01/2027 00:00:01"})
		})
	}

	for _, date := range []struct{ text, shown string }{
		{"2028-02-29", "29/02/2028"},
		{"2026-01-02", "02/01/2026"},
		{"2027-02-29", "2027-02-29"},
		{"2026-13-01", "2026-13-01"},
		{"2026-1-2", "2026-1-2"},
		{"09/12/2026", "09/12/2026"},
		{"2026-12-09T10:00:00-03:00", "2026-12-09T10:00:00-03:00"},
		{"dezembro", "dezembro"},
	} {
		t.Run("should print the period "+date.text+" as "+date.shown, func(t *testing.T) {
			t.Parallel()
			assertIdentification(t, map[string]string{"dCompet": date.text}, map[string]string{"dCompet": date.shown})
		})
	}

	for name, text := range map[string]string{
		"a day that does not exist":       "2026-02-30T10:00:00-03:00",
		"the hour 25":                     "2026-12-10T25:00:00-03:00",
		"the hour 24":                     "2026-12-10T24:00:00-03:00",
		"the minute 60":                   "2026-12-10T10:60:00-03:00",
		"no time zone":                    "2026-12-10T10:00:00",
		"a time zone that does not exist": "2026-12-10T10:00:00-99:00",
		"a text after the time zone":      "2026-12-10T10:00:00-03:00x",
		"a fraction of a second":          "2026-12-10T10:00:00.5-03:00",
		"an hour of one digit":            "2026-12-10T9:00:00-03:00",
		"a space in place of the T":       "2026-12-10 10:00:00-03:00",
		"only the date":                   "2026-12-10",
		"accents at the end of the time":  "2026-12-10T10:00:0é-03:00",
	} {
		t.Run("should print as received a date and time with "+name, func(t *testing.T) {
			t.Parallel()
			assertIdentification(t, map[string]string{"dhProc": text, "dhEmi": text},
				map[string]string{"dhProc": text, "dhEmi": text})
		})
	}

	t.Run("should cut a long invalid date at the end of its column (C16)", func(t *testing.T) {
		t.Parallel()
		long := "2026-12-09" + strings.Repeat("9", 80)
		words := pdfWords(t, identificationInvoice(t, map[string]string{"dCompet": long, "dhProc": long, "dhEmi": long}))
		for _, field := range identificationFields {
			if !strings.HasPrefix(field.element, "d") {
				continue
			}
			got, cell := field.textAt(words, field.top+0.37)
			require.Len(t, cell, 1, field.element)
			assert.Regexp(t, `^2026-12-099+\.\.\.$`, got, field.element)
			assert.Less(t, cell[0].xMax, field.limit, field.element)
			assert.Greater(t, cell[0].xMax, field.limit-0.40, "%s: the column is used up to its end", field.element)
		}
	})
}

func TestIdentification_Descriptions(t *testing.T) {
	t.Parallel()
	for _, option := range []struct{ element, code, shown string }{
		{"tpEmit", "1", "Prestador"},
		{"tpEmit", "2", "Tomador"},
		{"tpEmit", "3", "Intermediário"},
		{"tpEmit", "4", "4"},
		{"cStat", "100", "NFS-e Gerada"},
		{"cStat", "102", "NFS-e de Decisão Judicial ou Administrativa"},
		{"cStat", "103", "NFS-e Avulsa"},
		{"cStat", "107", "NFS-e MEI"},
		{"cStat", "101", "101"},
		{"finNFSe", "0", "NFS-e regular"},
		{"finNFSe", "1", "NFS-e de crédito"},
		{"finNFSe", "2", "NFS-e de débito"},
		{"finNFSe", "3", "3"},
	} {
		t.Run("should print "+option.element+" "+option.code+" as "+option.shown+" (C14)", func(t *testing.T) {
			t.Parallel()
			assertIdentification(t, map[string]string{option.element: option.code}, map[string]string{option.element: option.shown})
		})
	}

	for _, purpose := range []struct{ name, current, older, shown string }{
		{"the older position alone", "", "<finNFSe>2</finNFSe>", "NFS-e de débito"},
		{"both positions", "<finNFSe>1</finNFSe>", "<finNFSe>2</finNFSe>", "NFS-e de crédito"},
	} {
		t.Run("should describe the purpose of an invoice with "+purpose.name+" (C19)", func(t *testing.T) {
			t.Parallel()
			invoice := replaced(t, fixture(t, "nfse_v102_padrao.xml"), "<finNFSe>0</finNFSe>", purpose.current)
			invoice = replaced(t, invoice, "<indFinal>", purpose.older+"<indFinal>")
			field := identificationFields[len(identificationFields)-1]
			assert.Equal(t, purpose.shown, field.value(pdfWords(t, []byte(invoice))))
		})
	}

	t.Run("should print the purpose alone, without the type of the adjustment (C14)", func(t *testing.T) {
		t.Parallel()
		for _, adjustment := range []struct{ elements, shown string }{
			{"<finNFSe>1</finNFSe><tpNFSeCredito>05</tpNFSeCredito>", "NFS-e de crédito"},
			{"<finNFSe>2</finNFSe><tpNFSeDebito>06</tpNFSeDebito>", "NFS-e de débito"},
		} {
			invoice := replaced(t, fixture(t, "nfse_v102_padrao.xml"), "<finNFSe>0</finNFSe>", adjustment.elements)
			field := identificationFields[len(identificationFields)-1]
			assert.Equal(t, adjustment.shown, field.value(pdfWords(t, []byte(invoice))))
		}
	})
}
