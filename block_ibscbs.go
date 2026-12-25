package danfse

// drawIBSCBSBlock draws the IBS and CBS taxation.
func drawIBSCBSBlock(b blockContext) {
	pdf, nfse := b.pdf, b.nfse

	ibscbs := nfse.InfNFSe.DPS.InfDPS.IBSCBS

	pdf.SetFillColor(242, 242, 242)
	pdf.RectFromUpperLeftWithStyle(cmToPt(0.30), b.dy(18.32), cmToPt(4.90), cmToPt(0.64), "F")
	pdf.SetFillColor(0, 0, 0)

	// LINHA DIVISÓRIA ABAIXO DA TRIBUTAÇÃO FEDERAL (Y=18.32)
	pdf.Line(cmToPt(0.30), b.dy(18.32), cmToPt(20.70), b.dy(18.32))

	// Linha 1 (Y=18.32)
	pdf.SetFont("LiberationSans-Bold", "", 7)
	pdf.SetY(b.dy(18.39))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "TRIBUTAÇÃO IBS / CBS")

	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetX(cmToPt(5.41))
	pdf.Cell(nil, "CST / CCLASS TRIB")

	pdf.SetX(cmToPt(10.51))
	pdf.Cell(nil, "Indicador Op. / IBGE Incidência / Município Incidência / UF")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(b.dy(18.69))

	cstCclass := ibscbs.Valores.Trib.GIBSCBS.CClassTrib
	if cstCclass == "" {
		cstCclass = "-"
	}
	pdf.SetX(cmToPt(5.41))
	fitCell(pdf, colX3, cstCclass)

	locIbs := ibscbs.CIndOp
	if ibscbs.CLocalidadeIncid != "" {
		locIbs += " / " + ibscbs.CLocalidadeIncid
	}
	if ibscbs.XLocalidadeIncid != "" {
		locIbs += " / " + ibscbs.XLocalidadeIncid
	}
	if locIbs == "" {
		locIbs = "-"
	}
	pdf.SetX(cmToPt(10.51))
	fitCell(pdf, colXEnd, locIbs)

	// Linha 2 (Y=18.96)
	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetY(b.dy(19.03))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "Exclusões e Reduções da Base de Cálculo")

	pdf.SetX(cmToPt(5.41))
	pdf.Cell(nil, "Base de Cálculo Após Exclusões e Reduções")

	pdf.SetX(cmToPt(10.51))
	pdf.Cell(nil, "Red. Alíquota IBS / Red. Alíquota CBS")

	pdf.SetX(cmToPt(15.62))
	pdf.Cell(nil, "Alíquota - IBS UF / IBS MUN")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(b.dy(19.33))

	excl := "-" // Somatório
	pdf.SetX(cmToPt(0.40))
	fitCell(pdf, colX2, excl)

	bcIbscbs := ibscbs.Valores.VBC
	if bcIbscbs == "" {
		bcIbscbs = "-"
	}
	pdf.SetX(cmToPt(5.41))
	fitCell(pdf, colX3, bcIbscbs)

	redAliq := ibscbs.Valores.UF.PRedAliqUF
	if ibscbs.Valores.Mun.PRedAliqMun != "" {
		redAliq += " / " + ibscbs.Valores.Mun.PRedAliqMun
	}
	if ibscbs.Valores.Fed.PRedAliqCBS != "" {
		redAliq += " / " + ibscbs.Valores.Fed.PRedAliqCBS
	}
	if redAliq == "" {
		redAliq = "-"
	}
	pdf.SetX(cmToPt(10.51))
	fitCell(pdf, colX4, redAliq)

	aliqIbs := ibscbs.Valores.UF.PIBSUF
	if ibscbs.Valores.Mun.PIBSMun != "" {
		aliqIbs += " / " + ibscbs.Valores.Mun.PIBSMun
	}
	if aliqIbs == "" {
		aliqIbs = "-"
	}
	pdf.SetX(cmToPt(15.62))
	fitCell(pdf, colXEnd, aliqIbs)

	// Linha 3 (Y=19.61)
	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetY(b.dy(19.68))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "Alíq. Efetiva Municipal - IBS")

	pdf.SetX(cmToPt(5.41))
	pdf.Cell(nil, "Valor Apurado Municipal - IBS")

	pdf.SetX(cmToPt(10.51))
	pdf.Cell(nil, "Alíq. Efetiva Estadual - IBS")

	pdf.SetX(cmToPt(15.62))
	pdf.Cell(nil, "Valor Apurado Estadual - IBS")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(b.dy(19.98))

	aliqEfetMun := ibscbs.Valores.Mun.PAliqEfetMun
	if aliqEfetMun == "" {
		aliqEfetMun = "-"
	}
	pdf.SetX(cmToPt(0.40))
	fitCell(pdf, colX2, aliqEfetMun)

	vIbsMun := ibscbs.TotCIBS.GIBS.GIBSMunTot.VIBSMun
	if vIbsMun == "" {
		vIbsMun = "-"
	}
	pdf.SetX(cmToPt(5.41))
	fitCell(pdf, colX3, vIbsMun)

	aliqEfetUf := ibscbs.Valores.UF.PAliqEfetUF
	if aliqEfetUf == "" {
		aliqEfetUf = "-"
	}
	pdf.SetX(cmToPt(10.51))
	fitCell(pdf, colX4, aliqEfetUf)

	vIbsUf := ibscbs.TotCIBS.GIBS.GIBSUFTot.VIBSUF
	if vIbsUf == "" {
		vIbsUf = "-"
	}
	pdf.SetX(cmToPt(15.62))
	fitCell(pdf, colXEnd, vIbsUf)

	// Linha 4 (Y=20.26)
	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetY(b.dy(20.33))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "Valor Total Apurado - IBS")

	pdf.SetX(cmToPt(5.41))
	pdf.Cell(nil, "Alíquota - CBS")

	pdf.SetX(cmToPt(10.51))
	pdf.Cell(nil, "Alíquota Efetiva - CBS")

	pdf.SetX(cmToPt(15.62))
	pdf.Cell(nil, "Valor Total Apurado - CBS")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(b.dy(20.63))

	vIbsTot := ibscbs.TotCIBS.GIBS.VIBSTot
	if vIbsTot == "" {
		vIbsTot = "-"
	}
	pdf.SetX(cmToPt(0.40))
	fitCell(pdf, colX2, vIbsTot)

	pCbs := ibscbs.Valores.Fed.PCBS
	if pCbs == "" {
		pCbs = "-"
	}
	pdf.SetX(cmToPt(5.41))
	fitCell(pdf, colX3, pCbs)

	aliqEfetCbs := ibscbs.Valores.Fed.PAliqEfetCBS
	if aliqEfetCbs == "" {
		aliqEfetCbs = "-"
	}
	pdf.SetX(cmToPt(10.51))
	fitCell(pdf, colX4, aliqEfetCbs)

	vCbs := ibscbs.TotCIBS.GCBS.VCBS
	if vCbs == "" {
		vCbs = "-"
	}
	pdf.SetX(cmToPt(15.62))
	fitCell(pdf, colXEnd, vCbs)
}
