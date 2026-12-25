package danfse

// drawIdentificationBlock draws the NFS-e and DPS numbers and dates, then the
// issuer, status and purpose row.
func drawIdentificationBlock(b blockContext) {
	pdf, nfse := b.pdf, b.nfse

	// DADOS DA NOTA (NÚMERO, COMPETÊNCIA, EMISSÃO)
	pdf.SetFont("LiberationSans-Bold", "", 7)
	pdf.SetY(cmToPt(2.35))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "NÚMERO DA NFS-E")

	pdf.SetX(cmToPt(5.41))
	pdf.Cell(nil, "COMPETÊNCIA DA NFS-E")

	pdf.SetX(cmToPt(10.51))
	pdf.Cell(nil, "DATA E HORA DA EMISSÃO DA NFS-E")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(cmToPt(2.65))
	pdf.SetX(cmToPt(0.40))
	fitCell(pdf, colX2, nfse.InfNFSe.NNFSe)

	pdf.SetX(cmToPt(5.41))
	fitCell(pdf, colX3, nfse.InfNFSe.DPS.InfDPS.DCompet)

	pdf.SetX(cmToPt(10.51))
	fitCell(pdf, colXEnd, nfse.InfNFSe.DhProc)

	// DADOS DA DPS
	pdf.SetFont("LiberationSans-Bold", "", 7)
	pdf.SetY(cmToPt(3.05))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "NÚMERO DA DPS")

	pdf.SetX(cmToPt(5.41))
	pdf.Cell(nil, "SÉRIE DA DPS")

	pdf.SetX(cmToPt(10.51))
	pdf.Cell(nil, "DATA E HORA DA EMISSÃO DA DPS")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(cmToPt(3.35))
	pdf.SetX(cmToPt(0.40))
	fitCell(pdf, colX2, nfse.InfNFSe.DPS.InfDPS.NDPS)

	pdf.SetX(cmToPt(5.41))
	fitCell(pdf, colX3, nfse.InfNFSe.DPS.InfDPS.Serie)

	pdf.SetX(cmToPt(10.51))
	fitCell(pdf, colXEnd, nfse.InfNFSe.DPS.InfDPS.DhEmi)

	// EMITENTE DA NFS-e / SITUAÇÃO DA NFS-e / FINALIDADE
	// Fundo cinza APENAS para a célula "EMITENTE DA NFS-e"
	pdf.SetFillColor(242, 242, 242)
	pdf.RectFromUpperLeftWithStyle(cmToPt(0.30), cmToPt(3.67), cmToPt(4.90), cmToPt(0.67), "F")
	pdf.SetFillColor(0, 0, 0)

	pdf.SetFont("LiberationSans-Bold", "", 7)
	pdf.SetY(cmToPt(3.72))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "EMITENTE DA NFS-e")

	pdf.SetX(cmToPt(5.41))
	pdf.Cell(nil, "SITUAÇÃO DA NFS-e")

	pdf.SetX(cmToPt(10.51))
	pdf.Cell(nil, "FINALIDADE")

	// Valores das três células (NT 2.4.5): tpEmit, cStat e finNFSe, pela
	// descrição da opção prevista no leiaute — ver situacao.go.
	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(cmToPt(4.02))
	pdf.SetX(cmToPt(0.40))
	fitCell(pdf, colX2, formatTpEmit(nfse.InfNFSe.DPS.InfDPS.TpEmit))

	pdf.SetX(cmToPt(5.41))
	fitCell(pdf, colX3, formatCStat(nfse.InfNFSe.CStat))

	pdf.SetX(cmToPt(10.51))
	fitCell(pdf, colX4, formatFinNFSe(nfse.InfNFSe.DPS.InfDPS.IBSCBS.FinNFSe))
}
