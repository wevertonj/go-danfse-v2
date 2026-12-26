package danfse

import "cmp"

// subjectToISSQN tells whether the ISSQN falls on the operation. Without it, a
// sentence takes the place of the whole block.
func subjectToISSQN(nfse *NFSe) bool {
	return nfse.InfNFSe.DPS.InfDPS.Valores.Trib.TribMun.TribISSQN != "4"
}

// hasISSQNRegimeRow tells whether the row of the special regime has any value.
func hasISSQNRegimeRow(nfse *NFSe) bool {
	tribMun := nfse.InfNFSe.DPS.InfDPS.Valores.Trib.TribMun
	return cmp.Or(nfse.InfNFSe.DPS.InfDPS.Prest.RegTrib.RegEspTrib,
		tribMun.TpImunidade, tribMun.ExigSusp.TpSusp, tribMun.ExigSusp.NProcesso) != ""
}

// hasISSQNAdjustmentRow tells whether the row of the benefit, the adjustments and
// the discount has any value.
func hasISSQNAdjustmentRow(nfse *NFSe, calc calculation) bool {
	return calc.issqnAdjustments.present || cmp.Or(nfse.InfNFSe.Valores.TpBM, municipalBenefit(nfse),
		nfse.InfNFSe.DPS.InfDPS.Valores.VDescCondIncond.VDescIncond) != ""
}

// drawISSQNBlock draws the municipal taxation (ISSQN).
func drawISSQNBlock(b blockContext) {
	b = b.open(blockISSQN, "TRIBUTAÇÃO MUNICIPAL (ISSQN)")
	if b.collapsed() {
		b.sentence("TRIBUTAÇÃO MUNICIPAL (ISSQN) - OPERAÇÃO NÃO SUJEITA AO ISSQN")
		return
	}
	calculated := b.nfse.InfNFSe.Valores
	dps := b.nfse.InfNFSe.DPS.InfDPS
	tribMun := dps.Valores.Trib.TribMun

	b.fields(rowTitle,
		field{2, 1, "Tipo de Tributação do ISSQN", formatTribISSQN(tribMun.TribISSQN)},
		field{3, 2, "Município / Sigla UF / País de Incidência do ISSQN", b.placeValue(3, 2, issqnPlace(b.nfse))},
	)
	b.fields(rowSecond,
		field{1, 1, "Regime Especial de Tributação do ISSQN", formatRegEspTrib(dps.Prest.RegTrib.RegEspTrib)},
		field{2, 1, "Tipo de Imunidade do ISSQN", formatTpImunidade(tribMun.TpImunidade)},
		field{3, 1, "Suspensão da Exigibilidade do ISSQN", formatTpSusp(tribMun.ExigSusp.TpSusp)},
		field{4, 1, "Número Processo Suspensão", tribMun.ExigSusp.NProcesso},
	)
	b.fields(rowThird,
		field{1, 1, "Benefício Municipal", formatTpBM(calculated.TpBM)},
		field{2, 1, "Cálculo do BM", formatCurrency(municipalBenefit(b.nfse))},
		field{3, 1, "Total de Ajustes (Deduções/Reduções)", b.calc.issqnAdjustments.String()},
		field{4, 1, "Desconto Incondicionado", formatCurrency(dps.Valores.VDescCondIncond.VDescIncond)},
	)
	b.fields(rowFourth,
		field{1, 1, "BC ISSQN", formatCurrency(calculated.VBC)},
		field{2, 1, "Alíquota Aplicada", formatPercent(calculated.PAliqAplic)},
		field{3, 1, "Retenção do ISSQN", formatTpRetISSQN(tribMun.TpRetISSQN)},
		field{4, 1, "ISSQN Apurado", formatCurrency(calculated.VISSQN)},
	)
}

// municipalBenefit is the amount of the benefit: the calculated one or, without
// it, the declared one.
func municipalBenefit(nfse *NFSe) string {
	return cmp.Or(nfse.InfNFSe.Valores.VCalcBM, nfse.InfNFSe.DPS.InfDPS.Valores.Trib.TribMun.BM.VRedBCBM)
}

// issqnPlace returns where the ISSQN falls: the city, its state and the country
// of the result. Older documents have the city in the DPS. The name and the code
// are of the same city, so they are never taken from different places.
func issqnPlace(nfse *NFSe) place {
	tribMun := nfse.InfNFSe.DPS.InfDPS.Valores.Trib.TribMun
	name, code := nfse.InfNFSe.XLocIncid, nfse.InfNFSe.CLocIncid
	if name == "" && code == "" {
		name, code = tribMun.XLocIncid, tribMun.CLocIncid
	}
	uf, country := "", tribMun.CPaisResult
	if city, known := ibgeCities[code]; known {
		name = cmp.Or(name, city)
		uf, country = ufFromIBGE(code), cmp.Or(country, "BR")
	}
	return place{name: cmp.Or(name, code), after: joinFilled(placeSeparator, uf, country)}
}
