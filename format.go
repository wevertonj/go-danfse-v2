package danfse

import (
	"fmt"
	"strconv"
	"strings"
)

func formatDoc(doc string) string {
	if len(doc) == 14 {
		return fmt.Sprintf("%s.%s.%s/%s-%s", doc[0:2], doc[2:5], doc[5:8], doc[8:12], doc[12:14])
	} else if len(doc) == 11 {
		return fmt.Sprintf("%s.%s.%s-%s", doc[0:3], doc[3:6], doc[6:9], doc[9:11])
	}
	return doc
}

func formatCEP(cep string) string {
	if len(cep) == 8 {
		return fmt.Sprintf("%s.%s-%s", cep[0:2], cep[2:5], cep[5:8])
	}
	return cep
}

func formatTribISSQN(code string) string {
	switch code {
	case "1":
		return "Operação Tributável"
	case "2":
		return "Exportação de Serviço"
	case "3":
		return "Não Incidência"
	case "4":
		return "Imunidade"
	case "":
		return "-"
	default:
		return code
	}
}

func formatRegEspTrib(code string) string {
	switch code {
	case "0":
		return "Nenhum"
	case "1":
		return "Microempresa Municipal"
	case "2":
		return "Estimativa"
	case "3":
		return "Sociedade de Profissionais"
	case "4":
		return "Cooperativa"
	case "5":
		return "MEI"
	case "6":
		return "ME/EPP"
	case "9":
		return "Outros"
	case "":
		return "-"
	default:
		return code
	}
}

func formatTpRetISSQN(code string) string {
	switch code {
	case "1":
		return "Não Retido"
	case "2":
		return "Retido pelo Tomador"
	case "3":
		return "Retido pelo Intermediário"
	case "":
		return "-"
	default:
		return code
	}
}

func formatTpSusp(code string) string {
	switch code {
	case "0":
		return "Não"
	case "1":
		return "Exigibilidade Suspensa por Decisão Judicial"
	case "2":
		return "Exigibilidade Suspensa por Processo Administrativo"
	case "":
		return "-"
	default:
		return code
	}
}

func formatCurrency(val string) string {
	if val == "" || val == "-" {
		return val
	}
	f, err := strconv.ParseFloat(val, 64)
	if err != nil {
		return val
	}
	parts := strings.Split(fmt.Sprintf("%.2f", f), ".")
	intPart := parts[0]
	decPart := parts[1]
	var withSeps string
	for i, c := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			withSeps += "."
		}
		withSeps += string(c)
	}
	return "R$ " + withSeps + "," + decPart
}

// ufByIBGEPrefix mapeia os dois primeiros dígitos do código IBGE do município
// para a sigla da UF. Usado para derivar a UF quando o XML não a informa
// (ex.: <endNac> do tomador só traz cMun e CEP, sem UF).
var ufByIBGEPrefix = map[string]string{
	"11": "RO", "12": "AC", "13": "AM", "14": "RR", "15": "PA", "16": "AP", "17": "TO",
	"21": "MA", "22": "PI", "23": "CE", "24": "RN", "25": "PB", "26": "PE", "27": "AL", "28": "SE", "29": "BA",
	"31": "MG", "32": "ES", "33": "RJ", "35": "SP",
	"41": "PR", "42": "SC", "43": "RS",
	"50": "MS", "51": "MT", "52": "GO", "53": "DF",
}

// ufFromIBGE deriva a sigla da UF a partir do código IBGE do município (7 dígitos);
// retorna "" quando o código é inválido ou desconhecido.
func ufFromIBGE(cMun string) string {
	if len(cMun) < 2 {
		return ""
	}
	return ufByIBGEPrefix[cMun[:2]]
}

func formatMunUF(xMun, cMun, uf string) string {
	mun := xMun
	if mun == "" {
		mun = ibgeCities[cMun]
	}
	if mun == "" {
		mun = cMun
	}
	if uf == "" {
		// O <endNac> do tomador não traz UF; deriva-se do código IBGE.
		uf = ufFromIBGE(cMun)
	}
	if mun == "" {
		if uf != "" {
			return uf
		}
		return "-"
	}
	if uf != "" {
		return mun + " / " + uf
	}
	return mun
}

func formatOpSimpNac(code string) string {
	switch code {
	case "1":
		return "1 - Não Optante"
	case "2":
		return "2 - Optante - MEI"
	case "3":
		return "3 - Optante - ME/EPP"
	case "":
		return "-"
	default:
		return code
	}
}

func formatRegApTribSN(code string) string {
	switch code {
	case "1":
		return "1 - ME/EPP"
	case "2":
		return "2 - MEI"
	case "":
		return "-"
	default:
		return code
	}
}

func formatTpRetPisCofins(code string) string {
	switch code {
	case "1":
		return "PIS/COFINS/CSLL Não Retido"
	case "2":
		return "Retido pelo Tomador"
	case "":
		return "-"
	default:
		return code
	}
}

func formatTribNac(code string) string {
	if len(code) == 6 {
		return code[0:2] + "." + code[2:4] + "." + code[4:6]
	}
	return code
}

func formatPhone(p string) string {
	if len(p) == 10 {
		return fmt.Sprintf("(%s) %s-%s", p[0:2], p[2:6], p[6:10])
	} else if len(p) == 11 {
		return fmt.Sprintf("(%s) %s-%s", p[0:2], p[2:7], p[7:11])
	}
	return p
}
