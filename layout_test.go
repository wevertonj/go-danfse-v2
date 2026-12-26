package danfse

import (
	"fmt"
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type rowTop struct {
	block blockID
	row   rowID
	top   float64
}

// officialRows are the tops (cm) of the technical note for the full page, in
// the order they are printed.
var officialRows = []rowTop{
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
	{blockISSQN, rowTitle, 15.10},
	{blockISSQN, rowSecond, 15.74},
	{blockISSQN, rowThird, 16.40},
	{blockISSQN, rowFourth, 17.04},
	{blockFederal, rowTitle, 17.69},
	{blockFederal, rowSecond, 18.34},
	{blockIBSCBS, rowTitle, 18.99},
	{blockIBSCBS, rowSecond, 19.63},
	{blockIBSCBS, rowThird, 20.28},
	{blockIBSCBS, rowFourth, 20.93},
	{blockSimples, rowTitle, 21.57},
	{blockSimples, rowSecond, 22.22},
	{blockTotals, rowTitle, 22.87},
	{blockTotals, rowSecond, 23.56},
	{blockComplementary, rowTitle, 24.25},
	{blockComplementary, rowText, 24.65},
}

const officialReceipt = 28.14

func (r rowTop) key() rowKey { return rowKey{r.block, r.row} }

// assertTops checks that the page has exactly the rows of want, at their tops.
func assertTops(t *testing.T, want []rowTop, page pageLayout) {
	t.Helper()
	assert.Len(t, page.rows, len(want))
	for _, row := range want {
		got, printed := page.rows[row.key()]
		if assert.True(t, printed, "block %d row %d is missing", row.block, row.row) {
			assert.InDelta(t, row.top, got.top, 1e-9, "block %d row %d", row.block, row.row)
		}
	}
}

// movedUp returns the official rows without the ones of gone, those after each
// moved up by the height given for the block or row that left.
func movedUp(gone func(rowTop) bool, first rowTop, by float64) []rowTop {
	var rows []rowTop
	for _, row := range officialRows {
		if gone(row) {
			continue
		}
		if row.top > first.top {
			row.top -= by
		}
		rows = append(rows, row)
	}
	return rows
}

func officialRow(t *testing.T, block blockID, row rowID) rowTop {
	t.Helper()
	for _, r := range officialRows {
		if r.key() == (rowKey{block, row}) {
			return r
		}
	}
	require.Fail(t, "row not in the technical note")
	return rowTop{}
}

func fullPage(descriptionLines int) pageContent {
	return pageContent{descriptionLines: descriptionLines}
}

func without(blocks ...blockID) pageContent {
	content := fullPage(1)
	content.absentBlocks = map[blockID]bool{}
	for _, block := range blocks {
		content.absentBlocks[block] = true
	}
	return content
}

func TestStandardSheet_FullPage(t *testing.T) {
	t.Parallel()
	page := standardSheet().arrange(fullPage(1))

	t.Run("should put every row where the technical note does (C16)", func(t *testing.T) {
		assertTops(t, officialRows, page)
		assert.InDelta(t, officialReceipt, page.receiptTop, 1e-9)
		assert.True(t, page.receipt)
	})

	t.Run("should make each row end where the next one starts (C16)", func(t *testing.T) {
		for i, row := range officialRows {
			end := officialReceipt
			if i+1 < len(officialRows) {
				end = officialRows[i+1].top
			}
			assert.InDelta(t, end-row.top, page.rows[row.key()].height, 1e-9, "block %d row %d", row.block, row.row)
		}
	})

	t.Run("should leave 15 lines to the complementary information (C17)", func(t *testing.T) {
		assert.Equal(t, 1, page.descriptionLines)
		assert.Equal(t, 15, page.complementaryLines)
	})
}

func TestStandardSheet_AbsentBlocks(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		block  blockID
		height float64 // of the whole block in the technical note
		left   float64 // height of what stays in its place
	}{
		{"the taker", blockTaker, 1.94, 0.32},
		{"the recipient", blockRecipient, 1.95, 0.32},
		{"the intermediary", blockIntermediary, 1.93, 0.32},
		{"the ISSQN", blockISSQN, 2.59, 0.32},
		{"the Simples Nacional", blockSimples, 1.30, 0},
	} {
		t.Run("should move up what is below "+tc.name+" when it is absent (C17)", func(t *testing.T) {
			title := officialRow(t, tc.block, rowTitle)
			want := movedUp(func(r rowTop) bool {
				return r.block == tc.block && (r.row != rowTitle || tc.left == 0)
			}, title, tc.height-tc.left)

			page := standardSheet().arrange(without(tc.block))

			assertTops(t, want, page)
			assert.Equal(t, tc.left > 0, page.collapsed[tc.block])
			assert.InDelta(t, tc.left, page.rows[title.key()].height, 1e-9)
			assert.InDelta(t, officialReceipt, page.receiptTop, 1e-9, "the receipt does not move")
			assert.Equal(t, int((3.49+tc.height-tc.left)/0.2318), page.complementaryLines)
		})
	}

	t.Run("should keep one line for each absent block when all are absent (C17)", func(t *testing.T) {
		content := without(blockTaker, blockRecipient, blockIntermediary, blockISSQN, blockSimples)
		content.descriptionLines = 8

		page := standardSheet().arrange(content)

		const grown = 7 * 0.2318
		for _, want := range []rowTop{
			{blockProvider, rowRegimes, 6.28},
			{blockTaker, rowTitle, 6.93},
			{blockRecipient, rowTitle, 7.25},
			{blockIntermediary, rowTitle, 7.57},
			{blockService, rowTitle, 7.89},
			{blockService, rowDescription, 9.60},
			{blockISSQN, rowTitle, 10.24 + grown},
			{blockFederal, rowTitle, 10.56 + grown},
			{blockIBSCBS, rowTitle, 11.86 + grown},
			{blockTotals, rowTitle, 14.44 + grown},
			{blockComplementary, rowTitle, 15.82 + grown},
			{blockComplementary, rowText, 16.22 + grown},
		} {
			assert.InDelta(t, want.top, page.rows[want.key()].top, 1e-9, "block %d row %d", want.block, want.row)
		}
		assert.Equal(t, 8, page.descriptionLines)
		assert.Equal(t, 44, page.complementaryLines, "10.30 cm of lines")
	})
}

func TestStandardSheet_AbsentRows(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		key    rowKey
		height float64
	}{
		{"the Simples Nacional activity", rowKey{blockService, rowActivity}, 0.66},
		{"the special regime", rowKey{blockISSQN, rowSecond}, 0.66},
		{"the municipal benefit", rowKey{blockISSQN, rowThird}, 0.64},
		{"PIS and COFINS", rowKey{blockFederal, rowSecond}, 0.65},
	} {
		t.Run("should move up what is below the row of "+tc.name+" when it is absent (C17)", func(t *testing.T) {
			content := fullPage(1)
			content.absentRows = map[rowKey]bool{tc.key: true}

			page := standardSheet().arrange(content)

			assertTops(t, movedUp(func(r rowTop) bool { return r.key() == tc.key },
				officialRow(t, tc.key.block, tc.key.row), tc.height), page)
			assert.Empty(t, page.droppedRows, "the row was not there to be dropped")
		})
	}
}

func TestStandardSheet_Description(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		wanted, lines, complementary int
		cut                          bool
	}{
		{0, 1, 15, false},
		{1, 1, 15, false},
		{2, 2, 14, false},
		{8, 8, 8, false},
		{9, 8, 8, true},
	} {
		t.Run(fmt.Sprintf("should give %d lines to a description of %d on the full page (C17)", tc.lines, tc.wanted), func(t *testing.T) {
			page := standardSheet().arrange(fullPage(tc.wanted))

			assert.Equal(t, tc.lines, page.descriptionLines)
			assert.Equal(t, tc.cut, page.descriptionCut)
			assert.Equal(t, tc.complementary, page.complementaryLines)
			assert.InDelta(t, 15.10+float64(tc.lines-1)*0.2318, page.rows[rowKey{blockISSQN, rowTitle}].top, 1e-9)
			assert.True(t, page.receipt)
			assert.Empty(t, page.droppedRows)
		})
	}
}

// TestArrange_LackOfSpace asks for more lines of complementary information than
// the note has room for, since the standard page never gets there by itself.
func TestArrange_LackOfSpace(t *testing.T) {
	t.Parallel()
	address := func(block blockID) rowKey { return rowKey{block, rowAddress} }
	intermediary, recipient, taker := address(blockIntermediary), address(blockRecipient), address(blockTaker)
	arrange := func(minimum int) pageLayout {
		tight := standardSheet()
		tight.minComplementaryLines = minimum
		return tight.arrange(fullPage(8))
	}

	for _, tc := range []struct {
		name           string
		first, last    int // minimums of lines that ask for this step and no other
		grown          int // lines of description that the first of them leaves room for
		description    int // and the last one
		dropped        []rowKey
		receipt        bool
		complementary  int // with the description of the last one
		serviceMovedUp float64
	}{
		{"nothing", 1, 8, 8, 8, nil, true, 8, 0},
		{"the description", 9, 15, 7, 1, nil, true, 15, 0},
		{"then the address of the intermediary", 16, 17, 2, 1, []rowKey{intermediary}, true, 17, 0.64},
		{"then the address of the recipient", 18, 20, 3, 1, []rowKey{intermediary, recipient}, true, 20, 1.30},
		{"then the address of the taker", 21, 23, 3, 1, []rowKey{intermediary, recipient, taker}, true, 23, 1.95},
		{"then the receipt", 24, 26, 3, 1, []rowKey{intermediary, recipient, taker}, false, 26, 1.95},
	} {
		t.Run("should give up "+tc.name+" for the minimum of lines (C17)", func(t *testing.T) {
			for minimum, description := range map[int]int{tc.first: tc.grown, tc.last: tc.description} {
				page := arrange(minimum)

				assert.Equal(t, description, page.descriptionLines, "minimum %d", minimum)
				assert.Equal(t, description < 8, page.descriptionCut, "minimum %d", minimum)
				assert.Equal(t, tc.dropped, page.droppedRows, "minimum %d", minimum)
				for _, key := range tc.dropped {
					assert.NotContains(t, page.rows, key)
				}
				assert.Equal(t, tc.receipt, page.receipt, "minimum %d", minimum)
				assert.Equal(t, tc.complementary-(description-tc.description), page.complementaryLines, "minimum %d", minimum)
				assert.InDelta(t, 12.75-tc.serviceMovedUp, page.rows[rowKey{blockService, rowTitle}].top, 1e-9)
			}
		})
	}

	t.Run("should skip the address of an absent block (C17)", func(t *testing.T) {
		tight := standardSheet()
		tight.minComplementaryLines = 24
		content := without(blockIntermediary)

		page := tight.arrange(content)

		assert.Equal(t, []rowKey{recipient}, page.droppedRows)
		assert.True(t, page.receipt)
	})

	t.Run("should give the lines there are when nothing else can leave (C17)", func(t *testing.T) {
		page := arrange(100)

		assert.False(t, page.receipt)
		assert.Equal(t, 26, page.complementaryLines)
	})

	t.Run("should shorten the description by the one line that would leave 7 (C17)", func(t *testing.T) {
		longer := standardSheet()
		for i := range longer.blocks {
			for j := range longer.blocks[i].rows {
				if longer.blocks[i].rows[j].top > 13.80 {
					longer.blocks[i].rows[j].top += 0.23
				}
			}
		}

		page := longer.arrange(fullPage(8))

		assert.Equal(t, 7, page.descriptionLines)
		assert.True(t, page.descriptionCut)
		assert.Equal(t, 8, page.complementaryLines)
		assert.Empty(t, page.droppedRows)
	})

	t.Run("should give the description every line it asks for that the minimum leaves (C17)", func(t *testing.T) {
		for minimum := 1; minimum <= 27; minimum++ {
			for wanted := 1; wanted <= 10; wanted++ {
				tight := standardSheet()
				tight.minComplementaryLines = minimum
				content := fullPage(wanted)
				assertDescriptionGrown(t, tight, content, tight.arrange(content))
			}
		}
	})

	t.Run("should not change the content it was given", func(t *testing.T) {
		tight := standardSheet()
		tight.minComplementaryLines = 100
		content := fullPage(8)
		content.absentRows = map[rowKey]bool{}

		tight.arrange(content)

		assert.Empty(t, content.absentRows)
	})
}

// assertDescriptionGrown checks that the description has no more lines than it asks
// for nor than 8, and that, when it has less, another one would leave the
// complementary information without its minimum.
func assertDescriptionGrown(t *testing.T, s sheet, content pageContent, page pageLayout) {
	t.Helper()
	wanted := content.descriptionLines
	require.LessOrEqual(t, page.descriptionLines, min(wanted, 8))
	require.Equal(t, page.descriptionLines < wanted, page.descriptionCut)
	if page.descriptionLines == min(wanted, 8) {
		return
	}
	content.descriptionLines = page.descriptionLines + 1
	content.listLines = page.listLines
	content.withoutReceipt = !page.receipt
	content.absentRows = maps.Clone(content.absentRows)
	if content.absentRows == nil {
		content.absentRows = map[rowKey]bool{}
	}
	for _, dropped := range page.droppedRows {
		content.absentRows[dropped] = true
	}
	require.Less(t, s.place(content).complementaryLines, s.minComplementaryLines,
		"%d of the %d lines of description, with room for one more", page.descriptionLines, wanted)
}

func TestStandardSheet_EveryCombination(t *testing.T) {
	t.Parallel()
	blocks := []blockID{blockTaker, blockRecipient, blockIntermediary, blockISSQN, blockSimples}
	rows := []rowKey{{blockService, rowActivity}, {blockISSQN, rowSecond}, {blockISSQN, rowThird}, {blockFederal, rowSecond}}

	t.Run("should keep the rows in order, apart and above the receipt (C17)", func(t *testing.T) {
		for mask := range 1 << (len(blocks) + len(rows)) {
			content := pageContent{absentBlocks: map[blockID]bool{}, absentRows: map[rowKey]bool{}}
			for i, block := range blocks {
				content.absentBlocks[block] = mask&(1<<i) != 0
			}
			for i, row := range rows {
				content.absentRows[row] = mask&(1<<(len(blocks)+i)) != 0
			}
			for lines := 1; lines <= 9; lines++ {
				content.descriptionLines = lines

				page := standardSheet().arrange(content)

				end := 1.48
				for _, row := range officialRows {
					got, printed := page.rows[row.key()]
					if !printed {
						continue
					}
					require.InDelta(t, end, got.top, 1e-9, "absent %b, %d lines, block %d row %d", mask, lines, row.block, row.row)
					require.GreaterOrEqual(t, got.height, 0.32-1e-9)
					end = got.top + got.height
				}
				require.InDelta(t, officialReceipt, end, 1e-9)
				text := page.rows[rowKey{blockComplementary, rowText}]
				require.LessOrEqual(t, text.top+float64(page.complementaryLines)*0.2318, officialReceipt)
				require.Equal(t, min(lines, 8), page.descriptionLines)
				require.GreaterOrEqual(t, page.complementaryLines, 8)
				require.True(t, page.receipt)
				require.Empty(t, page.droppedRows)
			}
		}
	})
}
