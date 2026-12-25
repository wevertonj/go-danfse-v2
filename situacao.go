package danfse

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/signintech/gopdf"
)

// Situação da NFS-e: marca d'água do item 2.5 da NT 008/2026 v1.02 e os três
// campos do bloco EMITENTE / SITUAÇÃO / FINALIDADE (tabela 2.4.5).
//
// A NT manda carimbar "CANCELADA" (item 2.5.1) ou "SUBSTITUÍDA" (item 2.5.2) no
// DANFSe, mas o XML da NFS-e não carrega essa informação:
//
//   - o cStat de infNFSe é o código de situação da EMISSÃO (100 gerada, 102
//     decisão judicial/administrativa, 103 avulsa, 107 MEI) e não muda depois
//     que a nota é gerada — nenhum de seus valores significa cancelada;
//   - o chSubstda de infDPS/subst fica na NFS-e SUBSTITUTA, apontando para a
//     substituída. Usá-lo como gatilho carimbaria a nota errada; seu destino é o
//     campo de informações complementares (nota 7 do item 2.4.5).
//
// Cancelamento e substituição são documentos de EVENTO à parte (esquemas
// evento_v1.01.xsd e pedRegEvento_v1.01.xsd do padrão nacional), por isso o
// Render recebe os eventos vinculados à nota como parâmetro variádico.

const (
	maxEvents     = 100
	maxEventBytes = 256 << 10
)

// eventRequest is what the watermark needs from the request (infPedReg) of an
// event. The reason and the key of the replacing invoice are not printed.
type eventRequest struct {
	found bool     // whether the document has the group infPedReg
	key   *string  // chNFSe as it came, nil when absent
	types []string // elements that name the event type; the layout takes one
}

// situacao é o que os eventos vinculados dizem sobre a NFS-e. A ordem dos
// valores é a precedência entre os carimbos.
type situacao int

const (
	situacaoNormal situacao = iota
	situacaoCancelada
	situacaoSubstituida
)

// marcaDagua devolve o texto do carimbo do item 2.5 — vazio quando não há o que
// carimbar.
func (s situacao) marcaDagua() string {
	switch s {
	case situacaoCancelada:
		return "CANCELADA"
	case situacaoSubstituida:
		return "SUBSTITUÍDA"
	default:
		return ""
	}
}

// situacaoDosEventos resolve a situação da NFS-e de chave chave a partir dos
// documentos de evento recebidos. Evento que a biblioteca não reconhece por
// inteiro ou de outra nota é erro, e não descarte silencioso: um DANFSe impresso
// sem o carimbo de cancelada circula como se a nota ainda valesse.
func situacaoDosEventos(chave string, eventos [][]byte) (situacao, error) {
	if len(eventos) > maxEvents {
		return situacaoNormal, fmt.Errorf("%d eventos para uma só NFS-e, acima do limite de %d; envie só os que cancelam ou substituem a nota",
			len(eventos), maxEvents)
	}
	s := situacaoNormal
	for i, raw := range eventos {
		status, err := readEvent(raw, fmt.Sprintf("XML do evento %d", i+1), chave)
		if err != nil {
			return situacaoNormal, err
		}
		// O cancelamento por substituição é ele próprio um cancelamento; entre os
		// dois carimbos prevalece o que descreve o destino da nota, que é o maior.
		s = max(s, status)
	}
	return s, nil
}

// readEvent returns what one event says about the invoice of key invoiceKey.
func readEvent(raw []byte, label, invoiceKey string) (situacao, error) {
	document := xmlDocument{label: label, roots: []string{"evento", "pedRegEvento"}, maxBytes: maxEventBytes}
	if err := guardXML(raw, document); err != nil {
		return situacaoNormal, err
	}
	request, err := readEventRequest(raw, label)
	if err != nil {
		return situacaoNormal, err
	}
	if !request.found {
		return situacaoNormal, fmt.Errorf("%s sem o grupo infPedReg, que traz a chave da NFS-e e o tipo do evento; envie o documento completo", label)
	}
	if err := checkEventKey(request.key, label, invoiceKey); err != nil {
		return situacaoNormal, err
	}

	switch len(request.types) {
	case 0:
		return situacaoNormal, fmt.Errorf("%s sem o tipo do evento (e101101, por exemplo) em infPedReg; envie o documento completo", label)
	case 1:
		status, known := eventStatus(request.types[0])
		if !known {
			return situacaoNormal, fmt.Errorf("%s do tipo %s, que esta versão da biblioteca não conhece; atualize a biblioteca",
				label, quoteReceived(request.types[0]))
		}
		return status, nil
	default:
		return situacaoNormal, fmt.Errorf("%s com mais de um tipo de evento, %s e %s, no mesmo infPedReg; o leiaute aceita só um: envie um documento por evento",
			label, quoteReceived(request.types[0]), quoteReceived(request.types[1]))
	}
}

// readEventRequest walks a document guardXML has accepted. Every element from
// the root down to infPedReg has to be one the layout puts there, in its
// namespace: what is not recognized could be what cancels the invoice.
func readEventRequest(raw []byte, label string) (eventRequest, error) {
	var request eventRequest
	var open []string // groups from the root to the current one
	decoder := xml.NewDecoder(bytes.NewReader(raw))
	for {
		line, _ := decoder.InputPos()
		token, err := decoder.Token()
		if err == io.EOF {
			return request, nil
		}
		if err != nil {
			return request, fmt.Errorf("%s: falha ao ler: %w", label, err)
		}
		if _, ends := token.(xml.EndElement); ends {
			open = open[:len(open)-1]
			continue
		}
		element, starts := token.(xml.StartElement)
		if !starts {
			continue
		}

		name := element.Name.Local
		if len(open) == 0 {
			open = append(open, name)
			continue
		}
		group := open[len(open)-1]
		isType := group == "infPedReg" && isEventType(name)
		if !isType && !slices.Contains(eventChildren(group), name) {
			return request, fmt.Errorf("%s com o elemento %s na linha %d, dentro de %s, onde esta versão da biblioteca não o reconhece; confira o documento e, se o leiaute dele for mais novo, atualize a biblioteca",
				label, quoteReceived(name), line, group)
		}
		if err := checkEventNamespace(element.Name, label, line); err != nil {
			return request, err
		}

		switch {
		case isType:
			request.types = append(request.types, name)
			err = decoder.Skip()
		case name == "chNFSe":
			request.key = new(string)
			err = decoder.DecodeElement(request.key, &element)
		case eventChildren(name) != nil:
			request.found = request.found || name == "infPedReg"
			open = append(open, name)
		default:
			err = decoder.Skip()
		}
		if err != nil {
			return request, fmt.Errorf("%s: falha ao ler: %w", label, err)
		}
	}
}

// eventChildren lists the elements the national layout puts in each group on the
// way to the request, apart from the event types. It is nil for the elements
// whose content is not read.
func eventChildren(group string) []string {
	switch group {
	case "evento":
		return []string{"infEvento", "Signature"}
	case "infEvento":
		return []string{"verAplic", "ambGer", "nSeqEvento", "dhProc", "nDFSe", "emitRepres", "pedRegEvento"}
	case "pedRegEvento":
		return []string{"infPedReg", "Signature"}
	case "infPedReg":
		// Some published schemas have nPedRegEvento here; the ones of the current layout do not.
		return []string{"tpAmb", "verAplic", "dhEvento", "CNPJAutor", "CPFAutor", "chNFSe", "nPedRegEvento"}
	default:
		return nil
	}
}

func checkEventNamespace(name xml.Name, label string, line int) error {
	expected := nfseNamespace
	if name.Local == "Signature" {
		expected = xmldsigNamespace
	}
	switch name.Space {
	case expected:
		return nil
	case "":
		return fmt.Errorf("%s com o elemento %s sem namespace na linha %d; o esperado é %s", label, quoteReceived(name.Local), line, expected)
	default:
		return fmt.Errorf("%s com o elemento %s no namespace %s na linha %d; o esperado é %s",
			label, quoteReceived(name.Local), quoteReceived(name.Space), line, expected)
	}
}

// checkEventKey refuses an event that does not name the invoice of key
// invoiceKey. The key is compared as it came, apart from the prefix of the Id.
func checkEventKey(received *string, label, invoiceKey string) error {
	if received == nil {
		return fmt.Errorf("%s sem a chave de acesso da NFS-e (chNFSe) em infPedReg; envie o documento completo", label)
	}
	if sanitizeText(*received) == "" {
		return fmt.Errorf("%s com a chave de acesso da NFS-e (chNFSe) em branco; informe os 50 caracteres da chave", label)
	}
	key := strings.TrimPrefix(*received, accessKeyPrefix)
	if key == invoiceKey {
		return nil
	}
	if strings.ContainsFunc(*received, isBlank) {
		return fmt.Errorf("%s com espaço ou caractere invisível na chave de acesso (chNFSe) %s; remova-o", label, quoteReceived(*received))
	}
	if count := utf8.RuneCountInString(key); count != accessKeyChars {
		return fmt.Errorf("%s com a chave de acesso (chNFSe) %s com %d caracteres; informe exatamente %d",
			label, quoteReceived(key), count, accessKeyChars)
	}
	// The quoted key is cut, and two keys of the same issuer may only differ
	// after the cut: the position tells them apart.
	position := 1
	for _, char := range key {
		if char != rune(invoiceKey[position-1]) {
			break
		}
		position++
	}
	return fmt.Errorf("%s com a chave de acesso (chNFSe) %s, de outra NFS-e: difere da chave desta nota a partir da posição %d; envie só os eventos desta nota",
		label, quoteReceived(key), position)
}

// isEventType reports the names the national layout gives to the event types,
// "e" and six digits, whether or not this version knows the type.
func isEventType(name string) bool {
	digits, found := strings.CutPrefix(name, "e")
	return found && len(digits) == 6 && strings.Trim(digits, "0123456789") == ""
}

// eventStatus returns what an event type does to the invoice and whether the
// type is known. The neutral ones are listed so that a new type, which could be
// one more cancellation, is not taken for neutral.
func eventStatus(eventType string) (status situacao, known bool) {
	switch eventType {
	case "e101101", // Cancelamento
		"e105104", // Cancelamento deferido por análise fiscal
		"e305101": // Cancelamento por ofício
		return situacaoCancelada, true
	case "e105102": // Cancelamento por substituição
		return situacaoSubstituida, true
	case "e101103", // Solicitação de análise fiscal para cancelamento
		"e105105",                                  // Cancelamento indeferido por análise fiscal
		"e202201", "e203202", "e204203", "e205204", // Confirmação do prestador, tomador, intermediário e tácita
		"e202205", "e203206", "e204207", // Rejeição do prestador, tomador e intermediário
		"e205208",            // Anulação da rejeição
		"e305102", "e305103": // Bloqueio e desbloqueio por ofício
		return situacaoNormal, true
	default:
		return situacaoNormal, false
	}
}

// Marca d'água de NFS-e cancelada ou substituída, na forma do item 2.5 da NT
// 008/2026 v1.02: "disposta na diagonal, impressa em formato normal, com
// tamanho mínimo de cinquenta (50) pontos, fonte Arial e em cinza (K35)".
const (
	// marcaDaguaAngulo é a diagonal ascendente dos modelos dos itens 2.5.1/2.5.2.
	marcaDaguaAngulo = 45.0

	// marcaDaguaMinPt é o corpo mínimo que a NT fixa.
	marcaDaguaMinPt = 50.0

	// marcaDaguaOcupacao é a fração da diagonal útil que o carimbo ocupa; a NT
	// dá só o piso de corpo, e o modelo mostra o texto atravessando a página.
	marcaDaguaOcupacao = 0.75

	// marcaDaguaK é o cinza K35 (CMYK 0/0/0/35) prescrito pela NT.
	marcaDaguaK = 35

	// marcaDaguaCentroFonte desce o topo da célula até o meio das maiúsculas
	// cair no centro da página: ascendente (~0,90 do corpo) menos metade da
	// altura de maiúscula (~0,72/2).
	marcaDaguaCentroFonte = 0.54
)

// drawMarcaDagua carimba texto na diagonal da página. Chamada antes de qualquer
// conteúdo: no modelo da NT os campos e os fundos cinza são impressos POR CIMA
// do carimbo, que assim identifica a nota sem esconder dado nenhum.
func drawMarcaDagua(pdf *gopdf.GoPdf, texto string) error {
	if texto == "" {
		return nil
	}

	// Corda de 45° que cabe na área útil: a largura (20,70 cm) é o lado curto,
	// então é ela que limita o comprimento do carimbo.
	diagonal := cmToPt(20.70) * math.Sqrt2

	if err := pdf.SetFont("LiberationSans", "", marcaDaguaMinPt); err != nil {
		return fmt.Errorf("pdf: marca d'água: %w", err)
	}
	base, err := pdf.MeasureTextWidth(texto)
	if err != nil {
		return fmt.Errorf("pdf: marca d'água: %w", err)
	}
	corpo := float64(marcaDaguaMinPt)
	if base > 0 {
		// Escala pela largura medida para que "CANCELADA" e "SUBSTITUÍDA"
		// atravessem a mesma extensão, nunca abaixo do piso da NT.
		if escalado := marcaDaguaMinPt * marcaDaguaOcupacao * diagonal / base; escalado > corpo {
			corpo = escalado
		}
	}
	if err := pdf.SetFont("LiberationSans", "", corpo); err != nil {
		return fmt.Errorf("pdf: marca d'água: %w", err)
	}
	largura, err := pdf.MeasureTextWidth(texto)
	if err != nil {
		return fmt.Errorf("pdf: marca d'água: %w", err)
	}

	cx, cy := cmToPt(0.15+20.70/2), cmToPt(0.15+29.40/2)
	pdf.SetTextColorCMYK(0, 0, 0, marcaDaguaK)
	pdf.Rotate(marcaDaguaAngulo, cx, cy)
	pdf.SetXY(cx-largura/2, cy-corpo*marcaDaguaCentroFonte)
	pdf.Cell(nil, texto)
	pdf.RotateReset()
	pdf.SetTextColor(0, 0, 0)
	return nil
}

// formatTpEmit descreve o emitente da DPS (NFSe/infNFSe/DPS/infDPS/tpEmit).
//
// A tabela 2.4.5 da NT manda usar a descrição da opção do leiaute, e os exemplos
// dela não trazem o código junto ("Ex.: Prestador."). Daí a diferença para
// formatOpSimpNac e vizinhos, que prefixam o código. Código fora do leiaute sai
// cru — melhor um número rastreável que uma descrição inventada.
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

// formatCStat descreve a situação da NFS-e (NFSe/infNFSe/cStat) com as opções do
// ANEXO_I-SEFIN_ADN-DPS_NFSe v1.01. O leiaute v1.00.02 ainda listava
// "101 - NFS-e de Substituição Gerada"; a versão vigente removeu o código, então
// ele não é descrito aqui.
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

// formatFinNFSe descreve a finalidade da emissão
// (NFSe/infNFSe/DPS/infDPS/IBSCBS/finNFSe). O leiaute vigente prevê uma opção só.
func formatFinNFSe(code string) string {
	switch code {
	case "0":
		return "NFS-e regular"
	default:
		return code
	}
}
