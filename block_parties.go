package danfse

// drawProviderBlock draws the service provider (prestador).
func drawProviderBlock(b blockContext) {
	pdf, prest := b.pdf.begin("PRESTADOR / FORNECEDOR"), providerOf(b.nfse)

	// Fundo cinza para a célula de título (Y=4.34, alt=0.63)
	pdf.SetFillColor(242, 242, 242)
	pdf.RectFromUpperLeftWithStyle(cmToPt(0.30), cmToPt(4.34), cmToPt(4.90), cmToPt(0.64), "F")
	pdf.SetFillColor(0, 0, 0)

	// LINHA DIVISÓRIA ABAIXO DO EMITENTE (Cruza a página toda, desenhada depois do fundo para sobrepor)
	pdf.Line(cmToPt(0.30), cmToPt(4.34), cmToPt(20.70), cmToPt(4.34))

	pdf.SetFont("LiberationSans-Bold", "", 7)
	pdf.SetY(cmToPt(4.41))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell("PRESTADOR / FORNECEDOR")

	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetX(cmToPt(5.41))
	pdf.Cell("CNPJ / CPF / NIF")

	pdf.SetX(cmToPt(10.51))
	pdf.Cell("Indicador Municipal (Inscrição)")

	pdf.SetX(cmToPt(15.62))
	pdf.Cell("Telefone")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(cmToPt(4.71))
	pdf.SetX(cmToPt(5.41))
	fitCell(pdf, colX3, prest.documents.text())

	pdf.SetX(cmToPt(10.51))
	fitCell(pdf, colX4, prest.im)

	pdf.SetX(cmToPt(15.62))
	fitCell(pdf, colXEnd, formatPhone(prest.phone))

	// Linha 2 do Prestador
	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetY(cmToPt(5.05))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell("Nome / Nome Empresarial")

	pdf.SetX(cmToPt(10.51))
	pdf.Cell("Município / Sigla UF")

	pdf.SetX(cmToPt(15.62))
	pdf.Cell("Código IBGE / CEP")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(cmToPt(5.35))
	pdf.SetX(cmToPt(0.40))
	fitCell(pdf, colX3, prest.name)

	pdf.SetX(cmToPt(10.51))
	fitCell(pdf, colX4, prest.address.city())

	pdf.SetX(cmToPt(15.62))
	fitCell(pdf, colXEnd, prest.address.cityCode())

	// Linha 3 do Prestador
	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetY(cmToPt(5.69))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell("Endereço")

	pdf.SetX(cmToPt(10.51))
	pdf.Cell("E-mail")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(cmToPt(5.99))
	pdf.SetX(cmToPt(0.40))
	fitCell(pdf, colX3, prest.address.street())

	pdf.SetX(cmToPt(10.51))
	fitCell(pdf, colXEnd, prest.email)

	// Linha 4 do Prestador
	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetY(cmToPt(6.35))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell("Simples Nacional na Data de Competência")

	pdf.SetX(cmToPt(10.51))
	pdf.Cell("Regime de Apuração Tributária pelo SN")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(cmToPt(6.65))
	pdf.SetX(cmToPt(0.40))
	regimes := b.nfse.InfNFSe.DPS.InfDPS.Prest.RegTrib
	opSimp := formatOpSimpNac(regimes.OpSimpNac)
	fitCell(pdf, colX3, opSimp)

	pdf.SetX(cmToPt(10.51))
	regAp := formatRegApTribSN(regimes.RegApTribSN)
	fitCell(pdf, colXEnd, regAp)
}

// drawTakerBlock draws the service taker (tomador).
func drawTakerBlock(b blockContext) {
	pdf, toma := b.pdf.begin("TOMADOR / ADQUIRENTE"), takerOf(b.nfse)

	pdf.SetFillColor(242, 242, 242)
	pdf.RectFromUpperLeftWithStyle(cmToPt(0.30), cmToPt(6.92), cmToPt(4.90), cmToPt(0.64), "F")
	pdf.SetFillColor(0, 0, 0)

	// LINHA DIVISÓRIA ABAIXO DO PRESTADOR (desenhada depois do fundo para sobrepor)
	pdf.Line(cmToPt(0.30), cmToPt(6.92), cmToPt(20.70), cmToPt(6.92))

	pdf.SetFont("LiberationSans-Bold", "", 7)
	pdf.SetY(cmToPt(6.99))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell("TOMADOR / ADQUIRENTE")

	if !toma.identified() {
		// Tomador não identificado
		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(7.29))
		pdf.SetX(cmToPt(5.41))
		pdf.Cell("TOMADOR/ADQUIRENTE DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e")
	} else {
		pdf.SetFont("LiberationSans-Bold", "", 6)
		pdf.SetX(cmToPt(5.41))
		pdf.Cell("CNPJ / CPF / NIF")

		pdf.SetX(cmToPt(10.51))
		pdf.Cell("Indicador Municipal (Inscrição)")

		pdf.SetX(cmToPt(15.62))
		pdf.Cell("Telefone")

		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(7.29))
		pdf.SetX(cmToPt(5.41))
		fitCell(pdf, colX3, toma.documents.text())

		pdf.SetX(cmToPt(10.51))
		fitCell(pdf, colX4, toma.im)

		pdf.SetX(cmToPt(15.62))
		fitCell(pdf, colXEnd, formatPhone(toma.phone))

		// Linha 2 do Tomador
		pdf.SetFont("LiberationSans-Bold", "", 6)
		pdf.SetY(cmToPt(7.63))
		pdf.SetX(cmToPt(0.40))
		pdf.Cell("Nome / Nome Empresarial")

		pdf.SetX(cmToPt(10.51))
		pdf.Cell("Município / Sigla UF")

		pdf.SetX(cmToPt(15.62))
		pdf.Cell("Código IBGE / CEP")

		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(7.93))
		pdf.SetX(cmToPt(0.40))
		fitCell(pdf, colX3, toma.name)

		pdf.SetX(cmToPt(10.51))
		fitCell(pdf, colX4, toma.address.city())

		pdf.SetX(cmToPt(15.62))
		fitCell(pdf, colXEnd, toma.address.cityCode())

		// Linha 3 do Tomador
		pdf.SetFont("LiberationSans-Bold", "", 6)
		pdf.SetY(cmToPt(8.29))
		pdf.SetX(cmToPt(0.40))
		pdf.Cell("Endereço")

		pdf.SetX(cmToPt(10.51))
		pdf.Cell("E-mail")

		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(8.59))
		pdf.SetX(cmToPt(0.40))
		fitCell(pdf, colX3, toma.address.street())

		pdf.SetX(cmToPt(10.51))
		fitCell(pdf, colXEnd, toma.email)
	}
}

// drawRecipientBlock draws the recipient of the operation (destinatário).
func drawRecipientBlock(b blockContext) {
	pdf, dest := b.pdf.begin("DESTINATÁRIO DA OPERAÇÃO"), recipientOf(b.nfse)

	pdf.SetFillColor(242, 242, 242)
	pdf.RectFromUpperLeftWithStyle(cmToPt(0.30), cmToPt(8.86), cmToPt(4.90), cmToPt(0.64), "F")
	pdf.SetFillColor(0, 0, 0)

	// LINHA DIVISÓRIA ABAIXO DO TOMADOR
	pdf.Line(cmToPt(0.30), cmToPt(8.86), cmToPt(20.70), cmToPt(8.86))

	pdf.SetFont("LiberationSans-Bold", "", 7)
	pdf.SetY(cmToPt(8.93))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell("DESTINATÁRIO DA OPERAÇÃO")

	if !dest.identified() {
		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(9.23))
		pdf.SetX(cmToPt(5.41))
		pdf.Cell("DESTINATÁRIO DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e")
	} else {
		pdf.SetFont("LiberationSans-Bold", "", 6)
		pdf.SetX(cmToPt(5.41))
		pdf.Cell("CNPJ / CPF / NIF")
		pdf.SetX(cmToPt(15.62))
		pdf.Cell("Telefone")

		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(9.23))
		pdf.SetX(cmToPt(5.41))
		fitCell(pdf, colX3, dest.documents.text())

		pdf.SetX(cmToPt(15.62))
		fitCell(pdf, colXEnd, formatPhone(dest.phone))

		// Linha 2
		pdf.SetFont("LiberationSans-Bold", "", 6)
		pdf.SetY(cmToPt(9.57))
		pdf.SetX(cmToPt(0.40))
		pdf.Cell("Nome / Nome Empresarial")

		pdf.SetX(cmToPt(10.51))
		pdf.Cell("Município / Sigla UF")

		pdf.SetX(cmToPt(15.62))
		pdf.Cell("Código IBGE / CEP")

		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(9.87))
		pdf.SetX(cmToPt(0.40))
		fitCell(pdf, colX3, dest.name)

		pdf.SetX(cmToPt(10.51))
		fitCell(pdf, colX4, dest.address.city())

		pdf.SetX(cmToPt(15.62))
		fitCell(pdf, colXEnd, dest.address.cityCode())

		// Linha 3
		pdf.SetFont("LiberationSans-Bold", "", 6)
		pdf.SetY(cmToPt(10.23))
		pdf.SetX(cmToPt(0.40))
		pdf.Cell("Endereço")

		pdf.SetX(cmToPt(10.51))
		pdf.Cell("E-mail")

		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(10.53))
		pdf.SetX(cmToPt(0.40))
		fitCell(pdf, colX3, dest.address.street())

		pdf.SetX(cmToPt(10.51))
		fitCell(pdf, colXEnd, dest.email)
	}
}

// drawIntermediaryBlock draws the intermediary of the operation (intermediário).
func drawIntermediaryBlock(b blockContext) {
	pdf, interm := b.pdf.begin("INTERMEDIÁRIO DA OPERAÇÃO"), intermediaryOf(b.nfse)

	pdf.SetFillColor(242, 242, 242)
	pdf.RectFromUpperLeftWithStyle(cmToPt(0.30), cmToPt(10.80), cmToPt(4.90), cmToPt(0.64), "F")
	pdf.SetFillColor(0, 0, 0)

	// LINHA DIVISÓRIA ABAIXO DO DESTINATÁRIO
	pdf.Line(cmToPt(0.30), cmToPt(10.80), cmToPt(20.70), cmToPt(10.80))

	pdf.SetFont("LiberationSans-Bold", "", 7)
	pdf.SetY(cmToPt(10.87))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell("INTERMEDIÁRIO DA OPERAÇÃO")

	if !interm.identified() {
		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(11.17))
		pdf.SetX(cmToPt(5.41))
		pdf.Cell("INTERMEDIÁRIO DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e")
	} else {
		pdf.SetFont("LiberationSans-Bold", "", 6)
		pdf.SetX(cmToPt(5.41))
		pdf.Cell("CNPJ / CPF / NIF")
		pdf.SetX(cmToPt(10.51))
		pdf.Cell("Indicador Municipal (Inscrição)")
		pdf.SetX(cmToPt(15.62))
		pdf.Cell("Telefone")

		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(11.17))
		pdf.SetX(cmToPt(5.41))
		fitCell(pdf, colX3, interm.documents.text())

		pdf.SetX(cmToPt(10.51))
		fitCell(pdf, colX4, interm.im)

		pdf.SetX(cmToPt(15.62))
		fitCell(pdf, colXEnd, formatPhone(interm.phone))

		// Linha 2
		pdf.SetFont("LiberationSans-Bold", "", 6)
		pdf.SetY(cmToPt(11.51))
		pdf.SetX(cmToPt(0.40))
		pdf.Cell("Nome / Nome Empresarial")

		pdf.SetX(cmToPt(10.51))
		pdf.Cell("Município / Sigla UF")

		pdf.SetX(cmToPt(15.62))
		pdf.Cell("Código IBGE / CEP")

		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(11.81))
		pdf.SetX(cmToPt(0.40))
		fitCell(pdf, colX3, interm.name)

		pdf.SetX(cmToPt(10.51))
		fitCell(pdf, colX4, interm.address.city())

		pdf.SetX(cmToPt(15.62))
		fitCell(pdf, colXEnd, interm.address.cityCode())

		// Linha 3
		pdf.SetFont("LiberationSans-Bold", "", 6)
		pdf.SetY(cmToPt(12.16))
		pdf.SetX(cmToPt(0.40))
		pdf.Cell("Endereço")

		pdf.SetX(cmToPt(10.51))
		pdf.Cell("E-mail")

		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(12.46))
		pdf.SetX(cmToPt(0.40))
		fitCell(pdf, colX3, interm.address.street())

		pdf.SetX(cmToPt(10.51))
		fitCell(pdf, colXEnd, interm.email)
	}
}
