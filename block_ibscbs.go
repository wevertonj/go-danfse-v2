package danfse

import "cmp"

// drawIBSCBSBlock draws the IBS and CBS taxation. The issuer declares the codes in
// the DPS; the place, the rates and the amounts are what the issuing system
// calculated from them.
func drawIBSCBSBlock(b blockContext) {
	b = b.open(blockIBSCBS, "TRIBUTAÇÃO IBS / CBS")
	class := b.nfse.InfNFSe.DPS.InfDPS.IBSCBS.Valores.Trib
	calculated := b.nfse.InfNFSe.IBSCBS
	uf, mun, fed := calculated.Valores.UF, calculated.Valores.Mun, calculated.Valores.Fed
	totals := calculated.TotCIBS

	adjustments := b.calc.baseAdjustments
	if b.model == modelSpecial {
		adjustments = b.calc.baseAdjustmentsSpecial
	}

	b.fields(rowTitle,
		field{2, 1, "CST / cClassTrib", joinFilled(" / ", class.CST, class.CClassTrib)},
		field{3, 2, "Indicador de Operação / Código IBGE Incidência / Município Incidência / Sigla UF",
			b.placeValue(3, 2, ibscbsPlace(b.nfse))},
	)
	b.fields(rowSecond,
		field{1, 1, "Ajustes da Base de Cálculo", adjustments.String()},
		field{2, 1, "Base de Cálculo Após Ajustes", formatCurrency(calculated.Valores.VBC)},
		field{3, 1, "Red. Alíquota IBS / Red. Alíquota CBS", joinPercents(uf.PRedAliqUF, mun.PRedAliqMun, fed.PRedAliqCBS)},
		field{4, 1, "Alíquota – IBS UF / IBS Mun", joinPercents(uf.PIBSUF, mun.PIBSMun)},
	)
	b.fields(rowThird,
		field{1, 1, "Alíq. Efetiva Municipal – IBS", formatPercent(mun.PAliqEfetMun)},
		field{2, 1, "Valor Apurado Municipal – IBS", formatCurrency(totals.GIBS.GIBSMunTot.VIBSMun)},
		field{3, 1, "Alíq. Efetiva Estadual – IBS", formatPercent(uf.PAliqEfetUF)},
		field{4, 1, "Valor Apurado Estadual – IBS", formatCurrency(totals.GIBS.GIBSUFTot.VIBSUF)},
	)
	b.fields(rowFourth,
		field{1, 1, "Valor Total Apurado – IBS", formatCurrency(totals.GIBS.VIBSTot)},
		field{2, 1, "Alíquota - CBS", formatPercent(fed.PCBS)},
		field{3, 1, "Alíquota Efetiva – CBS", formatPercent(fed.PAliqEfetCBS)},
		field{4, 1, "Valor Total Apurado – CBS", formatCurrency(totals.GCBS.VCBS)},
	)
}

// ibscbsPlace returns the indicator of the operation and the city where the IBS
// falls. The state is the one of the city code, only when the code exists.
func ibscbsPlace(nfse *NFSe) place {
	group := nfse.InfNFSe.IBSCBS
	code := group.CLocalidadeIncid
	city, known := ibgeCities[code]
	uf := ""
	if known {
		uf = ufFromIBGE(code)
	}
	return place{
		before: joinFilled(placeSeparator, nfse.InfNFSe.DPS.InfDPS.IBSCBS.CIndOp, code),
		name:   cmp.Or(group.XLocalidadeIncid, city),
		after:  uf,
	}
}

// joinPercents keeps the place of each percentage, with a dash in the one that is
// absent, because only the order tells which is which. It is empty when all of
// them are absent.
func joinPercents(values ...string) string {
	if cmp.Or(values...) == "" {
		return ""
	}
	shown := make([]string, len(values))
	for i, value := range values {
		shown[i] = ouTraco(formatPercent(value))
	}
	return joinFilled(" / ", shown...)
}
