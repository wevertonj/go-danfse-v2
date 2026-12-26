package danfse

type DPSNode struct {
	InfDPS InfDPSNode `xml:"http://www.sped.fazenda.gov.br/nfse infDPS"`
}

type InfDPSNode struct {
	TpAmb         string `xml:"http://www.sped.fazenda.gov.br/nfse tpAmb"`
	DhEmi         string `xml:"http://www.sped.fazenda.gov.br/nfse dhEmi"`
	Serie         string `xml:"http://www.sped.fazenda.gov.br/nfse serie"`
	NDPS          string `xml:"http://www.sped.fazenda.gov.br/nfse nDPS"`
	DCompet       string `xml:"http://www.sped.fazenda.gov.br/nfse dCompet"`
	TpEmit        string `xml:"http://www.sped.fazenda.gov.br/nfse tpEmit"`
	FinNFSe       string `xml:"http://www.sped.fazenda.gov.br/nfse finNFSe"`
	TpNFSeDebito  string `xml:"http://www.sped.fazenda.gov.br/nfse tpNFSeDebito"`
	TpNFSeCredito string `xml:"http://www.sped.fazenda.gov.br/nfse tpNFSeCredito"`
	Subst         struct {
		ChSubstda string `xml:"http://www.sped.fazenda.gov.br/nfse chSubstda"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse subst"`
	Prest   PrestNode  `xml:"http://www.sped.fazenda.gov.br/nfse prest"`
	Toma    TomaNode   `xml:"http://www.sped.fazenda.gov.br/nfse toma"`
	IndDest string     `xml:"http://www.sped.fazenda.gov.br/nfse indDest"`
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
		EndNac  EnderNacNode `xml:"http://www.sped.fazenda.gov.br/nfse endNac"`
		EndExt  EnderExtNode `xml:"http://www.sped.fazenda.gov.br/nfse endExt"`
		XLgr    string       `xml:"http://www.sped.fazenda.gov.br/nfse xLgr"`
		Nro     string       `xml:"http://www.sped.fazenda.gov.br/nfse nro"`
		XCpl    string       `xml:"http://www.sped.fazenda.gov.br/nfse xCpl"`
		XBairro string       `xml:"http://www.sped.fazenda.gov.br/nfse xBairro"`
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
		EndNac  EnderNacNode `xml:"http://www.sped.fazenda.gov.br/nfse endNac"`
		EndExt  EnderExtNode `xml:"http://www.sped.fazenda.gov.br/nfse endExt"`
		XLgr    string       `xml:"http://www.sped.fazenda.gov.br/nfse xLgr"`
		Nro     string       `xml:"http://www.sped.fazenda.gov.br/nfse nro"`
		XCpl    string       `xml:"http://www.sped.fazenda.gov.br/nfse xCpl"`
		XBairro string       `xml:"http://www.sped.fazenda.gov.br/nfse xBairro"`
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
		EndNac  EnderNacNode `xml:"http://www.sped.fazenda.gov.br/nfse endNac"`
		EndExt  EnderExtNode `xml:"http://www.sped.fazenda.gov.br/nfse endExt"`
		XLgr    string       `xml:"http://www.sped.fazenda.gov.br/nfse xLgr"`
		Nro     string       `xml:"http://www.sped.fazenda.gov.br/nfse nro"`
		XCpl    string       `xml:"http://www.sped.fazenda.gov.br/nfse xCpl"`
		XBairro string       `xml:"http://www.sped.fazenda.gov.br/nfse xBairro"`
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
		EndNac  EnderNacNode `xml:"http://www.sped.fazenda.gov.br/nfse endNac"`
		EndExt  EnderExtNode `xml:"http://www.sped.fazenda.gov.br/nfse endExt"`
		XLgr    string       `xml:"http://www.sped.fazenda.gov.br/nfse xLgr"`
		Nro     string       `xml:"http://www.sped.fazenda.gov.br/nfse nro"`
		XCpl    string       `xml:"http://www.sped.fazenda.gov.br/nfse xCpl"`
		XBairro string       `xml:"http://www.sped.fazenda.gov.br/nfse xBairro"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse end"`
}

type ServNode struct {
	LocPrest struct {
		CLocPrestacao  string `xml:"http://www.sped.fazenda.gov.br/nfse cLocPrestacao"`
		XLocPrestacao  string `xml:"http://www.sped.fazenda.gov.br/nfse xLocPrestacao"`
		CPaisPrestacao string `xml:"http://www.sped.fazenda.gov.br/nfse cPaisPrestacao"`
		CMun           string `xml:"http://www.sped.fazenda.gov.br/nfse cMun"`
		XMun           string `xml:"http://www.sped.fazenda.gov.br/nfse xMun"`
		CEP            string `xml:"http://www.sped.fazenda.gov.br/nfse CEP"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse locPrest"`
	Obra struct {
		CObra        string `xml:"http://www.sped.fazenda.gov.br/nfse cObra"`
		Art          string `xml:"http://www.sped.fazenda.gov.br/nfse art"`
		InscImobFisc string `xml:"http://www.sped.fazenda.gov.br/nfse inscImobFisc"`
		CCIB         string `xml:"http://www.sped.fazenda.gov.br/nfse cCIB"`
		End          struct {
			CEP    string `xml:"http://www.sped.fazenda.gov.br/nfse CEP"`
			EndExt struct {
				CEndPost string `xml:"http://www.sped.fazenda.gov.br/nfse cEndPost"`
			} `xml:"http://www.sped.fazenda.gov.br/nfse endExt"`
		} `xml:"http://www.sped.fazenda.gov.br/nfse end"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse obra"`
	CServ struct {
		CTribNac  string `xml:"http://www.sped.fazenda.gov.br/nfse cTribNac"`
		CTribMun  string `xml:"http://www.sped.fazenda.gov.br/nfse cTribMun"`
		CNBS      string `xml:"http://www.sped.fazenda.gov.br/nfse cNBS"`
		XTribNac  string `xml:"http://www.sped.fazenda.gov.br/nfse xTribNac"`
		XTribMun  string `xml:"http://www.sped.fazenda.gov.br/nfse xTribMun"`
		CAtvSN    string `xml:"http://www.sped.fazenda.gov.br/nfse cAtvSN"`
		XDescServ string `xml:"http://www.sped.fazenda.gov.br/nfse xDescServ"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse cServ"`
	ComExt struct {
		NDUIMP string `xml:"http://www.sped.fazenda.gov.br/nfse nDUIMP"`
		NDUE   string `xml:"http://www.sped.fazenda.gov.br/nfse nDUE"`
		NDI    string `xml:"http://www.sped.fazenda.gov.br/nfse nDI"`
		NRE    string `xml:"http://www.sped.fazenda.gov.br/nfse nRE"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse comExt"`
	AtvEvento struct {
		IDAtvEvt string `xml:"http://www.sped.fazenda.gov.br/nfse idAtvEvt"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse atvEvento"`
	InfoCompl InfoComplNode `xml:"http://www.sped.fazenda.gov.br/nfse infoCompl"`
}

type InfoComplNode struct {
	IDDocTec string `xml:"http://www.sped.fazenda.gov.br/nfse idDocTec"`
	DocRef   string `xml:"http://www.sped.fazenda.gov.br/nfse docRef"`
	XPed     string `xml:"http://www.sped.fazenda.gov.br/nfse xPed"`
	GItemPed struct {
		XItemPed []string `xml:"http://www.sped.fazenda.gov.br/nfse xItemPed"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse gItemPed"`
	XInfComp string `xml:"http://www.sped.fazenda.gov.br/nfse xInfComp"`
	XOutInf  string `xml:"http://www.sped.fazenda.gov.br/nfse xOutInf"`
}

type ValoresDPS struct {
	VServPrest struct {
		VServ string `xml:"http://www.sped.fazenda.gov.br/nfse vServ"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse vServPrest"`
	Trib struct {
		TotTrib struct {
			VTotTrib struct {
				VTotTribFed string `xml:"http://www.sped.fazenda.gov.br/nfse vTotTribFed"`
				VTotTribEst string `xml:"http://www.sped.fazenda.gov.br/nfse vTotTribEst"`
				VTotTribMun string `xml:"http://www.sped.fazenda.gov.br/nfse vTotTribMun"`
			} `xml:"http://www.sped.fazenda.gov.br/nfse vTotTrib"`
			PTotTrib struct {
				PTotTribFed string `xml:"http://www.sped.fazenda.gov.br/nfse pTotTribFed"`
				PTotTribEst string `xml:"http://www.sped.fazenda.gov.br/nfse pTotTribEst"`
				PTotTribMun string `xml:"http://www.sped.fazenda.gov.br/nfse pTotTribMun"`
			} `xml:"http://www.sped.fazenda.gov.br/nfse pTotTrib"`
			IndTotTrib string `xml:"http://www.sped.fazenda.gov.br/nfse indTotTrib"`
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
	VAjusteBC struct {
		PAjusteBCISSQN string `xml:"http://www.sped.fazenda.gov.br/nfse pAjusteBCISSQN"`
		VAjusteBCISSQN string `xml:"http://www.sped.fazenda.gov.br/nfse vAjusteBCISSQN"`
		Documentos     struct {
			DocAjusteBC []DocAjusteBCNode `xml:"http://www.sped.fazenda.gov.br/nfse docAjusteBC"`
		} `xml:"http://www.sped.fazenda.gov.br/nfse documentos"`
		VAjusteBCIBSCBSComExt string `xml:"http://www.sped.fazenda.gov.br/nfse vAjusteBCIBSCBSComExt"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse vAjusteBC"`
	VDedRed struct {
		PDR        string `xml:"http://www.sped.fazenda.gov.br/nfse pDR"`
		VDR        string `xml:"http://www.sped.fazenda.gov.br/nfse vDR"`
		Documentos struct {
			DocDedRed []DocDedRedNode `xml:"http://www.sped.fazenda.gov.br/nfse docDedRed"`
		} `xml:"http://www.sped.fazenda.gov.br/nfse documentos"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse vDedRed"`
	VDescCondIncond struct {
		VDescIncond string `xml:"http://www.sped.fazenda.gov.br/nfse vDescIncond"`
		VDescCond   string `xml:"http://www.sped.fazenda.gov.br/nfse vDescCond"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse vDescCondIncond"`
}

// DocAjusteBCNode is a document that adjusts the tax base. Its amounts are left
// out because the page only shows their total: a malformed one here would refuse
// the invoice for a value nobody sees.
type DocAjusteBCNode struct {
	TpAjusteBC string `xml:"http://www.sped.fazenda.gov.br/nfse tpAjusteBC"`
}

// DocDedRedNode is what the older layouts bring instead of DocAjusteBCNode, with
// its amounts left out for the same reason.
type DocDedRedNode struct {
	TpDedRed string `xml:"http://www.sped.fazenda.gov.br/nfse tpDedRed"`
}
