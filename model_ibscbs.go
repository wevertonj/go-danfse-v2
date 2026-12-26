package danfse

// IBSCBSNode is the group the issuer declares in the DPS. It also keeps the
// amounts and totals that older documents bring there.
type IBSCBSNode struct {
	IndDest          string          `xml:"http://www.sped.fazenda.gov.br/nfse indDest"`
	Dest             DestNode        `xml:"http://www.sped.fazenda.gov.br/nfse dest"`
	FinNFSe          string          `xml:"http://www.sped.fazenda.gov.br/nfse finNFSe"`
	CIndOp           string          `xml:"http://www.sped.fazenda.gov.br/nfse cIndOp"`
	CLocalidadeIncid string          `xml:"http://www.sped.fazenda.gov.br/nfse cLocalidadeIncid"`
	XLocalidadeIncid string          `xml:"http://www.sped.fazenda.gov.br/nfse xLocalidadeIncid"`
	Imovel           ImovelNode      `xml:"http://www.sped.fazenda.gov.br/nfse imovel"`
	BensMoveis       []BemMovelNode  `xml:"http://www.sped.fazenda.gov.br/nfse bensMoveis"`
	Condominios      CondominiosNode `xml:"http://www.sped.fazenda.gov.br/nfse condominios"`
	Valores          struct {
		VDescIncond    string `xml:"http://www.sped.fazenda.gov.br/nfse vDescIncond"`
		VCalcReeRepRes string `xml:"http://www.sped.fazenda.gov.br/nfse vCalcReeRepRes"`
		VBC            string `xml:"http://www.sped.fazenda.gov.br/nfse vBC"`
		UF             struct {
			PRedAliqUF  string `xml:"http://www.sped.fazenda.gov.br/nfse pRedAliqUF"`
			PIBSUF      string `xml:"http://www.sped.fazenda.gov.br/nfse pIBSUF"`
			PAliqEfetUF string `xml:"http://www.sped.fazenda.gov.br/nfse pAliqEfetUF"`
		} `xml:"http://www.sped.fazenda.gov.br/nfse uf"`
		Mun struct {
			PRedAliqMun  string `xml:"http://www.sped.fazenda.gov.br/nfse pRedAliqMun"`
			PIBSMun      string `xml:"http://www.sped.fazenda.gov.br/nfse pIBSMun"`
			PAliqEfetMun string `xml:"http://www.sped.fazenda.gov.br/nfse pAliqEfetMun"`
		} `xml:"http://www.sped.fazenda.gov.br/nfse mun"`
		Fed struct {
			PRedAliqCBS  string `xml:"http://www.sped.fazenda.gov.br/nfse pRedAliqCBS"`
			PCBS         string `xml:"http://www.sped.fazenda.gov.br/nfse pCBS"`
			PAliqEfetCBS string `xml:"http://www.sped.fazenda.gov.br/nfse pAliqEfetCBS"`
		} `xml:"http://www.sped.fazenda.gov.br/nfse fed"`
		Trib struct {
			CST        string `xml:"http://www.sped.fazenda.gov.br/nfse CST"`
			CClassTrib string `xml:"http://www.sped.fazenda.gov.br/nfse cClassTrib"`
			GIBSCBS    struct {
				CST        string `xml:"http://www.sped.fazenda.gov.br/nfse CST"`
				CClassTrib string `xml:"http://www.sped.fazenda.gov.br/nfse cClassTrib"`
			} `xml:"http://www.sped.fazenda.gov.br/nfse gIBSCBS"`
		} `xml:"http://www.sped.fazenda.gov.br/nfse trib"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse valores"`
	TotCIBS struct {
		GIBS struct {
			GIBSMunTot struct {
				VIBSMun string `xml:"http://www.sped.fazenda.gov.br/nfse vIBSMun"`
			} `xml:"http://www.sped.fazenda.gov.br/nfse gIBSMunTot"`
			GIBSUFTot struct {
				VIBSUF string `xml:"http://www.sped.fazenda.gov.br/nfse vIBSUF"`
			} `xml:"http://www.sped.fazenda.gov.br/nfse gIBSUFTot"`
			VIBSTot string `xml:"http://www.sped.fazenda.gov.br/nfse vIBSTot"`
		} `xml:"http://www.sped.fazenda.gov.br/nfse gIBS"`
		GCBS struct {
			VCBS string `xml:"http://www.sped.fazenda.gov.br/nfse vCBS"`
		} `xml:"http://www.sped.fazenda.gov.br/nfse gCBS"`
		VTotNF string `xml:"http://www.sped.fazenda.gov.br/nfse vTotNF"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse totCIBS"`
}

// NFSeIBSCBSNode is the group the issuing system calculates and adds to the
// invoice, next to the DPS and not inside it.
type NFSeIBSCBSNode struct {
	CLocalidadeIncid string `xml:"http://www.sped.fazenda.gov.br/nfse cLocalidadeIncid"`
	XLocalidadeIncid string `xml:"http://www.sped.fazenda.gov.br/nfse xLocalidadeIncid"`
	Valores          struct {
		VBC                     string `xml:"http://www.sped.fazenda.gov.br/nfse vBC"`
		VCalcAjusteBCLocImoveis string `xml:"http://www.sped.fazenda.gov.br/nfse vCalcAjusteBCLocImoveis"`
		VCalcAjusteBCIBSCBS     string `xml:"http://www.sped.fazenda.gov.br/nfse vCalcAjusteBCIBSCBS"`
		VReceitaBrutaSN         string `xml:"http://www.sped.fazenda.gov.br/nfse vReceitaBrutaSN"`
		VCalcReeRepRes          string `xml:"http://www.sped.fazenda.gov.br/nfse vCalcReeRepRes"`
		VCalcDedRedIBSCBS       string `xml:"http://www.sped.fazenda.gov.br/nfse vCalcDedRedIBSCBS"`
		UF                      struct {
			PIBSUF      string `xml:"http://www.sped.fazenda.gov.br/nfse pIBSUF"`
			PRedAliqUF  string `xml:"http://www.sped.fazenda.gov.br/nfse pRedAliqUF"`
			PAliqEfetUF string `xml:"http://www.sped.fazenda.gov.br/nfse pAliqEfetUF"`
		} `xml:"http://www.sped.fazenda.gov.br/nfse uf"`
		Mun struct {
			PIBSMun      string `xml:"http://www.sped.fazenda.gov.br/nfse pIBSMun"`
			PRedAliqMun  string `xml:"http://www.sped.fazenda.gov.br/nfse pRedAliqMun"`
			PAliqEfetMun string `xml:"http://www.sped.fazenda.gov.br/nfse pAliqEfetMun"`
		} `xml:"http://www.sped.fazenda.gov.br/nfse mun"`
		Fed struct {
			PCBS         string `xml:"http://www.sped.fazenda.gov.br/nfse pCBS"`
			PRedAliqCBS  string `xml:"http://www.sped.fazenda.gov.br/nfse pRedAliqCBS"`
			PAliqEfetCBS string `xml:"http://www.sped.fazenda.gov.br/nfse pAliqEfetCBS"`
		} `xml:"http://www.sped.fazenda.gov.br/nfse fed"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse valores"`
	TotCIBS struct {
		VTotNF string `xml:"http://www.sped.fazenda.gov.br/nfse vTotNF"`
		GIBS   struct {
			VIBSTot   string `xml:"http://www.sped.fazenda.gov.br/nfse vIBSTot"`
			GIBSUFTot struct {
				VIBSUF string `xml:"http://www.sped.fazenda.gov.br/nfse vIBSUF"`
			} `xml:"http://www.sped.fazenda.gov.br/nfse gIBSUFTot"`
			GIBSMunTot struct {
				VIBSMun string `xml:"http://www.sped.fazenda.gov.br/nfse vIBSMun"`
			} `xml:"http://www.sped.fazenda.gov.br/nfse gIBSMunTot"`
		} `xml:"http://www.sped.fazenda.gov.br/nfse gIBS"`
		GCBS struct {
			VCBS string `xml:"http://www.sped.fazenda.gov.br/nfse vCBS"`
		} `xml:"http://www.sped.fazenda.gov.br/nfse gCBS"`
		GTribSN struct {
			PIBSSN string `xml:"http://www.sped.fazenda.gov.br/nfse pIBSSN"`
			VIBSSN string `xml:"http://www.sped.fazenda.gov.br/nfse vIBSSN"`
			PCBSSN string `xml:"http://www.sped.fazenda.gov.br/nfse pCBSSN"`
			VCBSSN string `xml:"http://www.sped.fazenda.gov.br/nfse vCBSSN"`
		} `xml:"http://www.sped.fazenda.gov.br/nfse gTribSN"`
	} `xml:"http://www.sped.fazenda.gov.br/nfse totCIBS"`
}
