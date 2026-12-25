package danfse

import "cmp"

// outsideSimples tells whether the provider declares not to be in the Simples
// Nacional, the only case in which the block may leave the page. A code that is
// absent or unknown declares nothing, so the block stays.
func outsideSimples(nfse *NFSe) bool {
	return nfse.InfNFSe.DPS.InfDPS.Prest.RegTrib.OpSimpNac == "1"
}

// hasSimplesRateRow tells whether the row of the rates and the amounts has any
// value.
func hasSimplesRateRow(nfse *NFSe) bool {
	rates := nfse.InfNFSe.IBSCBS.TotCIBS.GTribSN
	return cmp.Or(rates.PIBSSN, rates.VIBSSN, rates.PCBSSN, rates.VCBSSN) != ""
}

// drawSimplesBlock draws the IBS and the CBS paid inside the Simples Nacional.
func drawSimplesBlock(b blockContext) {
	b = b.open(blockSimples, "SIMPLES NACIONAL")
	group := b.nfse.InfNFSe.IBSCBS
	rates := group.TotCIBS.GTribSN

	b.fields(rowTitle,
		field{2, 1, "Receita Bruta no Simples Nacional", formatCurrency(group.Valores.VReceitaBrutaSN)},
	)
	b.fields(rowSecond,
		field{1, 1, "Alíq. Total do IBS no Simples Nacional", formatPercent(rates.PIBSSN)},
		field{2, 1, "Valor Apurado do IBS no Simples Nacional", formatCurrency(rates.VIBSSN)},
		field{3, 1, "Alíq. da CBS no Simples Nacional", formatPercent(rates.PCBSSN)},
		field{4, 1, "Valor Apurado da CBS no Simples Nacional", formatCurrency(rates.VCBSSN)},
	)
}
