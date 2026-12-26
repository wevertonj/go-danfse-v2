package danfse

import "maps"

// Every position of the page is here, in cm, as in item 2.4.5 of NT 008/2026
// v1.03.01, except what only the DANFSe Especial has, in layout_special.go.
// Nothing in this file touches the PDF: what depends on the font is measured
// before and comes in as a number of lines.

// Horizontal grid.
const (
	colX1   = 0.30
	colX2   = 5.41
	colX3   = 10.51
	colX4   = 15.62
	colXEnd = 20.60 // limit of the text in the last column

	columnWidth = 5.09
	fullWidth   = 20.40 // the four columns
	rightEdge   = 20.70 // where the lines and the shading end

	// textInset keeps the text off the frame at its left: the page border in the
	// first column, the box in the receipt.
	textInset = 0.10

	descriptionWidth   = 20.05
	complementaryWidth = 20.00
)

// columnX is the left edge of a column, from 1 to 4.
func columnX(column int) float64 {
	return [...]float64{colX1, colX2, colX3, colX4}[column-1]
}

// textX is where the text of a column starts.
func textX(column int) float64 {
	if column == 1 {
		return colX1 + textInset
	}
	return columnX(column)
}

// textLimit is where the next column starts, or the text of the page ends.
func textLimit(column int) float64 {
	return [...]float64{colX2, colX3, colX4, colXEnd}[column-1]
}

// What does not move with the content of the invoice.
const (
	pageEdge   = 0.15
	pageWidth  = 20.70
	pageHeight = 29.40

	headerTop          = 0.30
	headerHeight       = 1.16
	logoX              = 0.49
	logoTop            = 0.44
	logoWidth          = 4.00
	logoHeight         = 0.85
	headerTitleTop     = 0.35
	headerTitleStep    = 0.30
	headerTitleWidth   = 10.19
	municipalityStep   = 0.32 // two lines in the 0.64 of the field
	generatorTop       = 0.97
	environmentTypeTop = 1.22

	qrX              = 17.48
	qrTop            = 1.67
	qrSide           = 1.52
	authenticityX    = 15.80
	authenticityTop  = 3.36
	authenticityStep = 0.20

	receiptHeight = 0.67
	// receiptGutter is less than colGutter for the longest number and the key of
	// the widest alphanumeric CNPJ to stay whole.
	receiptGutter = 0.05
)

const (
	// labelOffset and valueOffset are the distances from the top of a row to its
	// label (or block title) and to its value. A text without a label starts at
	// the very top of its row.
	labelOffset = 0.07
	valueOffset = 0.37

	// singleLineHeight is what is left of an absent block (notes 2 to 4).
	singleLineHeight = 0.32

	// lineStep is how far MultiCell goes down for each line of 7 pt, rounded up
	// so that many lines do not reach the receipt nor pass the height they are
	// given, which would make MultiCell drop the last one.
	lineStep = 0.2318

	maxDescriptionLines = 8
)

type blockID int

const (
	blockIdentification blockID = iota + 1
	blockProvider
	blockTaker
	blockRecipient
	blockIntermediary
	blockService
	blockISSQN
	blockFederal
	blockIBSCBS
	blockSimples
	blockTotals
	blockComplementary

	// Only in the DANFSe Especial.
	blockProperty
	blockGoods
	blockCondominium
)

type rowID int

// The first row of a block is rowTitle, except in blockIdentification, which has
// no title.
const (
	rowTitle rowID = iota + 1
	rowSecond
	rowThird
	rowFourth

	rowAccessKey
	rowNumber
	rowDPS
	rowStatus

	rowName
	rowAddress
	rowRegimes

	rowCodeText
	rowActivity
	rowDescription

	rowText

	rowLease
	rowUnits
	rowGoods
	rowCharges
	rowDiscounts
)

type rowKey struct {
	block blockID
	row   rowID
}

// sheetRow is a row and its top on the page that has every row and a single line
// of description.
type sheetRow struct {
	row rowID
	top float64
}

type sheetBlock struct {
	id   blockID
	rows []sheetRow
	// singleLine tells that the absent block leaves one line in its place,
	// instead of nothing.
	singleLine bool
}

// sheet is a model of DANFSe: its blocks from top to bottom. The last row is the
// text of the complementary information, which takes what is left of the page.
type sheet struct {
	blocks                []sheetBlock
	receiptTop            float64
	minComplementaryLines int
}

func standardSheet() sheet {
	return sheet{
		receiptTop:            28.14,
		minComplementaryLines: 8,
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
			{id: blockISSQN, singleLine: true, rows: []sheetRow{
				{rowTitle, 15.10}, {rowSecond, 15.74}, {rowThird, 16.40}, {rowFourth, 17.04},
			}},
			{id: blockFederal, rows: []sheetRow{
				{rowTitle, 17.69}, {rowSecond, 18.34},
			}},
			{id: blockIBSCBS, rows: []sheetRow{
				{rowTitle, 18.99}, {rowSecond, 19.63}, {rowThird, 20.28}, {rowFourth, 20.93},
			}},
			{id: blockSimples, rows: []sheetRow{
				{rowTitle, 21.57}, {rowSecond, 22.22},
			}},
			{id: blockTotals, rows: []sheetRow{
				{rowTitle, 22.87}, {rowSecond, 23.56},
			}},
			{id: blockComplementary, rows: []sheetRow{
				{rowTitle, 24.25}, {rowText, 24.65},
			}},
		},
	}
}

// pageContent is what the invoice has to show, as far as the layout cares.
type pageContent struct {
	absentBlocks map[blockID]bool
	absentRows   map[rowKey]bool
	// descriptionLines is how many lines the description takes when nothing is cut.
	descriptionLines int
	// listLines is how many lines each row that is a list has. A row that is not
	// here has one.
	listLines      map[rowKey]int
	withoutReceipt bool
}

type placedRow struct {
	top, height float64
}

// pageLayout tells where each printed row is; the others are not in rows.
type pageLayout struct {
	rows map[rowKey]placedRow
	// collapsed has the absent blocks that keep a single line, at rowTitle.
	collapsed map[blockID]bool

	// Lines the texts and the lists have room for.
	descriptionLines   int
	complementaryLines int
	listLines          map[rowKey]int

	receipt    bool
	receiptTop float64

	// What the invoice has and the page does not show.
	descriptionCut bool
	droppedRows    []rowKey
}

// arrange places content on the sheet. While the complementary information lacks
// its minimum of lines, the page gives up one thing at a time: the description
// goes back to one line, the address rows of the parties leave, then the receipt
// does and then the lists lose their last lines.
func (s sheet) arrange(content pageContent) pageLayout {
	wanted := max(content.descriptionLines, 1)
	content.descriptionLines = min(wanted, maxDescriptionLines)
	absent := maps.Clone(content.absentRows)
	if absent == nil {
		absent = map[rowKey]bool{}
	}
	content.absentRows = absent
	content.listLines = maps.Clone(content.listLines)

	var dropped []rowKey
	drop := func(block blockID) func() {
		return func() {
			key := rowKey{block, rowAddress}
			if !content.absentBlocks[block] && !absent[key] {
				absent[key] = true
				dropped = append(dropped, key)
			}
		}
	}
	page := s.place(content)
	for _, giveUp := range []func(){
		func() { content.descriptionLines = 1 },
		drop(blockIntermediary),
		drop(blockRecipient),
		drop(blockTaker),
		func() { content.withoutReceipt = true },
	} {
		if page.complementaryLines >= s.minComplementaryLines {
			break
		}
		giveUp()
		page = s.place(content)
	}
	for page.complementaryLines < s.minComplementaryLines && s.shortenLongestList(content) {
		page = s.place(content)
	}

	page.descriptionCut = wanted > page.descriptionLines
	page.droppedRows = dropped
	return page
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

// linesAt is how many lines the row has. One that is not in listLines has one.
func linesAt(listLines map[rowKey]int, key rowKey) int {
	return max(listLines[key], 1)
}

// place stacks the rows of content, each as high as on the full page.
func (s sheet) place(content pageContent) pageLayout {
	page := pageLayout{
		rows:             map[rowKey]placedRow{},
		collapsed:        map[blockID]bool{},
		descriptionLines: content.descriptionLines,
		listLines:        content.listLines,
		receipt:          !content.withoutReceipt,
		receiptTop:       s.receiptTop,
	}
	bottom := s.receiptTop
	if content.withoutReceipt {
		bottom += receiptHeight
	}

	y := s.blocks[0].rows[0].top
	put := func(key rowKey, height float64) {
		page.rows[key] = placedRow{top: y, height: height}
		y += height
	}
	for i, block := range s.blocks {
		if content.absentBlocks[block.id] {
			if block.singleLine {
				page.collapsed[block.id] = true
				put(rowKey{block.id, block.rows[0].row}, singleLineHeight)
			}
			continue
		}
		for j, row := range block.rows {
			key := rowKey{block.id, row.row}
			if content.absentRows[key] {
				continue
			}
			height := s.rowEnd(i, j) - row.top + float64(linesAt(content.listLines, key)-1)*lineStep
			switch key {
			case rowKey{blockService, rowDescription}:
				height += float64(content.descriptionLines-1) * lineStep
			case rowKey{blockComplementary, rowText}:
				height = bottom - y
				page.complementaryLines = int(height / lineStep)
			}
			put(key, height)
		}
	}
	return page
}

// rowEnd is the top of what follows the row on the full page.
func (s sheet) rowEnd(block, row int) float64 {
	if rows := s.blocks[block].rows; row+1 < len(rows) {
		return rows[row+1].top
	}
	if block+1 < len(s.blocks) {
		return s.blocks[block+1].rows[0].top
	}
	return s.receiptTop
}
