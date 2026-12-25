package danfse

// drawFederalBlock draws the federal taxation, except CBS.
func drawFederalBlock(b blockContext) {
	b = b.open(blockFederal, "TRIBUTAÇÃO FEDERAL (EXCETO CBS)")
	tribFed := b.nfse.InfNFSe.DPS.InfDPS.Valores.Trib.TribFed

	b.fields(rowTitle,
		field{2, 1, "IRRF", formatCurrency(tribFed.VRetIRRF)},
		field{3, 1, "Contribuição Previdenciária - Retida", formatCurrency(tribFed.VRetCP)},
		field{4, 1, "Contribuições Sociais – Retidas", b.calc.socialContributionsRetained.String()},
	)
	b.fields(rowSecond,
		field{1, 1, "PIS - Débito Apuração Própria", b.calc.ownPIS.String()},
		field{2, 1, "COFINS - Débito Apuração Própria", b.calc.ownCOFINS.String()},
		field{3, 2, "Descrição Contrib. Sociais – Retidas", formatTpRetPisCofins(tribFed.PisCofins.TpRetPisCofins)},
	)
}
