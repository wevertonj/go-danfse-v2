package danfse

import "strings"

// drawComplementaryBlock draws the complementary information, in the lines left
// above the receipt, and right under it the total of the taxes.
func drawComplementaryBlock(b blockContext) {
	b = b.open(blockComplementary, "INFORMAÇÕES COMPLEMENTARES")
	row, printed := b.row(rowText)
	if !printed {
		return
	}
	info, top := composeInfo(b.pdf, b.nfse, b.model.complementaryItems(), b.page.complementaryLines), row.top
	if info.text != "" {
		b.paragraph(top, complementaryWidth, info.textLines, info.text)
		top += float64(info.textLines) * lineStep
	}
	b.paragraph(top, complementaryWidth, info.totalsLines, info.totals)
}

// drawReceiptBlock draws the acknowledgement strip (canhoto) at the page foot.
func drawReceiptBlock(b blockContext) {
	pdf := b.pdf.begin("canhoto")
	if !b.page.receipt {
		return
	}

	top, bottom := cmToPt(b.page.receiptTop), cmToPt(b.page.receiptTop+receiptHeight)
	pdf.Line(cmToPt(colX1), top, cmToPt(rightEdge), top)
	pdf.Line(cmToPt(colX1), bottom, cmToPt(rightEdge), bottom)
	for _, x := range []float64{colX1, colX2, colX3, rightEdge} {
		pdf.Line(cmToPt(x), top, cmToPt(x), bottom)
	}

	label := cmToPt(b.page.receiptTop + labelOffset)
	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetXY(cmToPt(colX1+textInset), label)
	pdf.Cell("DATA CIENTIFICAÇÃO")
	pdf.SetXY(cmToPt(colX2+textInset), label)
	pdf.Cell("IDENTIFICAÇÃO E ASSINATURA")
	pdf.SetXY(cmToPt(colX3+textInset), label)
	pdf.Cell("Nº NFS-e / CHAVE NFS-e")

	number := ouTraco(b.nfse.InfNFSe.NNFSe)
	key := ouTraco(strings.TrimPrefix(b.nfse.InfNFSe.ID, "NFS"))
	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetXY(cmToPt(colX3+textInset), cmToPt(b.page.receiptTop+valueOffset))
	pdf.Cell(truncText(pdf, number+" / "+key, cmToPt(rightEdge-receiptGutter)-pdf.GetX()))
}
