package danfse

// drawGoodsBlock draws the leased movable goods, with one in each line, as in item
// 3.4.1 of NT 008/2026 v1.03.01.
func drawGoodsBlock(b blockContext) {
	b = b.open(blockGoods, "BENS MÓVEIS OBJETO DA OPERAÇÃO")
	goods := b.nfse.InfNFSe.DPS.InfDPS.IBSCBS.BensMoveis

	b.list(rowGoods, len(goods), maxGoods,
		listColumn{1, 1, "Código NCM do(s) Bem(ns) Móvel(is)", func(i int) string { return formatNCM(goods[i].CNCMBemMovel) }},
		listColumn{2, 2, "Descrição do(s) Bem(ns) Móvel(is)", func(i int) string { return goods[i].XNCMBemMovel }},
		listColumn{4, 1, "Quantidade do(s) Bem(ns) Móvel(is)", func(i int) string { return goods[i].QtdNCMBemMovel }},
	)
}

// formatNCM prints a code of 8 digits as nnnn.nn.nn, and any other as received.
func formatNCM(code string) string {
	if len(code) == 8 && isDigits(code) {
		return code[0:4] + "." + code[4:6] + "." + code[6:8]
	}
	return code
}
