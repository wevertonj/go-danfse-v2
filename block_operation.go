package danfse

// drawOperationBlock draws the operation, which takes the place of the service in
// the DANFSe Especial, as in item 3.1.1 of NT 008/2026 v1.03.01. No municipal
// code nor its description is there.
func drawOperationBlock(b blockContext) {
	b = b.open(blockService, "OPERAÇÃO / FORNECIMENTO")
	code := b.nfse.InfNFSe.DPS.InfDPS.Serv.CServ

	b.fields(rowTitle,
		field{2, 1, "Código de Tributação Nacional", formatTribNac(code.CTribNac)},
		field{3, 1, "Código da NBS", formatNBS(code.CNBS)},
		field{4, 1, "Local da Operação / Sigla UF / País", b.placeValue(4, 1, servicePlace(b.nfse))},
	)
	b.unlabeled(rowCodeText,
		field{column: 1, span: 2, value: nationalCodeText(b.nfse)},
		field{column: 3, span: 2, value: b.nfse.InfNFSe.XNBS},
	)
	drawServiceDescription(b, "Descrição da Operação")
}
