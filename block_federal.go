package danfse

// drawFederalBlock draws the federal taxation, except CBS.
func drawFederalBlock(b blockContext) {
	b = b.open(blockFederal, "TRIBUTAÇÃO FEDERAL (EXCETO CBS)")
	tribFed := b.nfse.InfNFSe.DPS.InfDPS.Valores.Trib.TribFed

	b.fields(rowTitle,
		field{2, 1, "IRRF", tribFed.VRetIRRF},
		field{3, 1, "Contribuição Previdenciária - Retida", tribFed.VRetCP},
		field{4, 1, "Contribuições Sociais - Retidas", tribFed.VRetCSLL},
	)
	b.fields(rowSecond,
		field{1, 1, "PIS - Débito Apuração Própria", tribFed.PisCofins.VPis},
		field{2, 1, "COFINS - Débito Apuração Própria", tribFed.PisCofins.VCofins},
		field{3, 2, "Descrição Contrib. Sociais - Retidas", formatTpRetPisCofins(tribFed.PisCofins.TpRetPisCofins)},
	)
}
