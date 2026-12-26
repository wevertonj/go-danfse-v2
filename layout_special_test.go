package danfse

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// specialRows are the tops (cm) of the technical note for the full page of the
// DANFSe Especial, in the order they are printed.
var specialRows = []rowTop{
	{blockIdentification, rowAccessKey, 1.48},
	{blockIdentification, rowNumber, 2.27},
	{blockIdentification, rowDPS, 2.96},
	{blockIdentification, rowStatus, 3.65},
	{blockProvider, rowTitle, 4.34},
	{blockProvider, rowName, 4.99},
	{blockProvider, rowAddress, 5.62},
	{blockProvider, rowRegimes, 6.28},
	{blockTaker, rowTitle, 6.93},
	{blockTaker, rowName, 7.57},
	{blockTaker, rowAddress, 8.22},
	{blockRecipient, rowTitle, 8.87},
	{blockRecipient, rowName, 9.52},
	{blockRecipient, rowAddress, 10.16},
	{blockIntermediary, rowTitle, 10.82},
	{blockIntermediary, rowName, 11.46},
	{blockIntermediary, rowAddress, 12.11},
	{blockService, rowTitle, 12.75},
	{blockService, rowCodeText, 13.40},
	{blockService, rowActivity, 13.80},
	{blockService, rowDescription, 14.46},
	{blockProperty, rowTitle, 15.10},
	{blockProperty, rowLease, 15.75},
	{blockProperty, rowUnits, 16.40},
	{blockGoods, rowTitle, 17.05},
	{blockGoods, rowGoods, 17.69},
	{blockCondominium, rowTitle, 18.34},
	{blockCondominium, rowCharges, 18.99},
	{blockCondominium, rowDiscounts, 19.64},
	{blockFederal, rowTitle, 20.28},
	{blockFederal, rowSecond, 20.94},
	{blockIBSCBS, rowTitle, 21.58},
	{blockIBSCBS, rowSecond, 22.22},
	{blockIBSCBS, rowThird, 22.87},
	{blockIBSCBS, rowFourth, 23.52},
	{blockSimples, rowTitle, 24.17},
	{blockSimples, rowSecond, 24.82},
	{blockTotals, rowTitle, 25.47},
	{blockTotals, rowSecond, 26.15},
	{blockComplementary, rowTitle, 26.84},
	{blockComplementary, rowText, 27.25},
}

// specialRowsWithout returns the rows that gone does not take, each moved up by
// the height of the ones that left above it and down by the lines added above it.
func specialRowsWithout(gone func(rowKey) bool, extraLines map[rowKey]int) []rowTop {
	var rows []rowTop
	shift := 0.0
	for i, row := range specialRows {
		end := officialReceipt
		if i+1 < len(specialRows) {
			end = specialRows[i+1].top
		}
		if gone(row.key()) {
			shift -= end - row.top
			continue
		}
		rows = append(rows, rowTop{row.block, row.row, row.top + shift})
		shift += float64(extraLines[row.key()]) * 0.2318
	}
	return rows
}

func nothingGone(rowKey) bool { return false }

func TestModelOf(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		code string
		want danfseModel
	}{
		{"99.01.01", modelSpecial},
		{"99.05.01", modelSpecial},
		{"990301", modelSpecial},
		{" 99.01.01 ", modelSpecial},
		{"\n\t99.05.01\n", modelSpecial},
		{"\u200b99.01.01", modelSpecial},
		{"09.90.01", modelStandard},
		{" 09.90.01 ", modelStandard},
		{"099001", modelStandard},
		{"01.99.01", modelStandard},
		{"01.01.99", modelStandard},
		{"019901", modelStandard},
		{"9", modelStandard},
		{"", modelStandard},
		{"  ", modelStandard},
	} {
		t.Run("should choose the model of the code '"+tc.code+"' (C21)", func(t *testing.T) {
			t.Parallel()
			nfse, err := ParseXML([]byte(changed(t, readFixture(t, "mock_danfse.xml"),
				"<cTribNac>010101<", "<cTribNac>"+tc.code+"<")))
			require.NoError(t, err)
			require.NoError(t, normalizeInvoice(nfse))
			assert.Equal(t, tc.want, modelOf(nfse))
		})
	}

	t.Run("should choose the standard model without the code (C21)", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, modelStandard, modelOf(&NFSe{}))
	})

	t.Run("should give each model its sheet (C21)", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, standardSheet(), modelStandard.sheet())
		assert.Equal(t, specialSheet(), modelSpecial.sheet())
	})
}

func TestSpecialSheet_FullPage(t *testing.T) {
	t.Parallel()
	page := specialSheet().arrange(fullPage(1))

	t.Run("should put every row where the technical note does (C16, C22)", func(t *testing.T) {
		assertTops(t, specialRows, page)
		assert.InDelta(t, officialReceipt, page.receiptTop, 1e-9)
		assert.True(t, page.receipt)
	})

	t.Run("should make each row end where the next one starts (C16)", func(t *testing.T) {
		for i, row := range specialRows {
			end := officialReceipt
			if i+1 < len(specialRows) {
				end = specialRows[i+1].top
			}
			assert.InDelta(t, end-row.top, page.rows[row.key()].height, 1e-9, "block %d row %d", row.block, row.row)
		}
	})

	t.Run("should have no block of the ISSQN (C22)", func(t *testing.T) {
		for _, block := range specialSheet().blocks {
			assert.NotEqual(t, blockISSQN, block.id)
		}
		absent := specialSheet().arrange(without(blockISSQN))
		assertTops(t, specialRows, absent)
		assert.Empty(t, absent.collapsed)
	})

	t.Run("should leave the 3 lines of the minimum to the complementary information (C17)", func(t *testing.T) {
		assert.Equal(t, 1, page.descriptionLines)
		assert.Equal(t, 3, page.complementaryLines)
		assert.Empty(t, page.droppedRows)
	})

	t.Run("should take the description back to one line for the minimum of 3 (C17)", func(t *testing.T) {
		for _, wanted := range []int{2, 8} {
			short := specialSheet().arrange(fullPage(wanted))
			assert.Equal(t, 1, short.descriptionLines)
			assert.True(t, short.descriptionCut)
			assert.Equal(t, 3, short.complementaryLines)
			assert.Empty(t, short.droppedRows)
			assert.True(t, short.receipt)
		}
	})

	t.Run("should give the description the height of an absent block, down to the minimum of 3 (C17)", func(t *testing.T) {
		// The 1.62 cm of the taker and the 0.89 of the text hold 7 more lines and 3.
		roomy := specialSheet().arrange(pageContent{descriptionLines: 8, absentBlocks: map[blockID]bool{blockTaker: true}})
		assert.Equal(t, 8, roomy.descriptionLines)
		assert.Equal(t, 3, roomy.complementaryLines)
	})
}

func TestSpecialSheet_AbsentBlocks(t *testing.T) {
	t.Parallel()
	for name, block := range map[string]blockID{
		"the real estate": blockProperty, "the movable goods": blockGoods,
		"the condominium": blockCondominium, "the Simples Nacional": blockSimples,
	} {
		ofBlock := func(key rowKey) bool { return key.block == block }

		t.Run("should leave nothing in the place of "+name+" when it is absent (C17, C22)", func(t *testing.T) {
			page := specialSheet().arrange(without(block))

			assertTops(t, specialRowsWithout(ofBlock, nil), page)
			assert.Empty(t, page.collapsed)
		})

		t.Run("should leave nothing in the place of "+name+" when all its rows are absent (C22)", func(t *testing.T) {
			content := fullPage(1)
			content.absentRows = map[rowKey]bool{}
			for _, row := range specialRows {
				if ofBlock(row.key()) {
					content.absentRows[row.key()] = true
				}
			}

			page := specialSheet().arrange(content)

			assertTops(t, specialRowsWithout(ofBlock, nil), page)
			assert.Empty(t, page.collapsed)
		})
	}

	for name, block := range map[string]blockID{
		"the acquirer": blockTaker, "the recipient": blockRecipient, "the intermediary": blockIntermediary,
	} {
		t.Run("should leave a single line in the place of "+name+" (C17)", func(t *testing.T) {
			page := specialSheet().arrange(without(block))

			title := page.rows[rowKey{block, rowTitle}]
			assert.True(t, page.collapsed[block])
			assert.InDelta(t, 0.32, title.height, 1e-9)
			assert.NotContains(t, page.rows, rowKey{block, rowName})
			assert.NotContains(t, page.rows, rowKey{block, rowAddress})
		})
	}
}

func TestSpecialSheet_ListLines(t *testing.T) {
	t.Parallel()
	lists := map[string]rowKey{
		"units": {blockProperty, rowUnits}, "goods": {blockGoods, rowGoods},
		"charges": {blockCondominium, rowCharges}, "discounts": {blockCondominium, rowDiscounts},
	}
	for name, key := range lists {
		for _, lines := range []int{0, 1, 2, 6} {
			content := fullPage(1)
			content.listLines = map[rowKey]int{key: lines}
			extra := map[rowKey]int{key: max(lines, 1) - 1}

			page := specialSheet().place(content)

			t.Run("should move down what is below "+strconv.Itoa(lines)+" lines of "+name+" by each one after the first (C17)", func(t *testing.T) {
				assertTops(t, specialRowsWithout(nothingGone, extra), page)
			})
		}
	}

	t.Run("should add up the lines of the lists, the description and what is absent (C17)", func(t *testing.T) {
		content := without(blockGoods, blockSimples)
		content.descriptionLines = 3
		content.absentRows = map[rowKey]bool{{blockProperty, rowLease}: true}
		content.listLines = map[rowKey]int{
			lists["units"]: 6, lists["goods"]: 11, lists["charges"]: 4, lists["discounts"]: 2,
		}

		page := specialSheet().place(content)

		assertTops(t, specialRowsWithout(func(key rowKey) bool {
			return key.block == blockGoods || key.block == blockSimples || key == rowKey{blockProperty, rowLease}
		}, map[rowKey]int{
			{blockService, rowDescription}: 2, lists["units"]: 5, lists["charges"]: 3, lists["discounts"]: 1,
		}), page)
		assert.InDelta(t, officialReceipt, page.receiptTop, 1e-9, "the receipt does not move")
	})

	t.Run("should take the lines of a list from the complementary information (C17)", func(t *testing.T) {
		content := without(blockTaker) // 1.62 cm more than the 0.89 of the text
		content.listLines = map[rowKey]int{lists["goods"]: 5}

		page := specialSheet().arrange(content)

		assert.Equal(t, 6, page.complementaryLines)
		assert.Empty(t, page.droppedRows)
	})

	t.Run("should give up the address of the intermediary for the lines of a list (C17)", func(t *testing.T) {
		content := fullPage(1)
		content.listLines = map[rowKey]int{lists["units"]: 2}

		page := specialSheet().arrange(content)

		assert.Equal(t, []rowKey{{blockIntermediary, rowAddress}}, page.droppedRows)
		assert.GreaterOrEqual(t, page.complementaryLines, 3)
	})
}

func TestSpecialSheet_EveryCombination(t *testing.T) {
	t.Parallel()
	blocks := []blockID{blockTaker, blockRecipient, blockIntermediary, blockProperty, blockGoods, blockCondominium, blockSimples}
	t.Run("should keep the rows in order, apart and above the receipt (C17)", func(t *testing.T) {
		for mask := range 1 << len(blocks) {
			content := pageContent{absentBlocks: map[blockID]bool{}}
			for i, block := range blocks {
				content.absentBlocks[block] = mask&(1<<i) != 0
			}
			for lines := 1; lines <= 9; lines++ {
				content.descriptionLines = lines

				page := specialSheet().arrange(content)

				end := 1.48
				for _, row := range specialRows {
					got, printed := page.rows[row.key()]
					if !printed {
						continue
					}
					require.InDelta(t, end, got.top, 1e-9, "absent %b, %d lines, block %d row %d", mask, lines, row.block, row.row)
					end = got.top + got.height
				}
				require.InDelta(t, officialReceipt, end, 1e-9)
				assertDescriptionGrown(t, specialSheet(), content, page)
				require.GreaterOrEqual(t, page.complementaryLines, 3)
				require.True(t, page.receipt)
				require.Empty(t, page.droppedRows)
			}
		}
	})
}

func TestContentOf_SpecialBlocks(t *testing.T) {
	t.Parallel()
	t.Run("should give every list of the fixture its lines and leave the ISSQN out (C22)", func(t *testing.T) {
		nfse, err := ParseXML([]byte(readFixture(t, "nfse_v102_especial.xml")))
		require.NoError(t, err)
		require.NoError(t, normalizeInvoice(nfse))
		pdf := newPageWriter()
		pdf.AddTTFFont("LiberationSans", embeddedFontReg)

		content := contentOf(pdf, nfse, calculation{})

		page := modelOf(nfse).sheet().arrange(content)
		assert.Equal(t, map[rowKey]int{
			{blockProperty, rowUnits}: 2, {blockGoods, rowGoods}: 2,
			{blockCondominium, rowCharges}: 3, {blockCondominium, rowDiscounts}: 2,
		}, page.listLines)
		for key := range page.listLines {
			assert.Contains(t, page.rows, key)
			assert.Contains(t, page.rows, rowKey{key.block, rowTitle})
		}
		for key := range page.rows {
			assert.NotEqual(t, blockISSQN, key.block)
		}
	})
}

// spaceLists are the four lists of the sheet, from the top of the page down.
var spaceLists = [4]rowKey{
	{blockProperty, rowUnits}, {blockGoods, rowGoods}, {blockCondominium, rowCharges}, {blockCondominium, rowDiscounts},
}

func withLists(content pageContent, lines [4]int) pageContent {
	content.listLines = map[rowKey]int{}
	for i, key := range spaceLists {
		content.listLines[key] = lines[i]
	}
	return content
}

func listsOf(page pageLayout) (lines [4]int) {
	for i, key := range spaceLists {
		lines[i] = page.listLines[key]
	}
	return lines
}

// TestSpecialSheet_LackOfSpace has the four parties and every row, with a
// description of more than 8 lines and longer and longer lists.
func TestSpecialSheet_LackOfSpace(t *testing.T) {
	t.Parallel()
	intermediary := rowKey{blockIntermediary, rowAddress}
	recipient := rowKey{blockRecipient, rowAddress}
	taker := rowKey{blockTaker, rowAddress}
	all := []rowKey{intermediary, recipient, taker}

	for _, tc := range []struct {
		name        string
		lists       [4]int
		dropped     []rowKey
		receipt     bool
		shown       [4]int
		description int // with what the last step frees beyond the minimum
	}{
		{"only the description", [4]int{1, 1, 1, 1}, nil, true, [4]int{1, 1, 1, 1}, 1},
		{"the address of the intermediary", [4]int{2, 1, 1, 1}, all[:1], true, [4]int{2, 1, 1, 1}, 3},
		{"the address of the intermediary and nothing else", [4]int{1, 4, 1, 1}, all[:1], true, [4]int{1, 4, 1, 1}, 1},
		{"then the address of the recipient", [4]int{1, 5, 1, 1}, all[:2], true, [4]int{1, 5, 1, 1}, 3},
		{"then the address of the taker", [4]int{1, 8, 1, 1}, all, true, [4]int{1, 8, 1, 1}, 3},
		{"nothing after the address of the taker", [4]int{6, 5, 1, 1}, all, true, [4]int{6, 5, 1, 1}, 1},
		{"then the receipt", [4]int{1, 11, 1, 1}, all, false, [4]int{1, 11, 1, 1}, 3},
		{"nothing after the receipt", [4]int{3, 11, 1, 1}, all, false, [4]int{3, 11, 1, 1}, 1},
		{"then a line of the longest list", [4]int{4, 11, 1, 1}, all, false, [4]int{4, 10, 1, 1}, 1},
		{"then lines of the longest list until it is as long as the others", [4]int{6, 11, 4, 1}, all, false, [4]int{6, 5, 4, 1}, 1},
		{"a line of the discounts before one of the charges as long", [4]int{4, 1, 6, 6}, all, false, [4]int{4, 1, 6, 5}, 1},
		{"a line of the charges before one of the goods as long", [4]int{2, 7, 7, 1}, all, false, [4]int{2, 7, 6, 1}, 1},
		{"a line of the goods before one of the units as long", [4]int{6, 6, 4, 1}, all, false, [4]int{6, 5, 4, 1}, 1},
		{"lines of every list when all are full", [4]int{6, 11, 6, 6}, all, false, [4]int{4, 4, 4, 4}, 1},
	} {
		t.Run("should give up "+tc.name+" (C17)", func(t *testing.T) {
			t.Parallel()
			page := specialSheet().arrange(withLists(fullPage(9), tc.lists))

			assert.Equal(t, tc.description, page.descriptionLines)
			assert.True(t, page.descriptionCut)
			assert.Equal(t, tc.dropped, page.droppedRows)
			assert.Equal(t, tc.receipt, page.receipt)
			assert.Equal(t, tc.shown, listsOf(page))
			assert.Equal(t, 3, page.complementaryLines)
		})
	}

	t.Run("should give the description what is left above the minimum, up to what it asks for (C17)", func(t *testing.T) {
		t.Parallel()
		// The recipient that is the acquirer leaves 1.63 cm: 10 lines with the 0.89
		// of the text, 5 of them for the lists.
		for wanted, given := range map[int]int{1: 1, 2: 2, 3: 3, 4: 3, 8: 3, 9: 3} {
			content := withLists(without(blockRecipient), [4]int{2, 2, 3, 2})
			content.descriptionLines = wanted

			page := specialSheet().arrange(content)

			assert.Equal(t, given, page.descriptionLines, "%d lines asked for", wanted)
			assert.Equal(t, given < wanted, page.descriptionCut)
			assert.Equal(t, 6-given, page.complementaryLines)
			assert.Empty(t, page.droppedRows)
			assert.True(t, page.receipt)
			assert.Equal(t, [4]int{2, 2, 3, 2}, listsOf(page))
		}
	})

	t.Run("should bring nothing else back when the description grows (C17)", func(t *testing.T) {
		t.Parallel()
		content := withLists(fullPage(2), [4]int{1, 11, 1, 1})

		page := specialSheet().arrange(content)

		assert.Equal(t, 2, page.descriptionLines, "all it asks for")
		assert.False(t, page.descriptionCut)
		assert.Equal(t, 4, page.complementaryLines)
		assert.Equal(t, all, page.droppedRows)
		assert.False(t, page.receipt)
	})

	t.Run("should leave the lists that are not printed out of the cuts (C17)", func(t *testing.T) {
		t.Parallel()
		content := withLists(without(blockGoods), [4]int{6, 11, 6, 6})
		content.absentRows = map[rowKey]bool{spaceLists[3]: true}
		narrow := specialSheet()
		narrow.minComplementaryLines = 15

		page := narrow.arrange(content)

		assert.Equal(t, [4]int{5, 11, 5, 6}, listsOf(page))
	})

	t.Run("should leave one record and what tells there are more in every list, and never cut one of two lines (C17)", func(t *testing.T) {
		t.Parallel()
		narrow := specialSheet()
		narrow.minComplementaryLines = 100

		page := narrow.arrange(withLists(fullPage(9), [4]int{6, 11, 2, 1}))

		assert.Equal(t, [4]int{2, 2, 2, 1}, listsOf(page))
		assert.Equal(t, 12, page.complementaryLines, "what is left of the page")
	})

	t.Run("should not change the lists it was given", func(t *testing.T) {
		t.Parallel()
		content := withLists(fullPage(9), [4]int{6, 11, 6, 6})
		specialSheet().arrange(content)
		assert.Equal(t, withLists(fullPage(9), [4]int{6, 11, 6, 6}), content)
	})
}

// TestSpecialSheet_EveryListSize goes through the sizes that decide something in
// each list, with fewer and fewer parties.
func TestSpecialSheet_EveryListSize(t *testing.T) {
	t.Parallel()
	parties := []blockID{blockIntermediary, blockRecipient, blockTaker}

	t.Run("should cut only for the minimum of 3 lines, in the order of the note, and always fit above the border (C17)", func(t *testing.T) {
		for present := range len(parties) + 1 {
			for _, units := range []int{1, 2, 3, 6} {
				for _, goods := range []int{1, 2, 7, 10, 11} {
					for _, charges := range []int{1, 2, 5, 6} {
						for _, discounts := range []int{1, 2, 4, 6} {
							for _, wanted := range []int{1, 3, 9} {
								asked := [4]int{units, goods, charges, discounts}
								content := withLists(without(parties[present:]...), asked)
								content.descriptionLines = wanted
								assertCuts(t, content, asked, present, specialSheet().arrange(content))
							}
						}
					}
				}
			}
		}
	})
}

// assertCuts checks that whatever the page left out was the next thing to leave
// and that nothing of it would fit.
func assertCuts(t *testing.T, content pageContent, asked [4]int, parties int, page pageLayout) {
	t.Helper()
	at := func(message string) string {
		return message + ": " + fmt.Sprint(asked, parties, content.descriptionLines)
	}
	bottom := officialReceipt
	if !page.receipt {
		bottom += 0.67
	}
	end := 1.48
	for _, row := range specialRows {
		if got, printed := page.rows[row.key()]; printed {
			require.InDelta(t, end, got.top, 1e-9, at("a gap or a row over another"))
			end = got.top + got.height
		}
	}
	require.InDelta(t, bottom, end, 1e-9, at("the text does not end at the receipt"))
	text := page.rows[rowKey{blockComplementary, rowText}]
	require.LessOrEqual(t, text.top+float64(page.complementaryLines)*0.2318, bottom, at("the text is over the receipt"))
	require.GreaterOrEqual(t, page.complementaryLines, 3, at("less than the minimum"))

	shown, longest, listCut := listsOf(page), 0, false
	for _, lines := range shown {
		longest = max(longest, lines)
	}
	for i := range shown {
		require.LessOrEqual(t, shown[i], asked[i], at("lines nobody asked for"))
		if shown[i] < asked[i] {
			listCut = true
			require.GreaterOrEqual(t, shown[i], 2, at("a list without any record"))
			require.GreaterOrEqual(t, shown[i], longest-1, at("a shorter list was cut before a longer one"))
		}
	}

	// Each thing left out, given back alone, leaves less than the minimum.
	assertDescriptionGrown(t, specialSheet(), content, page)
	short := func(content pageContent) bool { return specialSheet().place(content).complementaryLines < 3 }
	whole := min(content.descriptionLines, 8)
	require.Equal(t, page.descriptionLines < content.descriptionLines, page.descriptionCut)
	content.descriptionLines = whole
	require.Equal(t, short(content), page.descriptionLines < whole || len(page.droppedRows) > 0 || !page.receipt || listCut,
		at("something was cut with room for everything, or nothing without it"))
	content.descriptionLines = 1
	content.absentRows = map[rowKey]bool{}
	for _, dropped := range page.droppedRows {
		require.True(t, short(content), at("an address left without need"))
		content.absentRows[dropped] = true
	}
	if !page.receipt {
		require.True(t, short(content), at("the receipt left without need"))
		require.Len(t, page.droppedRows, parties, at("the receipt left before an address"))
		content.withoutReceipt = true
	}
	if listCut {
		require.True(t, short(content), at("a list was cut without need"))
		require.False(t, page.receipt, at("a list was cut before the receipt left"))
		require.Equal(t, 3, page.complementaryLines, at("a list was cut more than it had to"))
	}
}

func TestLinesOfLists(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ limit, records, lines, shown int }{
		{5, 0, 0, 0}, {5, 1, 1, 1}, {5, 4, 4, 4}, {5, 5, 5, 5}, {5, 6, 6, 5}, {5, 100_000, 6, 5},
		{10, 0, 0, 0}, {10, 1, 1, 1}, {10, 9, 9, 9}, {10, 10, 10, 10}, {10, 11, 11, 10}, {10, 100_000, 11, 10},
	} {
		t.Run(fmt.Sprintf("should show %d of %d records in %d lines, %d at most (C22)", tc.shown, tc.records, tc.lines, tc.limit), func(t *testing.T) {
			assert.Equal(t, tc.lines, linesOf(tc.records, tc.limit))
			assert.Equal(t, tc.shown, recordsIn(tc.lines, tc.records, tc.limit))
		})
	}

	for _, tc := range []struct{ limit, records, lines, shown int }{
		{5, 1, 0, 0}, {5, 1, 1, 1}, {5, 2, 1, 0}, {5, 5, 4, 3}, {5, 6, 5, 4}, {5, 6, 2, 1}, {5, 6, 9, 5}, {5, 100_000, 3, 2},
		{10, 10, 9, 8}, {10, 11, 10, 9}, {10, 11, 2, 1}, {10, 11, 1, 0}, {10, 11, 20, 10}, {10, 100_000, 5, 4},
	} {
		t.Run(fmt.Sprintf("should leave a line to tell there are more with %d records, %d at most, in %d lines (C17)", tc.records, tc.limit, tc.lines), func(t *testing.T) {
			assert.Equal(t, tc.shown, recordsIn(tc.lines, tc.records, tc.limit))
		})
	}
}

// drawingContext is a page ready for a block, with room for these lines of lists.
func drawingContext(nfse *NFSe, lines map[rowKey]int) blockContext {
	pdf := newPageWriter()
	pdf.AddTTFFont("LiberationSans", embeddedFontReg)
	pdf.AddTTFFont("LiberationSans-Bold", embeddedFontBold)
	page := specialSheet().place(pageContent{descriptionLines: 1, listLines: lines})
	return blockContext{pdf: pdf, nfse: nfse, model: modelSpecial, page: page}
}

func TestList_Reads(t *testing.T) {
	t.Parallel()
	key := spaceLists[1]
	for _, tc := range []struct {
		name           string
		lines          map[rowKey]int
		records, limit int
		read           []int
	}{
		{"every record of a short list", map[rowKey]int{key: 3}, 3, 10, []int{0, 1, 2}},
		{"the first 5 of a million", map[rowKey]int{key: 6}, 1_000_000, 5, []int{0, 1, 2, 3, 4}},
		{"the first 10 of a million", map[rowKey]int{key: 11}, 1_000_000, 10, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}},
		{"the first 2 of a million in 3 lines", map[rowKey]int{key: 3}, 1_000_000, 10, []int{0, 1}},
		{"the only record with no lines given to the list", nil, 1, 10, []int{0}},
		{"the only record with zero lines given to the list", map[rowKey]int{key: 0}, 1, 10, []int{0}},
	} {
		t.Run("should read "+tc.name+", each once (C5, C17, C22)", func(t *testing.T) {
			t.Parallel()
			b := drawingContext(&NFSe{}, tc.lines)
			b.block = key.block
			var read []int
			b.list(key.row, tc.records, tc.limit, listColumn{1, 1, "Label", func(record int) string {
				read = append(read, record)
				return "Value"
			}})
			require.NoError(t, b.pdf.err)
			assert.Equal(t, tc.read, read)
		})
	}
}

// TestSpecialBlocks_ReadOnlyWhatIsShown counts allocations, which every record that
// is read makes, so it does not run in parallel.
func TestSpecialBlocks_ReadOnlyWhatIsShown(t *testing.T) {
	const few, many = 12, 50_000
	for name, tc := range map[string]struct {
		draw func(blockContext)
		fill func(group *IBSCBSNode, records int)
	}{
		"units": {drawPropertyBlock, func(group *IBSCBSNode, records int) {
			unit := UnidImobNode{InscImobFisc: "IMOB-1"}
			unit.End.XLgr, unit.End.Nro = "Rua Inventada", "7"
			group.Imovel.GUnidImob = slices.Repeat([]UnidImobNode{unit}, records)
		}},
		"goods": {drawGoodsBlock, func(group *IBSCBSNode, records int) {
			group.BensMoveis = slices.Repeat([]BemMovelNode{{CNCMBemMovel: "84713012", XNCMBemMovel: "Notebook", QtdNCMBemMovel: "7"}}, records)
		}},
		"charges and discounts": {drawCondominiumBlock, func(group *IBSCBSNode, records int) {
			group.Condominios.GCobranca = slices.Repeat([]CobrancaCondominioNode{{TpCobranca: "99", XTpCobranca: "Taxa", VCobranca: "1234.50"}}, records)
			group.Condominios.GDesconto = slices.Repeat([]DescontoCondominioNode{{TpDesconto: "1", XTpDesconto: "Abatimento", VDesconto: "1234.50"}}, records)
		}},
	} {
		t.Run("should draw as much for 50,000 "+name+" as for 12 (C5, C22)", func(t *testing.T) {
			allocations := func(records int) float64 {
				nfse := &NFSe{}
				tc.fill(&nfse.InfNFSe.DPS.InfDPS.IBSCBS, records)
				pdf := newPageWriter()
				pdf.AddTTFFont("LiberationSans", embeddedFontReg)
				lines := contentOf(pdf, nfse, calculation{}).listLines
				b := drawingContext(nfse, lines)
				tc.draw(b)
				require.NoError(t, b.pdf.err)
				return testing.AllocsPerRun(3, func() {
					contentOf(pdf, nfse, calculation{})
					tc.draw(b)
				})
			}
			assert.InDelta(t, allocations(few), allocations(many), 200)
		})
	}
}

func TestContentOf_PartOfTheError(t *testing.T) {
	t.Parallel()
	for code, part := range map[string]string{"990301": "OPERAÇÃO / FORNECIMENTO", "070201": "SERVIÇO PRESTADO"} {
		t.Run("should name the block that the model of "+code+" has when measuring fails (C10)", func(t *testing.T) {
			t.Parallel()
			nfse := &NFSe{}
			nfse.InfNFSe.DPS.InfDPS.Serv.CServ.CTribNac = code
			pdf := newPageWriter() // without the font

			contentOf(pdf, nfse, calculation{})

			require.Error(t, pdf.err)
			assert.Contains(t, pdf.err.Error(), "pdf: falha ao gerar o DANFSe ("+part+"): ")
		})
	}
}
