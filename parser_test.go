package danfse_test

import (
	"encoding/xml"
	"os"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wevertonj/go-danfse-v2"
)

func TestParseXML(t *testing.T) {
	xmlData, err := os.ReadFile("testdata/mock_danfse.xml")
	require.NoError(t, err)

	nfse, err := danfse.ParseXML(xmlData)
	require.NoError(t, err)

	assert.Equal(t, "NFS355030826048BJSEBRKWX5Z541700000000000459123847291", nfse.InfNFSe.ID)
	assert.Equal(t, "459123", nfse.InfNFSe.NNFSe)
	assert.Equal(t, "8BJSEBRKWX5Z54", nfse.InfNFSe.Emit.CNPJ)
	assert.Equal(t, "PRESTADOR DE TESTE LTDA", nfse.InfNFSe.Emit.XNome)
	assert.Equal(t, "58APBW6N000109", nfse.InfNFSe.DPS.InfDPS.Toma.CNPJ)
	assert.Equal(t, "14500.50", nfse.InfNFSe.Valores.VLiq)
	// Campos de nível infNFSe usados na seção "Serviço Prestado" do DANFSe.
	assert.Equal(t, "São Paulo", nfse.InfNFSe.XLocPrestacao)
	assert.Equal(t, "Análise e desenvolvimento de sistemas.", nfse.InfNFSe.XTribNac)
}

// filledFields maps the path of every exported text field that has a value, as
// in "InfNFSe.Emit.CNPJ", to that value.
func filledFields(t *testing.T, nfse *danfse.NFSe) map[string]string {
	t.Helper()
	fields := map[string]string{}
	var walk func(value reflect.Value, path string)
	walk = func(value reflect.Value, path string) {
		switch value.Kind() {
		case reflect.String:
			if value.String() != "" {
				fields[path] = value.String()
			}
		case reflect.Pointer:
			if !value.IsNil() {
				walk(value.Elem(), path)
			}
		case reflect.Struct:
			for i := range value.NumField() {
				field := value.Type().Field(i)
				if field.Type == reflect.TypeFor[xml.Name]() {
					continue
				}
				name := field.Name
				if path != "" {
					name = path + "." + name
				}
				walk(value.Field(i), name)
			}
		}
	}
	walk(reflect.ValueOf(nfse), "")
	return fields
}

func parseFixture(t *testing.T, name string) (*danfse.NFSe, []byte) {
	t.Helper()
	xmlData, err := os.ReadFile("testdata/" + name)
	require.NoError(t, err)
	nfse, err := danfse.ParseXML(xmlData)
	require.NoError(t, err)
	return nfse, xmlData
}

// assertFields checks the listed fields one by one. A field that is filled and
// not listed is not a failure, so the model can grow.
func assertFields(t *testing.T, expected map[string]string, nfse *danfse.NFSe) {
	t.Helper()
	got := filledFields(t, nfse)
	for path, value := range expected {
		assert.Equal(t, value, got[path], path)
	}
}

func TestParseXMLFixtures(t *testing.T) {
	t.Run("should keep reading every C2 exported field of the common invoice", func(t *testing.T) {
		nfse, _ := parseFixture(t, "mock_danfse.xml")

		assertFields(t, map[string]string{
			"InfNFSe.ID":                                         "NFS355030826048BJSEBRKWX5Z541700000000000459123847291",
			"InfNFSe.XLocEmi":                                    "São Paulo",
			"InfNFSe.XLocPrestacao":                              "São Paulo",
			"InfNFSe.NNFSe":                                      "459123",
			"InfNFSe.CLocIncid":                                  "3550308",
			"InfNFSe.XLocIncid":                                  "São Paulo",
			"InfNFSe.XTribNac":                                   "Análise e desenvolvimento de sistemas.",
			"InfNFSe.AmbGer":                                     "2",
			"InfNFSe.CStat":                                      "100",
			"InfNFSe.DhProc":                                     "2026-04-30T23:03:04-03:00",
			"InfNFSe.Emit.CNPJ":                                  "8BJSEBRKWX5Z54",
			"InfNFSe.Emit.XNome":                                 "PRESTADOR DE TESTE LTDA",
			"InfNFSe.Emit.EnderNac.XLgr":                         "AVENIDA PAULISTA",
			"InfNFSe.Emit.EnderNac.Nro":                          "1578",
			"InfNFSe.Emit.EnderNac.XBairro":                      "BELA VISTA",
			"InfNFSe.Emit.EnderNac.CMun":                         "3550308",
			"InfNFSe.Emit.EnderNac.UF":                           "SP",
			"InfNFSe.Emit.EnderNac.CEP":                          "01310200",
			"InfNFSe.Emit.Fone":                                  "11999999999",
			"InfNFSe.Emit.Email":                                 "prestador@exemplo.com",
			"InfNFSe.Valores.VLiq":                               "14500.50",
			"InfNFSe.DPS.InfDPS.TpAmb":                           "1",
			"InfNFSe.DPS.InfDPS.DhEmi":                           "2026-04-30T23:03:04-03:00",
			"InfNFSe.DPS.InfDPS.Serie":                           "70000",
			"InfNFSe.DPS.InfDPS.NDPS":                            "459123",
			"InfNFSe.DPS.InfDPS.DCompet":                         "2026-04-30",
			"InfNFSe.DPS.InfDPS.TpEmit":                          "1",
			"InfNFSe.DPS.InfDPS.Prest.CNPJ":                      "8BJSEBRKWX5Z54",
			"InfNFSe.DPS.InfDPS.Prest.Fone":                      "11999999999",
			"InfNFSe.DPS.InfDPS.Prest.Email":                     "teste@exemplo.com",
			"InfNFSe.DPS.InfDPS.Prest.RegTrib.OpSimpNac":         "3",
			"InfNFSe.DPS.InfDPS.Prest.RegTrib.RegApTribSN":       "1",
			"InfNFSe.DPS.InfDPS.Prest.RegTrib.RegEspTrib":        "0",
			"InfNFSe.DPS.InfDPS.Toma.CNPJ":                       "58APBW6N000109",
			"InfNFSe.DPS.InfDPS.Toma.XNome":                      "TOMADOR DE TESTE LTDA",
			"InfNFSe.DPS.InfDPS.Toma.End.EndNac.CMun":            "3550308",
			"InfNFSe.DPS.InfDPS.Toma.End.EndNac.CEP":             "04538133",
			"InfNFSe.DPS.InfDPS.Toma.End.XLgr":                   "AVENIDA BRIGADEIRO FARIA LIMA",
			"InfNFSe.DPS.InfDPS.Toma.End.Nro":                    "3477",
			"InfNFSe.DPS.InfDPS.Toma.End.XCpl":                   "ANDAR 18",
			"InfNFSe.DPS.InfDPS.Toma.End.XBairro":                "ITAIM BIBI",
			"InfNFSe.DPS.InfDPS.Serv.CServ.CTribNac":             "010101",
			"InfNFSe.DPS.InfDPS.Serv.CServ.XDescServ":            "Consultoria técnica em infraestrutura de TI e provisionamento de recursos em nuvem. Referente ao mês vigente. Pagamento via PIX: chave teste@exemplo.com",
			"InfNFSe.DPS.InfDPS.Valores.VServPrest.VServ":        "14500.50",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TotTrib.PTotTribSN": "6.00",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribMun.TribISSQN":  "1",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribMun.TpRetISSQN": "1",
		}, nfse)
	})

	t.Run("should read from the minimal invoice only what it has", func(t *testing.T) {
		nfse, _ := parseFixture(t, "mock_danfse_minimo.xml")

		assert.Equal(t, map[string]string{
			"InfNFSe.ID":                 "NFS355030826048BJSEBRKWX5Z541700000000000459123847291",
			"InfNFSe.Emit.EnderNac.CMun": "3550308",
			"InfNFSe.Emit.EnderNac.UF":   "SP",
			"InfNFSe.DPS.InfDPS.TpAmb":   "1",
		}, filledFields(t, nfse))
	})

	t.Run("should keep reading every C2 exported field of the invoice with long texts", func(t *testing.T) {
		nfse, xmlData := parseFixture(t, "mock_danfse_textos_longos.xml")

		assertFields(t, map[string]string{
			"InfNFSe.ID":                                                       "NFS3550308228BJSEBRKWX5Z540000000459123260470000A1B27",
			"InfNFSe.XLocEmi":                                                  "Vila Bela da Santíssima Trindade do Sul do Estado",
			"InfNFSe.XLocPrestacao":                                            "Vila Bela da Santíssima Trindade do Sul do Estado",
			"InfNFSe.NNFSe":                                                    "459123",
			"InfNFSe.CLocIncid":                                                "3550308",
			"InfNFSe.XLocIncid":                                                "Vila Bela da Santíssima Trindade do Sul do Estado",
			"InfNFSe.XTribNac":                                                 "Análise, desenvolvimento, manutenção, sustentação, hospedagem e operação assistida de sistemas de informação, incluindo consultoria especializada em arquitetura de software, integração de plataformas e governança de dados corporativos.",
			"InfNFSe.AmbGer":                                                   "2",
			"InfNFSe.CStat":                                                    "100",
			"InfNFSe.DhProc":                                                   "2026-04-30T23:03:04-03:00",
			"InfNFSe.Emit.CNPJ":                                                "8BJSEBRKWX5Z54",
			"InfNFSe.Emit.XNome":                                               "COMPANHIA BRASILEIRA DE DESENVOLVIMENTO DE SISTEMAS DE INFORMACAO E SERVICOS DIGITAIS DE ALTA COMPLEXIDADE SOCIEDADE ANONIMA DE CAPITAL FECHADO LTDA",
			"InfNFSe.Emit.EnderNac.XLgr":                                       "AVENIDA PROFESSOR DOUTOR FRANCISCO DE ASSIS RODRIGUES MONTEIRO DE BARROS FILHO",
			"InfNFSe.Emit.EnderNac.Nro":                                        "158788",
			"InfNFSe.Emit.EnderNac.XCpl":                                       "CONJUNTO COMERCIAL 1802 TORRE NORTE DO EDIFICIO EMPRESARIAL",
			"InfNFSe.Emit.EnderNac.XBairro":                                    "JARDIM DAS ORQUIDEAS DA SERRA DO MAR PAULISTA",
			"InfNFSe.Emit.EnderNac.CMun":                                       "3550308",
			"InfNFSe.Emit.EnderNac.UF":                                         "SP",
			"InfNFSe.Emit.EnderNac.CEP":                                        "01310200",
			"InfNFSe.Emit.Fone":                                                "11999999999",
			"InfNFSe.Emit.Email":                                               "departamento.de.faturamento.e.cobranca.eletronica@companhiabrasileiradesistemas.com.br",
			"InfNFSe.Valores.VLiq":                                             "14500.50",
			"InfNFSe.DPS.InfDPS.TpAmb":                                         "1",
			"InfNFSe.DPS.InfDPS.DhEmi":                                         "2026-04-30T23:03:04-03:00",
			"InfNFSe.DPS.InfDPS.Serie":                                         "70000",
			"InfNFSe.DPS.InfDPS.NDPS":                                          "459123",
			"InfNFSe.DPS.InfDPS.DCompet":                                       "2026-04-30",
			"InfNFSe.DPS.InfDPS.TpEmit":                                        "1",
			"InfNFSe.DPS.InfDPS.Prest.CNPJ":                                    "8BJSEBRKWX5Z54",
			"InfNFSe.DPS.InfDPS.Prest.IM":                                      "123456789012345678901234567890",
			"InfNFSe.DPS.InfDPS.Prest.Fone":                                    "11999999999",
			"InfNFSe.DPS.InfDPS.Prest.Email":                                   "teste@exemplo.com",
			"InfNFSe.DPS.InfDPS.Prest.RegTrib.OpSimpNac":                       "3",
			"InfNFSe.DPS.InfDPS.Prest.RegTrib.RegApTribSN":                     "1",
			"InfNFSe.DPS.InfDPS.Prest.RegTrib.RegEspTrib":                      "0",
			"InfNFSe.DPS.InfDPS.Toma.CNPJ":                                     "58APBW6N000109",
			"InfNFSe.DPS.InfDPS.Toma.XNome":                                    "ORGANIZACAO NACIONAL DE TOMADORES DE SERVICOS TECNOLOGICOS E ADMINISTRATIVOS DO SUDESTE BRASILEIRO SOCIEDADE EMPRESARIA LIMITADA",
			"InfNFSe.DPS.InfDPS.Toma.IM":                                       "987654321098765432109876543210",
			"InfNFSe.DPS.InfDPS.Toma.Fone":                                     "11988888888",
			"InfNFSe.DPS.InfDPS.Toma.Email":                                    "contas.a.pagar.setor.de.notas.fiscais.eletronicas@organizacaonacionaldetomadores.com.br",
			"InfNFSe.DPS.InfDPS.Toma.End.EndNac.CMun":                          "3550308",
			"InfNFSe.DPS.InfDPS.Toma.End.EndNac.CEP":                           "04538133",
			"InfNFSe.DPS.InfDPS.Toma.End.XLgr":                                 "AVENIDA BRIGADEIRO FARIA LIMA ESQUINA COM A RUA DOS TRES IRMAOS E ALAMEDA SANTOS",
			"InfNFSe.DPS.InfDPS.Toma.End.Nro":                                  "347799",
			"InfNFSe.DPS.InfDPS.Toma.End.XCpl":                                 "ANDAR 18 SALA 1802 BLOCO B CONJUNTO EMPRESARIAL TORRE SUL",
			"InfNFSe.DPS.InfDPS.Toma.End.XBairro":                              "ITAIM BIBI PROXIMO AO PARQUE DO POVO E AO SHOPPING",
			"InfNFSe.DPS.InfDPS.Interm.CNPJ":                                   "12345678000199",
			"InfNFSe.DPS.InfDPS.Interm.XNome":                                  "INTERMEDIARIA NACIONAL DE OPERACOES DIGITAIS E PLATAFORMAS DE PAGAMENTO ELETRONICO DO MERCADO BRASILEIRO SOCIEDADE ANONIMA",
			"InfNFSe.DPS.InfDPS.Interm.IM":                                     "112233445566778899001122334455",
			"InfNFSe.DPS.InfDPS.Interm.Fone":                                   "11977777777",
			"InfNFSe.DPS.InfDPS.Interm.Email":                                  "compliance.e.regulatorio.notas.fiscais@intermediarianacionaldeoperacoesdigitais.com.br",
			"InfNFSe.DPS.InfDPS.Interm.End.EndNac.CMun":                        "3550308",
			"InfNFSe.DPS.InfDPS.Interm.End.EndNac.CEP":                         "01452000",
			"InfNFSe.DPS.InfDPS.Interm.End.XLgr":                               "RUA DOUTOR RENATO PAES DE BARROS COM ACESSO PELA AVENIDA DAS NACOES UNIDAS",
			"InfNFSe.DPS.InfDPS.Interm.End.Nro":                                "101010",
			"InfNFSe.DPS.InfDPS.Interm.End.XCpl":                               "TORRE OESTE ANDAR 25 CONJUNTO 2504 E 2505 INTEGRADOS",
			"InfNFSe.DPS.InfDPS.Interm.End.XBairro":                            "VILA OLIMPIA REGIAO DA AVENIDA ENGENHEIRO LUIS CARLOS BERRINI",
			"InfNFSe.DPS.InfDPS.Serv.LocPrest.XLocPrestacao":                   "Vila Bela da Santíssima Trindade do Sul",
			"InfNFSe.DPS.InfDPS.Serv.LocPrest.CPaisPrestacao":                  "BR",
			"InfNFSe.DPS.InfDPS.Serv.CServ.CTribNac":                           "010101",
			"InfNFSe.DPS.InfDPS.Serv.CServ.CTribMun":                           "999888777666",
			"InfNFSe.DPS.InfDPS.Serv.CServ.CNBS":                               "123456789012",
			"InfNFSe.DPS.InfDPS.IBSCBS.Dest.CNPJ":                              "99887766000155",
			"InfNFSe.DPS.InfDPS.IBSCBS.Dest.XNome":                             "DESTINATARIA CONSOLIDADA DE OPERACOES INTERESTADUAIS E SERVICOS COMPARTILHADOS DO GRUPO ECONOMICO NACIONAL SOCIEDADE LIMITADA",
			"InfNFSe.DPS.InfDPS.IBSCBS.Dest.Fone":                              "11966666666",
			"InfNFSe.DPS.InfDPS.IBSCBS.Dest.Email":                             "recebimento.de.documentos.fiscais.eletronicos@destinatariaconsolidadadeoperacoes.com.br",
			"InfNFSe.DPS.InfDPS.IBSCBS.Dest.End.EndNac.CMun":                   "3550308",
			"InfNFSe.DPS.InfDPS.IBSCBS.Dest.End.EndNac.CEP":                    "05425070",
			"InfNFSe.DPS.InfDPS.IBSCBS.Dest.End.XLgr":                          "RUA HARMONIA COM ENTRADA PELA RUA GIRASSOL E SAIDA PARA A RUA FIDALGA VILA MADALENA",
			"InfNFSe.DPS.InfDPS.IBSCBS.Dest.End.Nro":                           "202020",
			"InfNFSe.DPS.InfDPS.IBSCBS.Dest.End.XCpl":                          "GALPAO A MODULOS 1 2 3 E 4 COM DOCA DE CARGA E DESCARGA",
			"InfNFSe.DPS.InfDPS.IBSCBS.Dest.End.XBairro":                       "VILA MADALENA REGIAO OESTE DA CIDADE DE SAO PAULO",
			"InfNFSe.DPS.InfDPS.IBSCBS.CIndOp":                                 "123456",
			"InfNFSe.DPS.InfDPS.IBSCBS.CLocalidadeIncid":                       "3550308",
			"InfNFSe.DPS.InfDPS.IBSCBS.XLocalidadeIncid":                       "Vila Bela da Santíssima Trindade do Sul do Estado",
			"InfNFSe.DPS.InfDPS.Valores.VServPrest.VServ":                      "14500.50",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TotTrib.PTotTribSN":               "6.00",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribMun.TribISSQN":                "1",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribMun.CLocIncid":                "3550308",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribMun.XLocIncid":                "Vila Bela da Santíssima Trindade do Sul do Estado",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribMun.CPaisResult":              "BR",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribMun.TpImunidade":              "1",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribMun.ExigSusp.TpSusp":          "1",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribMun.ExigSusp.NProcesso":       "0001234-56.2026.8.26.0100.999888777",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribMun.TpRetISSQN":               "1",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribFed.PisCofins.TpRetPisCofins": "1",
		}, nfse)

		// Too long to repeat here: compared with the file itself.
		service := nfse.InfNFSe.DPS.InfDPS.Serv
		require.Greater(t, len(service.CServ.XDescServ), 700)
		require.Greater(t, len(service.InfoCompl.XOutInf), 1500)
		assert.Contains(t, string(xmlData), "<xDescServ>"+service.CServ.XDescServ+"</xDescServ>")
		assert.Contains(t, string(xmlData), "<xOutInf>"+service.InfoCompl.XOutInf+"</xOutInf>")
	})

	t.Run("should read the v1.02 invoice with the C1 fields the schema does not have yet", func(t *testing.T) {
		nfse, xmlData := parseFixture(t, "nfse_v102_padrao.xml")

		for _, name := range []string{"cAtvSN", "regApIBSCBSSN", "gTribSN", "vReceitaBrutaSN"} {
			require.Contains(t, string(xmlData), "<"+name+">")
		}
		// The model does not read this group yet, so the file itself is checked.
		var property struct {
			CMun         string `xml:"infNFSe>DPS>infDPS>IBSCBS>imovel>cMun"`
			InscImobFisc string `xml:"infNFSe>DPS>infDPS>IBSCBS>imovel>gUnidImob>inscImobFisc"`
			CCIB         string `xml:"infNFSe>DPS>infDPS>IBSCBS>imovel>gUnidImob>cCIB"`
		}
		require.NoError(t, xml.Unmarshal(xmlData, &property))
		assert.Equal(t, "3509502", property.CMun)
		assert.Equal(t, "IMOB-0058-3", property.InscImobFisc)
		assert.Equal(t, "FICT0058", property.CCIB)
		assertFields(t, map[string]string{
			"InfNFSe.ID":                                                       "NFS42054072298765432000198000000000120726120001273510",
			"InfNFSe.XLocEmi":                                                  "Florianópolis",
			"InfNFSe.XLocPrestacao":                                            "Campinas",
			"InfNFSe.NNFSe":                                                    "1207",
			"InfNFSe.CLocIncid":                                                "3509502",
			"InfNFSe.XLocIncid":                                                "Campinas",
			"InfNFSe.XTribNac":                                                 "Execução, por empreitada, de obras de construção civil.",
			"InfNFSe.AmbGer":                                                   "2",
			"InfNFSe.CStat":                                                    "100",
			"InfNFSe.DhProc":                                                   "2026-12-10T09:15:42-03:00",
			"InfNFSe.Emit.CNPJ":                                                "98765432000198",
			"InfNFSe.Emit.XNome":                                               "CONSTRUTORA FICTICIA DO SUL LTDA",
			"InfNFSe.Emit.EnderNac.XLgr":                                       "RUA DAS FIGUEIRAS INVENTADAS",
			"InfNFSe.Emit.EnderNac.Nro":                                        "250",
			"InfNFSe.Emit.EnderNac.XCpl":                                       "SALA 1204",
			"InfNFSe.Emit.EnderNac.XBairro":                                    "CENTRO",
			"InfNFSe.Emit.EnderNac.CMun":                                       "4205407",
			"InfNFSe.Emit.EnderNac.UF":                                         "SC",
			"InfNFSe.Emit.EnderNac.CEP":                                        "88010000",
			"InfNFSe.Emit.Fone":                                                "4830000001",
			"InfNFSe.Emit.Email":                                               "fiscal@emitente.example",
			"InfNFSe.Valores.VLiq":                                             "7657.50",
			"InfNFSe.Valores.VTotalRet":                                        "1642.50",
			"InfNFSe.Valores.TpBM":                                             "2",
			"InfNFSe.Valores.VCalcBM":                                          "800.00",
			"InfNFSe.Valores.VBC":                                              "7200.00",
			"InfNFSe.Valores.PAliqAplic":                                       "5.00",
			"InfNFSe.Valores.VISSQN":                                           "360.00",
			"InfNFSe.DPS.InfDPS.TpAmb":                                         "1",
			"InfNFSe.DPS.InfDPS.DhEmi":                                         "2026-12-10T09:15:30-03:00",
			"InfNFSe.DPS.InfDPS.Serie":                                         "12",
			"InfNFSe.DPS.InfDPS.NDPS":                                          "3045",
			"InfNFSe.DPS.InfDPS.DCompet":                                       "2026-12-09",
			"InfNFSe.DPS.InfDPS.TpEmit":                                        "1",
			"InfNFSe.DPS.InfDPS.Prest.CNPJ":                                    "98765432000198",
			"InfNFSe.DPS.InfDPS.Prest.IM":                                      "4412087",
			"InfNFSe.DPS.InfDPS.Prest.Fone":                                    "4830000002",
			"InfNFSe.DPS.InfDPS.Prest.Email":                                   "contato@prestador.example",
			"InfNFSe.DPS.InfDPS.Prest.RegTrib.OpSimpNac":                       "3",
			"InfNFSe.DPS.InfDPS.Prest.RegTrib.RegApTribSN":                     "1",
			"InfNFSe.DPS.InfDPS.Prest.RegTrib.RegEspTrib":                      "2",
			"InfNFSe.DPS.InfDPS.Toma.CNPJ":                                     "12ABC34501DE35",
			"InfNFSe.DPS.InfDPS.Toma.XNome":                                    "TOMADORA FICTICIA DE EVENTOS SA",
			"InfNFSe.DPS.InfDPS.Toma.IM":                                       "778899",
			"InfNFSe.DPS.InfDPS.Toma.Fone":                                     "4130000003",
			"InfNFSe.DPS.InfDPS.Toma.Email":                                    "compras@tomadora.example",
			"InfNFSe.DPS.InfDPS.Toma.End.EndNac.CMun":                          "4106902",
			"InfNFSe.DPS.InfDPS.Toma.End.EndNac.CEP":                           "80010000",
			"InfNFSe.DPS.InfDPS.Toma.End.XLgr":                                 "AVENIDA DOS PINHEIROS IMAGINARIOS",
			"InfNFSe.DPS.InfDPS.Toma.End.Nro":                                  "1800",
			"InfNFSe.DPS.InfDPS.Toma.End.XCpl":                                 "ANDAR 7",
			"InfNFSe.DPS.InfDPS.Toma.End.XBairro":                              "BATEL",
			"InfNFSe.DPS.InfDPS.Interm.XNome":                                  "INTERMEDIARIO FICTICIO DA SILVA",
			"InfNFSe.DPS.InfDPS.Interm.IM":                                     "556677",
			"InfNFSe.DPS.InfDPS.Interm.Fone":                                   "1130000004",
			"InfNFSe.DPS.InfDPS.Interm.Email":                                  "contato@intermediario.example",
			"InfNFSe.DPS.InfDPS.Interm.End.EndNac.CMun":                        "3550308",
			"InfNFSe.DPS.InfDPS.Interm.End.EndNac.CEP":                         "01001000",
			"InfNFSe.DPS.InfDPS.Interm.End.XLgr":                               "PRACA DOS CORRETORES INVENTADOS",
			"InfNFSe.DPS.InfDPS.Interm.End.Nro":                                "33",
			"InfNFSe.DPS.InfDPS.Interm.End.XCpl":                               "CONJUNTO 41",
			"InfNFSe.DPS.InfDPS.Interm.End.XBairro":                            "SE",
			"InfNFSe.DPS.InfDPS.Serv.Obra.CObra":                               "900000000175",
			"InfNFSe.DPS.InfDPS.Serv.CServ.CTribNac":                           "070202",
			"InfNFSe.DPS.InfDPS.Serv.CServ.CTribMun":                           "015",
			"InfNFSe.DPS.InfDPS.Serv.CServ.CNBS":                               "101021100",
			"InfNFSe.DPS.InfDPS.Serv.CServ.XDescServ":                          "Reforma do pavilhão de exposições, com fornecimento de materiais, conforme contrato 58/2026.",
			"InfNFSe.DPS.InfDPS.IBSCBS.CIndOp":                                 "020201",
			"InfNFSe.DPS.InfDPS.Valores.VServPrest.VServ":                      "10000.00",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribMun.TribISSQN":                "1",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribMun.CPaisResult":              "US",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribMun.TpImunidade":              "1",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribMun.ExigSusp.TpSusp":          "1",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribMun.ExigSusp.NProcesso":       "000000050012026826011400000001",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribMun.TpRetISSQN":               "2",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribFed.VRetIRRF":                 "142.50",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribFed.VRetCP":                   "1045.00",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribFed.VRetCSLL":                 "95.00",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribFed.PisCofins.VPis":           "61.75",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribFed.PisCofins.VCofins":        "285.00",
			"InfNFSe.DPS.InfDPS.Valores.Trib.TribFed.PisCofins.TpRetPisCofins": "8",
			"InfNFSe.DPS.InfDPS.Valores.VDescCondIncond.VDescIncond":           "500.00",
			"InfNFSe.DPS.InfDPS.Valores.VDescCondIncond.VDescCond":             "200.00",
		}, nfse)
	})

	t.Run("should keep reading the C2 exported fields that no other test holds", func(t *testing.T) {
		nfse, err := danfse.ParseXML([]byte(`<NFSe xmlns="http://www.sped.fazenda.gov.br/nfse">
  <infNFSe>
    <emit><enderNac><xMun>Emitter City</xMun></enderNac></emit>
    <DPS><infDPS>
      <interm><cMun>1000001</cMun><xMun>Intermediary City</xMun><CEP>10000001</CEP><UF>AA</UF></interm>
      <serv>
        <locPrest><cMun>1000002</cMun><xMun>Service City</xMun><CEP>10000002</CEP></locPrest>
        <cServ><xTribNac>National service</xTribNac><xTribMun>Municipal service</xTribMun></cServ>
        <obra><art>ART-0001</art></obra>
      </serv>
      <IBSCBS>
        <dest><cMun>1000003</cMun><xMun>Recipient City</xMun><CEP>10000003</CEP><UF>BB</UF></dest>
        <valores><trib><gIBSCBS><cClassTrib>000001</cClassTrib></gIBSCBS></trib></valores>
      </IBSCBS>
    </infDPS></DPS>
  </infNFSe>
</NFSe>`))
		require.NoError(t, err)

		assertFields(t, map[string]string{
			"InfNFSe.Emit.EnderNac.XMun":                                "Emitter City",
			"InfNFSe.DPS.InfDPS.Interm.CMun":                            "1000001",
			"InfNFSe.DPS.InfDPS.Interm.XMun":                            "Intermediary City",
			"InfNFSe.DPS.InfDPS.Interm.CEP":                             "10000001",
			"InfNFSe.DPS.InfDPS.Interm.UF":                              "AA",
			"InfNFSe.DPS.InfDPS.Serv.LocPrest.CMun":                     "1000002",
			"InfNFSe.DPS.InfDPS.Serv.LocPrest.XMun":                     "Service City",
			"InfNFSe.DPS.InfDPS.Serv.LocPrest.CEP":                      "10000002",
			"InfNFSe.DPS.InfDPS.Serv.CServ.XTribNac":                    "National service",
			"InfNFSe.DPS.InfDPS.Serv.CServ.XTribMun":                    "Municipal service",
			"InfNFSe.DPS.InfDPS.Serv.Obra.Art":                          "ART-0001",
			"InfNFSe.DPS.InfDPS.IBSCBS.Dest.CMun":                       "1000003",
			"InfNFSe.DPS.InfDPS.IBSCBS.Dest.XMun":                       "Recipient City",
			"InfNFSe.DPS.InfDPS.IBSCBS.Dest.CEP":                        "10000003",
			"InfNFSe.DPS.InfDPS.IBSCBS.Dest.UF":                         "BB",
			"InfNFSe.DPS.InfDPS.IBSCBS.Valores.Trib.GIBSCBS.CClassTrib": "000001",
		}, nfse)
	})
}

func TestRenderV102Invoice(t *testing.T) {
	_, xmlData := parseFixture(t, "nfse_v102_padrao.xml")

	text := pdfText(t, xmlData)

	for _, printed := range []string{
		"42054072298765432000198000000000120726120001273510",
		"1207",
		"3045",
		"Florianópolis",
		"CONSTRUTORA FICTICIA DO SUL LTDA",
		"TOMADORA FICTICIA DE EVENTOS SA",
		"INTERMEDIARIO FICTICIO DA SILVA",
		"Reforma do pavilhão de exposições, com fornecimento de materiais, conforme contrato 58/2026.",
		"R$ 10.000,00",
		"R$ 1.642,50",
		"R$ 7.657,50",
	} {
		assert.Contains(t, text, printed)
	}
}
