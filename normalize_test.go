package danfse

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// blankText has a space, a line break and an invisible character.
const blankText = " \n\u200b"

// element is a node of the documents that these tests build.
type element struct {
	name, text string
	children   []*element
}

func (e *element) child(name string) *element {
	for _, child := range e.children {
		if child.name == name {
			return child
		}
	}
	e.children = append(e.children, &element{name: name})
	return e.children[len(e.children)-1]
}

func (e *element) write(out *strings.Builder) {
	name, _, _ := strings.Cut(e.name, "[")
	out.WriteString("<" + name + ">" + e.text)
	for _, child := range e.children {
		child.write(out)
	}
	out.WriteString("</" + name + ">")
}

// documentKey is the identifier of the invoices built from paths.
const documentKey = "NFS42054072298765432000198000000000120726120001273510"

// documentOf writes an invoice that has the given texts, by their paths, and no
// other but the ones every invoice needs.
func documentOf(texts ...map[string]string) string {
	root := &element{}
	for _, group := range texts {
		for _, path := range slices.Sorted(maps.Keys(group)) {
			node := root
			for _, name := range strings.Split(path, "/") {
				node = node.child(name)
			}
			node.text = group[path]
		}
	}
	root.child("infNFSe").child("DPS").child("infDPS").child("tpAmb").text = "1"
	var out strings.Builder
	root.children[0].write(&out)
	return `<NFSe xmlns="` + nfseNamespace + `">` +
		strings.Replace(out.String(), "<infNFSe>", `<infNFSe Id="`+documentKey+`">`, 1) + "</NFSe>"
}

// textsOf is what reading documentOf(texts...) has to give, without adoption.
func textsOf(texts ...map[string]string) map[string]string {
	all := map[string]string{"infNFSe/@Id": documentKey, declaration + "tpAmb": "1"}
	for _, group := range texts {
		maps.Copy(all, group)
	}
	return all
}

// adoption is an older layout of something, with the current path of each of its
// texts. Whatever is in the same adoption is taken together or not at all.
type adoption struct {
	name  string
	paths [][2]string // older and current
	// others are the current texts of the group that no older one goes to.
	others []string
}

func under(older, current string, names ...string) [][2]string {
	var paths [][2]string
	for _, name := range names {
		paths = append(paths, [2]string{older + name, current + name})
	}
	return paths
}

var adoptions = []adoption{
	{name: "finNFSe", paths: under(declaration+"IBSCBS/", declaration, "finNFSe")},
	{name: "indDest", paths: under(declaration+"IBSCBS/", declaration, "indDest")},
	{name: "dest", paths: under(declaration+"IBSCBS/dest/", declaration+"dest/",
		"CNPJ", "CPF", "NIF", "cNaoNIF", "xNome", "fone", "email", "cMun", "xMun", "CEP", "UF",
		"end/endNac/cMun", "end/endNac/CEP", "end/endExt/cPais", "end/endExt/cEndPost", "end/endExt/xCidade",
		"end/endExt/xEstProvReg", "end/xLgr", "end/nro", "end/xCpl", "end/xBairro")},
	{name: "nDI", paths: [][2]string{{declaration + "serv/comExt/nDI", declaration + "serv/comExt/nDUIMP"}}},
	{name: "nRE", paths: [][2]string{{declaration + "serv/comExt/nRE", declaration + "serv/comExt/nDUE"}}},
	{name: "CST and cClassTrib", paths: under(declaration+"IBSCBS/valores/trib/gIBSCBS/", declaration+"IBSCBS/valores/trib/", "CST", "cClassTrib")},
	{name: "vDedRed", paths: [][2]string{
		{declaration + "valores/vDedRed/pDR", declaration + "valores/vAjusteBC/pAjusteBCISSQN"},
		{declaration + "valores/vDedRed/vDR", declaration + "valores/vAjusteBC/vAjusteBCISSQN"},
	}, others: []string{
		declaration + "valores/vAjusteBC/vAjusteBCIBSCBSComExt",
		declaration + "valores/vAjusteBC/documentos/docAjusteBC[1]/tpAjusteBC",
	}},
	{name: "vCalcDR", paths: [][2]string{{"infNFSe/valores/vCalcDR", "infNFSe/valores/vCalcAjusteBCISSQN"}}},
	{name: "vCalcReeRepRes", paths: [][2]string{
		{"infNFSe/IBSCBS/valores/vCalcReeRepRes", "infNFSe/IBSCBS/valores/vCalcAjusteBCIBSCBS"}}},
	{name: "vCalcDedRedIBSCBS", paths: [][2]string{
		{"infNFSe/IBSCBS/valores/vCalcDedRedIBSCBS", "infNFSe/IBSCBS/valores/vCalcAjusteBCLocImoveis"}}},
	{name: "the place of incidence", paths: under(declaration+"IBSCBS/", "infNFSe/IBSCBS/", "cLocalidadeIncid", "xLocalidadeIncid")},
	{name: "valores and totCIBS", paths: append(
		under(declaration+"IBSCBS/", "infNFSe/IBSCBS/", "valores/vBC",
			"valores/uf/pIBSUF", "valores/uf/pRedAliqUF", "valores/uf/pAliqEfetUF",
			"valores/mun/pIBSMun", "valores/mun/pRedAliqMun", "valores/mun/pAliqEfetMun",
			"valores/fed/pCBS", "valores/fed/pRedAliqCBS", "valores/fed/pAliqEfetCBS",
			"totCIBS/vTotNF", "totCIBS/gIBS/vIBSTot", "totCIBS/gIBS/gIBSUFTot/vIBSUF",
			"totCIBS/gIBS/gIBSMunTot/vIBSMun", "totCIBS/gCBS/vCBS"),
		[2]string{declaration + "IBSCBS/valores/vCalcReeRepRes", "infNFSe/IBSCBS/valores/vCalcAjusteBCIBSCBS"},
	), others: []string{
		"infNFSe/IBSCBS/valores/vCalcAjusteBCLocImoveis", "infNFSe/IBSCBS/valores/vReceitaBrutaSN",
		"infNFSe/IBSCBS/totCIBS/gTribSN/vCBSSN",
	}},
}

// examples gives a value to each older text, to the current one that receives
// it, and another value to each current text of a document that has its own.
func (a adoption) examples() (older, adopted, current map[string]string) {
	older, adopted, current = map[string]string{}, map[string]string{}, map[string]string{}
	for i, path := range a.paths {
		older[path[0]] = fmt.Sprintf("1.%02d", i)
		adopted[path[1]] = older[path[0]]
		current[path[1]] = fmt.Sprintf("2.%02d", i)
	}
	return older, adopted, current
}

func isDecimalPath(path string) bool { return slices.Contains(decimalPaths, path) }

func TestAdoptOlderNames(t *testing.T) {
	t.Parallel()

	for _, tc := range adoptions {
		older, adopted, current := tc.examples()

		t.Run("should give to the current name the older "+tc.name+" and keep both (C2, C19)", func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, textsOf(older, adopted), readTexts(t, documentOf(older)))
		})

		t.Run("should not fill the older "+tc.name+" from the current one (C19)", func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, textsOf(current), readTexts(t, documentOf(current)))
		})

		t.Run("should prefer the current one when "+tc.name+" comes in both (C19)", func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, textsOf(older, current), readTexts(t, documentOf(older, current)))
		})

		t.Run("should take a blank as the absence of what replaced "+tc.name+" (C11, C19)", func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, textsOf(older, adopted), readTexts(t, documentOf(older, blankOf(current))))
			assert.Equal(t, textsOf(current), readTexts(t, documentOf(current, blankOf(older))))
		})

		if len(tc.paths) > 1 {
			t.Run("should not complete a current group with parts of the older "+tc.name+" (C19)", func(t *testing.T) {
				t.Parallel()
				for _, path := range append(slices.Collect(maps.Keys(current)), tc.others...) {
					single := map[string]string{path: "3.00"}
					assert.Equal(t, textsOf(older, single), readTexts(t, documentOf(older, single)), path)
				}
			})
		}

		for _, path := range tc.paths {
			if !isDecimalPath(path[0]) {
				continue
			}
			t.Run("should refuse an invalid decimal by the path it came in, "+path[0]+" (C3, C10, C19)", func(t *testing.T) {
				t.Parallel()
				const cause = "não é um número decimal; use só algarismos de 0 a 9, com ponto antes das casas decimais (ex.: 1234.56)"
				refused := func(texts map[string]string, at string) {
					document := documentOf(texts)
					pdf, err := NewDanfseRenderer().Render([]byte(document))
					assert.EqualError(t, err, "pdf: "+at+": o valor '1e5' "+cause)
					assert.Nil(t, pdf)
				}
				refused(map[string]string{path[0]: "1e5"}, path[0])
				refused(map[string]string{path[0]: "1.00", path[1]: "1e5"}, path[1])

				nfse, err := ParseXML([]byte(documentOf(map[string]string{path[0]: "1e5"})))
				require.NoError(t, err)
				assert.Equal(t, textsOf(map[string]string{path[0]: "1e5"}), filledTexts(nfse))
			})
		}
	}
}

// blankOf has the paths of texts with nothing to be seen in them.
func blankOf(texts map[string]string) map[string]string {
	blank := maps.Clone(texts)
	for path := range blank {
		blank[path] = blankText
	}
	return blank
}

func TestAdoptOlderNames_Documents(t *testing.T) {
	t.Parallel()
	const olderList, currentList = declaration + "valores/vDedRed/documentos/", declaration + "valores/vAjusteBC/documentos/"
	older := map[string]string{olderList + "docDedRed[1]/tpDedRed": "2", olderList + "docDedRed[2]/tpDedRed": "99"}

	t.Run("should give the older documents to the current list, in order (C2, C19)", func(t *testing.T) {
		t.Parallel()
		adopted := map[string]string{currentList + "docAjusteBC[1]/tpAjusteBC": "2", currentList + "docAjusteBC[2]/tpAjusteBC": "99"}
		assert.Equal(t, textsOf(older, adopted), readTexts(t, documentOf(older)))
	})

	t.Run("should not fill the older list from the current one (C19)", func(t *testing.T) {
		t.Parallel()
		current := map[string]string{currentList + "docAjusteBC[1]/tpAjusteBC": "199"}
		assert.Equal(t, textsOf(current), readTexts(t, documentOf(current)))
	})

	// The amounts of a document are not read, so one that has no type is there
	// all the same.
	for _, content := range []string{"199", ""} {
		t.Run("should not add the older documents to a list with the type '"+content+"' (C19)", func(t *testing.T) {
			t.Parallel()
			current := map[string]string{
				currentList + "docAjusteBC[1]/tpAjusteBC":   content,
				currentList + "docAjusteBC[1]/vAjusteAplic": "10.00",
			}
			nfse, err := ParseXML([]byte(documentOf(older, current)))
			require.NoError(t, err)
			assert.Equal(t, []DocAjusteBCNode{{TpAjusteBC: content}}, nfse.InfNFSe.DPS.InfDPS.Valores.VAjusteBC.Documentos.DocAjusteBC)
		})
	}

	for name, single := range map[string]string{
		"a percentage": "pAjusteBCISSQN", "an amount": "vAjusteBCISSQN", "a foreign trade amount": "vAjusteBCIBSCBSComExt",
	} {
		t.Run("should not add the older documents to a group with "+name+" (C19)", func(t *testing.T) {
			t.Parallel()
			current := map[string]string{declaration + "valores/vAjusteBC/" + single: "3.00"}
			assert.Equal(t, textsOf(older, current), readTexts(t, documentOf(older, current)))
		})
	}
}

func TestAdoptOlderNames_AlternativeDeductions(t *testing.T) {
	t.Parallel()
	const deduction, adjustment = declaration + "valores/vDedRed/", declaration + "valores/vAjusteBC/"
	older := map[string]string{
		deduction + "pDR": "1.01", deduction + "vDR": "20.02", deduction + "documentos/docDedRed[1]/tpDedRed": "99",
	}
	kept := map[string]string{
		adjustment + "pAjusteBCISSQN": "1.01", adjustment + "documentos/docAjusteBC[1]/tpAjusteBC": "99",
	}

	// Neither an equal amount nor a zero changes which one is adopted.
	for _, amount := range []string{"300.03", "20.02", "0.00"} {
		t.Run("should adopt all but the declared amount beside a calculated one of "+amount+" (C18, C19)", func(t *testing.T) {
			t.Parallel()
			calculated := map[string]string{"infNFSe/valores/vCalcDR": amount}
			adopted := map[string]string{"infNFSe/valores/vCalcAjusteBCISSQN": amount}
			assert.Equal(t, textsOf(older, kept, calculated, adopted), readTexts(t, documentOf(older, calculated)))
		})
	}

	t.Run("should adopt the declared amount beside a blank calculated one (C11, C19)", func(t *testing.T) {
		t.Parallel()
		blank := map[string]string{"infNFSe/valores/vCalcDR": blankText}
		adopted := map[string]string{adjustment + "vAjusteBCISSQN": "20.02"}
		assert.Equal(t, textsOf(older, kept, adopted), readTexts(t, documentOf(older, blank)))
	})
}

func TestAdoptOlderNames_Invoice(t *testing.T) {
	t.Parallel()

	t.Run("should not mix the older names of the invoice with the amounts of the DPS (C19)", func(t *testing.T) {
		t.Parallel()
		for older, current := range map[string]string{
			"vCalcReeRepRes": "vCalcAjusteBCIBSCBS", "vCalcDedRedIBSCBS": "vCalcAjusteBCLocImoveis",
		} {
			texts := map[string]string{
				"infNFSe/IBSCBS/valores/" + older: "1.00", declaration + "IBSCBS/valores/vBC": "2.00",
				declaration + "IBSCBS/valores/vCalcReeRepRes": "3.00", declaration + "IBSCBS/totCIBS/vTotNF": "4.00",
			}
			adopted := map[string]string{"infNFSe/IBSCBS/valores/" + current: "1.00"}
			assert.Equal(t, textsOf(texts, adopted), readTexts(t, documentOf(texts)))
		}
	})

	t.Run("should not make a pair of codes that the issuer did not declare (C19)", func(t *testing.T) {
		t.Parallel()
		texts := map[string]string{
			declaration + "IBSCBS/valores/trib/CST":                "000",
			declaration + "IBSCBS/valores/trib/gIBSCBS/CST":        "410",
			declaration + "IBSCBS/valores/trib/gIBSCBS/cClassTrib": "410001",
		}
		assert.Equal(t, textsOf(texts), readTexts(t, documentOf(texts)))
	})

	t.Run("should adopt the text as it came in the XML (C2)", func(t *testing.T) {
		t.Parallel()
		nfse, err := ParseXML([]byte(documentOf(map[string]string{declaration + "serv/comExt/nDI": " 26\n1 "})))
		require.NoError(t, err)
		assert.Equal(t, " 26\n1 ", nfse.InfNFSe.DPS.InfDPS.Serv.ComExt.NDUIMP)
	})

	for _, name := range []string{"nfse_v102_padrao.xml", "nfse_v102_especial.xml"} {
		t.Run("should not change the current invoice "+name+" (C19)", func(t *testing.T) {
			t.Parallel()
			document := []byte(readFixture(t, name))
			var asRead NFSe
			require.NoError(t, xml.Unmarshal(document, &asRead))
			nfse, err := ParseXML(document)
			require.NoError(t, err)
			assert.Equal(t, asRead, *nfse)
		})
	}

	// The sums are of the text without white space, whose amount pdftotext
	// decides. A change of what the page shows has to update them.
	for name, sum := range map[string]string{
		"mock_danfse_minimo.xml":        "2cee7f32b18b93195c587e5c71643ed71ddc0a22e8bce1250b680933bc99a175",
		"mock_danfse.xml":               "032ff1140332169da5f03c8bf4be3017c6860a207f2fff2cf8153d64b89739ae",
		"mock_danfse_textos_longos.xml": "a3bbf8270c0903929ad5818928e72e7f79baea6aaf78e328d4a14a0f669445da",
	} {
		t.Run("should keep the text of the page of "+name+" (C19)", func(t *testing.T) {
			t.Parallel()
			pdf, err := NewDanfseRenderer().Render([]byte(readFixture(t, name)))
			require.NoError(t, err)
			file := filepath.Join(t.TempDir(), "danfse.pdf")
			require.NoError(t, os.WriteFile(file, pdf, 0o600))
			text, err := exec.Command("pdftotext", "-raw", file, "-").Output()
			require.NoError(t, err, "pdftotext is required: install the poppler-utils package")
			got := sha256.Sum256([]byte(strings.Join(strings.Fields(string(text)), "")))
			assert.Equal(t, sum, hex.EncodeToString(got[:]), "the page has now:\n%s", text)
		})
	}
}
