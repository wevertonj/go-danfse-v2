package danfse_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wevertonj/go-danfse-v2"
)

const (
	nationalEnd = "<end><endNac><cMun>4106902</cMun><CEP>80010000</CEP></endNac>" +
		"<xLgr>RUA NOVA</xLgr><nro>9</nro><xBairro>BATEL</xBairro></end>"
	foreignEnd = "<end><endExt><cPais>UY</cPais><cEndPost>11000-A</cEndPost><xCidade>Montevideo</xCidade>" +
		"<xEstProvReg>Centro Sur</xEstProvReg></endExt><xLgr>CALLE UNO</xLgr><nro>5</nro><xCpl>PISO 2</xCpl><xBairro>CENTRO</xBairro></end>"
	regimes = "<regTrib><opSimpNac>1</opSimpNac><regEspTrib>0</regEspTrib></regTrib>"
)

// partyRows are the heights (cm) of the three rows of values of each party.
var partyRows = map[string][3]float64{
	"prest":  {4.71, 5.35, 5.99},
	"toma":   {7.29, 7.93, 8.59},
	"dest":   {9.23, 9.87, 10.53},
	"interm": {11.17, 11.81, 12.46},
}

// partyCells is what the page shows of a party.
type partyCells struct {
	Document, IM, Phone, Name, City, Code, Address, Email string
}

// cellAt joins the words whose top is on the row y and that start between the
// two columns (cm).
func cellAt(words []palavra, y, fromX, toX float64) string {
	var cell []palavra
	for _, word := range words {
		if word.xMin > fromX-0.05 && word.xMin < toX-0.05 {
			cell = append(cell, word)
		}
	}
	return linhaEm(cell, y-0.04)
}

func cellsOf(words []palavra, party string) partyCells {
	rows := partyRows[party]
	return partyCells{
		Document: cellAt(words, rows[0], 5.41, 10.51),
		IM:       cellAt(words, rows[0], 10.51, 15.62),
		Phone:    cellAt(words, rows[0], 15.62, 21),
		Name:     cellAt(words, rows[1], 0.40, 10.51),
		City:     cellAt(words, rows[1], 10.51, 15.62),
		Code:     cellAt(words, rows[1], 15.62, 21),
		Address:  cellAt(words, rows[2], 0.40, 10.51),
		Email:    cellAt(words, rows[2], 10.51, 21),
	}
}

// withGroup replaces the content of the only group called name.
func withGroup(t *testing.T, document, name, content string) string {
	t.Helper()
	group := regexp.MustCompile(`(?s)<` + name + `>.*</` + name + `>`)
	require.Len(t, group.FindAllString(document, -1), 1)
	return group.ReplaceAllLiteralString(document, "<"+name+">"+content+"</"+name+">")
}

// withParty replaces the content of a party of the v1.02 invoice, giving the
// provider the regimes the layout requires.
func withParty(t *testing.T, party, content string) string {
	t.Helper()
	if party == "prest" {
		content += regimes
	}
	return withGroup(t, fixture(t, "nfse_v102_padrao.xml"), party, content)
}

func TestParty_Read(t *testing.T) {
	t.Parallel()
	const base = "InfNFSe.DPS.InfDPS."

	t.Run("should read the groups of the v1.02 invoice", func(t *testing.T) {
		t.Parallel()
		nfse, _ := parseFixture(t, "nfse_v102_padrao.xml")

		assertFields(t, map[string]string{
			"InfNFSe.Emit.IM":                    "4412087",
			base + "Prest.XNome":                 "CONSTRUTORA FICTICIA DO SUL LTDA",
			base + "Prest.End.EndNac.CMun":       "4205407",
			base + "Prest.End.EndNac.CEP":        "88010000",
			base + "Prest.End.XLgr":              "RUA DAS FIGUEIRAS INVENTADAS",
			base + "Prest.End.Nro":               "250",
			base + "Prest.End.XCpl":              "SALA 1204",
			base + "Prest.End.XBairro":           "CENTRO",
			base + "Prest.RegTrib.RegApIBSCBSSN": "2",
			base + "Dest.NIF":                    "US-FICT-000417",
			base + "Dest.XNome":                  "FICTITIOUS EVENTS INC",
			base + "Dest.End.EndExt.CPais":       "US",
			base + "Dest.End.EndExt.CEndPost":    "62704",
			base + "Dest.End.EndExt.XCidade":     "Springfield",
			base + "Dest.End.EndExt.XEstProvReg": "Illinois",
			base + "Dest.End.XLgr":               "IMAGINARY STREET",
			base + "Dest.End.Nro":                "742",
			base + "Dest.End.XCpl":               "SUITE 5",
			base + "Dest.End.XBairro":            "DOWNTOWN",
			base + "Dest.Fone":                   "12175550104",
			base + "Dest.Email":                  "billing@recipient.example",
			base + "Interm.CPF":                  "52998224725",
		}, nfse)
	})

	for party, path := range map[string]string{"prest": "Prest.", "toma": "Toma.", "dest": "Dest.", "interm": "Interm."} {
		t.Run("should read each document and each address of "+party, func(t *testing.T) {
			t.Parallel()
			read := func(content string) *danfse.NFSe {
				nfse, err := danfse.ParseXML([]byte(withParty(t, party, content)))
				require.NoError(t, err)
				return nfse
			}

			assertFields(t, map[string]string{base + path + "CNPJ": "11222333000181"}, read("<CNPJ>11222333000181</CNPJ>"))
			assertFields(t, map[string]string{base + path + "CPF": "12345678909"}, read("<CPF>12345678909</CPF>"))
			assertFields(t, map[string]string{base + path + "NIF": "UY-1"}, read("<NIF>UY-1</NIF>"))
			assertFields(t, map[string]string{base + path + "CNaoNIF": "0"}, read("<cNaoNIF>0</cNaoNIF>"))
			assertFields(t, map[string]string{
				base + path + "End.EndNac.CMun": "4106902",
				base + path + "End.EndNac.CEP":  "80010000",
			}, read(nationalEnd))
			assertFields(t, map[string]string{
				base + path + "End.EndExt.CPais":       "UY",
				base + path + "End.EndExt.CEndPost":    "11000-A",
				base + path + "End.EndExt.XCidade":     "Montevideo",
				base + path + "End.EndExt.XEstProvReg": "Centro Sur",
				base + path + "End.XLgr":               "CALLE UNO",
			}, read(foreignEnd))
			if party != "dest" { // the layout has no CAEPF there
				assertFields(t, map[string]string{base + path + "CAEPF": "12345678909001"},
					read("<CPF>12345678909</CPF><CAEPF>12345678909001</CAEPF>"))
			}
		})
	}

	t.Run("should read an issuer identified by CPF", func(t *testing.T) {
		t.Parallel()
		nfse, err := danfse.ParseXML([]byte(replaced(t, fixture(t, "nfse_v102_padrao.xml"),
			"<CNPJ>98765432000198</CNPJ>", "<CPF>12345678909</CPF>")))
		require.NoError(t, err)
		assertFields(t, map[string]string{"InfNFSe.Emit.CPF": "12345678909"}, nfse)
	})
}

func TestParty_Document(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, document, want string }{
		{"a CNPJ", "<CNPJ>11222333000181</CNPJ>", "11.222.333/0001-81"},
		{"an alphanumeric CNPJ", "<CNPJ>12ABC34501DE35</CNPJ>", "12.ABC.345/01DE-35"},
		{"a CPF", "<CPF>12345678909</CPF>", "123.456.789-09"},
		{"a NIF", "<NIF>UY-FICT 99.1</NIF>", "UY-FICT 99.1"},
		{"a NIF of 14 digits, which is no CNPJ", "<NIF>11222333000181</NIF>", "11222333000181"},
		{"a NIF of 11 digits, which is no CPF", "<NIF>12345678909</NIF>", "12345678909"},
		{"the reason 0 for a missing NIF", "<cNaoNIF>0</cNaoNIF>", "Não informado na nota de origem"},
		{"the reason 1 for a missing NIF", "<cNaoNIF>1</cNaoNIF>", "Dispensado do NIF"},
		{"the reason 2 for a missing NIF", "<cNaoNIF>2</cNaoNIF>", "Não exigência do NIF"},
		{"a reason outside the domain as received", "<cNaoNIF>7</cNaoNIF>", "7"},
		{"a CNPJ in lower case as received", "<CNPJ>12abc34501de35</CNPJ>", "12abc34501de35"},
		{"a CNPJ already masked as received", "<CNPJ>11.222.333/0001-81</CNPJ>", "11.222.333/0001-81"},
		{"a CNPJ of 11 digits as received", "<CNPJ>12345678909</CNPJ>", "12345678909"},
		{"a CPF of 14 digits as received", "<CPF>11222333000181</CPF>", "11222333000181"},
		{"a CPF with letters as received", "<CPF>1234567890A</CPF>", "1234567890A"},
		{"a NIF without its control characters (C4)", "<NIF>\u200bUY\u0086-\u202e1\n\t2 </NIF>", "UY-1 2"},
		{"the CPF when the CNPJ is empty", "<CNPJ> </CNPJ><CPF>12345678909</CPF>", "123.456.789-09"},
		{"a dash for a document that is empty", "<NIF></NIF>", "-"},
		{"a dash for no document", "", "-"},
	} {
		t.Run("should print "+tc.name+" (C12)", func(t *testing.T) {
			t.Parallel()
			for party := range partyRows {
				words := pdfWords(t, []byte(withParty(t, party, tc.document+"<xNome>PARTY NAME</xNome>")))
				cells := cellsOf(words, party)
				assert.Equal(t, tc.want, cells.Document, party)
				assert.Equal(t, "PARTY NAME", cells.Name, party)
			}
		})
	}

	t.Run("should mark the cut of a NIF longer than its column", func(t *testing.T) {
		t.Parallel()
		words := pdfWords(t, []byte(withParty(t, "toma", "<NIF>"+strings.Repeat("7", 5000)+"</NIF>")))
		assert.Regexp(t, `^7{20,60}\.\.\.$`, cellsOf(words, "toma").Document)
	})
}

func TestParty_Identified(t *testing.T) {
	t.Parallel()
	phrases := map[string]string{
		"toma":   "TOMADOR/ADQUIRENTE DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e",
		"dest":   "DESTINATÁRIO DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e",
		"interm": "INTERMEDIÁRIO DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e",
	}
	for _, tc := range []struct {
		name, content string
		identified    bool
	}{
		{"a CNPJ alone", "<CNPJ>11222333000181</CNPJ>", true},
		{"a CPF alone", "<CPF>12345678909</CPF>", true},
		{"a NIF alone", "<NIF>UY-1</NIF>", true},
		{"a reason for no NIF alone", "<cNaoNIF>1</cNaoNIF>", true},
		{"a name alone", "<xNome>PARTY NAME</xNome>", true},
		{"nothing", "", false},
		{"blank document and name", "<CPF> </CPF><xNome>\u200b</xNome>", false},
		{"an address without document or name", nationalEnd, false},
	} {
		t.Run("should judge as identified only by document or name: "+tc.name+" (C12)", func(t *testing.T) {
			t.Parallel()
			for party, phrase := range phrases {
				text := pdfText(t, []byte(withParty(t, party, tc.content)))
				if tc.identified {
					assert.NotContains(t, text, phrase)
				} else {
					assert.Contains(t, text, phrase)
				}
			}
		})
	}
}

func TestParty_Address(t *testing.T) {
	t.Parallel()
	const name = "<NIF>UY-1</NIF><xNome>PARTY NAME</xNome>"
	for _, tc := range []struct{ name, end, city, code, address string }{
		{"a national address", nationalEnd, "Curitiba / PR", "4106902 / 80.010-000", "RUA NOVA, 9, BATEL"},
		{"a foreign address", foreignEnd, "Montevideo / Centro Sur / UY", "11000-A", "CALLE UNO, 5, PISO 2, CENTRO"},
		{
			"a foreign address without region or postal code",
			"<end><endExt><cPais>UY</cPais><cEndPost></cEndPost><xCidade>Montevideo</xCidade></endExt><nro>5</nro><xBairro>CENTRO</xBairro></end>",
			"Montevideo / UY", "-", "5, CENTRO",
		},
		{
			"a city code outside the table and a postal code out of format",
			"<end><endNac><cMun>999</cMun><CEP>80-010</CEP></endNac><xLgr>RUA NOVA</xLgr></end>",
			"999", "999 / 80-010", "RUA NOVA",
		},
		{
			"the city of the table over the name received",
			"<end><endNac><cMun>4106902</cMun><xMun>Other City</xMun><CEP>80010000</CEP></endNac></end>",
			"Curitiba / PR", "4106902 / 80.010-000", "-",
		},
		{
			"the state of the city code over the one received",
			"<end><endNac><cMun>4106902</cMun><UF>SP</UF><CEP>80010000</CEP></endNac></end>",
			"Curitiba / PR", "4106902 / 80.010-000", "-",
		},
		{
			"the state received for a city code outside the table",
			"<end><endNac><cMun>4199999</cMun><xMun>Other City</xMun><UF>SC</UF><CEP>80010000</CEP></endNac></end>",
			"Other City / SC", "4199999 / 80.010-000", "-",
		},
		{
			"the national address when a foreign one comes along",
			"<end><endNac><cMun>4106902</cMun><CEP>80010000</CEP></endNac><endExt><cPais>UY</cPais><cEndPost>11000-A</cEndPost>" +
				"<xCidade>Montevideo</xCidade><xEstProvReg>Centro Sur</xEstProvReg></endExt><xLgr>RUA NOVA</xLgr></end>",
			"Curitiba / PR", "4106902 / 80.010-000", "RUA NOVA",
		},
		{"a postal code without city", "<end><endNac><CEP>80010000</CEP></endNac></end>", "-", "80.010-000", "-"},
		{"an empty address", "<end></end>", "-", "-", "-"},
		{"no address", "", "-", "-", "-"},
	} {
		t.Run("should print "+tc.name+" (C13)", func(t *testing.T) {
			t.Parallel()
			for party := range partyRows {
				cells := cellsOf(pdfWords(t, []byte(withParty(t, party, name+tc.end))), party)
				assert.Equal(t, tc.city, cells.City, party)
				assert.Equal(t, tc.code, cells.Code, party)
				assert.Equal(t, tc.address, cells.Address, party)
			}
		})
	}

	t.Run("should keep printing the address the older documents bring outside end", func(t *testing.T) {
		t.Parallel()
		const flat = name + "<cMun>4106902</cMun><xMun>Curitiba</xMun><CEP>80010000</CEP><UF>PR</UF>"
		for _, party := range []string{"dest", "interm"} {
			cells := cellsOf(pdfWords(t, []byte(withParty(t, party, flat))), party)
			assert.Equal(t, "Curitiba / PR", cells.City, party)
			assert.Equal(t, "4106902 / 80.010-000", cells.Code, party)

			cells = cellsOf(pdfWords(t, []byte(withParty(t, party, flat+foreignEnd))), party)
			assert.Equal(t, "Montevideo / Centro Sur / UY", cells.City, party)
			assert.Equal(t, "11000-A", cells.Code, party)
		}
	})
}

func TestParty_Phone(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, end, phone, want string }{
		{"mask a phone of 10 digits of a national address", nationalEnd, "4130000009", "(41) 3000-0009"},
		{"mask a phone of 11 digits of a national address", nationalEnd, "41930000009", "(41) 93000-0009"},
		{"mask a phone without address", "", "4130000009", "(41) 3000-0009"},
		{"print a phone of 10 digits of a foreign address as received", foreignEnd, "5982000000", "5982000000"},
		{"print a phone of 11 digits of a foreign address as received", foreignEnd, "12175550104", "12175550104"},
	} {
		t.Run("should "+tc.name+" (C13)", func(t *testing.T) {
			t.Parallel()
			for party := range partyRows {
				content := "<NIF>UY-1</NIF><xNome>PARTY NAME</xNome>" + tc.end + "<fone>" + tc.phone + "</fone>"
				cells := cellsOf(pdfWords(t, []byte(withParty(t, party, content))), party)
				assert.Equal(t, tc.want, cells.Phone, party)
			}
		})
	}
}

func TestParty_Cells(t *testing.T) {
	t.Parallel()
	words := pdfWords(t, []byte(fixture(t, "nfse_v102_padrao.xml")))
	for party, want := range map[string]partyCells{
		"prest": {
			Document: "98.765.432/0001-98", IM: "4412087", Phone: "(48) 3000-0002", Name: "CONSTRUTORA FICTICIA DO SUL LTDA",
			City: "Florianópolis / SC", Code: "4205407 / 88.010-000",
			Address: "RUA DAS FIGUEIRAS INVENTADAS, 250, SALA 1204, CENTRO", Email: "contato@prestador.example",
		},
		"toma": {
			Document: "12.ABC.345/01DE-35", IM: "778899", Phone: "(41) 3000-0003", Name: "TOMADORA FICTICIA DE EVENTOS SA",
			City: "Curitiba / PR", Code: "4106902 / 80.010-000",
			Address: "AVENIDA DOS PINHEIROS IMAGINARIOS, 1800, ANDAR 7, BATEL", Email: "compras@tomadora.example",
		},
		"dest": { // the page has no IM there
			Document: "US-FICT-000417", Phone: "12175550104", Name: "FICTITIOUS EVENTS INC",
			City: "Springfield / Illinois / US", Code: "62704",
			Address: "IMAGINARY STREET, 742, SUITE 5, DOWNTOWN", Email: "billing@recipient.example",
		},
		"interm": {
			Document: "529.982.247-25", IM: "556677", Phone: "(11) 3000-0004", Name: "INTERMEDIARIO FICTICIO DA SILVA",
			City: "São Paulo / SP", Code: "3550308 / 01.001-000",
			Address: "PRACA DOS CORRETORES INVENTADOS, 33, CONJUNTO 41, SE", Email: "contato@intermediario.example",
		},
	} {
		t.Run("should print every cell of "+party+" of the v1.02 invoice", func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, want, cellsOf(words, party))
		})
	}
}

func TestParty_Recipient(t *testing.T) {
	t.Parallel()
	const old = "<dest><CPF>12345678909</CPF><xNome>OLD POSITION</xNome>" + nationalEnd + "</dest>"
	invoice := replaced(t, fixture(t, "nfse_v102_padrao.xml"), "<indFinal>", old+"<indFinal>")

	t.Run("should print the recipient of the DPS root", func(t *testing.T) {
		t.Parallel()
		cells := cellsOf(pdfWords(t, []byte(invoice)), "dest")
		assert.Equal(t, "US-FICT-000417", cells.Document)
		assert.Equal(t, "FICTITIOUS EVENTS INC", cells.Name)
		assert.Equal(t, "Springfield / Illinois / US", cells.City)
	})

	t.Run("should keep printing the recipient of the IBSCBS group when it is the only one", func(t *testing.T) {
		t.Parallel()
		root := regexp.MustCompile(`(?s)<dest>\s*<NIF>.*?</dest>`).FindString(invoice)
		require.NotEmpty(t, root)
		cells := cellsOf(pdfWords(t, []byte(replaced(t, invoice, root, ""))), "dest")
		assert.Equal(t, "123.456.789-09", cells.Document)
		assert.Equal(t, "OLD POSITION", cells.Name)
		assert.Equal(t, "Curitiba / PR", cells.City)
	})
}

func TestParty_Provider(t *testing.T) {
	t.Parallel()
	issuer := partyCells{
		IM: "4412087", Phone: "(48) 3000-0001", Name: "CONSTRUTORA FICTICIA DO SUL LTDA",
		City: "Florianópolis / SC", Code: "4205407 / 88.010-000",
		Address: "RUA DAS FIGUEIRAS INVENTADAS, 250, SALA 1204, CENTRO", Email: "fiscal@emitente.example",
	}
	nothing := partyCells{IM: "-", Phone: "-", Name: "-", City: "-", Code: "-", Address: "-", Email: "-"}
	with := func(cells partyCells, document string) partyCells {
		cells.Document = document
		return cells
	}
	const cnpj, alphanumeric = "<CNPJ>98765432000198</CNPJ>", "<CNPJ>12ABC34501DE35</CNPJ>"

	for _, tc := range []struct {
		name, issuer, provider string
		want                   partyCells
	}{
		{"complete from the issuer of the same CNPJ", cnpj, cnpj, with(issuer, "98.765.432/0001-98")},
		{"complete from the issuer of the same alphanumeric CNPJ", alphanumeric, alphanumeric, with(issuer, "12.ABC.345/01DE-35")},
		{"complete from the issuer of the same CPF", "<CPF>12345678909</CPF>", "<CPF>12345678909</CPF>", with(issuer, "123.456.789-09")},
		{"compare without the mask", "<CNPJ>98.765.432/0001-98</CNPJ>", cnpj, with(issuer, "98.765.432/0001-98")},
		{"compare without the case", alphanumeric, "<CNPJ>12abc34501de35</CNPJ>", with(issuer, "12abc34501de35")},
		{"not fold a letter outside ASCII into one of a CNPJ", "<CNPJ>12ABS34501DE35</CNPJ>", "<CNPJ>12ABſ34501DE35</CNPJ>", with(nothing, "12ABſ34501DE35")},
		{"not complete from the issuer of another CNPJ", cnpj, "<CNPJ>11222333000181</CNPJ>", with(nothing, "11.222.333/0001-81")},
		{"not complete from the issuer of another branch", cnpj, "<CNPJ>98765432000279</CNPJ>", with(nothing, "98.765.432/0002-79")},
		{"not complete from an issuer whose CNPJ has the digits of the CPF", "<CNPJ>12345678909</CNPJ>", "<CPF>12345678909</CPF>", with(nothing, "123.456.789-09")},
		{"not complete from an issuer whose CNPJ is the text of the NIF", cnpj, "<NIF>98765432000198</NIF>", with(nothing, "98765432000198")},
		{"not complete a provider that only says why it has no NIF", cnpj, "<cNaoNIF>1</cNaoNIF>", with(nothing, "Dispensado do NIF")},
		{"not complete a provider without document", cnpj, "", with(nothing, "-")},
		{"not take two missing documents for the same one", "", "", with(nothing, "-")},
		{"not take two masks without a digit for the same document", "<CNPJ>./-</CNPJ>", "<CNPJ>-/.</CNPJ>", with(nothing, "-/.")},
	} {
		t.Run("should "+tc.name+" (C15)", func(t *testing.T) {
			t.Parallel()
			document := withParty(t, "prest", tc.provider)
			if tc.issuer != cnpj {
				document = replaced(t, document, cnpj, tc.issuer)
			}
			assert.Equal(t, tc.want, cellsOf(pdfWords(t, []byte(document)), "prest"))
		})
	}

	t.Run("should prefer what the provider brings to what the issuer has (C15)", func(t *testing.T) {
		t.Parallel()
		provider := cnpj + "<IM>1</IM><xNome>PROVIDER</xNome>" + nationalEnd + "<fone>4130000009</fone><email>a@provider.example</email>"
		assert.Equal(t, partyCells{
			Document: "98.765.432/0001-98", IM: "1", Phone: "(41) 3000-0009", Name: "PROVIDER",
			City: "Curitiba / PR", Code: "4106902 / 80.010-000", Address: "RUA NOVA, 9, BATEL", Email: "a@provider.example",
		}, cellsOf(pdfWords(t, []byte(withParty(t, "prest", provider))), "prest"))
	})

	t.Run("should not mix the address of the provider with the one of the issuer (C15)", func(t *testing.T) {
		t.Parallel()
		provider := cnpj + "<end><endNac><cMun>4106902</cMun></endNac><xLgr>RUA NOVA</xLgr></end>"
		cells := cellsOf(pdfWords(t, []byte(withParty(t, "prest", provider))), "prest")
		assert.Equal(t, "Curitiba / PR", cells.City)
		assert.Equal(t, "RUA NOVA", cells.Address)
		assert.NotContains(t, cells.Code, "88.010-000")
	})
}

func TestParty_Regimes(t *testing.T) {
	t.Parallel()
	const old = "<regApIBSCBSSN>2</regApIBSCBSSN>"
	invoice := fixture(t, "nfse_v102_padrao.xml")
	for _, tc := range []struct{ name, element, want string }{
		{"valid", old, "2"},
		{"absent", "", ""},
		{"empty", "<regApIBSCBSSN></regApIBSCBSSN>", ""},
		{"outside the domain", "<regApIBSCBSSN>9</regApIBSCBSSN>", "9"},
	} {
		t.Run("should read the IBS and CBS regime when "+tc.name+" (C1)", func(t *testing.T) {
			t.Parallel()
			document := invoice
			if tc.element != old {
				document = replaced(t, invoice, old, tc.element)
			}
			nfse, err := danfse.ParseXML([]byte(document))
			require.NoError(t, err)
			assert.Equal(t, tc.want, filledFields(t, nfse)["InfNFSe.DPS.InfDPS.Prest.RegTrib.RegApIBSCBSSN"])
			pdfWords(t, []byte(document))
		})
	}

	t.Run("should print the pending option for the Simples Nacional (C1, C14)", func(t *testing.T) {
		t.Parallel()
		words := pdfWords(t, []byte(replaced(t, invoice, "<opSimpNac>3<", "<opSimpNac>4<")))
		assert.Equal(t, "Optante Pendente", cellAt(words, 6.65, 0.40, 10.51))
	})
}
