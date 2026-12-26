package danfse

import (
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
