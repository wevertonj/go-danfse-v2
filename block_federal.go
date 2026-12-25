package danfse

// drawFederalBlock draws the federal taxation, except CBS.
func drawFederalBlock(b blockContext) {
	pdf, nfse := b.pdf.begin("TRIBUTAÇÃO FEDERAL (EXCETO CBS)"), b.nfse

	tribFed := nfse.InfNFSe.DPS.InfDPS.Valores.Trib.TribFed

	pdf.SetFillColor(242, 242, 242)
	pdf.RectFromUpperLeftWithStyle(cmToPt(0.30), b.dy(17.02), cmToPt(4.90), cmToPt(0.64), "F")
	pdf.SetFillColor(0, 0, 0)

	// LINHA DIVISÓRIA ABAIXO DO BLOCO ISSQN (Início do próximo bloco em Y=17.02)
	pdf.Line(cmToPt(0.30), b.dy(17.02), cmToPt(20.70), b.dy(17.02))

	// Linha 1 (Y=17.02)
	pdf.SetFont("LiberationSans-Bold", "", 7)
	pdf.SetY(b.dy(17.09))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell("TRIBUTAÇÃO FEDERAL (EXCETO CBS)")

	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetX(cmToPt(5.41))
	pdf.Cell("IRRF")

	pdf.SetX(cmToPt(10.51))
	pdf.Cell("Contribuição Previdenciária - Retida")

	pdf.SetX(cmToPt(15.62))
	pdf.Cell("Contribuições Sociais - Retidas")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(b.dy(17.39))

	// Mock fallback if empty
	irrf := tribFed.VRetIRRF
	if irrf == "" {
		irrf = "-"
	}
	pdf.SetX(cmToPt(5.41))
	fitCell(pdf, colX3, irrf)

	cpRet := tribFed.VRetCP
	if cpRet == "" {
		cpRet = "-"
	}
	pdf.SetX(cmToPt(10.51))
	fitCell(pdf, colX4, cpRet)

	csllRet := tribFed.VRetCSLL
	if csllRet == "" {
		csllRet = "-"
	}
	pdf.SetX(cmToPt(15.62))
	fitCell(pdf, colXEnd, csllRet)

	// Linha 2 (Y=17.67)
	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetY(b.dy(17.74))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell("PIS - Débito Apuração Própria")

	pdf.SetX(cmToPt(5.41))
	pdf.Cell("COFINS - Débito Apuração Própria")

	pdf.SetX(cmToPt(10.51))
	pdf.Cell("Descrição Contrib. Sociais - Retidas")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(b.dy(18.04))

	pis := tribFed.PisCofins.VPis
	if pis == "" {
		pis = "-"
	}
	pdf.SetX(cmToPt(0.40))
	fitCell(pdf, colX2, pis)

	cofins := tribFed.PisCofins.VCofins
	if cofins == "" {
		cofins = "-"
	}
	pdf.SetX(cmToPt(5.41))
	fitCell(pdf, colX3, cofins)

	tpret := formatTpRetPisCofins(tribFed.PisCofins.TpRetPisCofins)
	pdf.SetX(cmToPt(10.51))
	fitCell(pdf, colXEnd, tpret)
}
