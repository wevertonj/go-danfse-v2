package danfse

// drawISSQNBlock draws the municipal taxation (ISSQN).
func drawISSQNBlock(b blockContext) {
	pdf, nfse := b.pdf, b.nfse

	tribMunNode := nfse.InfNFSe.DPS.InfDPS.Valores.Trib.TribMun
	issqnApurado := nfse.InfNFSe.Valores.VISSQN

	pdf.SetFillColor(242, 242, 242)
	pdf.RectFromUpperLeftWithStyle(cmToPt(0.30), b.dy(14.43), cmToPt(4.90), cmToPt(0.64), "F")
	pdf.SetFillColor(0, 0, 0)

	// LINHA DIVISÓRIA ABAIXO DA DESCRIÇÃO DO SERVIÇO (Início do próximo bloco em Y=14.43)
	// Desenhada depois do fundo para sobrepor
	pdf.Line(cmToPt(0.30), b.dy(14.43), cmToPt(20.70), b.dy(14.43))

	// Linha 1 (Y=14.43)
	pdf.SetFont("LiberationSans-Bold", "", 7)
	pdf.SetY(b.dy(14.50))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "TRIBUTAÇÃO MUNICIPAL (ISSQN)")

	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetY(b.dy(14.50))
	pdf.SetX(cmToPt(5.41))
	pdf.Cell(nil, "Tipo de Tributação do ISSQN")

	pdf.SetX(cmToPt(10.51))
	pdf.Cell(nil, "Município / Sigla UF / País da Incidência do ISSQN")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(b.dy(14.80))

	tpTrib := formatTribISSQN(tribMunNode.TribISSQN)
	pdf.SetX(cmToPt(5.41))
	fitCell(pdf, colX3, tpTrib)

	locIncid := tribMunNode.XLocIncid
	if tribMunNode.CPaisResult != "" {
		locIncid += " / " + tribMunNode.CPaisResult
	}
	if locIncid == "" {
		locIncid = "-"
	}
	pdf.SetX(cmToPt(10.51))
	fitCell(pdf, colXEnd, locIncid)

	// Linha 2 (Y=15.08)
	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetY(b.dy(15.15))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "Regime Especial de Tributação do ISSQN")
	pdf.SetX(cmToPt(5.41))
	pdf.Cell(nil, "Tipo de Imunidade do ISSQN")
	pdf.SetX(cmToPt(10.51))
	pdf.Cell(nil, "Suspensão da Exigibilidade do ISSQN")
	pdf.SetX(cmToPt(15.62))
	pdf.Cell(nil, "Número Processo Suspensão")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(b.dy(15.45))
	regEsp := formatRegEspTrib(nfse.InfNFSe.DPS.InfDPS.Prest.RegTrib.RegEspTrib)
	pdf.SetX(cmToPt(0.40))
	fitCell(pdf, colX2, regEsp)

	imunidade := tribMunNode.TpImunidade
	if imunidade == "" {
		imunidade = "-"
	}
	pdf.SetX(cmToPt(5.41))
	fitCell(pdf, colX3, imunidade)

	suspensao := formatTpSusp(tribMunNode.ExigSusp.TpSusp)
	pdf.SetX(cmToPt(10.51))
	fitCell(pdf, colX4, suspensao)

	processo := tribMunNode.ExigSusp.NProcesso
	if processo == "" {
		processo = "-"
	}
	pdf.SetX(cmToPt(15.62))
	fitCell(pdf, colXEnd, processo)

	// Linha 3 (Y=15.73)
	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetY(b.dy(15.80))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "Benefício Municipal")
	pdf.SetX(cmToPt(5.41))
	pdf.Cell(nil, "Cálculo do BM")
	pdf.SetX(cmToPt(10.51))
	pdf.Cell(nil, "Total Deduções/Reduções")
	pdf.SetX(cmToPt(15.62))
	pdf.Cell(nil, "Desconto Incondicionado")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(b.dy(16.10))
	bm := nfse.InfNFSe.Valores.TpBM
	if bm == "" {
		bm = "-"
	}
	pdf.SetX(cmToPt(0.40))
	fitCell(pdf, colX2, bm)

	calcBm := nfse.InfNFSe.Valores.VCalcBM
	if calcBm == "" {
		calcBm = tribMunNode.BM.VRedBCBM
	}
	if calcBm == "" {
		calcBm = "-"
	}
	pdf.SetX(cmToPt(5.41))
	fitCell(pdf, colX3, calcBm)

	totDed := nfse.InfNFSe.Valores.VCalcDR
	if totDed == "" {
		totDed = nfse.InfNFSe.DPS.InfDPS.Valores.VDedRed.VDR
	}
	if totDed == "" {
		totDed = "-"
	}
	pdf.SetX(cmToPt(10.51))
	fitCell(pdf, colX4, totDed)

	descInc := nfse.InfNFSe.DPS.InfDPS.Valores.VDescCondIncond.VDescIncond
	if descInc == "" {
		descInc = "-"
	}
	pdf.SetX(cmToPt(15.62))
	fitCell(pdf, colXEnd, descInc)

	// Linha 4 (Y=16.37)
	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetY(b.dy(16.44))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "BC ISSQN")
	pdf.SetX(cmToPt(5.41))
	pdf.Cell(nil, "Alíquota Aplicada")
	pdf.SetX(cmToPt(10.51))
	pdf.Cell(nil, "Retenção do ISSQN")
	pdf.SetX(cmToPt(15.62))
	pdf.Cell(nil, "ISSQN Apurado")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(b.dy(16.74))
	bcIssqn := nfse.InfNFSe.Valores.VBC
	if bcIssqn == "" {
		bcIssqn = "-"
	}
	pdf.SetX(cmToPt(0.40))
	fitCell(pdf, colX2, bcIssqn)

	aliq := nfse.InfNFSe.Valores.PAliqAplic
	if aliq == "" {
		aliq = "-"
	}
	pdf.SetX(cmToPt(5.41))
	fitCell(pdf, colX3, aliq)

	retIssqn := formatTpRetISSQN(tribMunNode.TpRetISSQN)
	pdf.SetX(cmToPt(10.51))
	fitCell(pdf, colX4, retIssqn)
	if issqnApurado == "" {
		issqnApurado = "-"
	}
	pdf.SetX(cmToPt(15.62))
	fitCell(pdf, colXEnd, issqnApurado)
}
