package danfse

import "slices"

// What the DANFSe Especial has of its own, in cm, as in item 3.4.1 of NT
// 008/2026 v1.03.01. The rest of the page is the one of layout.go.

// specialEnvironmentTop is where the type of environment goes, right below the
// sentence that takes the place of the municipality.
const specialEnvironmentTop = 0.90

// How many records of each list the page shows (notes 5 and 6).
const (
	maxUnits     = 5
	maxGoods     = 10
	maxCharges   = 5
	maxDiscounts = 5
)

// moreRecords is the last line of a list that has more records than it shows
// (notes 5 and 6).
const moreRecords = "(...)"

// linesOf is how many lines a list of records asks for: one each, up to limit,
// and one more to tell that there are others.
func linesOf(records, limit int) int {
	return min(records, limit+1)
}

// recordsIn is how many of the records fit in the lines the page gave to their
// list. When it is less than all of them, the last line is left to moreRecords.
func recordsIn(lines, records, limit int) int {
	if records <= min(lines, limit) {
		return records
	}
	return max(min(lines-1, limit), 0)
}

// shortenLongestList takes a line from the longest list on the page, false when
// none has a line to spare: each keeps a record and the line that tells there are
// others. Of lists as long as each other, the lowest on the page is shortened.
func (s sheet) shortenLongestList(content pageContent) bool {
	var longest rowKey
	lines := 2
	for _, block := range s.blocks {
		for _, row := range block.rows {
			key := rowKey{block.id, row.row}
			if content.absentBlocks[block.id] || content.absentRows[key] {
				continue
			}
			if own := linesAt(content.listLines, key); own >= lines {
				longest, lines = key, own
			}
		}
	}
	if lines == 2 {
		return false
	}
	content.listLines[longest]--
	return true
}

// anyFilled tells whether any record has something to show, even past the ones the
// page has room for.
func anyFilled[T comparable](records []T) bool {
	var empty T
	return slices.ContainsFunc(records, func(record T) bool { return record != empty })
}

func specialSheet() sheet {
	return sheet{
		receiptTop:            28.14,
		minComplementaryLines: 3,
		blocks: []sheetBlock{
			{id: blockIdentification, rows: []sheetRow{
				{rowAccessKey, 1.48}, {rowNumber, 2.27}, {rowDPS, 2.96}, {rowStatus, 3.65},
			}},
			{id: blockProvider, rows: []sheetRow{
				{rowTitle, 4.34}, {rowName, 4.99}, {rowAddress, 5.62}, {rowRegimes, 6.28},
			}},
			{id: blockTaker, singleLine: true, rows: []sheetRow{
				{rowTitle, 6.93}, {rowName, 7.57}, {rowAddress, 8.22},
			}},
			{id: blockRecipient, singleLine: true, rows: []sheetRow{
				{rowTitle, 8.87}, {rowName, 9.52}, {rowAddress, 10.16},
			}},
			{id: blockIntermediary, singleLine: true, rows: []sheetRow{
				{rowTitle, 10.82}, {rowName, 11.46}, {rowAddress, 12.11},
			}},
			{id: blockService, rows: []sheetRow{
				{rowTitle, 12.75}, {rowCodeText, 13.40}, {rowActivity, 13.80}, {rowDescription, 14.46},
			}},
			{id: blockProperty, rows: []sheetRow{
				{rowTitle, 15.10}, {rowLease, 15.75}, {rowUnits, 16.40},
			}},
			{id: blockGoods, rows: []sheetRow{
				{rowTitle, 17.05}, {rowGoods, 17.69},
			}},
			{id: blockCondominium, rows: []sheetRow{
				{rowTitle, 18.34}, {rowCharges, 18.99}, {rowDiscounts, 19.64},
			}},
			{id: blockFederal, rows: []sheetRow{
				{rowTitle, 20.28}, {rowSecond, 20.94},
			}},
			{id: blockIBSCBS, rows: []sheetRow{
				{rowTitle, 21.58}, {rowSecond, 22.22}, {rowThird, 22.87}, {rowFourth, 23.52},
			}},
			{id: blockSimples, rows: []sheetRow{
				{rowTitle, 24.17}, {rowSecond, 24.82},
			}},
			{id: blockTotals, rows: []sheetRow{
				{rowTitle, 25.47}, {rowSecond, 26.15},
			}},
			{id: blockComplementary, rows: []sheetRow{
				{rowTitle, 26.84}, {rowText, 27.25},
			}},
		},
	}
}
