package danfse

// drawIBSCBSBlock draws the IBS and CBS taxation.
func drawIBSCBSBlock(b blockContext) {
	b = b.open(blockIBSCBS, "TRIBUTAÇÃO IBS / CBS")
	ibscbs := b.nfse.InfNFSe.DPS.InfDPS.IBSCBS
	uf, mun, fed := ibscbs.Valores.UF, ibscbs.Valores.Mun, ibscbs.Valores.Fed
	totals := ibscbs.TotCIBS

	place := ibscbs.CIndOp
	if ibscbs.CLocalidadeIncid != "" {
		place += " / " + ibscbs.CLocalidadeIncid
	}
	if ibscbs.XLocalidadeIncid != "" {
		place += " / " + ibscbs.XLocalidadeIncid
	}
	b.fields(rowTitle,
		field{2, 1, "CST / CCLASS TRIB", ibscbs.Valores.Trib.GIBSCBS.CClassTrib},
		field{3, 2, "Indicador Op. / IBGE Incidência / Município Incidência / UF", place},
	)

	reductions := uf.PRedAliqUF
	if mun.PRedAliqMun != "" {
		reductions += " / " + mun.PRedAliqMun
	}
	if fed.PRedAliqCBS != "" {
		reductions += " / " + fed.PRedAliqCBS
	}
	rates := uf.PIBSUF
	if mun.PIBSMun != "" {
		rates += " / " + mun.PIBSMun
	}
	b.fields(rowSecond,
		field{1, 1, "Exclusões e Reduções da Base de Cálculo", ""},
		field{2, 1, "Base de Cálculo Após Exclusões e Reduções", ibscbs.Valores.VBC},
		field{3, 1, "Red. Alíquota IBS / Red. Alíquota CBS", reductions},
		field{4, 1, "Alíquota - IBS UF / IBS MUN", rates},
	)

	b.fields(rowThird,
		field{1, 1, "Alíq. Efetiva Municipal - IBS", mun.PAliqEfetMun},
		field{2, 1, "Valor Apurado Municipal - IBS", totals.GIBS.GIBSMunTot.VIBSMun},
		field{3, 1, "Alíq. Efetiva Estadual - IBS", uf.PAliqEfetUF},
		field{4, 1, "Valor Apurado Estadual - IBS", totals.GIBS.GIBSUFTot.VIBSUF},
	)

	b.fields(rowFourth,
		field{1, 1, "Valor Total Apurado - IBS", totals.GIBS.VIBSTot},
		field{2, 1, "Alíquota - CBS", fed.PCBS},
		field{3, 1, "Alíquota Efetiva - CBS", fed.PAliqEfetCBS},
		field{4, 1, "Valor Total Apurado - CBS", totals.GCBS.VCBS},
	)
}
