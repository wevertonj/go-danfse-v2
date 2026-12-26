package danfse

import "encoding/xml"

type NFSe struct {
	XMLName xml.Name    `xml:"http://www.sped.fazenda.gov.br/nfse NFSe"`
	InfNFSe InfNFSeNode `xml:"http://www.sped.fazenda.gov.br/nfse infNFSe"`
}

type InfNFSeNode struct {
	ID            string         `xml:"Id,attr"`
	XLocEmi       string         `xml:"http://www.sped.fazenda.gov.br/nfse xLocEmi"`
	XLocPrestacao string         `xml:"http://www.sped.fazenda.gov.br/nfse xLocPrestacao"`
	NNFSe         string         `xml:"http://www.sped.fazenda.gov.br/nfse nNFSe"`
	CLocIncid     string         `xml:"http://www.sped.fazenda.gov.br/nfse cLocIncid"`
	XLocIncid     string         `xml:"http://www.sped.fazenda.gov.br/nfse xLocIncid"`
	XTribNac      string         `xml:"http://www.sped.fazenda.gov.br/nfse xTribNac"`
	XTribMun      string         `xml:"http://www.sped.fazenda.gov.br/nfse xTribMun"`
	XNBS          string         `xml:"http://www.sped.fazenda.gov.br/nfse xNBS"`
	AmbGer        string         `xml:"http://www.sped.fazenda.gov.br/nfse ambGer"`
	CStat         string         `xml:"http://www.sped.fazenda.gov.br/nfse cStat"`
	DhProc        string         `xml:"http://www.sped.fazenda.gov.br/nfse dhProc"`
	Emit          EmitNode       `xml:"http://www.sped.fazenda.gov.br/nfse emit"`
	Valores       Valores        `xml:"http://www.sped.fazenda.gov.br/nfse valores"`
	XOutInf       string         `xml:"http://www.sped.fazenda.gov.br/nfse xOutInf"`
	IBSCBS        NFSeIBSCBSNode `xml:"http://www.sped.fazenda.gov.br/nfse IBSCBS"`
	DPS           DPSNode        `xml:"http://www.sped.fazenda.gov.br/nfse DPS"`
}

type EmitNode struct {
	CNPJ     string       `xml:"http://www.sped.fazenda.gov.br/nfse CNPJ"`
	CPF      string       `xml:"http://www.sped.fazenda.gov.br/nfse CPF"`
	IM       string       `xml:"http://www.sped.fazenda.gov.br/nfse IM"`
	XNome    string       `xml:"http://www.sped.fazenda.gov.br/nfse xNome"`
	EnderNac EnderNacNode `xml:"http://www.sped.fazenda.gov.br/nfse enderNac"`
	Fone     string       `xml:"http://www.sped.fazenda.gov.br/nfse fone"`
	Email    string       `xml:"http://www.sped.fazenda.gov.br/nfse email"`
}

type EnderNacNode struct {
	XLgr    string `xml:"http://www.sped.fazenda.gov.br/nfse xLgr"`
	Nro     string `xml:"http://www.sped.fazenda.gov.br/nfse nro"`
	XCpl    string `xml:"http://www.sped.fazenda.gov.br/nfse xCpl"`
	XBairro string `xml:"http://www.sped.fazenda.gov.br/nfse xBairro"`
	CMun    string `xml:"http://www.sped.fazenda.gov.br/nfse cMun"`
	XMun    string `xml:"http://www.sped.fazenda.gov.br/nfse xMun"`
	UF      string `xml:"http://www.sped.fazenda.gov.br/nfse UF"`
	CEP     string `xml:"http://www.sped.fazenda.gov.br/nfse CEP"`
}

type EnderExtNode struct {
	CPais       string `xml:"http://www.sped.fazenda.gov.br/nfse cPais"`
	CEndPost    string `xml:"http://www.sped.fazenda.gov.br/nfse cEndPost"`
	XCidade     string `xml:"http://www.sped.fazenda.gov.br/nfse xCidade"`
	XEstProvReg string `xml:"http://www.sped.fazenda.gov.br/nfse xEstProvReg"`
}

type Valores struct {
	VLiq               string `xml:"http://www.sped.fazenda.gov.br/nfse vLiq"`
	VTotalRet          string `xml:"http://www.sped.fazenda.gov.br/nfse vTotalRet"`
	TpBM               string `xml:"http://www.sped.fazenda.gov.br/nfse tpBM"`
	VCalcBM            string `xml:"http://www.sped.fazenda.gov.br/nfse vCalcBM"`
	VCalcDR            string `xml:"http://www.sped.fazenda.gov.br/nfse vCalcDR"`
	VCalcAjusteBCISSQN string `xml:"http://www.sped.fazenda.gov.br/nfse vCalcAjusteBCISSQN"`
	VBC                string `xml:"http://www.sped.fazenda.gov.br/nfse vBC"`
	PAliqAplic         string `xml:"http://www.sped.fazenda.gov.br/nfse pAliqAplic"`
	VISSQN             string `xml:"http://www.sped.fazenda.gov.br/nfse vISSQN"`
}
