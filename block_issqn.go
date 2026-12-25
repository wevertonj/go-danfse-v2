package danfse

// drawISSQNBlock draws the municipal taxation (ISSQN).
func drawISSQNBlock(b blockContext) {
	b = b.open(blockISSQN, "TRIBUTAÇÃO MUNICIPAL (ISSQN)")
	calculated := b.nfse.InfNFSe.Valores
	declared := b.nfse.InfNFSe.DPS.InfDPS.Valores
	tribMun := declared.Trib.TribMun

	place := tribMun.XLocIncid
	if tribMun.CPaisResult != "" {
		place += " / " + tribMun.CPaisResult
	}
	b.fields(rowTitle,
		field{2, 1, "Tipo de Tributação do ISSQN", formatTribISSQN(tribMun.TribISSQN)},
		field{3, 2, "Município / Sigla UF / País da Incidência do ISSQN", place},
	)

	b.fields(rowSecond,
		field{1, 1, "Regime Especial de Tributação do ISSQN", formatRegEspTrib(b.nfse.InfNFSe.DPS.InfDPS.Prest.RegTrib.RegEspTrib)},
		field{2, 1, "Tipo de Imunidade do ISSQN", tribMun.TpImunidade},
		field{3, 1, "Suspensão da Exigibilidade do ISSQN", formatTpSusp(tribMun.ExigSusp.TpSusp)},
		field{4, 1, "Número Processo Suspensão", tribMun.ExigSusp.NProcesso},
	)

	benefit := calculated.VCalcBM
	if benefit == "" {
		benefit = tribMun.BM.VRedBCBM
	}
	deductions := calculated.VCalcDR
	if deductions == "" {
		deductions = declared.VDedRed.VDR
	}
	b.fields(rowThird,
		field{1, 1, "Benefício Municipal", calculated.TpBM},
		field{2, 1, "Cálculo do BM", benefit},
		field{3, 1, "Total Deduções/Reduções", deductions},
		field{4, 1, "Desconto Incondicionado", declared.VDescCondIncond.VDescIncond},
	)

	b.fields(rowFourth,
		field{1, 1, "BC ISSQN", calculated.VBC},
		field{2, 1, "Alíquota Aplicada", calculated.PAliqAplic},
		field{3, 1, "Retenção do ISSQN", formatTpRetISSQN(tribMun.TpRetISSQN)},
		field{4, 1, "ISSQN Apurado", calculated.VISSQN},
	)
}
