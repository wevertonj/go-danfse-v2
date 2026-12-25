package danfse

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"
)

const (
	accessKeyPrefix = "NFS"
	accessKeyChars  = 50

	// maxReceivedChars is the most characters of a received value an error
	// message repeats.
	maxReceivedChars = 40

	verificationAddress = "https://www.nfse.gov.br/ConsultaPublica/?tpc=1&chave="
)

// parseAccessKey takes the access key out of the Id of infNFSe. The Id is used
// as it came, neither trimmed nor converted to upper case: the key goes to the
// QR code, and a repaired one could be the key of another invoice.
//
// The check digit is not verified: the national layout names the algorithm but
// publishes neither its weights nor the value of each letter.
func parseAccessKey(id string) (string, error) {
	if sanitizeText(id) == "" {
		return "", errors.New("chave de acesso (infNFSe/@Id) ausente ou vazia; informe NFS seguido dos 50 caracteres da chave")
	}
	key, found := strings.CutPrefix(id, accessKeyPrefix)
	// The quoted value is sanitized, which erases a space or invisible character:
	// when that is the cause, the message has to name it instead.
	if !found {
		if strings.HasPrefix(sanitizeText(id), accessKeyPrefix) {
			return "", fmt.Errorf("chave de acesso (infNFSe/@Id) %s com espaço ou caractere invisível antes do prefixo NFS ou dentro dele; remova-o",
				quoteReceived(id))
		}
		return "", fmt.Errorf("chave de acesso (infNFSe/@Id) %s sem o prefixo NFS; informe NFS, em maiúsculas, seguido dos 50 caracteres da chave",
			quoteReceived(id))
	}
	if count := utf8.RuneCountInString(key); count != accessKeyChars {
		return "", fmt.Errorf("chave de acesso (infNFSe/@Id) %s com %d caracteres depois do prefixo NFS; informe exatamente 50",
			quoteReceived(id), count)
	}
	position := 0
	for _, char := range key {
		position++
		if !accessKeyAccepts(position, char) {
			if isBlank(char) {
				return "", fmt.Errorf("chave de acesso (infNFSe/@Id) %s com espaço ou caractere invisível na posição %d da chave; remova-o",
					quoteReceived(id), position)
			}
			return "", fmt.Errorf("chave de acesso (infNFSe/@Id) %s com o caractere da posição %d fora do formato; use algarismos de 0 a 9 e, só nas posições 10 a 23 e 46 a 49, também letras maiúsculas de A a Z",
				quoteReceived(id), position)
		}
	}
	return key, nil
}

// accessKeyAccepts reports whether char may stand at position, counted from 1.
// Letters are allowed in the taxpayer registration (10 to 23) and in the random
// code (46 to 49).
func accessKeyAccepts(position int, char rune) bool {
	if char >= '0' && char <= '9' {
		return true
	}
	allowsLetter := (position >= 10 && position <= 23) || (position >= 46 && position <= 49)
	return allowsLetter && char >= 'A' && char <= 'Z'
}

// verificationURL is the address of the public consultation of the invoice,
// printed as the QR code.
func verificationURL(key string) string {
	return verificationAddress + url.QueryEscape(key)
}

// quoteReceived prepares a value read from the XML to be repeated in an error
// message: sanitized, cut to maxReceivedChars, ellipsis included, and between
// single quotes.
func quoteReceived(value string) string {
	chars := []rune(sanitizeText(value))
	if len(chars) > maxReceivedChars {
		return "'" + string(chars[:maxReceivedChars-len(ellipsis)]) + ellipsis + "'"
	}
	return "'" + string(chars) + "'"
}
