package danfse

type DPSNode struct {
	InfDPS InfDPSNode `xml:"http://www.sped.fazenda.gov.br/nfse infDPS"`
}

type InfDPSNode struct {
	TpAmb   string     `xml:"http://www.sped.fazenda.gov.br/nfse tpAmb"`
	DhEmi   string     `xml:"http://www.sped.fazenda.gov.br/nfse dhEmi"`
	Serie   string     `xml:"http://www.sped.fazenda.gov.br/nfse serie"`
	NDPS    string     `xml:"http://www.sped.fazenda.gov.br/nfse nDPS"`
	DCompet string     `xml:"http://www.sped.fazenda.gov.br/nfse dCompet"`
	TpEmit  string     `xml:"http://www.sped.fazenda.gov.br/nfse tpEmit"`
	Prest   PrestNode  `xml:"http://www.sped.fazenda.gov.br/nfse prest"`
	Toma    TomaNode   `xml:"http://www.sped.fazenda.gov.br/nfse toma"`
	Dest    DestNode   `xml:"http://www.sped.fazenda.gov.br/nfse dest"`
	Interm  IntermNode `xml:"http://www.sped.fazenda.gov.br/nfse interm"`
	Serv    ServNode   `xml:"http://www.sped.fazenda.gov.br/nfse serv"`
	IBSCBS  IBSCBSNode `xml:"http://www.sped.fazenda.gov.br/nfse IBSCBS"`
	Valores ValoresDPS `xml:"http://www.sped.fazenda.gov.br/nfse valores"`
}

type PrestNode struct {
	CNPJ    string `xml:"http://www.sped.fazenda.gov.br/nfse CNPJ"`
	CPF     string `xml:"http://www.sped.fazenda.gov.br/nfse CPF"`
	NIF     string `xml:"http://www.sped.fazenda.gov.br/nfse NIF"`
	CNaoNIF string `xml:"http://www.sped.fazenda.gov.br/nfse cNaoNIF"`
	CAEPF   string `xml:"http://www.sped.fazenda.gov.br/nfse CAEPF"`
	IM      string `xml:"http://www.sped.fazenda.gov.br/nfse IM"`
	XNome   string `xml:"http://www.sped.fazenda.gov.br/nfse xNome"`
	End     struct {
		EndNac EnderNacNode `xml:"http://www.sped.fazenda.gov.br/nfse endNac"`
		EndExt struct {
			CPais       string `xml:"http://www.sped.fazenda.gov.br/nfse cPais"`
			CEndPost    string `xml:"http://www.sped.fazenda.gov.br/nfse cEndPost"`
			XCidade     string `xml:"http://www.sped.fazenda.gov.br/nfse xCidade"`
			XEstProvReg string `xml:"http://www.sped.fazenda.gov.br/nfse xEstProvReg"`
		} `xml:"http://www.sped.fazenda.gov.br/nfse endExt"`
		XLgr    string `xml:"http://www.sped.fazenda.gov.br/nfse xLgr"`
		Nro     string `xml:"http://www.sped.fazenda.gov.br/nfse nro"`
		XCpl    string `xml:"http://www.sped.fazenda.gov.br/nfse xCpl"`
		XBairro string `xml:"http://www.sped.fazenda.gov.br/nfse xBairro"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse end"`
	Fone    string `xml:"http://www.sped.fazenda.gov.br/nfse fone"`
	Email   string `xml:"http://www.sped.fazenda.gov.br/nfse email"`
	RegTrib struct {
		OpSimpNac     string `xml:"http://www.sped.fazenda.gov.br/nfse opSimpNac"`
		RegApTribSN   string `xml:"http://www.sped.fazenda.gov.br/nfse regApTribSN"`
		RegApIBSCBSSN string `xml:"http://www.sped.fazenda.gov.br/nfse regApIBSCBSSN"`
		RegEspTrib    string `xml:"http://www.sped.fazenda.gov.br/nfse regEspTrib"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse regTrib"`
}

type TomaNode struct {
	CNPJ    string `xml:"http://www.sped.fazenda.gov.br/nfse CNPJ"`
	CPF     string `xml:"http://www.sped.fazenda.gov.br/nfse CPF"`
	NIF     string `xml:"http://www.sped.fazenda.gov.br/nfse NIF"`
	CNaoNIF string `xml:"http://www.sped.fazenda.gov.br/nfse cNaoNIF"`
	CAEPF   string `xml:"http://www.sped.fazenda.gov.br/nfse CAEPF"`
	XNome   string `xml:"http://www.sped.fazenda.gov.br/nfse xNome"`
	IM      string `xml:"http://www.sped.fazenda.gov.br/nfse IM"`
	Fone    string `xml:"http://www.sped.fazenda.gov.br/nfse fone"`
	Email   string `xml:"http://www.sped.fazenda.gov.br/nfse email"`
	End     struct {
		EndNac EnderNacNode `xml:"http://www.sped.fazenda.gov.br/nfse endNac"`
		EndExt struct {
			CPais       string `xml:"http://www.sped.fazenda.gov.br/nfse cPais"`
			CEndPost    string `xml:"http://www.sped.fazenda.gov.br/nfse cEndPost"`
			XCidade     string `xml:"http://www.sped.fazenda.gov.br/nfse xCidade"`
			XEstProvReg string `xml:"http://www.sped.fazenda.gov.br/nfse xEstProvReg"`
		} `xml:"http://www.sped.fazenda.gov.br/nfse endExt"`
		XLgr    string `xml:"http://www.sped.fazenda.gov.br/nfse xLgr"`
		Nro     string `xml:"http://www.sped.fazenda.gov.br/nfse nro"`
		XCpl    string `xml:"http://www.sped.fazenda.gov.br/nfse xCpl"`
		XBairro string `xml:"http://www.sped.fazenda.gov.br/nfse xBairro"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse end"`
}

type IntermNode struct {
	CNPJ    string `xml:"http://www.sped.fazenda.gov.br/nfse CNPJ"`
	CPF     string `xml:"http://www.sped.fazenda.gov.br/nfse CPF"`
	NIF     string `xml:"http://www.sped.fazenda.gov.br/nfse NIF"`
	CNaoNIF string `xml:"http://www.sped.fazenda.gov.br/nfse cNaoNIF"`
	CAEPF   string `xml:"http://www.sped.fazenda.gov.br/nfse CAEPF"`
	XNome   string `xml:"http://www.sped.fazenda.gov.br/nfse xNome"`
	IM      string `xml:"http://www.sped.fazenda.gov.br/nfse IM"`
	Fone    string `xml:"http://www.sped.fazenda.gov.br/nfse fone"`
	Email   string `xml:"http://www.sped.fazenda.gov.br/nfse email"`
	CMun    string `xml:"http://www.sped.fazenda.gov.br/nfse cMun"`
	XMun    string `xml:"http://www.sped.fazenda.gov.br/nfse xMun"`
	CEP     string `xml:"http://www.sped.fazenda.gov.br/nfse CEP"`
	UF      string `xml:"http://www.sped.fazenda.gov.br/nfse UF"`
	End     struct {
		EndNac EnderNacNode `xml:"http://www.sped.fazenda.gov.br/nfse endNac"`
		EndExt struct {
			CPais       string `xml:"http://www.sped.fazenda.gov.br/nfse cPais"`
			CEndPost    string `xml:"http://www.sped.fazenda.gov.br/nfse cEndPost"`
			XCidade     string `xml:"http://www.sped.fazenda.gov.br/nfse xCidade"`
			XEstProvReg string `xml:"http://www.sped.fazenda.gov.br/nfse xEstProvReg"`
		} `xml:"http://www.sped.fazenda.gov.br/nfse endExt"`
		XLgr    string `xml:"http://www.sped.fazenda.gov.br/nfse xLgr"`
		Nro     string `xml:"http://www.sped.fazenda.gov.br/nfse nro"`
		XCpl    string `xml:"http://www.sped.fazenda.gov.br/nfse xCpl"`
		XBairro string `xml:"http://www.sped.fazenda.gov.br/nfse xBairro"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse end"`
}

type DestNode struct {
	CNPJ    string `xml:"http://www.sped.fazenda.gov.br/nfse CNPJ"`
	CPF     string `xml:"http://www.sped.fazenda.gov.br/nfse CPF"`
	NIF     string `xml:"http://www.sped.fazenda.gov.br/nfse NIF"`
	CNaoNIF string `xml:"http://www.sped.fazenda.gov.br/nfse cNaoNIF"`
	XNome   string `xml:"http://www.sped.fazenda.gov.br/nfse xNome"`
	Fone    string `xml:"http://www.sped.fazenda.gov.br/nfse fone"`
	Email   string `xml:"http://www.sped.fazenda.gov.br/nfse email"`
	CMun    string `xml:"http://www.sped.fazenda.gov.br/nfse cMun"`
	XMun    string `xml:"http://www.sped.fazenda.gov.br/nfse xMun"`
	CEP     string `xml:"http://www.sped.fazenda.gov.br/nfse CEP"`
	UF      string `xml:"http://www.sped.fazenda.gov.br/nfse UF"`
	End     struct {
		EndNac EnderNacNode `xml:"http://www.sped.fazenda.gov.br/nfse endNac"`
		EndExt struct {
			CPais       string `xml:"http://www.sped.fazenda.gov.br/nfse cPais"`
			CEndPost    string `xml:"http://www.sped.fazenda.gov.br/nfse cEndPost"`
			XCidade     string `xml:"http://www.sped.fazenda.gov.br/nfse xCidade"`
			XEstProvReg string `xml:"http://www.sped.fazenda.gov.br/nfse xEstProvReg"`
		} `xml:"http://www.sped.fazenda.gov.br/nfse endExt"`
		XLgr    string `xml:"http://www.sped.fazenda.gov.br/nfse xLgr"`
		Nro     string `xml:"http://www.sped.fazenda.gov.br/nfse nro"`
		XCpl    string `xml:"http://www.sped.fazenda.gov.br/nfse xCpl"`
		XBairro string `xml:"http://www.sped.fazenda.gov.br/nfse xBairro"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse end"`
}

type ServNode struct {
	LocPrest struct {
		XLocPrestacao  string `xml:"http://www.sped.fazenda.gov.br/nfse xLocPrestacao"`
		CPaisPrestacao string `xml:"http://www.sped.fazenda.gov.br/nfse cPaisPrestacao"`
		CMun           string `xml:"http://www.sped.fazenda.gov.br/nfse cMun"`
		XMun           string `xml:"http://www.sped.fazenda.gov.br/nfse xMun"`
		CEP            string `xml:"http://www.sped.fazenda.gov.br/nfse CEP"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse locPrest"`
	Obra struct {
		CObra string `xml:"http://www.sped.fazenda.gov.br/nfse cObra"`
		Art   string `xml:"http://www.sped.fazenda.gov.br/nfse art"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse obra"`
	CServ struct {
		CTribNac  string `xml:"http://www.sped.fazenda.gov.br/nfse cTribNac"`
		CTribMun  string `xml:"http://www.sped.fazenda.gov.br/nfse cTribMun"`
		CNBS      string `xml:"http://www.sped.fazenda.gov.br/nfse cNBS"`
		XTribNac  string `xml:"http://www.sped.fazenda.gov.br/nfse xTribNac"`
		XTribMun  string `xml:"http://www.sped.fazenda.gov.br/nfse xTribMun"`
		XDescServ string `xml:"http://www.sped.fazenda.gov.br/nfse xDescServ"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse cServ"`
	InfoCompl InfoComplNode `xml:"http://www.sped.fazenda.gov.br/nfse infoCompl"`
}

type InfoComplNode struct {
	XOutInf string `xml:"http://www.sped.fazenda.gov.br/nfse xOutInf"`
}

type ValoresDPS struct {
	VServPrest struct {
		VServ string `xml:"http://www.sped.fazenda.gov.br/nfse vServ"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse vServPrest"`
	Trib struct {
		TotTrib struct {
			PTotTribSN string `xml:"http://www.sped.fazenda.gov.br/nfse pTotTribSN"`
		} `xml:"http://www.sped.fazenda.gov.br/nfse totTrib"`
		TribMun struct {
			TribISSQN   string `xml:"http://www.sped.fazenda.gov.br/nfse tribISSQN"`
			CLocIncid   string `xml:"http://www.sped.fazenda.gov.br/nfse cLocIncid"`
			XLocIncid   string `xml:"http://www.sped.fazenda.gov.br/nfse xLocIncid"`
			CPaisResult string `xml:"http://www.sped.fazenda.gov.br/nfse cPaisResult"`
			TpImunidade string `xml:"http://www.sped.fazenda.gov.br/nfse tpImunidade"`
			ExigSusp    struct {
				TpSusp    string `xml:"http://www.sped.fazenda.gov.br/nfse tpSusp"`
				NProcesso string `xml:"http://www.sped.fazenda.gov.br/nfse nProcesso"`
			} `xml:"http://www.sped.fazenda.gov.br/nfse exigSusp"`
			TpRetISSQN string `xml:"http://www.sped.fazenda.gov.br/nfse tpRetISSQN"`
			BM         struct {
				VRedBCBM string `xml:"http://www.sped.fazenda.gov.br/nfse vRedBCBM"`
			} `xml:"http://www.sped.fazenda.gov.br/nfse BM"`
		} `xml:"http://www.sped.fazenda.gov.br/nfse tribMun"`
		TribFed struct {
			VRetIRRF  string `xml:"http://www.sped.fazenda.gov.br/nfse vRetIRRF"`
			VRetCP    string `xml:"http://www.sped.fazenda.gov.br/nfse vRetCP"`
			VRetCSLL  string `xml:"http://www.sped.fazenda.gov.br/nfse vRetCSLL"`
			PisCofins struct {
				VPis           string `xml:"http://www.sped.fazenda.gov.br/nfse vPis"`
				VCofins        string `xml:"http://www.sped.fazenda.gov.br/nfse vCofins"`
				TpRetPisCofins string `xml:"http://www.sped.fazenda.gov.br/nfse tpRetPisCofins"`
			} `xml:"http://www.sped.fazenda.gov.br/nfse piscofins"`
		} `xml:"http://www.sped.fazenda.gov.br/nfse tribFed"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse trib"`
	VDedRed struct {
		VDR string `xml:"http://www.sped.fazenda.gov.br/nfse vDR"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse vDedRed"`
	VDescCondIncond struct {
		VDescIncond string `xml:"http://www.sped.fazenda.gov.br/nfse vDescIncond"`
		VDescCond   string `xml:"http://www.sped.fazenda.gov.br/nfse vDescCond"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse vDescCondIncond"`
}
