package danfse

// drawProviderBlock draws the service provider (prestador).
func drawProviderBlock(b blockContext) {
	b = b.open(blockProvider, "PRESTADOR / FORNECEDOR")
	prest := providerOf(b.nfse)

	b.fields(rowTitle,
		field{2, 1, "CNPJ / CPF / NIF", prest.documents.text()},
		field{3, 1, "Indicador Municipal (Inscrição)", prest.im},
		field{4, 1, "Telefone", prest.phoneText()},
	)
	drawPartyAddress(b, prest)

	regimes := b.nfse.InfNFSe.DPS.InfDPS.Prest.RegTrib
	b.fields(rowRegimes,
		field{1, 1, "Simples Nacional na Data de Competência", formatOpSimpNac(regimes.OpSimpNac)},
		field{2, 2, "Regime de Apuração Tributária pelo SN", formatRegApTribSN(regimes.RegApTribSN)},
		field{4, 1, "Reg. Apur. Tributária pelo SN para IBS/CBS", formatRegApIBSCBSSN(regimes.RegApIBSCBSSN)},
	)
}

// drawTakerBlock draws the service taker (tomador).
func drawTakerBlock(b blockContext) {
	b = b.open(blockTaker, "TOMADOR / ADQUIRENTE")
	if b.collapsed() {
		b.sentence("TOMADOR/ADQUIRENTE DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e")
		return
	}
	toma := takerOf(b.nfse)

	b.fields(rowTitle,
		field{2, 1, "CNPJ / CPF / NIF", toma.documents.text()},
		field{3, 1, "Indicador Municipal (Inscrição)", toma.im},
		field{4, 1, "Telefone", toma.phoneText()},
	)
	drawPartyAddress(b, toma)
}

// recipientIsTaker tells whether the invoice declares the taker as the recipient,
// which leaves nothing else to print about the recipient, even when it is informed.
// Without an identified taker the declaration points to nobody, and the recipient
// is printed like any other party.
func recipientIsTaker(nfse *NFSe) bool {
	return nfse.InfNFSe.DPS.InfDPS.IndDest == "0" && takerOf(nfse).identified()
}

// drawRecipientBlock draws the recipient of the operation (destinatário).
func drawRecipientBlock(b blockContext) {
	b = b.open(blockRecipient, "DESTINATÁRIO DA OPERAÇÃO")
	if b.collapsed() {
		if recipientIsTaker(b.nfse) {
			b.sentence("O DESTINATÁRIO É O PRÓPRIO TOMADOR/ADQUIRENTE DA OPERAÇÃO")
			return
		}
		b.sentence("DESTINATÁRIO DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e")
		return
	}
	dest := recipientOf(b.nfse)

	b.fields(rowTitle,
		field{2, 1, "CNPJ / CPF / NIF", dest.documents.text()},
		field{4, 1, "Telefone", dest.phoneText()},
	)
	drawPartyAddress(b, dest)
}

// drawIntermediaryBlock draws the intermediary of the operation (intermediário).
func drawIntermediaryBlock(b blockContext) {
	b = b.open(blockIntermediary, "INTERMEDIÁRIO DA OPERAÇÃO")
	if b.collapsed() {
		b.sentence("INTERMEDIÁRIO DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e")
		return
	}
	interm := intermediaryOf(b.nfse)

	b.fields(rowTitle,
		field{2, 1, "CNPJ / CPF / NIF", interm.documents.text()},
		field{3, 1, "Indicador Municipal (Inscrição)", interm.im},
		field{4, 1, "Telefone", interm.phoneText()},
	)
	drawPartyAddress(b, interm)
}

// drawPartyAddress draws the name and address rows, the same for every party.
func drawPartyAddress(b blockContext, p party) {
	b.fields(rowName,
		field{1, 2, "Nome / Nome Empresarial", p.name},
		field{3, 1, "Município / Sigla UF", b.placeValue(3, 1, p.address.city())},
		field{4, 1, "Código IBGE / CEP", p.address.cityCode()},
	)
	b.fields(rowAddress,
		field{1, 2, "Endereço", p.address.street()},
		field{3, 2, "E-mail", p.email},
	)
}
