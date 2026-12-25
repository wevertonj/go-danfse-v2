package danfse_test

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wevertonj/go-danfse-v2"
)

const drawnNumber = `([\d.]+)`

// drawnAreas returns the grey areas of the page in cm: left, bottom, width and
// height, in the order they are drawn.
func drawnAreas(t *testing.T, drawing string) [][4]float64 {
	t.Helper()
	return drawnNumbers(t, drawing, drawnNumber+" "+drawnNumber+" "+drawnNumber+" "+drawnNumber+` re f`)
}

// drawnLineTops returns the heights of the horizontal lines, in the order they
// are drawn, all of them as wide as the page, and how many vertical ones there are.
func drawnLineTops(t *testing.T, drawing string) (tops []float64, vertical int) {
	t.Helper()
	for _, line := range drawnNumbers(t, drawing, drawnNumber+" "+drawnNumber+" m "+drawnNumber+" "+drawnNumber+" l S") {
		fromX, y, toX, toY := line[0], line[1], line[2], pdfPageHeight/ptPerCm-line[3]
		if y == toY {
			assert.InDelta(t, 0.30, fromX, 0.002)
			assert.InDelta(t, 20.70, toX, 0.002)
			tops = append(tops, y)
			continue
		}
		vertical++
		assert.InDelta(t, 28.14, y, 0.002)
		assert.InDelta(t, 28.81, toY, 0.002)
	}
	return tops, vertical
}

func assertAreas(t *testing.T, want, got [][4]float64) {
	t.Helper()
	require.Len(t, got, len(want))
	for i := range want {
		for j := range want[i] {
			assert.InDelta(t, want[i][j], got[i][j], 0.002, "item %d: want %v, got %v", i, want[i], got[i])
		}
	}
}

// capitalsTop is where the capitals of a word start: pdftotext gives the box of
// the font, which starts higher by a fixed share of its height.
func capitalsTop(word palavra) float64 {
	return word.yMin + 0.158*(word.yMax-word.yMin)
}

// wordsBetween returns the words whose capitals start from top to end, from left
// to right.
func wordsBetween(words []palavra, top, end float64) []palavra {
	var found []palavra
	for _, word := range words {
		if y := capitalsTop(word); y >= top && y < end {
			found = append(found, word)
		}
	}
	slices.SortFunc(found, func(a, b palavra) int { return int(math.Copysign(1, a.xMin-b.xMin)) })
	return found
}

// assertCentered checks that the words are the whole text, in the middle of the
// 20.40 cm that start at 0.30.
func assertCentered(t *testing.T, text string, words []palavra) {
	t.Helper()
	require.NotEmpty(t, words, text)
	var printed []string
	for _, word := range words {
		printed = append(printed, word.texto)
	}
	assert.Equal(t, text, strings.Join(printed, " "))
	assert.InDelta(t, 10.50, (words[0].xMin+words[len(words)-1].xMax)/2, 0.05, text)
}

type collapsedBlock struct {
	top      float64
	sentence string
}

const (
	takerSentence        = "TOMADOR/ADQUIRENTE DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e"
	recipientSentence    = "DESTINATÁRIO DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e"
	intermediarySentence = "INTERMEDIÁRIO DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e"
)

// drawnPage is what the drawing of a fixture has, against the full page.
type drawnPage struct {
	fixture string
	noISSQN bool // the ISSQN does not fall on the operation
	// partyAreas are the grey titles of the parties that are there.
	partyAreas [][4]float64
	partyLines []float64
	collapsed  []collapsedBlock
	movedUp    float64 // what is below the parties
	noActivity float64 // height that the service leaves without its activity
	noISSQNRow float64 // height of the rows that the ISSQN leaves
	noRates    float64 // height of the rates of the Simples Nacional
}

func (p drawnPage) name() string {
	if p.noISSQN {
		return p.fixture + " without ISSQN"
	}
	return p.fixture
}

func (p drawnPage) document(t *testing.T) []byte {
	t.Helper()
	if p.noISSQN {
		return withoutISSQN(t, p.fixture)
	}
	return []byte(fixture(t, p.fixture))
}

// withoutISSQN is the fixture of an operation on which the ISSQN does not fall.
func withoutISSQN(t *testing.T, name string) []byte {
	t.Helper()
	return []byte(replaced(t, fixture(t, name), "<tribISSQN>1</tribISSQN>", "<tribISSQN>4</tribISSQN>"))
}

// drawnPages are fixtures with fewer and fewer blocks.
var drawnPages = []drawnPage{
	{
		fixture:    "nfse_v102_padrao.xml",
		partyAreas: [][4]float64{{0.30, 7.57, 5.09, 0.64}, {0.30, 9.52, 5.09, 0.65}, {0.30, 11.46, 5.09, 0.64}},
		partyLines: []float64{6.93, 8.87, 10.82},
	},
	{
		fixture:    "nfse_v102_padrao.xml",
		noISSQN:    true,
		partyAreas: [][4]float64{{0.30, 7.57, 5.09, 0.64}, {0.30, 9.52, 5.09, 0.65}, {0.30, 11.46, 5.09, 0.64}},
		partyLines: []float64{6.93, 8.87, 10.82},
		collapsed:  []collapsedBlock{{15.10, issqnSentence}},
		noISSQNRow: 2.27,
	},
	{
		fixture:    "mock_danfse.xml",
		partyAreas: [][4]float64{{0.30, 7.57, 5.09, 0.64}},
		partyLines: []float64{6.93, 8.87, 9.19},
		collapsed:  []collapsedBlock{{8.87, recipientSentence}, {9.19, intermediarySentence}},
		movedUp:    3.24,
		noActivity: 0.66,
		noISSQNRow: 0.64,
		noRates:    0.65,
	},
	{
		fixture:    "mock_danfse_minimo.xml",
		partyLines: []float64{6.93, 7.25, 7.57},
		collapsed:  []collapsedBlock{{6.93, takerSentence}, {7.25, recipientSentence}, {7.57, intermediarySentence}},
		movedUp:    4.86,
		noActivity: 0.66,
		noISSQNRow: 1.30,
		noRates:    0.65,
	},
}

func TestRenderer_ShadingAndLinesByPage(t *testing.T) {
	t.Parallel()
	for _, page := range drawnPages {
		drawing := pageDrawing(t, page.document(t))

		t.Run("should shade in 5% the header, the titles, the issuer and the final amount of "+page.name()+" (C16)", func(t *testing.T) {
			want := [][4]float64{{0.30, 1.46, 20.40, 1.16}, {0.30, 4.34, 5.09, 0.69}, {0.30, 4.99, 5.09, 0.65}}
			want = append(want, page.partyAreas...)
			for _, area := range [][4]float64{
				{0.30, 13.40, 5.09, 0.65},
				{0.30, 15.74, 5.09, 0.64},
				{0.30, 18.34, 5.09, 0.65},
				{0.30, 19.63, 5.09, 0.64},
				{0.30, 22.22, 5.09, 0.65},
				{0.30, 23.56, 5.09, 0.69},
				{15.62, 24.25, 5.08, 0.69},
				{0.30, 24.65, 20.40, 0.40},
			} {
				bottom := area[1]
				if bottom == 15.74 && page.noISSQN {
					continue
				}
				if bottom > 13.40 {
					area[1] -= page.noActivity
				}
				if bottom > 15.74 {
					area[1] -= page.noISSQNRow
				}
				if bottom > 22.22 {
					area[1] -= page.noRates
				}
				area[1] -= page.movedUp
				want = append(want, area)
			}

			assertAreas(t, want, drawnAreas(t, drawing))
			assert.Equal(t, len(want), strings.Count(drawing, "0.949 0.949 0.949 rg"))
		})

		t.Run("should draw a line on top of each block of "+page.name()+" and the box of the receipt (C16)", func(t *testing.T) {
			want := append([]float64{1.48, 4.34}, page.partyLines...)
			want = append(want, 12.75-page.movedUp)
			want = append(want, 15.10-page.movedUp-page.noActivity)
			for _, top := range []float64{17.69, 18.99, 21.57} {
				want = append(want, top-page.movedUp-page.noActivity-page.noISSQNRow)
			}
			for _, top := range []float64{22.87, 24.25} {
				want = append(want, top-page.movedUp-page.noActivity-page.noISSQNRow-page.noRates)
			}
			want = append(want, 28.14, 28.81)

			tops, vertical := drawnLineTops(t, drawing)

			assert.InDeltaSlice(t, want, tops, 0.002)
			assert.Equal(t, 4, vertical)
		})
	}
}

func TestRenderer_CollapsedBlocks(t *testing.T) {
	t.Parallel()
	texts := regexp.MustCompile(drawnNumber + " " + drawnNumber + ` TD\n/(F\d) (\d+) Tf`)
	for _, page := range drawnPages {
		xmlData := page.document(t)
		words, drawing := pdfWords(t, xmlData), pageDrawing(t, xmlData)
		tops, _ := drawnLineTops(t, drawing)
		for _, block := range page.collapsed {
			end := block.top + 0.32

			t.Run("should leave only the centered sentence "+block.sentence+" in "+page.name()+" (C17)", func(t *testing.T) {
				assertCentered(t, block.sentence, wordsBetween(words, block.top, end))
			})

			t.Run("should write "+block.sentence+" in "+page.name()+" with the regular 7 pt font, once (C16)", func(t *testing.T) {
				var fonts []string
				for _, text := range texts.FindAllStringSubmatch(drawing, -1) {
					y, err := strconv.ParseFloat(text[2], 64)
					require.NoError(t, err)
					if y = (pdfPageHeight - y) / ptPerCm; y > block.top && y < end {
						fonts = append(fonts, text[3]+" "+text[4])
					}
				}
				assert.Equal(t, []string{"F1 7"}, fonts)
			})

			t.Run("should draw the line and no shading for "+block.sentence+" in "+page.name()+" (C17)", func(t *testing.T) {
				assert.True(t, slices.ContainsFunc(tops, func(y float64) bool { return math.Abs(y-block.top) < 0.002 }))
				for _, area := range drawnAreas(t, drawing) {
					top := area[1] - area[3]
					assert.False(t, top < end-0.002 && area[1] > block.top+0.002, "shading from %.2f to %.2f", top, area[1])
				}
			})
		}
	}
}

// TestRenderer_LackOfSpace draws the page that gave everything up and compares it
// with the full one: each word, line and grey area is gone with its row or moved
// up with it.
func TestRenderer_LackOfSpace(t *testing.T) {
	t.Parallel()
	xmlData := []byte(fixture(t, "nfse_v102_padrao.xml"))
	tight, err := danfse.RenderChanged(xmlData, danfse.PageChange{MinComplementaryLines: 100})
	require.NoError(t, err)
	// moved returns where what the full page has at y goes, false when it leaves.
	moved := func(y float64) (float64, bool) {
		up := 0.0
		for _, gone := range [][2]float64{{8.22, 8.87}, {10.16, 10.82}, {12.11, 12.75}} {
			if y >= gone[1]-0.002 {
				up += gone[1] - gone[0]
			} else if y >= gone[0]+0.002 {
				return 0, false
			}
		}
		return y - up, y < 28.13
	}

	t.Run("should print only the rows that stay, at their new heights (C17)", func(t *testing.T) {
		printed := wordsOf(t, tight)
		count := 0
		for _, word := range pdfWords(t, xmlData) {
			y, stays := moved(capitalsTop(word))
			if !stays {
				continue
			}
			count++
			assert.True(t, slices.ContainsFunc(printed, func(got palavra) bool {
				return got.texto == word.texto && math.Abs(capitalsTop(got)-y) < 0.01 && math.Abs(got.xMin-word.xMin) < 0.01
			}), "%q is not at %.2f, %.2f", word.texto, word.xMin, y)
		}
		assert.Len(t, printed, count, "nothing else is on the page")
	})

	t.Run("should not print the labels nor the values of the rows that left (C17)", func(t *testing.T) {
		text := ""
		for _, word := range wordsOf(t, tight) {
			text += word.texto + " "
			assert.False(t, word.xMin < 0.30 || word.yMin < 0.20, "%q at the corner of the page", word.texto)
		}
		assert.Equal(t, 1, strings.Count(text, "Endereço "), "only the one of the provider")
		assert.Equal(t, 1, strings.Count(text, "E-mail "), "only the one of the provider")
		for _, gone := range []string{
			"PINHEIROS", "compras@tomadora.example", "IMAGINARY", "billing@recipient.example",
			"CORRETORES", "contato@intermediario.example", "CIENTIFICAÇÃO:", "ASSINATURA", "Nº",
		} {
			assert.Contains(t, pdfText(t, xmlData), gone)
			assert.NotContains(t, text, gone)
		}
	})

	t.Run("should not draw the lines nor the shading of what left (C17)", func(t *testing.T) {
		full, drawing := pageDrawing(t, xmlData), drawingOf(t, tight)
		var wantTops []float64
		fullTops, _ := drawnLineTops(t, full)
		for _, y := range fullTops {
			if y, stays := moved(y); stays {
				wantTops = append(wantTops, y)
			}
		}
		tops, vertical := drawnLineTops(t, drawing)
		assert.InDeltaSlice(t, wantTops, tops, 0.002)
		assert.Zero(t, vertical, "the box of the receipt")

		var wantAreas [][4]float64
		for _, area := range drawnAreas(t, full) {
			top, stays := moved(area[1] - area[3])
			require.True(t, stays)
			area[1] = top + area[3]
			wantAreas = append(wantAreas, area)
		}
		assertAreas(t, wantAreas, drawnAreas(t, drawing))
	})

}

func TestRenderer_NoRows(t *testing.T) {
	t.Parallel()
	for _, page := range drawnPages {
		t.Run("should draw nothing of the blocks of "+page.name()+" without their rows", func(t *testing.T) {
			pdf, err := danfse.RenderChanged(page.document(t), danfse.PageChange{NoRows: true})
			require.NoError(t, err)

			for _, word := range wordsOf(t, pdf) {
				header := word.yMin > 0.20 && word.yMax < 1.48
				authenticity := word.xMin > 15.75 && word.yMin > 3.30 && word.yMax < 4.10
				assert.True(t, header || authenticity, "%q at %.2f, %.2f", word.texto, word.xMin, word.yMin)
			}
			drawing := drawingOf(t, pdf)
			assertAreas(t, [][4]float64{{0.30, 1.46, 20.40, 1.16}}, drawnAreas(t, drawing))
			assert.NotContains(t, drawing, " l S")
		})
	}
}

// TestRenderer_FieldsBesideTheQRCode has texts longer than an invoice brings.
func TestRenderer_FieldsBesideTheQRCode(t *testing.T) {
	t.Parallel()
	const limit = 15.62
	mock := fixture(t, "mock_danfse.xml")
	assertCut := func(t *testing.T, words []palavra, x, top float64) {
		t.Helper()
		var value []palavra
		for _, word := range wordsBetween(words, top+0.32, top+0.42) {
			if word.xMin > x-0.05 && word.xMin < limit {
				value = append(value, word)
			}
		}
		require.Len(t, value, 1)
		assert.InDelta(t, x, value[0].xMin, 0.05)
		assert.LessOrEqual(t, value[0].xMax, limit)
		assert.Greater(t, value[0].xMax, limit-0.40, "the column is used up to its end")
		assert.True(t, strings.HasSuffix(value[0].texto, "..."), value[0].texto)
	}

	t.Run("should cut an access key before the QR code (C16)", func(t *testing.T) {
		t.Parallel()
		pdf, err := danfse.RenderChanged([]byte(mock), danfse.PageChange{AccessKey: strings.Repeat("9", 140)})
		require.NoError(t, err)
		assertCut(t, wordsOf(t, pdf), 0.40, 1.48)
	})

	for _, tc := range []struct {
		element string
		top     float64
	}{{"dhProc", 2.27}, {"dhEmi", 2.96}} {
		t.Run("should cut a long "+tc.element+" before the QR code (C16)", func(t *testing.T) {
			t.Parallel()
			const date = "2026-04-30T23:03:04-03:00"
			open := "<" + tc.element + ">"
			long := replaced(t, mock, open+date, open+date+strings.Repeat("9", 80))
			assertCut(t, pdfWords(t, []byte(long)), 10.51, tc.top)
		})
	}

	t.Run("should keep whole the access key of 50 characters (C16)", func(t *testing.T) {
		t.Parallel()
		key := wordsBetween(pdfWords(t, []byte(mock)), 1.80, 1.90)
		require.Len(t, key, 1)
		assert.Equal(t, "355030826048BJSEBRKWX5Z541700000000000459123847291", key[0].texto)
		assert.LessOrEqual(t, key[0].xMax, limit)
	})
}
