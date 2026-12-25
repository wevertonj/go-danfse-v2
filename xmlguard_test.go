package danfse

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	guardOpen  = `<NFSe xmlns="http://www.sped.fazenda.gov.br/nfse">`
	guardClose = `</NFSe>`
)

func readFixture(t *testing.T, name string) string {
	t.Helper()
	content, err := os.ReadFile("testdata/" + name)
	require.NoError(t, err)
	return string(content)
}

// changed replaces the first old of the fixture and fails when there is none.
func changed(t *testing.T, content, old, replacement string) string {
	t.Helper()
	result := strings.Replace(content, old, replacement, 1)
	require.NotEqual(t, content, result, "the mutation did not match")
	return result
}

// between returns the first stretch of content from start to end, both included.
func between(t *testing.T, content, start, end string) string {
	t.Helper()
	from := strings.Index(content, start)
	require.GreaterOrEqual(t, from, 0)
	size := strings.Index(content[from:], end)
	require.GreaterOrEqual(t, size, 0)
	return content[from : from+size+len(end)]
}

// assertRefused checks that ParseXML and Render refuse document for the cause.
func assertRefused(t *testing.T, document, cause string) {
	t.Helper()
	nfse, err := ParseXML([]byte(document))
	require.EqualError(t, err, cause)
	assert.Nil(t, nfse)

	pdf, err := NewDanfseRenderer().Render([]byte(document))
	require.EqualError(t, err, "pdf: "+cause)
	assert.Nil(t, pdf)
}

func assertAccepted(t *testing.T, document string) {
	t.Helper()
	_, err := NewDanfseRenderer().Render([]byte(document))
	require.NoError(t, err)
}

func repeatedError(name string, line int, parent string) string {
	return fmt.Sprintf("XML da NFS-e com o elemento '%s' repetido na linha %d, dentro de '%s'; o leiaute aceita só um: remova o excedente", name, line, parent)
}

// lineOf returns the line of the last occurrence of text in document.
func lineOf(t *testing.T, document, text string) int {
	t.Helper()
	at := strings.LastIndex(document, text)
	require.GreaterOrEqual(t, at, 0)
	return 1 + strings.Count(document[:at], "\n")
}

func TestGuardXML_Repeated(t *testing.T) {
	t.Parallel()
	mock := readFixture(t, "mock_danfse.xml")
	dps := between(t, mock, "<DPS ", "</DPS>")
	emit := between(t, mock, "<emit>", "</emit>")

	for _, tc := range []struct{ name, document, element, tag, parent string }{
		{"infNFSe", changed(t, mock, "</NFSe>", "<infNFSe><valores><vLiq>999999.99</vLiq></valores></infNFSe></NFSe>"), "infNFSe", "<infNFSe>", "NFSe"},
		{"DPS", changed(t, mock, dps, dps+dps), "DPS", "<DPS ", "infNFSe"},
		{"valores", changed(t, mock, "<DPS ", "<valores><vLiq>1.00</vLiq></valores><DPS "), "valores", "<valores><vLiq>1.00", "infNFSe"},
		{"emit", changed(t, mock, emit, emit+emit), "emit", "<emit>", "infNFSe"},
		{"an element unknown to the library", changed(t, mock, "<emit>", "<novo/><novo/><emit>"), "novo", "<novo/>", "infNFSe"},
		{"an element that comes back after others", changed(t, mock, "</infNFSe>", "<nNFSe>1</nNFSe></infNFSe>"), "nNFSe", "<nNFSe>1<", "infNFSe"},
		{"an element written with a prefix", changed(t, mock, "</NFSe>", `<n:infNFSe xmlns:n="http://www.sped.fazenda.gov.br/nfse"/></NFSe>`), "infNFSe", "<n:infNFSe", "NFSe"},
		{"an element of another namespace", changed(t, mock, "</infNFSe>", `<x:a xmlns:x="urn:x"/><y:a xmlns:y="urn:x"/></infNFSe>`), "a", "<y:a", "infNFSe"},
		{"a list name in another namespace", changed(t, mock, "</infNFSe>", `<bensMoveis xmlns="urn:x"/><bensMoveis xmlns="urn:x"/></infNFSe>`), "bensMoveis", "<bensMoveis", "infNFSe"},
		{"the signature itself", changed(t, mock, "</NFSe>", strings.Repeat(`<Signature xmlns="http://www.w3.org/2000/09/xmldsig#"/>`, 2)+"</NFSe>"), "Signature", "<Signature", "NFSe"},
		{"infNFSe inside a Signature that is not of XML-DSig", changed(t, mock, "</NFSe>", "<Signature><infNFSe/><infNFSe/></Signature></NFSe>"), "infNFSe", "<infNFSe/>", "Signature"},
		{"infNFSe after the signature", changed(t, mock, "</NFSe>", `<Signature xmlns="http://www.w3.org/2000/09/xmldsig#"><a/></Signature><infNFSe/></NFSe>`), "infNFSe", "<infNFSe/>", "NFSe"},
	} {
		t.Run("should refuse repeated "+tc.name+" (C7, C10)", func(t *testing.T) {
			t.Parallel()
			assertRefused(t, tc.document, repeatedError(tc.element, lineOf(t, tc.document, tc.tag), tc.parent))
		})
	}

	t.Run("should refuse a repeat among any number of siblings (C7)", func(t *testing.T) {
		t.Parallel()
		for _, siblings := range []int{1, 15, 16, 17, 18, 40} {
			var names strings.Builder
			for i := range siblings {
				fmt.Fprintf(&names, "<e%d/>", i)
			}
			assert.NoError(t, guardXML([]byte(guardOpen+names.String()+guardClose), invoiceDocument))
			for _, repeated := range []int{0, siblings - 1} {
				document := fmt.Sprintf("%s%s<e%d/>%s", guardOpen, names.String(), repeated, guardClose)
				assert.EqualError(t, guardXML([]byte(document), invoiceDocument), repeatedError(fmt.Sprintf("e%d", repeated), 1, "NFSe"))
			}
		}
	})

	t.Run("should tell the line and the parent of the repeated element (C10)", func(t *testing.T) {
		t.Parallel()
		document := guardOpen + "\n<a>\n<b/>\n</a>\n<c>\n<b/>\n<b\n x=''/></c>" + guardClose
		assertRefused(t, document, "XML da NFS-e com o elemento 'b' repetido na linha 7, dentro de 'c'; o leiaute aceita só um: remova o excedente")
	})

	t.Run("should accept the same names under two wide parents in a row (C7)", func(t *testing.T) {
		t.Parallel()
		var children strings.Builder
		for i := range 40 {
			fmt.Fprintf(&children, "<e%d/>", i)
		}
		document := guardOpen + "<a>" + children.String() + "</a><b>" + children.String() + "</b>" + guardClose
		assert.NoError(t, guardXML([]byte(document), invoiceDocument))
	})

	t.Run("should accept the lists of the layout (C7)", func(t *testing.T) {
		t.Parallel()
		for _, name := range []string{"xItemPed", "refNFSe", "gUnidImob", "gCobranca", "gDetCobranca",
			"gDesconto", "docAjusteBC", "docDedRed", "bensMoveis", "gAjusteBCLocImoveis"} {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				assertAccepted(t, changed(t, mock, "</serv>", "<lista>"+strings.Repeat("<"+name+"/>", 3)+"</lista></serv>"))
			})
		}
	})

	t.Run("should accept the same name under different parents (C7)", func(t *testing.T) {
		t.Parallel()
		document := guardOpen + strings.Repeat("<bensMoveis><a/><b/></bensMoveis>", 3) + guardClose
		assert.NoError(t, guardXML([]byte(document), invoiceDocument))
	})

	t.Run("should accept the same name in different namespaces (C7)", func(t *testing.T) {
		t.Parallel()
		document := guardOpen + `<a/><a xmlns="urn:x"/><a xmlns="urn:y"/>` + guardClose
		assert.NoError(t, guardXML([]byte(document), invoiceDocument))
	})

	t.Run("should ignore repeated names inside the signatures (C7)", func(t *testing.T) {
		t.Parallel()
		signature := `<ds:Signature xmlns:ds="http://www.w3.org/2000/09/xmldsig#"><ds:Reference/><ds:Reference/>` +
			`<ds:KeyInfo><ds:X509Data><ds:X509Certificate/><ds:X509Certificate/></ds:X509Data></ds:KeyInfo></ds:Signature>`
		document := changed(t, mock, "</DPS>", signature+"</DPS>")
		assertAccepted(t, changed(t, document, "</NFSe>", signature+"</NFSe>"))
	})
}

func TestGuardXML_Attributes(t *testing.T) {
	t.Parallel()
	mock := readFixture(t, "mock_danfse.xml")
	const id = `<infNFSe Id="NFS355030826048BJSEBRKWX5Z541700000000000459123847291"`

	const prefixedID = "XML da NFS-e com o atributo Id do elemento 'infNFSe' escrito com prefixo na linha 3; informe Id sem prefixo"
	for _, tc := range []struct{ name, attributes, cause string }{
		{"a repeated Id", `Id="NFS1"`, "XML da NFS-e com o atributo 'Id' repetido no elemento 'infNFSe', na linha 3; deixe só um"},
		{"an Id in another namespace", `xmlns:x="urn:x" x:Id="NFS1"`, prefixedID},
		{"a prefix called Id", `xmlns:Id="NFS1"`, prefixedID},
		{"another repeated attribute", `versao="1" b="" versao="2"`, "XML da NFS-e com o atributo 'versao' repetido no elemento 'infNFSe', na linha 3; deixe só um"},
		{"an attribute repeated under two prefixes", `xmlns:x="urn:x" xmlns:y="urn:x" xmlns:z="urn:z" x:a="1" z:a="" a="" y:a="2"`, "XML da NFS-e com o atributo 'a' repetido no elemento 'infNFSe', na linha 3; deixe só um"},
	} {
		t.Run("should refuse "+tc.name+" (C7, C10)", func(t *testing.T) {
			t.Parallel()
			assertRefused(t, changed(t, mock, id, id+" "+tc.attributes), tc.cause)
		})
	}

	const emptyPrefix = "XML da NFS-e com o prefixo '%s' declarado com namespace vazio no elemento '%s', na linha %d; informe o namespace dele ou remova o prefixo"
	t.Run("should refuse an Id under a prefix declared empty (C7, C10)", func(t *testing.T) {
		t.Parallel()
		prefixed := strings.Replace(id, "Id=", `xmlns:a="" a:Id=`, 1)
		assertRefused(t, changed(t, mock, id, prefixed), fmt.Sprintf(emptyPrefix, "a", "infNFSe", 3))
	})

	t.Run("should refuse a prefix declared empty in an ancestor (C7, C10)", func(t *testing.T) {
		t.Parallel()
		document := changed(t, mock, id, strings.Replace(id, "Id=", "a:Id=", 1))
		document = changed(t, document, "<NFSe ", `<NFSe xmlns:a="" `)
		assertRefused(t, document, fmt.Sprintf(emptyPrefix, "a", "NFSe", 2))
	})

	t.Run("should accept an empty default namespace and an empty prefix inside the signatures (C7)", func(t *testing.T) {
		t.Parallel()
		document := guardOpen + `<a xmlns=""/><Signature xmlns="http://www.w3.org/2000/09/xmldsig#"><b xmlns:c=""/></Signature>` + guardClose
		assert.NoError(t, guardXML([]byte(document), invoiceDocument))
	})

	t.Run("should accept the same local name in different namespaces (C7)", func(t *testing.T) {
		t.Parallel()
		assertAccepted(t, changed(t, mock, id, id+` versao="1" xmlns:versao="urn:x" versao:versao="1"`))
	})
}

func TestGuardXML_MixedContent(t *testing.T) {
	t.Parallel()
	mock := readFixture(t, "mock_danfse.xml")
	const value = "<vLiq>14500.50</vLiq>"
	mixed := func(line int, element string) string {
		return fmt.Sprintf("XML da NFS-e com texto na linha %d misturado aos elementos filhos de '%s'; deixe só o texto ou só os elementos", line, element)
	}

	for name, content := range map[string]string{
		"on both sides of a child":           "14<x>500</x>.50",
		"before a child":                     "14<x/>",
		"after a child":                      "<x/>14",
		"between children":                   "<x/>14<y/>",
		"after a list":                       "<bensMoveis/><bensMoveis/>14",
		"apart from the child":               "14<!-- a --> <x/>",
		"after a comment":                    "<x/> <!-- a -->14",
		"in a CDATA section":                 "<x/><![CDATA[14]]>",
		"written as an entity":               "<x/>&#49;",
		"made of a space that is not of XML": "<x/>\u00a0",
		"beside a signature":                 `<Signature xmlns="http://www.w3.org/2000/09/xmldsig#">a</Signature>14`,
	} {
		t.Run("should refuse text "+name+" (C7, C10)", func(t *testing.T) {
			t.Parallel()
			document := changed(t, mock, value, "<vLiq>"+content+"</vLiq>")
			assertRefused(t, document, mixed(lineOf(t, mock, value), "vLiq"))
		})
	}

	t.Run("should tell the line of the text and not of the child (C10)", func(t *testing.T) {
		t.Parallel()
		assertRefused(t, guardOpen+"\n<a>\n\n x\n<b/></a>"+guardClose, mixed(4, "a"))
		assertRefused(t, guardOpen+"\n<a>\n<b/>\r\n\n x\n\n</a>"+guardClose, mixed(5, "a"))
	})

	for name, content := range map[string]string{
		"indentation around the children":     "<a>\r\n\t <b/>\n <c/> \n</a>",
		"a value split by a comment":          "<a>14<!-- x -->500<![CDATA[.5]]>&#48;</a>",
		"a value beside an indented group":    "<a>14</a><b> <c/> </b><d>14</d><e><f/></e><g>14</g>",
		"mixed content inside the signatures": `<Signature xmlns="http://www.w3.org/2000/09/xmldsig#">a<b>c<d/>e</b>f</Signature><a/>`,
	} {
		t.Run("should accept "+name+" (C7)", func(t *testing.T) {
			t.Parallel()
			assert.NoError(t, guardXML([]byte(guardOpen+content+guardClose), invoiceDocument))
		})
	}

	t.Run("should read a value split by a comment whole (C7)", func(t *testing.T) {
		t.Parallel()
		nfse, err := ParseXML([]byte(changed(t, mock, value, "<vLiq>14<!-- x -->500.50</vLiq>")))
		require.NoError(t, err)
		assert.Equal(t, "14500.50", nfse.InfNFSe.Valores.VLiq)
	})
}

func TestGuardXML_Structure(t *testing.T) {
	t.Parallel()
	mock := readFixture(t, "mock_danfse.xml")
	const declaration = `<?xml version="1.0" encoding="utf-8"?>`
	const dtdError = "XML da NFS-e com declaração DTD (<!DOCTYPE> ou semelhante), que o leiaute não usa; remova-a"
	const looseLess = "XML da NFS-e com o caractere < solto na linha 2; escreva &lt; no lugar dele"
	const emptyError = "XML da NFS-e vazio, sem elemento raiz; envie o documento completo"

	for _, tc := range []struct{ name, document, cause string }{
		{"a DTD", changed(t, mock, declaration, declaration+"<!DOCTYPE NFSe>"), dtdError},
		{"a DTD with entities", changed(t, mock, declaration, declaration+`<!DOCTYPE NFSe [<!ENTITY a "b">]>`), dtdError},
		{"a DTD after the root", mock + "<!DOCTYPE NFSe>", dtdError},
		{"text after the root", mock + "lixo", "XML da NFS-e com texto depois do fim do elemento raiz: 'lixo'; remova-o"},
		{"text before the root", changed(t, mock, declaration, declaration+"lixo"), "XML da NFS-e com texto antes do elemento raiz: 'lixo'; remova-o"},
		{"long text after the root", mock + strings.Repeat("x", 400), "XML da NFS-e com texto depois do fim do elemento raiz: '" + strings.Repeat("x", 37) + "...'; remova-o"},
		{"a second root", mock + "<NFSe/>", "XML da NFS-e com um segundo elemento raiz, 'NFSe'; envie um documento por arquivo"},
		{"another root", `<DPS xmlns="http://www.sped.fazenda.gov.br/nfse"/>`, "XML da NFS-e com o elemento raiz 'DPS'; o esperado é NFSe: confira se o arquivo enviado é o documento certo"},
		{"another namespace", `<NFSe xmlns="http://www.abrasf.org.br/nfse.xsd"/>`, "XML da NFS-e com o elemento raiz NFSe no namespace 'http://www.abrasf.org.br/nfse.xsd'; o esperado é http://www.sped.fazenda.gov.br/nfse"},
		{"no namespace", `<NFSe/>`, `XML da NFS-e com o elemento raiz NFSe sem namespace; declare xmlns="http://www.sped.fazenda.gov.br/nfse"`},
		{"an empty document", "", emptyError},
		{"a document without a root", declaration, emptyError},
		{"another encoding", changed(t, mock, "utf-8", "ISO-8859-1"), "XML da NFS-e no encoding 'ISO-8859-1'; regrave o arquivo em UTF-8"},
		{"UTF-16", "\xFF\xFE<\x00N\x00", "XML da NFS-e no encoding 'UTF-16'; regrave o arquivo em UTF-8"},
		{"UTF-16 in the other byte order", "\xFE\xFF\x00<\x00N", "XML da NFS-e no encoding 'UTF-16'; regrave o arquivo em UTF-8"},
		{"bytes outside UTF-8", changed(t, mock, "<xLocEmi>São Paulo", "<xLocEmi>S\xe3o Paulo"), "XML da NFS-e com bytes que não são UTF-8 na linha 4; regrave o arquivo em UTF-8"},
		{"XML 1.1", changed(t, mock, `version="1.0"`, `version="1.1"`), "XML da NFS-e declara uma versão de XML diferente de 1.0; regrave o arquivo em XML 1.0"},
		{"a truncated document", guardOpen + "\n<infNFSe>", "XML da NFS-e termina na linha 2 com elemento ou marcação sem fechar; envie o documento completo"},
		{"tags closed out of order", guardOpen + "\n<a><b></a></b>" + guardClose, "XML da NFS-e com o elemento 'b' fechado por outra tag na linha 2; feche-o com o mesmo nome e prefixo"},
		{"a tag closed with another prefix", guardOpen + "\n<x:a></a>" + guardClose, "XML da NFS-e com o elemento 'a' fechado por outra tag na linha 2; feche-o com o mesmo nome e prefixo"},
		{"a long name closed by another tag", guardOpen + "\n<" + strings.Repeat("a", 400) + "></b>" + guardClose, "XML da NFS-e com o elemento '" + strings.Repeat("a", 37) + "...' fechado por outra tag na linha 2; feche-o com o mesmo nome e prefixo"},
		{"a closing tag after the root", guardOpen + guardClose + "\n</x>", "XML da NFS-e com tag de fechamento sem a de abertura na linha 2; remova-a"},
		{"an unknown entity", guardOpen + "\n&nbsp;" + guardClose, "XML da NFS-e com a entidade '&nbsp;', que o XML não define, na linha 2; escreva o próprio caractere no lugar dela"},
		{"a long unknown entity", guardOpen + "\n&" + strings.Repeat("a", 400) + ";" + guardClose, "XML da NFS-e com a entidade '&" + strings.Repeat("a", 36) + "...', que o XML não define, na linha 2; escreva o próprio caractere no lugar dela"},
		{"a loose ampersand", guardOpen + "\n<a>A & B</a>" + guardClose, "XML da NFS-e com o caractere & solto na linha 2; escreva &amp; no lugar dele"},
		{"a control character", guardOpen + "\n<a>\x0b</a>" + guardClose, "XML da NFS-e com o caractere 'U+000B', proibido em XML, na linha 2; remova-o"},
		{"a control character written as a code", guardOpen + "\n<a>&#1;</a>" + guardClose, "XML da NFS-e com o caractere 'U+0001', proibido em XML, na linha 2; remova-o"},
		{"a loose less-than sign", guardOpen + "\n<a>A < B</a>" + guardClose, looseLess},
		{"a less-than sign before a number", guardOpen + "\n<a>A <5</a>" + guardClose, looseLess},
		{"a less-than sign in an attribute", guardOpen + "\n<a b='A < B'/>" + guardClose, "XML da NFS-e com o caractere < dentro do valor de um atributo na linha 2; escreva &lt; no lugar dele"},
		{"an attribute without quotes", guardOpen + "\n<a b=c/>" + guardClose, "XML da NFS-e com um atributo sem aspas na linha 2; ponha o valor entre aspas"},
		{"a loose end of CDATA", guardOpen + "\n<a>x]]>y</a>" + guardClose, "XML da NFS-e com a sequência ]]> solta no texto na linha 2; escreva ]]&gt; no lugar dela"},
		{"an attribute name that starts with a number", guardOpen + "\n<a 5='x'/>" + guardClose, "XML da NFS-e malformado na linha 2; corrija a marcação e envie de novo"},
		{"any other markup error", guardOpen + "\n<a b/>" + guardClose, "XML da NFS-e malformado na linha 2; corrija a marcação e envie de novo"},
	} {
		t.Run("should refuse "+tc.name+" (C7, C10)", func(t *testing.T) {
			t.Parallel()
			assertRefused(t, tc.document, tc.cause)
		})
	}

	for name, document := range map[string]string{
		"a byte order mark":                               "\uFEFF" + mock,
		"comments and instructions":                       changed(t, mock, declaration, declaration+"<!-- a --><?b c?>") + "\n<!-- d -->\n<?e f?>",
		"white space after the root":                      mock + " \t\r\n",
		"a document without declaration":                  changed(t, mock, declaration, ""),
		"a prefixed document with the national namespace": `<n:NFSe xmlns:n="http://www.sped.fazenda.gov.br/nfse"/>`,
	} {
		t.Run("should accept "+name+" (C7)", func(t *testing.T) {
			t.Parallel()
			assert.NoError(t, guardXML([]byte(document), invoiceDocument))
		})
	}
}

func TestGuardXML_InvalidCharacterLine(t *testing.T) {
	t.Parallel()
	forbidden := func(code string, line int) string {
		return fmt.Sprintf("XML da NFS-e com o caractere '%s', proibido em XML, na linha %d; remova-o", code, line)
	}
	const notUTF8 = "XML da NFS-e com bytes que não são UTF-8 na linha %d; regrave o arquivo em UTF-8"

	for _, tc := range []struct{ name, content, cause string }{
		{"a control character before line breaks", "\n<a>\x0b\n\n\n</a>", forbidden("U+000B", 2)},
		{"a control character between line breaks", "\n<a>\t\r\n\nx\x0b\n\n</a>", forbidden("U+000B", 4)},
		{"a control character in an attribute", "\n<a\n b='1\n\x0b\n\n'\n/>", forbidden("U+000B", 4)},
		{"a control character in a CDATA section", "\n<a><![CDATA[&#11;\n\x0b\n\n]]></a>", forbidden("U+000B", 3)},
		{"the character U+FFFE", "\n<a>\ufffe\n\n</a>", forbidden("U+FFFE", 2)},
		{"the character U+FFFF", "\n<a>\uffff\n\n</a>", forbidden("U+FFFF", 2)},
		{"a decimal reference before the character itself", "\n<a>&#10;&#233;\n&#11;\n\x0c\n</a>", forbidden("U+000B", 3)},
		{"a hexadecimal reference", "\n<a>&#xe9;&#xD800;\n&#xB;\n\n</a>", forbidden("U+000B", 3)},
		{"a byte outside UTF-8 before line breaks", "\n<a>\xe7\n\n\n</a>", fmt.Sprintf(notUTF8, 2)},
		{"a byte outside UTF-8 between line breaks", "\n<a>\n\nç\uFFFD\n\xe7\n\n</a>", fmt.Sprintf(notUTF8, 5)},
		{"a byte outside UTF-8 in an attribute", "\n<a\n b='1\n\xe7\n\n'\n/>", fmt.Sprintf(notUTF8, 4)},
	} {
		t.Run("should tell the line of "+tc.name+" (C10)", func(t *testing.T) {
			t.Parallel()
			assertRefused(t, guardOpen+tc.content+guardClose, tc.cause)
		})
	}
}

func TestGuardXML_Limits(t *testing.T) {
	t.Parallel()
	mock := readFixture(t, "mock_danfse.xml")
	padded := func(size int) string { return mock + strings.Repeat(" ", size-len(mock)) }

	t.Run("should accept 4 MiB and refuse one byte more (C5)", func(t *testing.T) {
		t.Parallel()
		assertAccepted(t, padded(4<<20))
		assertRefused(t, padded(4<<20+1),
			"XML da NFS-e com 4194305 bytes, acima do limite de 4 MiB; confira se o arquivo enviado é o documento certo")
	})

	t.Run("should check the size before reading the document (C5)", func(t *testing.T) {
		t.Parallel()
		err := guardXML([]byte(strings.Repeat("<", 4<<20+1)), invoiceDocument)
		assert.ErrorContains(t, err, "acima do limite de 4 MiB")
	})

	const depthError = "XML da NFS-e com mais de 64 níveis de elementos, um dentro do outro; confira se o arquivo segue o leiaute nacional"
	nested := func(levels int) string {
		return strings.Repeat("<a>", levels) + strings.Repeat("</a>", levels)
	}
	t.Run("should accept 64 levels and refuse 65 (C5)", func(t *testing.T) {
		t.Parallel()
		assert.NoError(t, guardXML([]byte(guardOpen+nested(63)+guardClose), invoiceDocument))
		assertRefused(t, guardOpen+nested(64)+guardClose, depthError)
	})

	t.Run("should count the levels inside the signature (C5)", func(t *testing.T) {
		t.Parallel()
		signed := func(levels int) string {
			return guardOpen + `<Signature xmlns="http://www.w3.org/2000/09/xmldsig#">` + nested(levels) + "</Signature>" + guardClose
		}
		assert.NoError(t, guardXML([]byte(signed(62)), invoiceDocument))
		assertRefused(t, signed(63), depthError)
	})

	t.Run("should apply the description of another document (C5, C10)", func(t *testing.T) {
		t.Parallel()
		event := xmlDocument{label: "XML do evento 3", roots: []string{"evento", "pedRegEvento"}, maxBytes: 256 << 10}

		for _, root := range event.roots {
			assert.NoError(t, guardXML([]byte(`<`+root+` xmlns="http://www.sped.fazenda.gov.br/nfse"/>`), event))
		}
		assert.EqualError(t, guardXML([]byte("<x/>"), event),
			"XML do evento 3 com o elemento raiz 'x'; o esperado é evento ou pedRegEvento: confira se o arquivo enviado é o documento certo")
		assert.EqualError(t, guardXML(make([]byte, 256<<10+1), event),
			"XML do evento 3 com 262145 bytes, acima do limite de 256 KiB; confira se o arquivo enviado é o documento certo")
	})
}

func TestParseXML_KeepsInput(t *testing.T) {
	t.Run("should not change the bytes received nor the fields read (C2)", func(t *testing.T) {
		document := []byte(changed(t, readFixture(t, "mock_danfse.xml"), "<vLiq>14500.50<", "<vLiq> NaN <"))
		original := bytes.Clone(document)

		nfse, err := ParseXML(document)
		require.NoError(t, err)
		assert.Equal(t, " NaN ", nfse.InfNFSe.Valores.VLiq)

		_, err = NewDanfseRenderer().Render(document)
		require.Error(t, err)
		assert.Equal(t, original, document)
	})
}

// letters names the i-th element of a hostile document in few bytes.
func letters(i int) string {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	name := []byte{alphabet[i%len(alphabet)]}
	for i /= len(alphabet); i > 0; i /= len(alphabet) {
		name = append(name, alphabet[i%len(alphabet)])
	}
	return string(name)
}

func TestGuardXML_HostileDocument(t *testing.T) {
	// filled repeats piece between head and tail up to the size limit.
	filled := func(head, tail string, limit int, piece func(i int) string) string {
		var document strings.Builder
		document.WriteString(head)
		for i := 0; ; i++ {
			next := piece(i)
			if document.Len()+len(next)+len(tail) > limit {
				return document.String() + tail
			}
			document.WriteString(next)
		}
	}
	longNamespace := strings.Repeat("u", 1<<20)
	wide := filled(guardOpen+"<w>", "</w>", 2<<20, func(i int) string { return "<" + letters(i) + "/>" })

	// More children than the list holds, so that each small parent needs its map.
	var children strings.Builder
	for i := range maxListedSiblings + 2 {
		children.WriteString("<" + letters(i) + "/>")
	}

	for name, document := range map[string]string{
		"distinct siblings": filled(guardOpen, guardClose, maxInvoiceBytes, func(i int) string { return "<" + letters(i) + "/>" }),
		"small parents beside a wide one": filled(wide, guardClose, maxInvoiceBytes,
			func(int) string { return "<bensMoveis>" + children.String() + "</bensMoveis>" }),
		"distinct attributes": filled(guardOpen+"<a", "/>"+guardClose, maxInvoiceBytes, func(i int) string { return " " + letters(i) + `=""` }),
		"a long namespace over many elements": filled(guardOpen+`<a xmlns="`+longNamespace+`">`, "</a>"+guardClose, maxInvoiceBytes,
			func(i int) string { return "<" + letters(i) + "/>" }),
	} {
		t.Run("should check 4 MiB of "+name+" in linear time (C5)", func(t *testing.T) {
			start := time.Now()
			require.NoError(t, guardXML([]byte(document), invoiceDocument))
			assert.Less(t, time.Since(start), 30*time.Second)
		})
	}
}
