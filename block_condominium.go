package danfse

// drawCondominiumBlock draws what a condominium charges from one of its members
// and the discounts it gives, with one in each line, as in item 3.4.1 of NT
// 008/2026 v1.03.01.
func drawCondominiumBlock(b blockContext) {
	b = b.open(blockCondominium, "OPERAÇÕES DE CONDOMÍNIOS")
	condominium := b.nfse.InfNFSe.DPS.InfDPS.IBSCBS.Condominios
	charges, discounts := condominium.GCobranca, condominium.GDesconto

	b.fields(rowTitle,
		field{4, 1, "Data de Vencimento Original", formatDate(condominium.DVencOrig)},
	)
	b.list(rowCharges, len(charges), maxCharges,
		listColumn{1, 1, "Tipo(s) de Cobrança", func(i int) string { return formatTpCobranca(charges[i].TpCobranca) }},
		listColumn{2, 2, "Descrição do(s) Tipo(s) de Cobrança", func(i int) string { return charges[i].XTpCobranca }},
		listColumn{4, 1, "Valor da(s) Cobrança(s)", func(i int) string { return formatCurrency(charges[i].VCobranca) }},
	)
	b.list(rowDiscounts, len(discounts), maxDiscounts,
		listColumn{1, 1, "Tipo(s) de Desconto", func(i int) string { return formatTpDesconto(discounts[i].TpDesconto) }},
		listColumn{2, 2, "Descrição do(s) Tipo(s) de Desconto", func(i int) string { return discounts[i].XTpDesconto }},
		listColumn{4, 1, "Valor do(s) Desconto(s)", func(i int) string { return formatCurrency(discounts[i].VDesconto) }},
	)
}

// hasCondominium tells whether any row of the block, the one of the title
// included, has something to show.
func hasCondominium(condominium CondominiosNode) bool {
	return condominium.DVencOrig != "" || anyFilled(condominium.GCobranca) || anyFilled(condominium.GDesconto)
}
