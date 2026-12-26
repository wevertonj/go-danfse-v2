package danfse

// drawTotalsBlock draws the total amounts of the NFS-e.
func drawTotalsBlock(b blockContext) {
	b = b.open(blockTotals, "VALOR TOTAL DA NFS-e")
	calculated := b.nfse.InfNFSe.Valores
	declared := b.nfse.InfNFSe.DPS.InfDPS.Valores
	discounts := declared.VDescCondIncond

	operation, withheld := "VALOR DA OPERAÇÃO / SERVIÇO", "Total das Retenções (ISSQN / Federais)"
	if b.model == modelSpecial {
		operation, withheld = "VALOR DA OPER. / FORNECIMENTO", "Total das Retenções Federais"
	}

	b.fields(rowTitle,
		field{2, 1, operation, formatCurrency(declared.VServPrest.VServ)},
		field{3, 1, "Desconto Incondicionado", formatCurrency(discounts.VDescIncond)},
		field{4, 1, "Desconto Condicionado", formatCurrency(discounts.VDescCond)},
	)

	b.shade(rowSecond, 4, columnWidth)
	b.fields(rowSecond,
		field{1, 1, withheld, formatCurrency(calculated.VTotalRet)},
		field{2, 1, "VALOR LÍQUIDO DA NFS-e", formatCurrency(calculated.VLiq)},
		field{3, 1, "Total do IBS/CBS", b.calc.ibsCBSTotal.String()},
		field{4, 1, "VALOR LÍQUIDO DA NFS-e + IBS/CBS", b.calc.netWithIBSCBS.String()},
	)
}
