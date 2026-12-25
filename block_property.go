package danfse

import (
	"cmp"
	"slices"
)

// drawPropertyBlock draws the real estate of the operation, with a unit in each
// line, as in item 3.4.1 of NT 008/2026 v1.03.01.
func drawPropertyBlock(b blockContext) {
	b = b.open(blockProperty, "IMÓVEIS OBJETO DA OPERAÇÃO")
	property := b.nfse.InfNFSe.DPS.InfDPS.IBSCBS.Imovel
	lease, units := property.GLocacao, property.GUnidImob

	b.fields(rowTitle,
		field{2, 2, "Código IBGE / Município / Sigla UF", b.placeValue(2, 2, propertyPlace(property.CMun))},
		field{4, 1, "Data de Vencimento Original", formatDate(lease.DVencOrig)},
	)
	b.fields(rowLease,
		field{1, 1, "Percentual de Copropriedade", formatPercent(lease.PCopropriedade)},
		field{2, 1, "Valor Total da Operação com Bem Imóvel", formatCurrency(lease.VTotOper)},
		field{3, 1, "Valor Total do Desconto Incondicionado", formatCurrency(lease.VDescIncondTot)},
		field{4, 1, "Valor Total do Desconto Condicionado", formatCurrency(lease.VDescCondTot)},
	)
	b.list(rowUnits, len(units), maxUnits,
		listColumn{1, 3, "CIB(s) / Endereço(s)", func(unit int) string { return units[unit].location() }},
		listColumn{4, 1, "Inscrição(ões) Imobiliária(s)", func(unit int) string { return units[unit].InscImobFisc }},
	)
}

// hasProperty tells whether any row of the block, the one of the title included,
// has something to show.
func hasProperty(property ImovelNode) bool {
	return property.CMun != "" || property.GLocacao != LocacaoImovelNode{} || hasUnitsRow(property)
}

func hasLeaseRow(property ImovelNode) bool {
	lease := property.GLocacao
	return cmp.Or(lease.PCopropriedade, lease.VTotOper, lease.VDescIncondTot, lease.VDescCondTot) != ""
}

// hasUnitsRow tells whether any unit is filled in, even past the ones shown.
func hasUnitsRow(property ImovelNode) bool {
	return slices.ContainsFunc(property.GUnidImob, func(unit UnidImobNode) bool { return unit != UnidImobNode{} })
}

// propertyPlace returns the code, the name and the state of a city. An unknown
// code takes the place of the name, as in the address of the parties.
func propertyPlace(code string) place {
	city := formatMunUF("", code, "")
	if ibgeCities[code] != "" {
		city.before = code
	}
	return city
}

// location returns what identifies the unit: its CIB or, without it, its address.
func (u UnidImobNode) location() string {
	if u.CCIB != "" {
		return u.CCIB
	}
	postalCode := ""
	if u.End.CEP != "" {
		postalCode = "CEP " + formatCEP(u.End.CEP)
	}
	street := partyAddress{XLgr: u.End.XLgr, Nro: u.End.Nro, XCpl: u.End.XCpl, XBairro: u.End.XBairro}.street()
	return joinFilled(", ", street, postalCode)
}
