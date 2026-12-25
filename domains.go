package danfse

// Descriptions of the coded fields of the national layout, worded as in its
// documents. A code out of the domain comes back as received: a traceable
// number is better than an invented description. An absent field comes back
// empty, and the cell prints the dash.

// formatTpEmit describes who issued the DPS.
func formatTpEmit(code string) string {
	switch code {
	case "1":
		return "Prestador"
	case "2":
		return "Tomador"
	case "3":
		return "Intermediário"
	default:
		return code
	}
}

// formatCStat describes the status the invoice was issued with. Cancellation and
// replacement are events, not one of its codes.
func formatCStat(code string) string {
	switch code {
	case "100":
		return "NFS-e Gerada"
	case "102":
		return "NFS-e de Decisão Judicial ou Administrativa"
	case "103":
		return "NFS-e Avulsa"
	case "107":
		return "NFS-e MEI"
	default:
		return code
	}
}

// formatFinNFSe describes the purpose of the invoice.
func formatFinNFSe(code string) string {
	switch code {
	case "0":
		return "NFS-e regular"
	case "1":
		return "NFS-e de crédito"
	case "2":
		return "NFS-e de débito"
	default:
		return code
	}
}

// formatTpNFSeDebito describes the type of a debit adjustment invoice.
func formatTpNFSeDebito(code string) string {
	switch code {
	case "01":
		return "Transferência de créditos para Cooperativas"
	case "02":
		return "Anulação de Crédito por Saídas Imunes/Isentas"
	case "03":
		return "Débitos de notas fiscais não processadas na apuração"
	case "04":
		return "Multa e juros"
	case "05":
		return "Transferência de crédito na sucessão"
	case "06":
		return "Pagamento Antecipado"
	default:
		return code
	}
}

// formatTpNFSeCredito describes the type of a credit adjustment invoice.
func formatTpNFSeCredito(code string) string {
	switch code {
	case "01":
		return "Multa e juros"
	case "05":
		return "Transferência de crédito na sucessão"
	default:
		return code
	}
}

// formatOpSimpNac describes the situation of the provider in the Simples Nacional.
func formatOpSimpNac(code string) string {
	switch code {
	case "1":
		return "Não Optante"
	case "2":
		return "Optante - Microempreendedor Individual (MEI)"
	case "3":
		return "Optante - Microempresa ou Empresa de Pequeno Porte (ME/EPP)"
	case "4":
		return "Optante Pendente"
	default:
		return code
	}
}

// formatRegApTribSN describes how the taxes of a Simples Nacional provider
// are assessed.
func formatRegApTribSN(code string) string {
	switch code {
	case "1":
		return "Regime de apuração dos tributos federais e municipal pelo SN"
	case "2":
		return "Regime de apuração dos tributos federais pelo SN e o ISSQN pela NFS-e conforme respectiva legislação municipal do tributo"
	case "3":
		return "Regime de apuração dos tributos federais e municipal pela NFS-e conforme respectivas legislações federal e municipal de cada tributo"
	default:
		return code
	}
}

// formatRegApIBSCBSSN describes how the IBS and the CBS of a Simples Nacional
// provider are assessed.
func formatRegApIBSCBSSN(code string) string {
	switch code {
	case "1":
		return "IBS e CBS apurados pelo SN"
	case "2":
		return "CBS apurada pelo SN e IBS apurado pelo regime regular"
	case "3":
		return "IBS e CBS apurados pelo regime regular"
	default:
		return code
	}
}

// formatCAtvSN describes the activity of the provider in the Simples Nacional. The
// layout and NT 008 number the untaxed operations differently, 90 and 99. NT 008
// also writes the first three codes with a leading zero, and the layout without it.
func formatCAtvSN(code string) string {
	switch code {
	case "7", "07":
		return "Prestação de serviços, cessão de direitos, de uso ou de espaço com incidência do ISS, tributados exclusivamente pelo Anexo III"
	case "8", "08":
		return "Prestação de serviços contábeis autorizados a pagar o ISS em valor fixo em guia do Município - Anexo III"
	case "9", "09":
		return "Prestação de serviços - Sujeitos ao Fator “R” – Anexo III ou V"
	case "10":
		return "Prestação de serviços de transporte municipal rodoviário, metroviário, ferroviário e aquaviário de passageiros relacionados no subitem 16.01 da lista anexa à LC 116/2003 - Anexo III"
	case "11":
		return "Locação de bens móveis e operações com serviços, bens imateriais e direitos, inclusive com bens imóveis, sem incidência de ISS - Anexo III"
	case "12":
		return "Prestação de serviços da área da construção civil relacionados nos subitens 7.02 e 7.05 da lista anexa à LC 116/2003 - Anexo III"
	case "13":
		return "Prestação de serviços da área da construção civil relacionados nos subitens 7.02 e 7.05 da lista anexa à LC 116/2003 - Anexo IV"
	case "14":
		return "Prestação de serviços - Anexo IV"
	case "90", "99":
		return "Operações não tributadas"
	default:
		return code
	}
}

// formatTribISSQN describes how the ISSQN falls on the service.
func formatTribISSQN(code string) string {
	switch code {
	case "1":
		return "Operação tributável"
	case "2":
		return "Imunidade"
	case "3":
		return "Exportação de serviço"
	case "4":
		return "Não Incidência"
	default:
		return code
	}
}

// formatRegEspTrib describes the special municipal taxation regime.
func formatRegEspTrib(code string) string {
	switch code {
	case "0":
		return "Nenhum"
	case "1":
		return "Ato Cooperado (Cooperativa)"
	case "2":
		return "Estimativa"
	case "3":
		return "Microempresa Municipal"
	case "4":
		return "Notário ou Registrador"
	case "5":
		return "Profissional Autônomo"
	case "6":
		return "Sociedade de Profissionais"
	case "9":
		return "Outros"
	default:
		return code
	}
}

// formatTpImunidade describes the ISSQN immunity.
func formatTpImunidade(code string) string {
	switch code {
	case "0":
		return "Imunidade (tipo não informado na nota de origem)"
	case "1":
		return "Patrimônio, renda ou serviços, uns dos outros (CF88, Art 150, VI, a)"
	case "2":
		return "Entidades religiosas e templos de qualquer culto, inclusive suas organizações assistenciais e beneficentes (CF88, Art 150, VI, b)"
	case "3":
		return "Patrimônio, renda ou serviços dos partidos políticos, inclusive suas fundações, das entidades sindicais dos trabalhadores, das instituições de educação e de assistência social, sem fins lucrativos, atendidos os requisitos da lei (CF88, Art 150, VI, c)"
	case "4":
		return "Livros, jornais, periódicos e o papel destinado a sua impressão (CF88, Art 150, VI, d)"
	case "5":
		return "Fonogramas e videofonogramas musicais produzidos no Brasil contendo obras musicais ou literomusicais de autores brasileiros e/ou obras em geral interpretadas por artistas brasileiros bem como os suportes materiais ou arquivos digitais que os contenham, salvo na etapa de replicação industrial de mídias ópticas de leitura a laser. (CF88, Art 150, VI, e)"
	default:
		return code
	}
}

// formatTpSusp describes why the ISSQN is not enforceable. The technical note
// NT 008 spells out these two texts, which the layout annex words differently.
func formatTpSusp(code string) string {
	switch code {
	case "1":
		return "Exigibilidade Suspensa por Decisão Judicial"
	case "2":
		return "Exigibilidade Suspensa por Processo Administrativo"
	default:
		return code
	}
}

// formatTpBM describes the municipal benefit. The text of the layout also names
// parameters of the city ('ppBM', 'vInfoBM' and 'aliqDifBM') that the invoice does
// not bring, so they are left out.
func formatTpBM(code string) string {
	switch code {
	case "1":
		return "Isenção"
	case "2":
		return "Redução da BC em %"
	case "3":
		return "Redução da BC em R$"
	case "4":
		return "Alíquota Diferenciada"
	default:
		return code
	}
}

// formatTpRetISSQN describes who withholds the ISSQN.
func formatTpRetISSQN(code string) string {
	switch code {
	case "1":
		return "Não Retido"
	case "2":
		return "Retido pelo tomador"
	case "3":
		return "Retido pelo Intermediário"
	default:
		return code
	}
}

// formatTpRetPisCofins describes which of PIS, COFINS and CSLL are withheld.
func formatTpRetPisCofins(code string) string {
	switch code {
	case "0":
		return "PIS/COFINS/CSLL Não Retidos"
	case "1":
		return "PIS/COFINS Retido"
	case "2":
		return "PIS/COFINS Não Retido"
	case "3":
		return "PIS/COFINS/CSLL Retidos"
	case "4":
		return "PIS/COFINS Retidos, CSLL Não Retido"
	case "5":
		return "PIS Retido, COFINS/CSLL Não Retido"
	case "6":
		return "COFINS Retido, PIS/CSLL Não Retido"
	case "7":
		return "PIS Não Retido, COFINS/CSLL Retidos"
	case "8":
		return "PIS/COFINS Não Retidos, CSLL Retido"
	case "9":
		return "COFINS Não Retido, PIS/CSLL Retidos"
	default:
		return code
	}
}

// formatAmbGer describes the system that generated the invoice.
func formatAmbGer(code string) string {
	switch code {
	case "1":
		return "Sistema Próprio do Município"
	case "2":
		return "Sefin Nacional NFS-e"
	default:
		return code
	}
}

// formatTpAmb describes the environment of the invoice.
func formatTpAmb(code string) string {
	switch code {
	case "1":
		return "Produção"
	case "2":
		return "Homologação"
	default:
		return code
	}
}

// formatCNaoNIF describes why the foreign tax number is missing.
func formatCNaoNIF(code string) string {
	switch code {
	case "0":
		return "Não informado na nota de origem"
	case "1":
		return "Dispensado do NIF"
	case "2":
		return "Não exigência do NIF"
	default:
		return code
	}
}

// formatTpCobranca describes a condominium charge.
func formatTpCobranca(code string) string {
	switch code {
	case "01":
		return "Condomínio Ordinário"
	case "02":
		return "Condomínio Privativo"
	case "03":
		return "Fundo De Promoção E Propaganda (FPP)"
	case "04":
		return "Impostos e Taxas"
	case "05":
		return "Fundo de Reserva"
	case "99":
		return "Outra Cobrança"
	default:
		return code
	}
}

// formatTpDesconto describes a condominium discount.
func formatTpDesconto(code string) string {
	switch code {
	case "1":
		return "Desconto Incondicionado"
	case "2":
		return "Desconto Condicionado"
	default:
		return code
	}
}
