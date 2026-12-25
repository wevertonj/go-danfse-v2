package danfse

import "strings"

// drawComplementaryBlock draws the complementary information, in the lines left
// above the receipt.
func drawComplementaryBlock(b blockContext) {
	b = b.open(blockComplementary, "INFORMAÇÕES COMPLEMENTARES")
	if row, printed := b.row(rowText); printed {
		b.paragraph(row.top, complementaryWidth, b.page.complementaryLines, b.nfse.InfNFSe.DPS.InfDPS.Serv.InfoCompl.XOutInf)
	}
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
	pdf.Cell("DATA CIENTIFICAÇÃO:")
	pdf.SetXY(cmToPt(colX2+textInset), label)
	pdf.Cell("IDENTIFICAÇÃO E ASSINATURA")
	pdf.SetXY(cmToPt(colX3+textInset), label)
	pdf.Cell("Nº NFS-e / CHAVE NFS-e")

	number := ouTraco(b.nfse.InfNFSe.NNFSe)
	key := ouTraco(strings.TrimPrefix(b.nfse.InfNFSe.ID, "NFS"))
	pdf.SetFont("LiberationSans", "", 6)
	pdf.SetXY(cmToPt(colX3+textInset), cmToPt(b.page.receiptTop+valueOffset))
	fitCell(pdf, colXEnd, number+" / "+key)
}
