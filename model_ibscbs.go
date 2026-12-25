package danfse

type IBSCBSNode struct {
	Dest             DestNode `xml:"http://www.sped.fazenda.gov.br/nfse dest"`
	FinNFSe          string   `xml:"http://www.sped.fazenda.gov.br/nfse finNFSe"`
	CIndOp           string   `xml:"http://www.sped.fazenda.gov.br/nfse cIndOp"`
	CLocalidadeIncid string   `xml:"http://www.sped.fazenda.gov.br/nfse cLocalidadeIncid"`
	XLocalidadeIncid string   `xml:"http://www.sped.fazenda.gov.br/nfse xLocalidadeIncid"`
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
			GIBSCBS struct {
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
