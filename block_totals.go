package danfse

// drawTotalsBlock draws the total amounts of the NFS-e.
func drawTotalsBlock(b blockContext) {
	b = b.open(blockTotals, "VALOR TOTAL DA NFS-E")
	calculated := b.nfse.InfNFSe.Valores
	declared := b.nfse.InfNFSe.DPS.InfDPS.Valores
	discounts := declared.VDescCondIncond

	b.fields(rowTitle,
		field{2, 1, "Valor da Operação / Serviço", formatCurrency(declared.VServPrest.VServ)},
		field{3, 1, "Desconto Incondicionado", formatCurrency(discounts.VDescIncond)},
		field{4, 1, "Desconto Condicionado", formatCurrency(discounts.VDescCond)},
	)

	b.shade(rowSecond, 4, columnWidth)
	b.fields(rowSecond,
		field{1, 1, "Total das Retenções (ISSQN / Federais)", formatCurrency(calculated.VTotalRet)},
		field{2, 1, "Valor Líquido da NFS-e", formatCurrency(calculated.VLiq)},
		field{3, 1, "Total do IBS/CBS", ""},
		field{4, 1, "Valor Líquido da NFS-e + IBS/CBS", formatCurrency(b.nfse.InfNFSe.DPS.InfDPS.IBSCBS.TotCIBS.VTotNF)},
	)
}
