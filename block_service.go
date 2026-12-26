package danfse

import "cmp"

// drawServiceBlock draws the service.
func drawServiceBlock(b blockContext) {
	b = b.open(blockService, "SERVIÇO PRESTADO")
	serv := b.nfse.InfNFSe.DPS.InfDPS.Serv

	b.fields(rowTitle,
		field{2, 1, "Código de Tributação Nacional / Municipal", joinFilled(" / ", formatTribNac(serv.CServ.CTribNac), serv.CServ.CTribMun)},
		field{3, 1, "Código da NBS", formatNBS(serv.CServ.CNBS)},
		field{4, 1, "Local da Prestação / Sigla UF / País", b.placeValue(4, 1, servicePlace(b.nfse))},
	)

	b.unlabeled(rowCodeText, field{column: 1, span: 4, value: serviceCodeText(b.nfse)})

	drawServiceDescription(b, "Descrição do Serviço")
}

// drawServiceDescription draws the last rows of the service, which only differ
// between the models in the label of the description.
func drawServiceDescription(b blockContext, label string) {
	serv := b.nfse.InfNFSe.DPS.InfDPS.Serv
	b.fields(rowActivity, field{1, 4, "Código da Atividade do Simples Nacional", formatCAtvSN(serv.CServ.CAtvSN)})

	if row, printed := b.row(rowDescription); printed {
		b.pdf.SetFont("LiberationSans-Bold", "", 6)
		b.pdf.SetXY(cmToPt(textX(1)), cmToPt(row.top+labelOffset))
		b.pdf.Cell(label)
		b.paragraph(row.top+valueOffset, descriptionWidth, b.page.descriptionLines, serv.CServ.XDescServ)
	}
}

// formatNBS prints the 9 digits of an NBS code as n.nnnn.nn.nn. Any other text
// comes back as received.
func formatNBS(code string) string {
	if len(code) == 9 && isDigits(code) {
		return code[0:1] + "." + code[1:5] + "." + code[5:7] + "." + code[7:9]
	}
	return code
}

// servicePlace returns where the service was provided: the name, the state and
// the country. In the authorized NFS-e the name comes in
// <infNFSe><xLocPrestacao>; the <locPrest> of the DPS usually has only the code
// of the city, or the country when the service was provided abroad. Whatever is
// not informed comes from a single code, so that the city of one is never beside
// the state of another.
func servicePlace(nfse *NFSe) place {
	locPrest := nfse.InfNFSe.DPS.InfDPS.Serv.LocPrest
	code := cmp.Or(locPrest.CLocPrestacao, locPrest.CMun)
	city, known := ibgeCities[code]

	named := locPrest.XMun
	if locPrest.CMun != "" && locPrest.CMun != code {
		named = ""
	}
	uf, country := "", locPrest.CPaisPrestacao
	if known && (country == "" || country == "BR") {
		uf, country = ufFromIBGE(code), "BR"
	}
	return place{
		name:  cmp.Or(nfse.InfNFSe.XLocPrestacao, named, city, code),
		after: joinFilled(placeSeparator, uf, country),
	}
}

// serviceCodeText returns the description of the municipal code or, without it,
// of the national one. The authorized NFS-e has both in <infNFSe>, which wins over
// the DPS.
func serviceCodeText(nfse *NFSe) string {
	inf, code := nfse.InfNFSe, nfse.InfNFSe.DPS.InfDPS.Serv.CServ
	return cmp.Or(inf.XTribMun, code.XTribMun, nationalCodeText(nfse))
}

func nationalCodeText(nfse *NFSe) string {
	return cmp.Or(nfse.InfNFSe.XTribNac, nfse.InfNFSe.DPS.InfDPS.Serv.CServ.XTribNac)
}
