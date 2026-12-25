package danfse

import (
	"cmp"
	"strings"
)

// party is what the document prints about a provider, taker, recipient or
// intermediary, whichever group of the XML it came from.
type party struct {
	documents partyDocuments
	im        string
	name      string
	address   partyAddress
	phone     string
	email     string
}

// partyDocuments holds the alternatives of the layout to identify a party.
type partyDocuments struct {
	cnpj, cpf, nif, cNaoNIF string
}

// partyAddress has the shape of the end group of every party, so that each of
// them converts to it.
type partyAddress struct {
	EndNac  EnderNacNode
	EndExt  EnderExtNode
	XLgr    string
	Nro     string
	XCpl    string
	XBairro string
}

// providerOf completes the provider with the issuer of the invoice only when
// both are the same person: otherwise the data of one would be printed as if it
// were of the other.
func providerOf(nfse *NFSe) party {
	prest, emit := nfse.InfNFSe.DPS.InfDPS.Prest, nfse.InfNFSe.Emit
	provider := party{
		documents: partyDocuments{prest.CNPJ, prest.CPF, prest.NIF, prest.CNaoNIF},
		im:        prest.IM,
		name:      prest.XNome,
		address:   partyAddress(prest.End),
		phone:     prest.Fone,
		email:     prest.Email,
	}
	if !provider.documents.same(partyDocuments{cnpj: emit.CNPJ, cpf: emit.CPF}) {
		return provider
	}
	provider.im = cmp.Or(provider.im, emit.IM)
	provider.name = cmp.Or(provider.name, emit.XNome)
	provider.phone = cmp.Or(provider.phone, emit.Fone)
	provider.email = cmp.Or(provider.email, emit.Email)
	// The address is taken whole: parts of two would make one that does not exist.
	provider.address = cmp.Or(provider.address, partyAddress{
		EndNac:  emit.EnderNac,
		XLgr:    emit.EnderNac.XLgr,
		Nro:     emit.EnderNac.Nro,
		XCpl:    emit.EnderNac.XCpl,
		XBairro: emit.EnderNac.XBairro,
	})
	return provider
}

func takerOf(nfse *NFSe) party {
	toma := nfse.InfNFSe.DPS.InfDPS.Toma
	return party{
		documents: partyDocuments{toma.CNPJ, toma.CPF, toma.NIF, toma.CNaoNIF},
		im:        toma.IM,
		name:      toma.XNome,
		address:   partyAddress(toma.End),
		phone:     toma.Fone,
		email:     toma.Email,
	}
}

// recipientOf reads the recipient of the IBSCBS group, where the older layouts
// have it, only when the DPS brings none in its own place.
func recipientOf(nfse *NFSe) party {
	dest := cmp.Or(nfse.InfNFSe.DPS.InfDPS.Dest, nfse.InfNFSe.DPS.InfDPS.IBSCBS.Dest)
	return party{
		documents: partyDocuments{dest.CNPJ, dest.CPF, dest.NIF, dest.CNaoNIF},
		name:      dest.XNome,
		address:   partyAddress(dest.End).orOutsideEnd(EnderNacNode{CMun: dest.CMun, XMun: dest.XMun, UF: dest.UF, CEP: dest.CEP}),
		phone:     dest.Fone,
		email:     dest.Email,
	}
}

func intermediaryOf(nfse *NFSe) party {
	interm := nfse.InfNFSe.DPS.InfDPS.Interm
	return party{
		documents: partyDocuments{interm.CNPJ, interm.CPF, interm.NIF, interm.CNaoNIF},
		im:        interm.IM,
		name:      interm.XNome,
		address:   partyAddress(interm.End).orOutsideEnd(EnderNacNode{CMun: interm.CMun, XMun: interm.XMun, UF: interm.UF, CEP: interm.CEP}),
		phone:     interm.Fone,
		email:     interm.Email,
	}
}

// identified tells whether the invoice says who the party is.
func (p party) identified() bool {
	return p.documents != partyDocuments{} || p.name != ""
}

// phoneText masks only the phone of a national address: a foreign number may
// have as many digits as a Brazilian one.
func (p party) phoneText() string {
	if p.address.foreign() {
		return p.phone
	}
	return formatPhone(p.phone)
}

// text returns the document to print. Each one is masked only in the format of
// its own field: a foreign number of 14 digits is not a CNPJ.
func (d partyDocuments) text() string {
	switch {
	case d.cnpj != "":
		return maskDoc(d.cnpj, 14)
	case d.cpf != "":
		return maskDoc(d.cpf, 11)
	case d.nif != "":
		return d.nif
	default:
		return formatCNaoNIF(d.cNaoNIF)
	}
}

func maskDoc(doc string, size int) string {
	if len(doc) != size {
		return doc
	}
	return formatDoc(doc)
}

// same tells whether both carry the same CNPJ or, without any CNPJ, the same
// CPF, whatever the mask and the case. Missing documents are not the same one.
func (d partyDocuments) same(other partyDocuments) bool {
	if d.cnpj != "" || other.cnpj != "" {
		return sameDoc(d.cnpj, other.cnpj)
	}
	return sameDoc(d.cpf, other.cpf)
}

func sameDoc(a, b string) bool {
	a = comparableDoc(a)
	return a != "" && a == comparableDoc(b)
}

// comparableDoc folds only ASCII: other letters have no place in a document, and
// some of them would become one of A to Z.
func comparableDoc(doc string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case strings.ContainsRune("./- ", r):
			return -1
		case r >= 'a' && r <= 'z':
			return r - 'a' + 'A'
		}
		return r
	}, doc)
}

// orOutsideEnd completes an address without city with the national one that the
// older documents bring outside the end group.
func (a partyAddress) orOutsideEnd(national EnderNacNode) partyAddress {
	if !a.foreign() {
		a.EndNac = cmp.Or(a.EndNac, national)
	}
	return a
}

// foreign lets the national address win when a document brings both.
func (a partyAddress) foreign() bool {
	return a.EndNac == EnderNacNode{} && a.EndExt != EnderExtNode{}
}

// city returns the city with its state or, abroad, with its region and country.
func (a partyAddress) city() string {
	if a.foreign() {
		return joinFilled(" / ", a.EndExt.XCidade, a.EndExt.XEstProvReg, a.EndExt.CPais)
	}
	// The city and the state come from the same source: the name of one with the
	// state of the other would be a city that does not exist.
	if name := ibgeCities[a.EndNac.CMun]; name != "" {
		return formatMunUF(name, a.EndNac.CMun, "")
	}
	return formatMunUF(a.EndNac.XMun, a.EndNac.CMun, a.EndNac.UF)
}

// cityCode returns the "Código IBGE / CEP" cell, which only exists when the
// postal code was informed. A foreign city has no IBGE code.
func (a partyAddress) cityCode() string {
	if a.foreign() {
		return a.EndExt.CEndPost
	}
	if a.EndNac.CEP == "" {
		return ""
	}
	return joinFilled(" / ", a.EndNac.CMun, formatCEP(a.EndNac.CEP))
}

// street returns the address in a single line.
func (a partyAddress) street() string {
	return joinFilled(", ", a.XLgr, a.Nro, a.XCpl, a.XBairro)
}

// joinFilled joins the parts that are not empty.
func joinFilled(separator string, parts ...string) string {
	filled := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			filled = append(filled, part)
		}
	}
	return strings.Join(filled, separator)
}
