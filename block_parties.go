package danfse

// drawProviderBlock draws the service provider (prestador).
func drawProviderBlock(b blockContext) {
	pdf, nfse := b.pdf, b.nfse

	// Fundo cinza para a célula de título (Y=4.34, alt=0.63)
	pdf.SetFillColor(242, 242, 242)
	pdf.RectFromUpperLeftWithStyle(cmToPt(0.30), cmToPt(4.34), cmToPt(4.90), cmToPt(0.64), "F")
	pdf.SetFillColor(0, 0, 0)

	// LINHA DIVISÓRIA ABAIXO DO EMITENTE (Cruza a página toda, desenhada depois do fundo para sobrepor)
	pdf.Line(cmToPt(0.30), cmToPt(4.34), cmToPt(20.70), cmToPt(4.34))

	pdf.SetFont("LiberationSans-Bold", "", 7)
	pdf.SetY(cmToPt(4.41))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "PRESTADOR / FORNECEDOR")

	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetX(cmToPt(5.41))
	pdf.Cell(nil, "CNPJ / CPF / NIF")

	pdf.SetX(cmToPt(10.51))
	pdf.Cell(nil, "Indicador Municipal (Inscrição)")

	pdf.SetX(cmToPt(15.62))
	pdf.Cell(nil, "Telefone")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(cmToPt(4.71))
	pdf.SetX(cmToPt(5.41))
	fitCell(pdf, colX3, formatDoc(nfse.InfNFSe.Emit.CNPJ))

	pdf.SetX(cmToPt(10.51))
	fitCell(pdf, colX4, nfse.InfNFSe.DPS.InfDPS.Prest.IM)

	fone := nfse.InfNFSe.Emit.Fone
	if fone == "" {
		fone = nfse.InfNFSe.DPS.InfDPS.Prest.Fone
	}
	pdf.SetX(cmToPt(15.62))
	fitCell(pdf, colXEnd, formatPhone(fone))

	// Linha 2 do Prestador
	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetY(cmToPt(5.05))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "Nome / Nome Empresarial")

	pdf.SetX(cmToPt(10.51))
	pdf.Cell(nil, "Município / Sigla UF")

	pdf.SetX(cmToPt(15.62))
	pdf.Cell(nil, "Código IBGE / CEP")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(cmToPt(5.35))
	pdf.SetX(cmToPt(0.40))
	fitCell(pdf, colX3, nfse.InfNFSe.Emit.XNome)

	munUF := formatMunUF(nfse.InfNFSe.Emit.EnderNac.XMun, nfse.InfNFSe.Emit.EnderNac.CMun, nfse.InfNFSe.Emit.EnderNac.UF)
	pdf.SetX(cmToPt(10.51))
	fitCell(pdf, colX4, munUF)

	ibgeCep := joinIBGEAndCEP(nfse.InfNFSe.Emit.EnderNac.CMun, nfse.InfNFSe.Emit.EnderNac.CEP)
	pdf.SetX(cmToPt(15.62))
	fitCell(pdf, colXEnd, ibgeCep)

	// Linha 3 do Prestador
	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetY(cmToPt(5.69))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "Endereço")

	pdf.SetX(cmToPt(10.51))
	pdf.Cell(nil, "E-mail")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(cmToPt(5.99))
	pdf.SetX(cmToPt(0.40))
	end := joinAddress(nfse.InfNFSe.Emit.EnderNac.XLgr, nfse.InfNFSe.Emit.EnderNac.Nro, nfse.InfNFSe.Emit.EnderNac.XCpl, nfse.InfNFSe.Emit.EnderNac.XBairro)
	fitCell(pdf, colX3, end)

	email := nfse.InfNFSe.Emit.Email
	if email == "" {
		email = nfse.InfNFSe.DPS.InfDPS.Prest.Email
	}
	pdf.SetX(cmToPt(10.51))
	fitCell(pdf, colXEnd, email)

	// Linha 4 do Prestador
	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetY(cmToPt(6.35))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "Simples Nacional na Data de Competência")

	pdf.SetX(cmToPt(10.51))
	pdf.Cell(nil, "Regime de Apuração Tributária pelo SN")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(cmToPt(6.65))
	pdf.SetX(cmToPt(0.40))
	opSimp := formatOpSimpNac(nfse.InfNFSe.DPS.InfDPS.Prest.RegTrib.OpSimpNac)
	fitCell(pdf, colX3, opSimp)

	pdf.SetX(cmToPt(10.51))
	regAp := formatRegApTribSN(nfse.InfNFSe.DPS.InfDPS.Prest.RegTrib.RegApTribSN)
	fitCell(pdf, colXEnd, regAp)
}

// drawTakerBlock draws the service taker (tomador).
func drawTakerBlock(b blockContext) {
	pdf, nfse := b.pdf, b.nfse

	pdf.SetFillColor(242, 242, 242)
	pdf.RectFromUpperLeftWithStyle(cmToPt(0.30), cmToPt(6.92), cmToPt(4.90), cmToPt(0.64), "F")
	pdf.SetFillColor(0, 0, 0)

	// LINHA DIVISÓRIA ABAIXO DO PRESTADOR (desenhada depois do fundo para sobrepor)
	pdf.Line(cmToPt(0.30), cmToPt(6.92), cmToPt(20.70), cmToPt(6.92))

	pdf.SetFont("LiberationSans-Bold", "", 7)
	pdf.SetY(cmToPt(6.99))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "TOMADOR / ADQUIRENTE")

	toma := nfse.InfNFSe.DPS.InfDPS.Toma
	if toma.XNome == "" && toma.CNPJ == "" {
		// Tomador não identificado
		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(7.29))
		pdf.SetX(cmToPt(5.41))
		pdf.Cell(nil, "TOMADOR/ADQUIRENTE DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e")
	} else {
		pdf.SetFont("LiberationSans-Bold", "", 6)
		pdf.SetX(cmToPt(5.41))
		pdf.Cell(nil, "CNPJ / CPF / NIF")

		pdf.SetX(cmToPt(10.51))
		pdf.Cell(nil, "Indicador Municipal (Inscrição)")

		pdf.SetX(cmToPt(15.62))
		pdf.Cell(nil, "Telefone")

		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(7.29))
		pdf.SetX(cmToPt(5.41))
		fitCell(pdf, colX3, formatDoc(toma.CNPJ))

		pdf.SetX(cmToPt(10.51))
		fitCell(pdf, colX4, toma.IM)

		pdf.SetX(cmToPt(15.62))
		fitCell(pdf, colXEnd, formatPhone(toma.Fone))

		// Linha 2 do Tomador
		pdf.SetFont("LiberationSans-Bold", "", 6)
		pdf.SetY(cmToPt(7.63))
		pdf.SetX(cmToPt(0.40))
		pdf.Cell(nil, "Nome / Nome Empresarial")

		pdf.SetX(cmToPt(10.51))
		pdf.Cell(nil, "Município / Sigla UF")

		pdf.SetX(cmToPt(15.62))
		pdf.Cell(nil, "Código IBGE / CEP")

		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(7.93))
		pdf.SetX(cmToPt(0.40))
		fitCell(pdf, colX3, toma.XNome)

		munUFToma := formatMunUF(toma.End.EndNac.XMun, toma.End.EndNac.CMun, toma.End.EndNac.UF)
		pdf.SetX(cmToPt(10.51))
		fitCell(pdf, colX4, munUFToma)

		ibgeCepToma := joinIBGEAndCEP(toma.End.EndNac.CMun, toma.End.EndNac.CEP)
		pdf.SetX(cmToPt(15.62))
		fitCell(pdf, colXEnd, ibgeCepToma)

		// Linha 3 do Tomador
		pdf.SetFont("LiberationSans-Bold", "", 6)
		pdf.SetY(cmToPt(8.29))
		pdf.SetX(cmToPt(0.40))
		pdf.Cell(nil, "Endereço")

		pdf.SetX(cmToPt(10.51))
		pdf.Cell(nil, "E-mail")

		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(8.59))
		pdf.SetX(cmToPt(0.40))
		endToma := joinAddress(toma.End.XLgr, toma.End.Nro, toma.End.XCpl, toma.End.XBairro)
		fitCell(pdf, colX3, endToma)

		pdf.SetX(cmToPt(10.51))
		fitCell(pdf, colXEnd, toma.Email)
	}
}

// drawRecipientBlock draws the recipient of the operation (destinatário).
func drawRecipientBlock(b blockContext) {
	pdf, nfse := b.pdf, b.nfse

	dest := nfse.InfNFSe.DPS.InfDPS.IBSCBS.Dest

	pdf.SetFillColor(242, 242, 242)
	pdf.RectFromUpperLeftWithStyle(cmToPt(0.30), cmToPt(8.86), cmToPt(4.90), cmToPt(0.64), "F")
	pdf.SetFillColor(0, 0, 0)

	// LINHA DIVISÓRIA ABAIXO DO TOMADOR
	pdf.Line(cmToPt(0.30), cmToPt(8.86), cmToPt(20.70), cmToPt(8.86))

	pdf.SetFont("LiberationSans-Bold", "", 7)
	pdf.SetY(cmToPt(8.93))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "DESTINATÁRIO DA OPERAÇÃO")

	if dest.XNome == "" && dest.CNPJ == "" {
		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(9.23))
		pdf.SetX(cmToPt(5.41))
		pdf.Cell(nil, "DESTINATÁRIO DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e")
	} else {
		pdf.SetFont("LiberationSans-Bold", "", 6)
		pdf.SetX(cmToPt(5.41))
		pdf.Cell(nil, "CNPJ / CPF / NIF")
		pdf.SetX(cmToPt(15.62))
		pdf.Cell(nil, "Telefone")

		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(9.23))
		pdf.SetX(cmToPt(5.41))
		fitCell(pdf, colX3, formatDoc(dest.CNPJ))

		pdf.SetX(cmToPt(15.62))
		fitCell(pdf, colXEnd, formatPhone(dest.Fone))

		// Linha 2
		pdf.SetFont("LiberationSans-Bold", "", 6)
		pdf.SetY(cmToPt(9.57))
		pdf.SetX(cmToPt(0.40))
		pdf.Cell(nil, "Nome / Nome Empresarial")

		pdf.SetX(cmToPt(10.51))
		pdf.Cell(nil, "Município / Sigla UF")

		pdf.SetX(cmToPt(15.62))
		pdf.Cell(nil, "Código IBGE / CEP")

		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(9.87))
		pdf.SetX(cmToPt(0.40))
		fitCell(pdf, colX3, dest.XNome)

		munUFDest := formatMunUF(dest.XMun, dest.CMun, dest.UF)
		pdf.SetX(cmToPt(10.51))
		fitCell(pdf, colX4, munUFDest)

		ibgeCepDest := joinIBGEAndCEP(dest.CMun, dest.CEP)
		pdf.SetX(cmToPt(15.62))
		fitCell(pdf, colXEnd, ibgeCepDest)

		// Linha 3
		pdf.SetFont("LiberationSans-Bold", "", 6)
		pdf.SetY(cmToPt(10.23))
		pdf.SetX(cmToPt(0.40))
		pdf.Cell(nil, "Endereço")

		pdf.SetX(cmToPt(10.51))
		pdf.Cell(nil, "E-mail")

		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(10.53))
		pdf.SetX(cmToPt(0.40))
		endD := joinAddress(dest.End.XLgr, dest.End.Nro, dest.End.XCpl, dest.End.XBairro)
		fitCell(pdf, colX3, endD)

		pdf.SetX(cmToPt(10.51))
		fitCell(pdf, colXEnd, dest.Email)
	}
}

// drawIntermediaryBlock draws the intermediary of the operation (intermediário).
func drawIntermediaryBlock(b blockContext) {
	pdf, nfse := b.pdf, b.nfse

	interm := nfse.InfNFSe.DPS.InfDPS.Interm

	pdf.SetFillColor(242, 242, 242)
	pdf.RectFromUpperLeftWithStyle(cmToPt(0.30), cmToPt(10.80), cmToPt(4.90), cmToPt(0.64), "F")
	pdf.SetFillColor(0, 0, 0)

	// LINHA DIVISÓRIA ABAIXO DO DESTINATÁRIO
	pdf.Line(cmToPt(0.30), cmToPt(10.80), cmToPt(20.70), cmToPt(10.80))

	pdf.SetFont("LiberationSans-Bold", "", 7)
	pdf.SetY(cmToPt(10.87))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "INTERMEDIÁRIO DA OPERAÇÃO")

	if interm.XNome == "" && interm.CNPJ == "" {
		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(11.17))
		pdf.SetX(cmToPt(5.41))
		pdf.Cell(nil, "INTERMEDIÁRIO DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e")
	} else {
		pdf.SetFont("LiberationSans-Bold", "", 6)
		pdf.SetX(cmToPt(5.41))
		pdf.Cell(nil, "CNPJ / CPF / NIF")
		pdf.SetX(cmToPt(10.51))
		pdf.Cell(nil, "Indicador Municipal (Inscrição)")
		pdf.SetX(cmToPt(15.62))
		pdf.Cell(nil, "Telefone")

		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(11.17))
		pdf.SetX(cmToPt(5.41))
		fitCell(pdf, colX3, formatDoc(interm.CNPJ))

		pdf.SetX(cmToPt(10.51))
		fitCell(pdf, colX4, interm.IM)

		pdf.SetX(cmToPt(15.62))
		fitCell(pdf, colXEnd, formatPhone(interm.Fone))

		// Linha 2
		pdf.SetFont("LiberationSans-Bold", "", 6)
		pdf.SetY(cmToPt(11.51))
		pdf.SetX(cmToPt(0.40))
		pdf.Cell(nil, "Nome / Nome Empresarial")

		pdf.SetX(cmToPt(10.51))
		pdf.Cell(nil, "Município / Sigla UF")

		pdf.SetX(cmToPt(15.62))
		pdf.Cell(nil, "Código IBGE / CEP")

		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(11.81))
		pdf.SetX(cmToPt(0.40))
		fitCell(pdf, colX3, interm.XNome)

		munUFInt := formatMunUF(interm.XMun, interm.CMun, interm.UF)
		pdf.SetX(cmToPt(10.51))
		fitCell(pdf, colX4, munUFInt)

		ibgeCepInt := joinIBGEAndCEP(interm.CMun, interm.CEP)
		pdf.SetX(cmToPt(15.62))
		fitCell(pdf, colXEnd, ibgeCepInt)

		// Linha 3
		pdf.SetFont("LiberationSans-Bold", "", 6)
		pdf.SetY(cmToPt(12.16))
		pdf.SetX(cmToPt(0.40))
		pdf.Cell(nil, "Endereço")

		pdf.SetX(cmToPt(10.51))
		pdf.Cell(nil, "E-mail")

		pdf.SetFont("LiberationSans", "", 7)
		pdf.SetY(cmToPt(12.46))
		pdf.SetX(cmToPt(0.40))
		endI := joinAddress(interm.End.XLgr, interm.End.Nro, interm.End.XCpl, interm.End.XBairro)
		fitCell(pdf, colX3, endI)

		pdf.SetX(cmToPt(10.51))
		fitCell(pdf, colXEnd, interm.Email)
	}
}

// joinAddress composes the single-line address, skipping the absent parts.
func joinAddress(xLgr, nro, xCpl, xBairro string) string {
	end := xLgr
	if nro != "" {
		end += ", " + nro
	}
	if xCpl != "" {
		end += ", " + xCpl
	}
	if xBairro != "" {
		end += ", " + xBairro
	}
	return end
}

// joinIBGEAndCEP composes the "Código IBGE / CEP" cell, which only exists when
// the CEP was informed.
func joinIBGEAndCEP(cMun, cep string) string {
	if cep == "" {
		return "-"
	}
	return cMun + " / " + formatCEP(cep)
}
