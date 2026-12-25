package danfse

// drawIdentificationBlock draws the NFS-e and DPS numbers and dates, then the
// issuer, status and purpose row.
func drawIdentificationBlock(b blockContext) {
	b.pdf.begin("NÚMERO DA NFS-E / EMITENTE DA NFS-e")
	b.block = blockIdentification
	inf := b.nfse.InfNFSe
	dps := inf.DPS.InfDPS

	b.fields(rowNumber,
		field{1, 1, "NÚMERO DA NFS-E", inf.NNFSe},
		field{2, 1, "COMPETÊNCIA DA NFS-E", dps.DCompet},
		field{3, 1, "DATA E HORA DA EMISSÃO DA NFS-E", inf.DhProc},
	)
	b.fields(rowDPS,
		field{1, 1, "NÚMERO DA DPS", dps.NDPS},
		field{2, 1, "SÉRIE DA DPS", dps.Serie},
		field{3, 1, "DATA E HORA DA EMISSÃO DA DPS", dps.DhEmi},
	)

	// The descriptions of the options come from domains.go.
	b.shade(rowStatus, 1, columnWidth)
	b.fields(rowStatus,
		field{1, 1, "EMITENTE DA NFS-e", formatTpEmit(dps.TpEmit)},
		field{2, 1, "SITUAÇÃO DA NFS-e", formatCStat(inf.CStat)},
		field{3, 1, "FINALIDADE", formatFinNFSe(dps.IBSCBS.FinNFSe)},
	)
}
