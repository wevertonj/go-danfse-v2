package danfse

// drawTotalsBlock draws the total amounts of the NFS-e.
func drawTotalsBlock(b blockContext) {
	pdf, nfse := b.pdf, b.nfse
	ibscbs := nfse.InfNFSe.DPS.InfDPS.IBSCBS

	pdf.SetFillColor(242, 242, 242)
	pdf.RectFromUpperLeftWithStyle(cmToPt(0.30), b.dy(20.90), cmToPt(4.90), cmToPt(0.67), "F")
	pdf.SetFillColor(0, 0, 0)

	// LINHA DIVISÓRIA FINAL DO BLOCO IBS/CBS (Início de Valor Total) Y=20.90
	pdf.Line(cmToPt(0.30), b.dy(20.90), cmToPt(20.70), b.dy(20.90))

	// Linha 1 (Y=20.90)
	pdf.SetFont("LiberationSans-Bold", "", 7)
	pdf.SetY(b.dy(20.97))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "VALOR TOTAL DA NFS-E")

	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetX(cmToPt(5.41))
	pdf.Cell(nil, "Valor da Operação / Serviço")

	pdf.SetX(cmToPt(10.51))
	pdf.Cell(nil, "Desconto Incondicionado")

	pdf.SetX(cmToPt(15.62))
	pdf.Cell(nil, "Desconto Condicionado")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(b.dy(21.27))

	vServ := nfse.InfNFSe.DPS.InfDPS.Valores.VServPrest.VServ
	vServ = formatCurrency(vServ)
	if vServ == "" {
		vServ = "-"
	}
	pdf.SetX(cmToPt(5.41))
	fitCell(pdf, colX3, vServ)

	vDescIncond := nfse.InfNFSe.DPS.InfDPS.Valores.VDescCondIncond.VDescIncond
	vDescIncond = formatCurrency(vDescIncond)
	if vDescIncond == "" {
		vDescIncond = "-"
	}
	pdf.SetX(cmToPt(10.51))
	fitCell(pdf, colX4, vDescIncond)

	vDescCond := nfse.InfNFSe.DPS.InfDPS.Valores.VDescCondIncond.VDescCond
	vDescCond = formatCurrency(vDescCond)
	if vDescCond == "" {
		vDescCond = "-"
	}
	pdf.SetX(cmToPt(15.62))
	fitCell(pdf, colXEnd, vDescCond)

	// Linha 2 (Y=21.59)
	// Neste bloco não colocamos a linha horizontal (como no modelo original, o título "TOTAL DAS RETENÇÕES" está em X=0.30 mas o fundo cinza só vai até Y=21.57 - NT prevê Y=21.59 para a linha 2, então não desenhamos divisória na linha 2)
	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetY(b.dy(21.66))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "Total das Retenções (ISSQN / Federais)")

	pdf.SetX(cmToPt(5.41))
	pdf.Cell(nil, "Valor Líquido da NFS-e")

	pdf.SetX(cmToPt(10.51))
	pdf.Cell(nil, "Total do IBS/CBS")

	pdf.SetX(cmToPt(15.62))
	pdf.Cell(nil, "Valor Líquido da NFS-e + IBS/CBS")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(b.dy(21.96))

	vTotalRet := nfse.InfNFSe.Valores.VTotalRet
	vTotalRet = formatCurrency(vTotalRet)
	if vTotalRet == "" {
		vTotalRet = "-"
	}
	pdf.SetX(cmToPt(0.40))
	fitCell(pdf, colX2, vTotalRet)

	vLiq := nfse.InfNFSe.Valores.VLiq
	vLiq = formatCurrency(vLiq)
	if vLiq == "" {
		vLiq = "-"
	}
	pdf.SetX(cmToPt(5.41))
	fitCell(pdf, colX3, vLiq)

	vTotIbsCbs := "-"
	// TODO: calcular soma se necessário
	pdf.SetX(cmToPt(10.51))
	fitCell(pdf, colX4, vTotIbsCbs)

	vTotNF := ibscbs.TotCIBS.VTotNF
	vTotNF = formatCurrency(vTotNF)
	if vTotNF == "" {
		vTotNF = "-"
	}
	pdf.SetX(cmToPt(15.62))
	fitCell(pdf, colXEnd, vTotNF)

	// LINHA DIVISÓRIA FINAL DO BLOCO (Y=22.27)
	pdf.Line(cmToPt(0.30), b.dy(22.27), cmToPt(20.70), b.dy(22.27))
}
