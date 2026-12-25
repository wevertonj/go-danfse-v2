package danfse

import (
	"encoding/xml"
	"fmt"
)

// ParseXML converte o XML da NFS-e em structs para uso na renderização. A
// estrutura e os limites do documento são conferidos antes; os campos voltam como
// vieram no XML, sem conferência de valor. O campo que falta e que um leiaute
// anterior trazia com outro nome ou em outra posição recebe o valor de lá, e o
// campo antigo continua preenchido. Um decimal antigo inválido não é repassado.
func ParseXML(xmlData []byte) (*NFSe, error) {
	if err := guardXML(xmlData, invoiceDocument); err != nil {
		return nil, err
	}
	var n NFSe
	if err := xml.Unmarshal(xmlData, &n); err != nil {
		return nil, fmt.Errorf("falha ao parsear xml: %w", err)
	}
	adoptOlderNames(&n.InfNFSe)
	return &n, nil
}
