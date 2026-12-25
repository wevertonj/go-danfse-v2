package danfse

// drawServiceBlock draws the service.
func drawServiceBlock(b blockContext) {
	b = b.open(blockService, "SERVIÇO PRESTADO")
	serv := b.nfse.InfNFSe.DPS.InfDPS.Serv

	code := formatTribNac(serv.CServ.CTribNac)
	if serv.CServ.CTribMun != "" {
		code += " / " + serv.CServ.CTribMun
	}
	b.fields(rowTitle,
		field{2, 1, "Código de Tributação Nacional / Municipal", code},
		field{3, 1, "Código da NBS", serv.CServ.CNBS},
		field{4, 1, "Local da Prestação / Sigla UF / País", servicePlace(b.nfse)},
	)

	if row, printed := b.row(rowCodeText); printed {
		b.pdf.SetFont("LiberationSans", "", 7)
		b.pdf.SetXY(cmToPt(textX(1)), cmToPt(row.top))
		fitCell(b.pdf, colXEnd, serviceCodeText(b.nfse))
	}

	if row, printed := b.row(rowDescription); printed {
		b.pdf.SetFont("LiberationSans-Bold", "", 6)
		b.pdf.SetXY(cmToPt(textX(1)), cmToPt(row.top+labelOffset))
		b.pdf.Cell("Descrição do Serviço")
		b.paragraph(row.top+valueOffset, descriptionWidth, b.page.descriptionLines, serv.CServ.XDescServ)
	}
}

// servicePlace returns where the service was provided. In the authorized NFS-e
// it comes in <infNFSe><xLocPrestacao>; the <locPrest> of the DPS usually has
// only the code of the city.
func servicePlace(nfse *NFSe) string {
	locPrest := nfse.InfNFSe.DPS.InfDPS.Serv.LocPrest
	place := nfse.InfNFSe.XLocPrestacao
	if place == "" {
		place = locPrest.XMun
	}
	if place == "" {
		place = ibgeCities[locPrest.CMun]
	}
	if place == "" {
		place = locPrest.CMun
	}
	if place == "" {
		return ""
	}
	// The NFS-e has no state here: it is taken from the IBGE code of the place
	// of incidence of the ISSQN.
	if uf := ufFromIBGE(nfse.InfNFSe.CLocIncid); uf != "" {
		place += " / " + uf
	}
	if locPrest.CPaisPrestacao != "" {
		place += " / " + locPrest.CPaisPrestacao
	}
	return place
}

// serviceCodeText returns the description of the municipal code or, without it,
// of the national one, which the authorized NFS-e has in <infNFSe><xTribNac>.
func serviceCodeText(nfse *NFSe) string {
	code := nfse.InfNFSe.DPS.InfDPS.Serv.CServ
	if code.XTribMun != "" {
		return code.XTribMun
	}
	if code.XTribNac != "" {
		return code.XTribNac
	}
	return nfse.InfNFSe.XTribNac
}
