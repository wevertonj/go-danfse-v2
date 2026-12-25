package danfse

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// The texts are typed from the layout documents, never read from the code.
func TestDomainDescriptions(t *testing.T) {
	type option struct{ code, want string }
	domains := []struct {
		field   string
		format  func(string) string
		options []option
		unknown string
	}{
		{
			field:  "tpEmit",
			format: formatTpEmit,
			options: []option{
				{"1", "Prestador"},
				{"2", "Tomador"},
				{"3", "Intermediário"},
			},
			unknown: "4",
		},
		{
			field:  "cStat",
			format: formatCStat,
			options: []option{
				{"100", "NFS-e Gerada"},
				{"102", "NFS-e de Decisão Judicial ou Administrativa"},
				{"103", "NFS-e Avulsa"},
				{"107", "NFS-e MEI"},
			},
			unknown: "101",
		},
		{
			field:  "finNFSe",
			format: formatFinNFSe,
			options: []option{
				{"0", "NFS-e regular"},
				{"1", "NFS-e de crédito"},
				{"2", "NFS-e de débito"},
			},
			unknown: "3",
		},
		{
			field:  "tpNFSeDebito",
			format: formatTpNFSeDebito,
			options: []option{
				{"01", "Transferência de créditos para Cooperativas"},
				{"02", "Anulação de Crédito por Saídas Imunes/Isentas"},
				{"03", "Débitos de notas fiscais não processadas na apuração"},
				{"04", "Multa e juros"},
				{"05", "Transferência de crédito na sucessão"},
				{"06", "Pagamento Antecipado"},
			},
			unknown: "07",
		},
		{
			field:  "tpNFSeCredito",
			format: formatTpNFSeCredito,
			options: []option{
				{"01", "Multa e juros"},
				{"05", "Transferência de crédito na sucessão"},
			},
			unknown: "02",
		},
		{
			field:  "opSimpNac",
			format: formatOpSimpNac,
			options: []option{
				{"1", "Não Optante"},
				{"2", "Optante - Microempreendedor Individual (MEI)"},
				{"3", "Optante - Microempresa ou Empresa de Pequeno Porte (ME/EPP)"},
				{"4", "Optante Pendente"},
			},
			unknown: "5",
		},
		{
			field:  "regApTribSN",
			format: formatRegApTribSN,
			options: []option{
				{"1", "Regime de apuração dos tributos federais e municipal pelo SN"},
				{"2", "Regime de apuração dos tributos federais pelo SN e o ISSQN pela NFS-e conforme respectiva legislação municipal do tributo"},
				{"3", "Regime de apuração dos tributos federais e municipal pela NFS-e conforme respectivas legislações federal e municipal de cada tributo"},
			},
			unknown: "4",
		},
		{
			field:  "regApIBSCBSSN",
			format: formatRegApIBSCBSSN,
			options: []option{
				{"1", "IBS e CBS apurados pelo SN"},
				{"2", "CBS apurada pelo SN e IBS apurado pelo regime regular"},
				{"3", "IBS e CBS apurados pelo regime regular"},
			},
			unknown: "4",
		},
		{
			field:  "cAtvSN",
			format: formatCAtvSN,
			options: []option{
				{"7", "Prestação de serviços, cessão de direitos, de uso ou de espaço com incidência do ISS, tributados exclusivamente pelo Anexo III"},
				{"07", "Prestação de serviços, cessão de direitos, de uso ou de espaço com incidência do ISS, tributados exclusivamente pelo Anexo III"},
				{"8", "Prestação de serviços contábeis autorizados a pagar o ISS em valor fixo em guia do Município - Anexo III"},
				{"08", "Prestação de serviços contábeis autorizados a pagar o ISS em valor fixo em guia do Município - Anexo III"},
				{"9", "Prestação de serviços - Sujeitos ao Fator “R” – Anexo III ou V"},
				{"09", "Prestação de serviços - Sujeitos ao Fator “R” – Anexo III ou V"},
				{"10", "Prestação de serviços de transporte municipal rodoviário, metroviário, ferroviário e aquaviário de passageiros relacionados no subitem 16.01 da lista anexa à LC 116/2003 - Anexo III"},
				{"11", "Locação de bens móveis e operações com serviços, bens imateriais e direitos, inclusive com bens imóveis, sem incidência de ISS - Anexo III"},
				{"12", "Prestação de serviços da área da construção civil relacionados nos subitens 7.02 e 7.05 da lista anexa à LC 116/2003 - Anexo III"},
				{"13", "Prestação de serviços da área da construção civil relacionados nos subitens 7.02 e 7.05 da lista anexa à LC 116/2003 - Anexo IV"},
				{"14", "Prestação de serviços - Anexo IV"},
				{"90", "Operações não tributadas"},
				{"99", "Operações não tributadas"},
			},
			unknown: "6",
		},
		{
			field:  "tribISSQN",
			format: formatTribISSQN,
			options: []option{
				{"1", "Operação tributável"},
				{"2", "Imunidade"},
				{"3", "Exportação de serviço"},
				{"4", "Não Incidência"},
			},
			unknown: "5",
		},
		{
			field:  "regEspTrib",
			format: formatRegEspTrib,
			options: []option{
				{"0", "Nenhum"},
				{"1", "Ato Cooperado (Cooperativa)"},
				{"2", "Estimativa"},
				{"3", "Microempresa Municipal"},
				{"4", "Notário ou Registrador"},
				{"5", "Profissional Autônomo"},
				{"6", "Sociedade de Profissionais"},
				{"9", "Outros"},
			},
			unknown: "7",
		},
		{
			field:  "tpImunidade",
			format: formatTpImunidade,
			options: []option{
				{"0", "Imunidade (tipo não informado na nota de origem)"},
				{"1", "Patrimônio, renda ou serviços, uns dos outros (CF88, Art 150, VI, a)"},
				{"2", "Entidades religiosas e templos de qualquer culto, inclusive suas organizações assistenciais e beneficentes (CF88, Art 150, VI, b)"},
				{"3", "Patrimônio, renda ou serviços dos partidos políticos, inclusive suas fundações, das entidades sindicais dos trabalhadores, das instituições de educação e de assistência social, sem fins lucrativos, atendidos os requisitos da lei (CF88, Art 150, VI, c)"},
				{"4", "Livros, jornais, periódicos e o papel destinado a sua impressão (CF88, Art 150, VI, d)"},
				{"5", "Fonogramas e videofonogramas musicais produzidos no Brasil contendo obras musicais ou literomusicais de autores brasileiros e/ou obras em geral interpretadas por artistas brasileiros bem como os suportes materiais ou arquivos digitais que os contenham, salvo na etapa de replicação industrial de mídias ópticas de leitura a laser. (CF88, Art 150, VI, e)"},
			},
			unknown: "6",
		},
		{
			field:  "tpSusp",
			format: formatTpSusp,
			options: []option{
				{"1", "Exigibilidade Suspensa por Decisão Judicial"},
				{"2", "Exigibilidade Suspensa por Processo Administrativo"},
			},
			unknown: "0",
		},
		{
			field:  "tpBM",
			format: formatTpBM,
			options: []option{
				{"1", "Isenção"},
				{"2", "Redução da BC em 'ppBM' %"},
				{"3", "Redução da BC em R$ 'vInfoBM'"},
				{"4", "Alíquota Diferenciada de 'aliqDifBM' %"},
			},
			unknown: "5",
		},
		{
			field:  "tpRetISSQN",
			format: formatTpRetISSQN,
			options: []option{
				{"1", "Não Retido"},
				{"2", "Retido pelo tomador"},
				{"3", "Retido pelo Intermediário"},
			},
			unknown: "4",
		},
		{
			field:  "tpRetPisCofins",
			format: formatTpRetPisCofins,
			options: []option{
				{"0", "PIS/COFINS/CSLL Não Retidos"},
				{"1", "PIS/COFINS Retido"},
				{"2", "PIS/COFINS Não Retido"},
				{"3", "PIS/COFINS/CSLL Retidos"},
				{"4", "PIS/COFINS Retidos, CSLL Não Retido"},
				{"5", "PIS Retido, COFINS/CSLL Não Retido"},
				{"6", "COFINS Retido, PIS/CSLL Não Retido"},
				{"7", "PIS Não Retido, COFINS/CSLL Retidos"},
				{"8", "PIS/COFINS Não Retidos, CSLL Retido"},
				{"9", "COFINS Não Retido, PIS/CSLL Retidos"},
			},
			unknown: "10",
		},
		{
			field:  "ambGer",
			format: formatAmbGer,
			options: []option{
				{"1", "Sistema Próprio do Município"},
				{"2", "Sefin Nacional NFS-e"},
			},
			unknown: "3",
		},
		{
			field:  "tpAmb",
			format: formatTpAmb,
			options: []option{
				{"1", "Produção"},
				{"2", "Homologação"},
			},
			unknown: "3",
		},
		{
			field:  "cNaoNIF",
			format: formatCNaoNIF,
			options: []option{
				{"0", "Não informado na nota de origem"},
				{"1", "Dispensado do NIF"},
				{"2", "Não exigência do NIF"},
			},
			unknown: "3",
		},
		{
			field:  "tpCobranca",
			format: formatTpCobranca,
			options: []option{
				{"01", "Condomínio Ordinário"},
				{"02", "Condomínio Privativo"},
				{"03", "Fundo De Promoção E Propaganda (FPP)"},
				{"04", "Impostos e Taxas"},
				{"05", "Fundo de Reserva"},
				{"99", "Outra Cobrança"},
			},
			unknown: "06",
		},
		{
			field:  "tpDesconto",
			format: formatTpDesconto,
			options: []option{
				{"1", "Desconto Incondicionado"},
				{"2", "Desconto Condicionado"},
			},
			unknown: "3",
		},
	}
	for _, domain := range domains {
		for _, option := range domain.options {
			t.Run("should describe "+domain.field+" "+option.code+" (C14)", func(t *testing.T) {
				assert.Equal(t, option.want, domain.format(option.code))
			})
		}
		t.Run("should print "+domain.field+" "+domain.unknown+", out of the domain, as received (C14)", func(t *testing.T) {
			assert.Equal(t, domain.unknown, domain.format(domain.unknown))
		})
		t.Run("should leave an absent "+domain.field+" to the dash of the cell", func(t *testing.T) {
			assert.Empty(t, domain.format(""))
		})
	}
}
