package danfse

import (
	"bytes"
	"cmp"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	nfseNamespace    = "http://www.sped.fazenda.gov.br/nfse"
	xmldsigNamespace = "http://www.w3.org/2000/09/xmldsig#"

	maxInvoiceBytes = 4 << 20
	maxElementDepth = 64

	// maxNamespaceChars is how much of a namespace takes part in the comparison
	// of names. One long declaration may apply to every element of the document,
	// so comparing it whole would cost the product of the two. Two that only
	// differ after this point count as the same.
	maxNamespaceChars = 256

	// xmlBlanks is the white space of XML, which only indents.
	xmlBlanks = " \t\r\n"

	// maxListedSiblings is how many siblings are compared one by one before
	// their names go to a map.
	maxListedSiblings = 16
)

var errOtherEncoding = errors.New("encoding other than UTF-8")

// xmlDocument describes a document guardXML accepts.
type xmlDocument struct {
	label    string // how the error messages call it, as in "XML da NFS-e"
	root     string // accepted root element, in the NFS-e namespace
	maxBytes int

	// refusedRoots has the cause of each root that is not just a wrong document.
	refusedRoots map[string]string
}

var invoiceDocument = xmlDocument{
	label:    "XML da NFS-e",
	root:     "NFSe",
	maxBytes: maxInvoiceBytes,
}

// guardXML walks the tokens of data and refuses what xml.Unmarshal would accept
// in silence: it keeps the last of the repeated elements, drops an element
// written in the middle of a value, stops reading at the end of the root and has
// no ceiling of its own. The decoder is set as the one
// of xml.Unmarshal, so both read the same document.
//
// The content of an XML signature repeats names and mixes text by design and is
// never read by this library: there only the well-formedness and the depth are checked.
func guardXML(data []byte, doc xmlDocument) error {
	if len(data) > doc.maxBytes {
		return fmt.Errorf("%s com %d bytes, acima do limite de %s; confira se o arquivo enviado é o documento certo",
			doc.label, len(data), formatByteLimit(doc.maxBytes))
	}
	if bytes.HasPrefix(data, []byte("\xFE\xFF")) || bytes.HasPrefix(data, []byte("\xFF\xFE")) {
		return encodingError(doc.label, "UTF-16")
	}

	decoder := xml.NewDecoder(bytes.NewReader(data))
	var charset string
	decoder.CharsetReader = func(name string, _ io.Reader) (io.Reader, error) {
		charset = name
		return nil, errOtherEncoding
	}

	var (
		open           []openElement
		rootSeen       bool
		signatureDepth int // depth of the open signature, 0 when outside of one
	)
	for {
		start := decoder.InputOffset()
		line, _ := decoder.InputPos()
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if errors.Is(err, errOtherEncoding) {
			return encodingError(doc.label, charset)
		}
		if err != nil {
			return malformedError(doc.label, err, open, data[start:decoder.InputOffset()], line)
		}

		switch token := token.(type) {
		case xml.Directive:
			return fmt.Errorf("%s com declaração DTD (<!DOCTYPE> ou semelhante), que o leiaute não usa; remova-a", doc.label)

		case xml.CharData:
			if start == 0 {
				token = bytes.TrimPrefix(token, []byte("\uFEFF"))
			}
			if signatureDepth > 0 || len(bytes.Trim(token, xmlBlanks)) == 0 {
				continue
			}
			if len(open) > 0 {
				raw := data[start:decoder.InputOffset()]
				blanks := len(raw) - len(bytes.TrimLeft(raw, xmlBlanks))
				parent := &open[len(open)-1]
				parent.textLine = line + bytes.Count(raw[:blanks], []byte("\n"))
				if parent.hasChild {
					return mixedError(doc.label, parent)
				}
				continue
			}
			if rootSeen {
				return fmt.Errorf("%s com texto depois do fim do elemento raiz: %s; remova-o", doc.label, quoteReceived(string(token)))
			}
			return fmt.Errorf("%s com texto antes do elemento raiz: %s; remova-o", doc.label, quoteReceived(string(token)))

		case xml.StartElement:
			if len(open) >= maxElementDepth {
				return fmt.Errorf("%s com mais de %d níveis de elementos, um dentro do outro; confira se o arquivo segue o leiaute nacional",
					doc.label, maxElementDepth)
			}
			if signatureDepth == 0 {
				if len(open) > 0 {
					parent := &open[len(open)-1]
					parent.hasChild = true
					if parent.textLine > 0 {
						return mixedError(doc.label, parent)
					}
					if !parent.addChild(token.Name) {
						return fmt.Errorf("%s com o elemento %s repetido na linha %d, dentro de %s; o leiaute aceita só um: remova o excedente",
							doc.label, quoteReceived(token.Name.Local), line, quoteReceived(parent.name))
					}
				} else if err := checkRoot(token.Name, rootSeen, doc); err != nil {
					return err
				}
				if token.Name == (xml.Name{Space: xmldsigNamespace, Local: "Signature"}) {
					signatureDepth = len(open) + 1
				} else if err := checkAttributes(token, doc.label, line); err != nil {
					return err
				}
			}
			rootSeen = true
			open = pushElement(open, token.Name.Local)

		case xml.EndElement:
			if len(open) == signatureDepth {
				signatureDepth = 0
			}
			open = open[:len(open)-1]
		}
	}
	if !rootSeen {
		return fmt.Errorf("%s vazio, sem elemento raiz; envie o documento completo", doc.label)
	}
	return nil
}

func checkRoot(name xml.Name, rootSeen bool, doc xmlDocument) error {
	if rootSeen {
		return fmt.Errorf("%s com um segundo elemento raiz, %s; envie um documento por arquivo", doc.label, quoteReceived(name.Local))
	}
	if cause, refused := doc.refusedRoots[name.Local]; refused {
		return fmt.Errorf("%s %s", doc.label, cause)
	}
	if name.Local != doc.root {
		return fmt.Errorf("%s com o elemento raiz %s; o esperado é %s: confira se o arquivo enviado é o documento certo",
			doc.label, quoteReceived(name.Local), doc.root)
	}
	if name.Space == "" {
		return fmt.Errorf("%s com o elemento raiz %s sem namespace; declare xmlns=\"%s\"", doc.label, name.Local, nfseNamespace)
	}
	if name.Space != nfseNamespace {
		return fmt.Errorf("%s com o elemento raiz %s no namespace %s; o esperado é %s",
			doc.label, name.Local, quoteReceived(name.Space), nfseNamespace)
	}
	return nil
}

// checkAttributes refuses the Id written with a prefix because xml.Unmarshal
// looks at the local name alone: to it a:Id and even xmlns:Id are the Id, and the
// last one wins. A prefix declared with an empty namespace, which XML does not
// allow, would hide the prefix of the names that use it.
func checkAttributes(element xml.StartElement, label string, line int) error {
	for _, attr := range element.Attr {
		if attr.Name.Space == "xmlns" && attr.Value == "" {
			return fmt.Errorf("%s com o prefixo %s declarado com namespace vazio no elemento %s, na linha %d; informe o namespace dele ou remova o prefixo",
				label, quoteReceived(attr.Name.Local), quoteReceived(element.Name.Local), line)
		}
		if attr.Name.Local == "Id" && attr.Name.Space != "" {
			return fmt.Errorf("%s com o atributo Id do elemento %s escrito com prefixo na linha %d; informe Id sem prefixo",
				label, quoteReceived(element.Name.Local), line)
		}
	}
	if len(element.Attr) < 2 {
		return nil
	}
	names := make([]xml.Name, len(element.Attr))
	for i, attr := range element.Attr {
		names[i] = comparableName(attr.Name)
	}
	slices.SortFunc(names, func(a, b xml.Name) int {
		return cmp.Or(cmp.Compare(a.Local, b.Local), cmp.Compare(a.Space, b.Space))
	})
	for i, name := range names[1:] {
		if name == names[i] {
			return fmt.Errorf("%s com o atributo %s repetido no elemento %s, na linha %d; deixe só um",
				label, quoteReceived(name.Local), quoteReceived(element.Name.Local), line)
		}
	}
	return nil
}

func comparableName(name xml.Name) xml.Name {
	name.Space = name.Space[:min(len(name.Space), maxNamespaceChars)]
	return name
}

// openElement is what an element not yet closed has had so far. The names of its
// children start in a list, which avoids a map per element, and go on in a map,
// which keeps wide elements linear.
type openElement struct {
	name     string
	textLine int // line of the last text other than white space, 0 when none
	hasChild bool
	listed   []xml.Name
	mapped   map[xml.Name]struct{}
}

// pushElement opens an element, reusing only the list of the last one closed at
// the same depth. The map is dropped, so that a wide element does not hold its
// memory after it ends.
func pushElement(open []openElement, name string) []openElement {
	if len(open) == cap(open) {
		return append(open, openElement{name: name})
	}
	open = open[:len(open)+1]
	last := &open[len(open)-1]
	*last = openElement{name: name, listed: last.listed[:0]}
	return open
}

// addChild records a child and reports false when it repeats one that may not
// repeat.
func (e *openElement) addChild(name xml.Name) bool {
	if isRepeatable(name) {
		return true
	}
	name = comparableName(name)
	if slices.Contains(e.listed, name) {
		return false
	}
	if len(e.listed) < maxListedSiblings {
		e.listed = append(e.listed, name)
		return true
	}
	if _, repeated := e.mapped[name]; repeated {
		return false
	}
	if e.mapped == nil {
		e.mapped = make(map[xml.Name]struct{})
	}
	e.mapped[name] = struct{}{}
	return true
}

// isRepeatable reports the elements the national layout declares as lists.
func isRepeatable(name xml.Name) bool {
	if name.Space != nfseNamespace {
		return false
	}
	switch name.Local {
	case "xItemPed", "refNFSe", "gUnidImob", "gCobranca", "gDetCobranca", "gDesconto",
		"docAjusteBC", "docDedRed", "bensMoveis", "gAjusteBCLocImoveis":
		return true
	default:
		return false
	}
}

func encodingError(label, encoding string) error {
	return fmt.Errorf("%s no encoding %s; regrave o arquivo em UTF-8", label, quoteReceived(encoding))
}

func mixedError(label string, element *openElement) error {
	return fmt.Errorf("%s com texto na linha %d misturado aos elementos filhos de %s; deixe só o texto ou só os elementos",
		label, element.textLine, quoteReceived(element.name))
}

// malformedError translates the errors of the decoder, whose texts are in
// English and repeat received names whole. The decoder tells its causes apart
// only by the text, so one it words differently gets the general message. The
// refused token is raw, which starts at line start.
func malformedError(label string, err error, open []openElement, raw []byte, start int) error {
	var syntax *xml.SyntaxError
	if !errors.As(err, &syntax) {
		// With the encoding handled apart, the declared version is the only other
		// thing the decoder refuses.
		return fmt.Errorf("%s declara uma versão de XML diferente de 1.0; regrave o arquivo em XML 1.0", label)
	}
	message, line := syntax.Msg, syntax.Line
	if entity, found := strings.CutPrefix(message, "invalid character entity "); found {
		if strings.HasSuffix(entity, " (no semicolon)") {
			return fmt.Errorf("%s com o caractere & solto na linha %d; escreva &amp; no lugar dele", label, line)
		}
		return fmt.Errorf("%s com a entidade %s, que o XML não define, na linha %d; escreva o próprio caractere no lugar dela",
			label, quoteReceived(entity), line)
	}
	if code, found := strings.CutPrefix(message, "illegal character code "); found {
		return fmt.Errorf("%s com o caractere %s, proibido em XML, na linha %d; remova-o", label, quoteReceived(code), invalidCharacterLine(raw, start, line))
	}
	switch {
	case message == "expected element name after <",
		strings.HasPrefix(message, "invalid XML name") && len(raw) > 1 && raw[1] >= '0' && raw[1] <= '9':
		return fmt.Errorf("%s com o caractere < solto na linha %d; escreva &lt; no lugar dele", label, line)
	case message == "unescaped < inside quoted string":
		return fmt.Errorf("%s com o caractere < dentro do valor de um atributo na linha %d; escreva &lt; no lugar dele", label, line)
	case strings.HasPrefix(message, "unquoted or missing attribute value"):
		return fmt.Errorf("%s com um atributo sem aspas na linha %d; ponha o valor entre aspas", label, line)
	case strings.HasPrefix(message, "unescaped ]]>"):
		return fmt.Errorf("%s com a sequência ]]> solta no texto na linha %d; escreva ]]&gt; no lugar dela", label, line)
	case strings.HasPrefix(message, "element <") && len(open) > 0:
		return fmt.Errorf("%s com o elemento %s fechado por outra tag na linha %d; feche-o com o mesmo nome e prefixo",
			label, quoteReceived(open[len(open)-1].name), line)
	case strings.HasPrefix(message, "unexpected end element"):
		return fmt.Errorf("%s com tag de fechamento sem a de abertura na linha %d; remova-a", label, line)
	case strings.HasPrefix(message, "unexpected EOF"):
		return fmt.Errorf("%s termina na linha %d com elemento ou marcação sem fechar; envie o documento completo", label, line)
	case message == "invalid UTF-8":
		return fmt.Errorf("%s com bytes que não são UTF-8 na linha %d; regrave o arquivo em UTF-8", label, invalidCharacterLine(raw, start, line))
	default:
		return fmt.Errorf("%s malformado na linha %d; corrija a marcação e envie de novo", label, line)
	}
}

// invalidCharacterLine finds the line of the first character of raw that XML does
// not allow, written as it is or as a reference. The decoder only checks a text
// after reading it whole, so the line it tells, used here as the fallback, is the
// one where the text ends.
func invalidCharacterLine(raw []byte, line, fallback int) int {
	references := !bytes.HasPrefix(raw, []byte("<![CDATA["))
	for i := 0; i < len(raw); {
		char, size := utf8.DecodeRune(raw[i:])
		if char == utf8.RuneError && size == 1 {
			return line
		}
		if references && char == '&' {
			char = referencedCharacter(raw[i:])
		} else if char == '\n' {
			line++
		}
		if char < ' ' && char != '\t' && char != '\n' && char != '\r' || char == 0xFFFE || char == 0xFFFF {
			return line
		}
		i += size
	}
	return fallback
}

// referencedCharacter reads the numeric reference text starts with. Anything else
// comes back as '&', which is allowed.
func referencedCharacter(text []byte) rune {
	reference, _, _ := bytes.Cut(text, []byte(";"))
	digits, numeric := bytes.CutPrefix(reference, []byte("&#"))
	if !numeric {
		return '&'
	}
	base := 10
	if hexadecimal, found := bytes.CutPrefix(digits, []byte("x")); found {
		digits, base = hexadecimal, 16
	}
	code, err := strconv.ParseInt(string(digits), base, 32)
	if err != nil {
		return '&'
	}
	return rune(code)
}

func formatByteLimit(limit int) string {
	if limit%(1<<20) == 0 {
		return fmt.Sprintf("%d MiB", limit>>20)
	}
	return fmt.Sprintf("%d KiB", limit>>10)
}
