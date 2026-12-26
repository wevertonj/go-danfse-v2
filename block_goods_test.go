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

const (
	goodsTitle = "BENS MÓVEIS OBJETO DA OPERAÇÃO"

	// firstListTop is where the first block after the operation starts in
	// nfse_v102_especial.xml, whose recipient leaves a single line.
	firstListTop = 15.10 - 1.63
)

// printedList is a list of records in three columns: its labels, the height of its
// row with a single record, and what each line has to show.
type printedList struct {
	labels [3]string
	height float64
	lines  [][3]string
}

// listCells are the columns the lists of goods, charges and discounts share.
var listCells = [3]struct{ x, limit float64 }{{0.40, 5.41}, {5.41, 15.62}, {15.62, 20.60}}

var moreLine = [3]string{"(...)", "(...)", "(...)"}

func goodsList(lines ...[3]string) printedList {
	return printedList{
		labels: [3]string{"Código NCM do(s) Bem(ns) Móvel(is)", "Descrição do(s) Bem(ns) Móvel(is)", "Quantidade do(s) Bem(ns) Móvel(is)"},
		height: 0.65,
		lines:  lines,
	}
}

// goodsInvoice is the fixture with these goods and without the other lists.
func goodsInvoice(t *testing.T, goods string) string {
	t.Helper()
	invoice := withoutGroup(t, withoutGroup(t, fixture(t, "nfse_v102_especial.xml"), "imovel"), "condominios")
	return replaced(t, withGroup(t, invoice, "bensMoveis", ""), "<bensMoveis></bensMoveis>", goods)
}

// goodsShown is where the block of the goods is and what it prints.
func goodsShown(top float64, lines ...[3]string) printedBlock {
	return printedBlock{title: goodsTitle, top: top, titleHeight: 0.64, lists: []printedList{goodsList(lines...)}}
}

// printedBlock is a block of lists. The date is only in the condominium.
type printedBlock struct {
	title            string
	top, titleHeight float64
	date             string
	lists            []printedList
}

func (b printedBlock) end() float64 {
	end := b.top + b.titleHeight
	for _, list := range b.lists {
		end += list.height + float64(len(list.lines)-1)*descriptionStep
	}
	return end
}

// assertIn checks every text of the block, that it has nothing else, and that the
// next one starts right below it.
func (b printedBlock) assertIn(t *testing.T, pdf []byte) {
	t.Helper()
	words := wordsOf(t, pdf)
	count := 0
	assertText := func(text string, x, top, limit float64) {
		assertTextAt(t, words, text, x, top, limit)
		count += len(strings.Fields(text))
	}
	assertText(b.title, 0.40, b.top+0.07, 5.41)
	if b.date != "" {
		assertText("Data de Vencimento Original", 15.62, b.top+0.07, 20.60)
		assertText(b.date, 15.62, b.top+0.37, 20.60)
	}
	top := b.top + b.titleHeight
	for _, list := range b.lists {
		for column, cell := range listCells {
			assertText(list.labels[column], cell.x, top+0.07, cell.limit)
			for i, line := range list.lines {
				assertText(line[column], cell.x, top+0.37+float64(i)*descriptionStep, cell.limit)
			}
		}
		top += list.height + float64(len(list.lines)-1)*descriptionStep
	}
	assert.Len(t, wordsBetween(words, b.top, b.end()), count, "nothing else is in the block")
	assertNoOverlap(t, words)

	drawing := drawingOf(t, pdf)
	lines, _ := drawnLineTops(t, drawing)
	for _, top := range []float64{b.top, b.end()} {
		assert.True(t, slices.ContainsFunc(lines, func(line float64) bool { return math.Abs(line-top) < 0.01 }), "no line at %.2f in %v", top, lines)
	}
	var shaded [][4]float64
	for _, area := range drawnAreas(t, drawing) {
		if bottom := area[1]; bottom > b.top+0.01 && bottom < b.end()+0.01 {
			shaded = append(shaded, area)
		}
	}
	assertAreas(t, [][4]float64{{0.30, b.top + b.titleHeight, 5.09, b.titleHeight}}, shaded)
	assertSinglePage(t, pdf)
}

// numberedGoods returns goods and what each of them prints.
func numberedGoods(count int) (elements string, shown [][3]string) {
	var out strings.Builder
	for i := 1; i <= count; i++ {
		fmt.Fprintf(&out, "<bensMoveis><cNCMBemMovel>%08d</cNCMBemMovel><xNCMBemMovel>Bem %d</xNCMBemMovel><qtdNCMBemMovel>%d</qtdNCMBemMovel></bensMoveis>", 84710000+i, i, 5*i)
		shown = append(shown, [3]string{fmt.Sprintf("8471.%02d.%02d", i/100%100, i%100), fmt.Sprintf("Bem %d", i), fmt.Sprint(5 * i)})
	}
	return out.String(), shown
}

func TestGoods_Positions(t *testing.T) {
	t.Parallel()
	pdf := rendered(t, fixture(t, "nfse_v102_especial.xml"))

	t.Run("should print every field of the fixture as in the model (C16, C22)", func(t *testing.T) {
		goodsShown(17.05-1.63+descriptionStep, // the second unit of the real estate
			[3]string{"9403.30.00", "Estação de trabalho de madeira.", "12"},
			[3]string{"8471.30.12", "Computador portátil.", "4"},
		).assertIn(t, pdf)
	})

	t.Run("should print title, labels and values in their styles (C16, C24)", func(t *testing.T) {
		styles := printedStyles(t, pdf)
		assert.Equal(t, textStyle{"21", "#000000", true}, styles[goodsTitle])
		for _, label := range goodsList().labels {
			assert.Equal(t, textStyle{"18", "#000000", true}, styles[label], label)
		}
		for _, value := range []string{"9403.30.00", "Estação de trabalho de madeira.", "12"} {
			assert.Equal(t, textStyle{"21", "#000000", false}, styles[value], value)
		}
	})
}

func TestGoods_Records(t *testing.T) {
	t.Parallel()
	for _, count := range []int{1, 2, 9, 10, 11, 12, 99} {
		t.Run(fmt.Sprintf("should print a line for each of %d goods, ten at most (C22)", count), func(t *testing.T) {
			t.Parallel()
			elements, shown := numberedGoods(count)
			if count > 10 {
				shown = append(shown[:10:10], moreLine)
			}
			goodsShown(firstListTop, shown...).assertIn(t, rendered(t, goodsInvoice(t, elements)))
		})
	}

	const code, text, quantity = "<cNCMBemMovel>84713012</cNCMBemMovel>", "<xNCMBemMovel>Notebook</xNCMBemMovel>", "<qtdNCMBemMovel>7</qtdNCMBemMovel>"
	first, last := [3]string{"8471.00.01", "Bem 1", "5"}, [3]string{"8471.00.02", "Bem 2", "10"}
	elements, _ := numberedGoods(2)
	for name, tc := range map[string]struct {
		content string
		shown   [3]string
	}{
		"no code":                  {text + quantity, [3]string{"-", "Notebook", "7"}},
		"no description":           {code + quantity, [3]string{"8471.30.12", "-", "7"}},
		"no quantity":              {code + text, [3]string{"8471.30.12", "Notebook", "-"}},
		"a blank description":      {code + "<xNCMBemMovel> \u200b</xNCMBemMovel>" + quantity, [3]string{"8471.30.12", "-", "7"}},
		"nothing":                  {"", [3]string{"-", "-", "-"}},
		"a code of 7 digits":       {"<cNCMBemMovel>8471301</cNCMBemMovel>", [3]string{"8471301", "-", "-"}},
		"a code of 9 digits":       {"<cNCMBemMovel>847130129</cNCMBemMovel>", [3]string{"847130129", "-", "-"}},
		"a code already formatted": {"<cNCMBemMovel>8471.30.12</cNCMBemMovel>", [3]string{"8471.30.12", "-", "-"}},
		"a code with a letter":     {"<cNCMBemMovel>8471301A</cNCMBemMovel>", [3]string{"8471301A", "-", "-"}},
		"a zero quantity":          {"<qtdNCMBemMovel>0</qtdNCMBemMovel>", [3]string{"-", "-", "0"}},
		"a quantity in thousands":  {"<qtdNCMBemMovel>12000</qtdNCMBemMovel>", [3]string{"-", "-", "12000"}},
		"a fractional quantity":    {"<qtdNCMBemMovel>1.5000</qtdNCMBemMovel>", [3]string{"-", "-", "1.5000"}},
	} {
		t.Run("should keep the three columns of each record in one line when the second has "+name+" (C11, C22)", func(t *testing.T) {
			t.Parallel()
			goods := strings.Replace(elements, "</bensMoveis>", "</bensMoveis><bensMoveis>"+tc.content+"</bensMoveis>", 1)
			goodsShown(firstListTop, first, tc.shown, last).assertIn(t, rendered(t, goodsInvoice(t, goods)))
		})
	}

	blank := "<bensMoveis><xNCMBemMovel> </xNCMBemMovel><qtdNCMBemMovel>\u200b</qtdNCMBemMovel></bensMoveis>"
	t.Run("should tell that there are more goods when only the eleventh is filled (C11, C22)", func(t *testing.T) {
		t.Parallel()
		one, _ := numberedGoods(1)
		lines := append(slices.Repeat([][3]string{{"-", "-", "-"}}, 10), moreLine)
		goodsShown(firstListTop, lines...).assertIn(t, rendered(t, goodsInvoice(t, strings.Repeat(blank, 10)+one)))
	})

	for name, goods := range map[string]string{
		"no goods": "", "an empty one": "<bensMoveis/>", "goods of blanks": strings.Repeat(blank, 11),
	} {
		t.Run("should leave nothing in the place of the block with "+name+" (C17, C22)", func(t *testing.T) {
			t.Parallel()
			words := wordsOf(t, rendered(t, goodsInvoice(t, goods)))
			assert.NotContains(t, joined(words), "BENS MÓVEIS")
			assert.NotContains(t, joined(words), "Código NCM")
			assertTextAt(t, words, "TRIBUTAÇÃO FEDERAL (EXCETO CBS)", 0.40, firstListTop+0.07, 5.41)
		})
	}
}

// assertCutCell checks that long is cut with an ellipsis near the end of its column.
func assertCutCell(t *testing.T, words []palavra, long string, x, top, limit float64) {
	t.Helper()
	got, printed := identificationField{x: x, limit: limit}.textAt(words, top)
	require.NotEmpty(t, printed)
	kept, cut := strings.CutSuffix(got, "...")
	assert.True(t, cut, got)
	assert.True(t, strings.HasPrefix(long, kept), got)
	right := printed[len(printed)-1].xMax
	assert.LessOrEqual(t, right, limit-0.10)
	assert.Greater(t, right, limit-0.60, "the column is not used up to its end")
}

var longCells = map[string]string{
	"one word": strings.Repeat("W", 300), "narrow letters": strings.Repeat("il", 300), "many words": strings.Repeat("Abc de ", 60),
}

func TestGoods_LongTexts(t *testing.T) {
	t.Parallel()
	for name, long := range longCells {
		t.Run("should cut every text before the next column: "+name+" (C16, C24)", func(t *testing.T) {
			t.Parallel()
			goods := "<bensMoveis><cNCMBemMovel>" + long + "</cNCMBemMovel><xNCMBemMovel>" + long + "</xNCMBemMovel><qtdNCMBemMovel>" + long + "</qtdNCMBemMovel></bensMoveis>" +
				"<bensMoveis><cNCMBemMovel>84713012</cNCMBemMovel><xNCMBemMovel>" + long + "</xNCMBemMovel><qtdNCMBemMovel>7</qtdNCMBemMovel></bensMoveis>"
			words := wordsOf(t, rendered(t, goodsInvoice(t, goods)))
			top := firstListTop + 0.64 + 0.37
			for _, cell := range listCells {
				assertCutCell(t, words, long, cell.x, top, cell.limit)
			}
			assertTextAt(t, words, "8471.30.12", 0.40, top+descriptionStep, 5.41)
			assertCutCell(t, words, long, 5.41, top+descriptionStep, 15.62)
			assertTextAt(t, words, "7", 15.62, top+descriptionStep, 20.60)
			assertNoOverlap(t, words)
		})
	}
}

func TestGoods_LackOfLines(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ goods, lines, records int }{
		{11, 11, 10}, {11, 10, 9}, {11, 2, 1}, {11, 1, 0}, {10, 10, 10}, {10, 9, 8}, {3, 2, 1}, {1, 1, 1},
	} {
		t.Run(fmt.Sprintf("should print %d of %d goods in %d lines (C17)", tc.records, tc.goods, tc.lines), func(t *testing.T) {
			t.Parallel()
			elements, shown := numberedGoods(tc.goods)
			shown = shown[:tc.records:tc.records]
			if tc.records < tc.goods {
				shown = append(shown, moreLine)
			}
			pdf, err := danfse.RenderChanged([]byte(goodsInvoice(t, elements)), danfse.PageChange{ListLines: tc.lines})
			require.NoError(t, err)
			goodsShown(firstListTop, shown...).assertIn(t, pdf)
		})
	}
}

func TestGoods_HugeList(t *testing.T) {
	t.Parallel()
	t.Run("should draw the first ten of 20,000 goods (C5, C22)", func(t *testing.T) {
		t.Parallel()
		elements, shown := numberedGoods(20_000)
		invoice := goodsInvoice(t, elements)
		start := time.Now()
		pdf := rendered(t, invoice)
		elapsed := time.Since(start)
		t.Logf("20,000 goods in %s", elapsed)
		assert.Less(t, elapsed, 60*time.Second)
		goodsShown(firstListTop, append(shown[:10:10], moreLine)...).assertIn(t, pdf)
	})
}
