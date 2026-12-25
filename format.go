package danfse

import (
	"fmt"
	"time"
)

// isDigits reports whether s is made only of ASCII digits, at least one. Every
// byte of such a text is a whole character, so it can be sliced by position.
func isDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return s != ""
}

// isCNPJ accepts the alphanumeric CNPJ, whose letters are uppercase.
func isCNPJ(s string) bool {
	for i := 0; i < len(s); i++ {
		if (s[i] < '0' || s[i] > '9') && (s[i] < 'A' || s[i] > 'Z') {
			return false
		}
	}
	return len(s) == 14
}

func formatDoc(doc string) string {
	if isCNPJ(doc) {
		return fmt.Sprintf("%s.%s.%s/%s-%s", doc[0:2], doc[2:5], doc[5:8], doc[8:12], doc[12:14])
	} else if len(doc) == 11 && isDigits(doc) {
		return fmt.Sprintf("%s.%s.%s-%s", doc[0:3], doc[3:6], doc[6:9], doc[9:11])
	}
	return doc
}

func formatCEP(cep string) string {
	if len(cep) == 8 && isDigits(cep) {
		return fmt.Sprintf("%s.%s-%s", cep[0:2], cep[2:5], cep[5:8])
	}
	return cep
}

// formatCurrency prints an amount in reais. A text that is not a valid amount
// comes back as received, so that it is never shown as a different value.
func formatCurrency(val string) string {
	cents, present, err := parseCents(val)
	if err != nil || !present {
		return val
	}
	return formatCents(cents)
}

// formatDate prints a date of the XML as DD/MM/AAAA. A text that is not a date
// comes back as received.
func formatDate(text string) string {
	date, err := time.Parse(time.DateOnly, text)
	if err != nil {
		return text
	}
	return date.Format("02/01/2006")
}

// formatDateTime prints a date and time of the XML as DD/MM/AAAA hh:mm:ss, with
// the hour the issuer wrote: the time zone is checked, but neither applied nor
// shown. A text in any other format comes back as received.
func formatDateTime(text string) string {
	const dateTime = "2006-01-02T15:04:05"
	if len(text) < len(dateTime) {
		return text
	}
	// Apart from the time zone, the length leaves no room for the fraction of a
	// second nor for the hour of one digit that time.Parse also takes.
	date, err := time.Parse(dateTime, text[:len(dateTime)])
	if err != nil {
		return text
	}
	if _, err := time.Parse("Z07:00", text[len(dateTime):]); err != nil {
		return text
	}
	return date.Format("02/01/2006 15:04:05")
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
	if len(cMun) != 7 || !isDigits(cMun) {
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

func formatTribNac(code string) string {
	if len(code) == 6 && isDigits(code) {
		return code[0:2] + "." + code[2:4] + "." + code[4:6]
	}
	return code
}

func formatPhone(p string) string {
	if !isDigits(p) {
		return p
	}
	if len(p) == 10 {
		return fmt.Sprintf("(%s) %s-%s", p[0:2], p[2:6], p[6:10])
	} else if len(p) == 11 {
		return fmt.Sprintf("(%s) %s-%s", p[0:2], p[2:7], p[7:11])
	}
	return p
}
