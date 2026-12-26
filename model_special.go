package danfse

// ImovelNode is the real estate the operation is about, except construction
// sites. The lease is only declared when there is one: a condominium invoice
// brings the units alone.
type ImovelNode struct {
	CMun      string            `xml:"http://www.sped.fazenda.gov.br/nfse cMun"`
	GLocacao  LocacaoImovelNode `xml:"http://www.sped.fazenda.gov.br/nfse gLocacao"`
	GUnidImob []UnidImobNode    `xml:"http://www.sped.fazenda.gov.br/nfse gUnidImob"`
}

type LocacaoImovelNode struct {
	PCopropriedade string `xml:"http://www.sped.fazenda.gov.br/nfse pCopropriedade"`
	VTotOper       string `xml:"http://www.sped.fazenda.gov.br/nfse vTotOper"`
	VDescIncondTot string `xml:"http://www.sped.fazenda.gov.br/nfse vDescIncondTot"`
	VDescCondTot   string `xml:"http://www.sped.fazenda.gov.br/nfse vDescCondTot"`
	DVencOrig      string `xml:"http://www.sped.fazenda.gov.br/nfse dVencOrig"`
}

// UnidImobNode is a real estate unit, identified by either its code or its
// address. Its tax base adjustments are left out because the page only uses
// their total, which the invoice brings calculated.
type UnidImobNode struct {
	InscImobFisc string `xml:"http://www.sped.fazenda.gov.br/nfse inscImobFisc"`
	CCIB         string `xml:"http://www.sped.fazenda.gov.br/nfse cCIB"`
	End          struct {
		CEP     string `xml:"http://www.sped.fazenda.gov.br/nfse CEP"`
		XLgr    string `xml:"http://www.sped.fazenda.gov.br/nfse xLgr"`
		Nro     string `xml:"http://www.sped.fazenda.gov.br/nfse nro"`
		XCpl    string `xml:"http://www.sped.fazenda.gov.br/nfse xCpl"`
		XBairro string `xml:"http://www.sped.fazenda.gov.br/nfse xBairro"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse end"`
}

// BemMovelNode is one of the leased movable goods.
type BemMovelNode struct {
	CNCMBemMovel   string `xml:"http://www.sped.fazenda.gov.br/nfse cNCMBemMovel"`
	XNCMBemMovel   string `xml:"http://www.sped.fazenda.gov.br/nfse xNCMBemMovel"`
	QtdNCMBemMovel string `xml:"http://www.sped.fazenda.gov.br/nfse qtdNCMBemMovel"`
}

// CondominiosNode is what a condominium charges from one of its members.
type CondominiosNode struct {
	DVencOrig string                   `xml:"http://www.sped.fazenda.gov.br/nfse dVencOrig"`
	GCobranca []CobrancaCondominioNode `xml:"http://www.sped.fazenda.gov.br/nfse gCobranca"`
	GDesconto []DescontoCondominioNode `xml:"http://www.sped.fazenda.gov.br/nfse gDesconto"`
}

// CobrancaCondominioNode is a charge. Its breakdown is left out because the page
// does not show it: a malformed amount there would refuse the invoice for a
// value nobody sees.
type CobrancaCondominioNode struct {
	TpCobranca  string `xml:"http://www.sped.fazenda.gov.br/nfse tpCobranca"`
	XTpCobranca string `xml:"http://www.sped.fazenda.gov.br/nfse xTpCobranca"`
	VCobranca   string `xml:"http://www.sped.fazenda.gov.br/nfse vCobranca"`
}

type DescontoCondominioNode struct {
	TpDesconto  string `xml:"http://www.sped.fazenda.gov.br/nfse tpDesconto"`
	XTpDesconto string `xml:"http://www.sped.fazenda.gov.br/nfse xTpDesconto"`
	VDesconto   string `xml:"http://www.sped.fazenda.gov.br/nfse vDesconto"`
}
