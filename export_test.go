package danfse

import "slices"

// PageChange is what RenderChanged makes different from Render: pages and values
// that no accepted invoice gets to.
type PageChange struct {
	MinComplementaryLines int         // of the sheet, when not 0
	AccessKey             string      // printed instead of the one in the invoice
	ListLines             int         // the most the page gives to each list, when not 0
	NoRows                bool        // no row of any block nor the receipt is printed
	Checked               func(*NFSe) // changes the texts after they are checked and added up
}

// RenderChanged draws the invoice with the same functions as Render, in the same
// order.
func RenderChanged(xmlData []byte, change PageChange) ([]byte, error) {
	nfse, err := ParseXML(xmlData)
	if err != nil {
		return nil, err
	}
	key, err := parseAccessKey(nfse.InfNFSe.ID)
	if err != nil {
		return nil, err
	}
	if change.AccessKey != "" {
		key = change.AccessKey
	}
	if err := normalizeInvoice(nfse); err != nil {
		return nil, err
	}
	calc, err := calculate(nfse)
	if err != nil {
		return nil, err
	}
	if change.Checked != nil {
		change.Checked(nfse)
	}

	pdf := newPageWriter()
	pdf.AddTTFFont("LiberationSans", embeddedFontReg)
	pdf.AddTTFFont("LiberationSans-Bold", embeddedFontBold)
	model := modelOf(nfse)
	sheet := model.sheet()
	if change.MinComplementaryLines != 0 {
		sheet.minComplementaryLines = change.MinComplementaryLines
	}
	content := contentOf(pdf, nfse, calc)
	if change.ListLines != 0 {
		for row, lines := range content.listLines {
			content.listLines[row] = min(lines, change.ListLines)
		}
	}
	page := sheet.arrange(content)
	if change.NoRows {
		page.rows, page.receipt = nil, false
	}

	pdf.SetLineWidth(1.0)
	pdf.RectFromUpperLeftWithStyle(cmToPt(pageEdge), cmToPt(pageEdge), cmToPt(pageWidth), cmToPt(pageHeight), "D")
	pdf.SetLineWidth(0.5)
	b := blockContext{pdf: pdf, nfse: nfse, model: model, calc: calc, page: page}
	drawHeaderBlock(b, embeddedLogo)
	drawAccessKeyBlock(b, key)
	operation := []func(blockContext){drawServiceBlock, drawISSQNBlock}
	if model == modelSpecial {
		operation = []func(blockContext){drawOperationBlock, drawPropertyBlock, drawGoodsBlock, drawCondominiumBlock}
	}
	for _, draw := range slices.Concat([]func(blockContext){
		drawIdentificationBlock, drawProviderBlock, drawTakerBlock, drawRecipientBlock,
		drawIntermediaryBlock,
	}, operation, []func(blockContext){
		drawFederalBlock, drawIBSCBSBlock, drawSimplesBlock, drawTotalsBlock, drawComplementaryBlock, drawReceiptBlock,
	}) {
		draw(b)
	}
	return pdf.Bytes()
}

// Where the border of the page is, in cm from the top left of the paper.
const (
	BorderStart  = pageEdge
	BorderRight  = pageEdge + pageWidth
	BorderBottom = pageEdge + pageHeight
)

// ComposedInfo is the complementary information as the block composes it.
type ComposedInfo struct {
	Text, Totals           string
	TextLines, TotalsLines int
}

// ComposeInfo composes it for a block of the given number of lines.
func ComposeInfo(xmlData []byte, lines int) (ComposedInfo, error) {
	nfse, err := ParseXML(xmlData)
	if err != nil {
		return ComposedInfo{}, err
	}
	if err := normalizeInvoice(nfse); err != nil {
		return ComposedInfo{}, err
	}
	pdf := newPageWriter()
	pdf.AddTTFFont("LiberationSans", embeddedFontReg)
	info := composeInfo(pdf, nfse, modelOf(nfse).complementaryItems(), lines)
	return ComposedInfo{info.text, info.totals, info.textLines, info.totalsLines}, pdf.err
}
