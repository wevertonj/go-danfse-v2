package danfse

import (
	"encoding/xml"
	"fmt"
	"maps"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const declaration = "infNFSe/DPS/infDPS/"

// withDeclared replaces the whole element at path, which is relative to infDPS.
// Each name of the path is the first one after the element before it.
func withDeclared(t *testing.T, document, path, element string) string {
	t.Helper()
	at := strings.Index(document, "<infDPS")
	require.Positive(t, at)
	names := strings.Split(path, "/")
	for i, name := range names {
		if i > 0 {
			end := strings.Index(document[at:], "</"+names[i-1]+">")
			require.Positive(t, end, path)
			next := strings.Index(document[at:], "<"+name+">")
			require.Greater(t, end, next, path)
		}
		next := strings.Index(document[at:], "<"+name+">")
		require.Positive(t, next, path)
		at += next
	}
	closing := "</" + names[len(names)-1] + ">"
	size := strings.Index(document[at:], closing)
	require.Positive(t, size, path)
	return document[:at] + element + document[at+size+len(closing):]
}

// filledTexts maps the path of every text of the invoice that has a value to it.
func filledTexts(nfse *NFSe) map[string]string {
	texts := map[string]string{}
	var visit func(value reflect.Value, path string)
	visit = func(value reflect.Value, path string) {
		switch value.Kind() {
		case reflect.String:
			if value.String() != "" {
				texts[path] = value.String()
			}
		case reflect.Slice:
			for i := range value.Len() {
				visit(value.Index(i), fmt.Sprintf("%s[%d]", path, i+1))
			}
		case reflect.Struct:
			for i := range value.NumField() {
				field := value.Type().Field(i)
				if field.Type != reflect.TypeFor[xml.Name]() {
					visit(value.Field(i), strings.TrimPrefix(path+"/"+xmlFieldName(field), "/"))
				}
			}
		}
	}
	visit(reflect.ValueOf(nfse).Elem(), "")
	return texts
}

// readTexts reads document as Render does before drawing it.
func readTexts(t *testing.T, document string) map[string]string {
	t.Helper()
	nfse, err := ParseXML([]byte(document))
	require.NoError(t, err)
	require.NoError(t, normalizeInvoice(nfse))
	return filledTexts(nfse)
}

// declaredWith is texts with everything under path, relative to infDPS,
// replaced by the given values.
func declaredWith(texts map[string]string, path string, values map[string]string) map[string]string {
	result := maps.Clone(texts)
	for name := range texts {
		rest, found := strings.CutPrefix(name, declaration+path)
		if found && (rest == "" || rest[0] == '/' || rest[0] == '[') {
			delete(result, name)
		}
	}
	for name, value := range values {
		result[declaration+name] = value
	}
	return result
}

func TestDeclaration_Read(t *testing.T) {
	t.Parallel()
	complete := readFixture(t, "nfse_v102_padrao.xml")

	t.Run("should read from the v1.02 invoice what the page shows and nothing else", func(t *testing.T) {
		t.Parallel()
		got := map[string]string{}
		for path, value := range readTexts(t, complete) {
			name, declared := strings.CutPrefix(path, declaration)
			group, _, _ := strings.Cut(name, "/")
			switch group {
			case "finNFSe", "tpNFSeDebito", "tpNFSeCredito", "subst", "indDest", "serv", "valores", "IBSCBS":
				if declared {
					got[name] = value
				}
			}
		}

		assert.Equal(t, map[string]string{
			"finNFSe":                                                "0",
			"subst/chSubstda":                                        "42054072298765432000198000000000119826120001240960",
			"serv/locPrest/cLocPrestacao":                            "3509502",
			"serv/cServ/cTribNac":                                    "070202",
			"serv/cServ/cTribMun":                                    "015",
			"serv/cServ/cNBS":                                        "101021100",
			"serv/cServ/cAtvSN":                                      "12",
			"serv/cServ/xDescServ":                                   "Reforma do pavilhão de exposições, com fornecimento de materiais, conforme contrato 58/2026.",
			"serv/comExt/nDUIMP":                                     "26BR00001234567",
			"serv/comExt/nDUE":                                       "26BR0007654321",
			"serv/obra/inscImobFisc":                                 "IMOB-0042-7",
			"serv/obra/cObra":                                        "900000000175",
			"serv/atvEvento/idAtvEvt":                                "EVT-2026-031",
			"serv/infoCompl/idDocTec":                                "ART-2026-5501",
			"serv/infoCompl/docRef":                                  "Contrato 58/2026",
			"serv/infoCompl/xPed":                                    "PED-7710",
			"serv/infoCompl/gItemPed/xItemPed[1]":                    "10",
			"serv/infoCompl/gItemPed/xItemPed[2]":                    "20",
			"serv/infoCompl/xInfComp":                                "Medição única da obra, aceita em 08/12/2026.",
			"valores/vServPrest/vServ":                               "10000.00",
			"valores/vDescCondIncond/vDescIncond":                    "500.00",
			"valores/vDescCondIncond/vDescCond":                      "200.00",
			"valores/vAjusteBC/vAjusteBCISSQN":                       "300.00",
			"valores/vAjusteBC/vAjusteBCIBSCBSComExt":                "-100.00",
			"valores/vAjusteBC/documentos/docAjusteBC[1]/tpAjusteBC": "2",
			"valores/vAjusteBC/documentos/docAjusteBC[2]/tpAjusteBC": "199",
			"valores/vAjusteBC/documentos/docAjusteBC[3]/tpAjusteBC": "99",
			"valores/trib/tribMun/tribISSQN":                         "1",
			"valores/trib/tribMun/cPaisResult":                       "US",
			"valores/trib/tribMun/tpImunidade":                       "1",
			"valores/trib/tribMun/exigSusp/tpSusp":                   "1",
			"valores/trib/tribMun/exigSusp/nProcesso":                "000000050012026826011400000001",
			"valores/trib/tribMun/tpRetISSQN":                        "2",
			"valores/trib/tribFed/piscofins/vPis":                    "61.75",
			"valores/trib/tribFed/piscofins/vCofins":                 "285.00",
			"valores/trib/tribFed/piscofins/tpRetPisCofins":          "8",
			"valores/trib/tribFed/vRetCP":                            "1045.00",
			"valores/trib/tribFed/vRetIRRF":                          "142.50",
			"valores/trib/tribFed/vRetCSLL":                          "95.00",
			"valores/trib/totTrib/vTotTrib/vTotTribFed":              "1345.60",
			"valores/trib/totTrib/vTotTrib/vTotTribEst":              "4.98",
			"valores/trib/totTrib/vTotTrib/vTotTribMun":              "368.29",
			"indDest":            "1",
			"IBSCBS/cIndOp":      "020201",
			"IBSCBS/imovel/cMun": "3509502",
			"IBSCBS/imovel/gUnidImob[1]/inscImobFisc": "IMOB-0058-3",
			"IBSCBS/imovel/gUnidImob[1]/cCIB":         "FICT0058",
			"IBSCBS/valores/trib/CST":                 "200",
			"IBSCBS/valores/trib/cClassTrib":          "200052",
		}, got)
	})

	const simpleEnd = "<xLgr>RUA NOVA</xLgr><nro>9</nro><xBairro>CENTRO</xBairro></end>"
	const foreignEnd = "<end><endExt><cEndPost>11000-A</cEndPost><xCidade>Montevideo</xCidade>" +
		"<xEstProvReg>Centro Sur</xEstProvReg></endExt>" + simpleEnd
	for _, tc := range []struct {
		name, path, element string
		want                map[string]string
	}{
		{"a service provided abroad", "serv/locPrest", "<locPrest><cPaisPrestacao>UY</cPaisPrestacao></locPrest>",
			map[string]string{"serv/locPrest/cPaisPrestacao": "UY"}},
		{"a construction site by its property code", "serv/obra", "<obra><cCIB>FICT0042</cCIB></obra>",
			map[string]string{"serv/obra/cCIB": "FICT0042"}},
		{"a construction site by its national address", "serv/obra", "<obra><end><CEP>13010000</CEP>" + simpleEnd + "</obra>",
			map[string]string{"serv/obra/end/CEP": "13010000"}},
		{"a construction site by its foreign address", "serv/obra", "<obra>" + foreignEnd + "</obra>",
			map[string]string{"serv/obra/end/endExt/cEndPost": "11000-A"}},
		{"an event by its address", "serv/atvEvento/idAtvEvt", foreignEnd, nil},
		{"the ISSQN adjustment as a percentage", "valores/vAjusteBC", "<vAjusteBC><pAjusteBCISSQN>12.50</pAjusteBCISSQN></vAjusteBC>",
			map[string]string{"valores/vAjusteBC/pAjusteBCISSQN": "12.50"}},
		{"the ISSQN adjustment as an amount", "valores/vAjusteBC", "<vAjusteBC><vAjusteBCISSQN>71.93</vAjusteBCISSQN></vAjusteBC>",
			map[string]string{"valores/vAjusteBC/vAjusteBCISSQN": "71.93"}},
		{"a municipal benefit as an amount", "valores/trib/tribMun/BM", "<BM><nBM>35095020400001</nBM><vRedBCBM>800.00</vRedBCBM></BM>",
			map[string]string{"valores/trib/tribMun/BM/vRedBCBM": "800.00"}},
		{"the total of taxes as amounts", "valores/trib/totTrib", "<totTrib><vTotTrib><vTotTribFed>1.01</vTotTribFed>" +
			"<vTotTribEst>0.00</vTotTribEst><vTotTribMun>1.03</vTotTribMun></vTotTrib></totTrib>",
			map[string]string{"valores/trib/totTrib/vTotTrib/vTotTribFed": "1.01",
				"valores/trib/totTrib/vTotTrib/vTotTribEst": "0.00", "valores/trib/totTrib/vTotTrib/vTotTribMun": "1.03"}},
		{"the total of taxes as percentages", "valores/trib/totTrib", "<totTrib><pTotTrib><pTotTribFed>13.45</pTotTribFed>" +
			"<pTotTribEst>0.00</pTotTribEst><pTotTribMun>3.68</pTotTribMun></pTotTrib></totTrib>",
			map[string]string{"valores/trib/totTrib/pTotTrib/pTotTribFed": "13.45",
				"valores/trib/totTrib/pTotTrib/pTotTribEst": "0.00", "valores/trib/totTrib/pTotTrib/pTotTribMun": "3.68"}},
		{"the total of taxes as not informed", "valores/trib/totTrib", "<totTrib><indTotTrib>0</indTotTrib></totTrib>",
			map[string]string{"valores/trib/totTrib/indTotTrib": "0"}},
		{"the total of taxes as the Simples Nacional rate", "valores/trib/totTrib", "<totTrib><pTotTribSN>6.00</pTotTribSN></totTrib>",
			map[string]string{"valores/trib/totTrib/pTotTribSN": "6.00"}},
		{"a credit invoice and its type", "finNFSe", "<finNFSe>1</finNFSe><tpNFSeCredito>05</tpNFSeCredito>",
			map[string]string{"finNFSe": "1", "tpNFSeCredito": "05"}},
		{"a debit invoice and its type", "finNFSe", "<finNFSe>2</finNFSe><tpNFSeDebito>06</tpNFSeDebito>",
			map[string]string{"finNFSe": "2", "tpNFSeDebito": "06"}},
	} {
		t.Run("should read "+tc.name, func(t *testing.T) {
			t.Parallel()
			document := withDeclared(t, complete, tc.path, tc.element)
			assert.Equal(t, declaredWith(readTexts(t, complete), tc.path, tc.want), readTexts(t, document))
			assertAccepted(t, document)
		})
	}

	for _, source := range []struct {
		document string
		paths    []string
	}{
		{complete, []string{
			"finNFSe", "subst", "serv/locPrest", "serv/cServ", "serv/cServ/cAtvSN", "serv/comExt", "serv/obra",
			"serv/atvEvento", "serv/infoCompl", "serv/infoCompl/gItemPed", "valores/vServPrest", "valores/vDescCondIncond",
			"valores/vAjusteBC", "valores/vAjusteBC/documentos", "valores/trib", "valores/trib/tribMun",
			"valores/trib/tribMun/exigSusp", "valores/trib/tribFed", "valores/trib/tribFed/piscofins",
			"valores/trib/totTrib", "valores/trib/totTrib/vTotTrib", "serv", "valores",
		}},
		// The fixture has no value read from these groups.
		{everyBranch(t), []string{
			"serv/obra/end", "serv/obra/end/endExt", "valores/trib/tribMun/BM", "valores/trib/totTrib/pTotTrib",
		}},
	} {
		for _, path := range source.paths {
			t.Run("should keep the rest when "+path+" is absent or empty (C1, C11)", func(t *testing.T) {
				t.Parallel()
				original := readTexts(t, source.document)
				want := declaredWith(original, path, nil)
				require.NotEqual(t, original, want, "no value read from the group")
				for _, element := range []string{"", "<" + path[strings.LastIndex(path, "/")+1:] + "/>"} {
					document := withDeclared(t, source.document, path, element)
					assert.Equal(t, want, readTexts(t, document))
					assertAccepted(t, document)
				}
			})
		}
	}

	t.Run("should keep the older position of finNFSe apart (C2)", func(t *testing.T) {
		t.Parallel()
		got := readTexts(t, changed(t, complete, "<indFinal>", "<finNFSe>2</finNFSe><indFinal>"))
		assert.Equal(t, "0", got[declaration+"finNFSe"])
		assert.Equal(t, "2", got[declaration+"IBSCBS/finNFSe"])
	})

	t.Run("should keep the older deduction apart from the adjustment (C2)", func(t *testing.T) {
		t.Parallel()
		got := readTexts(t, changed(t, complete, "<vAjusteBC>", "<vDedRed><vDR>77.00</vDR></vDedRed><vAjusteBC>"))
		assert.Equal(t, "77.00", got[declaration+"valores/vDedRed/vDR"])
		assert.Equal(t, "300.00", got[declaration+"valores/vAjusteBC/vAjusteBCISSQN"])
	})

	t.Run("should draw an invoice whose unused amounts are malformed (C3)", func(t *testing.T) {
		t.Parallel()
		document := complete
		for _, path := range []string{
			"serv/comExt/vFatura", "valores/vServPrest/vReceb", "valores/vAjusteBC/documentos/docAjusteBC/vTotDoc",
			"valores/vAjusteBC/documentos/docAjusteBC/vAjusteAplic", "valores/trib/tribMun/BM/pRedBCBM",
			"valores/trib/tribMun/pAliq", "valores/trib/tribFed/piscofins/vBCPisCofins",
		} {
			name := path[strings.LastIndex(path, "/")+1:]
			document = withDeclared(t, document, path, "<"+name+">12,5%</"+name+">")
		}
		assert.Equal(t, readTexts(t, complete), readTexts(t, document))
		assertAccepted(t, document)
	})
}

func TestDeclaration_Lists(t *testing.T) {
	t.Parallel()
	complete := readFixture(t, "nfse_v102_padrao.xml")

	t.Run("should read 99 order items in order", func(t *testing.T) {
		t.Parallel()
		var items strings.Builder
		want := map[string]string{}
		for i := 1; i <= 99; i++ {
			fmt.Fprintf(&items, "<xItemPed> item\u200b\n%d </xItemPed>", i)
			want[fmt.Sprintf("serv/infoCompl/gItemPed/xItemPed[%d]", i)] = fmt.Sprintf("item %d", i)
		}
		document := withDeclared(t, complete, "serv/infoCompl/gItemPed", "<gItemPed>"+items.String()+"</gItemPed>")
		assert.Equal(t, declaredWith(readTexts(t, complete), "serv/infoCompl/gItemPed", want), readTexts(t, document))
		assertAccepted(t, document)
	})

	t.Run("should read 1000 adjustment documents in order", func(t *testing.T) {
		t.Parallel()
		const path = "valores/vAjusteBC/documentos"
		var documents strings.Builder
		want := map[string]string{}
		for i := 1; i <= 1000; i++ {
			fmt.Fprintf(&documents, "<docAjusteBC><tpAjusteBC>%d</tpAjusteBC></docAjusteBC>", i)
			want[fmt.Sprintf("%s/docAjusteBC[%d]/tpAjusteBC", path, i)] = fmt.Sprint(i)
		}
		document := withDeclared(t, complete, path, "<documentos>"+documents.String()+"</documentos>")
		assert.Equal(t, declaredWith(readTexts(t, complete), path, want), readTexts(t, document))
		assertAccepted(t, document)
	})
}

// everyBranch is the v1.02 invoice with all the branches of each choice at once,
// which the schema does not allow, so that no field read is left without a value.
func everyBranch(t *testing.T) string {
	t.Helper()
	document := readFixture(t, "nfse_v102_padrao.xml")
	for _, edit := range [][2]string{
		{"</finNFSe>", "</finNFSe><tpNFSeDebito>04</tpNFSeDebito><tpNFSeCredito>01</tpNFSeCredito>"},
		{"</cObra>", "</cObra><cCIB>FICT0042</cCIB><end><CEP>13010000</CEP><endExt><cEndPost>11000-A</cEndPost></endExt></end>"},
		{"<pRedBCBM>", "<vRedBCBM>800.00</vRedBCBM><pRedBCBM>"},
		{"<vAjusteBCISSQN>", "<pAjusteBCISSQN>12.50</pAjusteBCISSQN><vAjusteBCISSQN>"},
		{"</vTotTrib>", "</vTotTrib><pTotTrib><pTotTribFed>13.45</pTotTribFed><pTotTribEst>0.05</pTotTribEst>" +
			"<pTotTribMun>3.68</pTotTribMun></pTotTrib><indTotTrib>0</indTotTrib><pTotTribSN>6.00</pTotTribSN>"},
	} {
		document = changed(t, document, edit[0], edit[1])
	}
	return document
}

func TestDeclaration_FieldStates(t *testing.T) {
	t.Parallel()
	document := everyBranch(t)

	type state struct{ content, want string }
	check := func(t *testing.T, path, modelPath string, states []state) {
		t.Helper()
		original := readTexts(t, document)
		require.NotEmpty(t, original[declaration+modelPath])
		name := path[strings.LastIndex(path, "/")+1:]
		for _, state := range states {
			want := maps.Clone(original)
			want[declaration+modelPath] = state.want
			if state.want == "" {
				delete(want, declaration+modelPath)
			}
			element := "<" + name + ">" + state.content + "</" + name + ">"
			assert.Equal(t, want, readTexts(t, withDeclared(t, document, path, element)), element)
		}
	}

	for path, item := range map[string]string{
		"finNFSe": "", "tpNFSeDebito": "", "tpNFSeCredito": "", "subst/chSubstda": "",
		"serv/locPrest/cLocPrestacao": "", "serv/cServ/cAtvSN": "", "serv/comExt/nDUIMP": "", "serv/comExt/nDUE": "",
		"serv/obra/inscImobFisc": "", "serv/obra/cCIB": "", "serv/obra/end/CEP": "", "serv/obra/end/endExt/cEndPost": "",
		"serv/atvEvento/idAtvEvt": "", "serv/infoCompl/idDocTec": "", "serv/infoCompl/docRef": "",
		"serv/infoCompl/xPed": "", "serv/infoCompl/xInfComp": "", "valores/trib/totTrib/indTotTrib": "",
		"serv/infoCompl/gItemPed/xItemPed":                    "serv/infoCompl/gItemPed/xItemPed[1]",
		"valores/vAjusteBC/documentos/docAjusteBC/tpAjusteBC": "valores/vAjusteBC/documentos/docAjusteBC[1]/tpAjusteBC",
	} {
		t.Run("should read, sanitize and limit "+path+" (C4)", func(t *testing.T) {
			t.Parallel()
			modelPath := path
			if item != "" {
				modelPath = item
			}
			check(t, path, modelPath, []state{
				{"", ""},
				{" \n\t ", ""},
				{"\n one\u200b\ttwo ", "one two"},
				{strings.Repeat("x", 2001), strings.Repeat("x", 1997) + "..."},
			})
		})
	}

	covered := 0
	for _, path := range decimalPaths {
		path, declared := strings.CutPrefix(path, declaration)
		if !declared || !strings.HasPrefix(path, "valores/vAjusteBC/") && !strings.HasPrefix(path, "valores/trib/totTrib/") {
			continue
		}
		covered++
		signed := path == "valores/vAjusteBC/vAjusteBCIBSCBSComExt"

		t.Run("should read, tell empty from zero and refuse an invalid "+path+" (C3, C10)", func(t *testing.T) {
			t.Parallel()
			states := []state{{"", ""}, {" \n ", ""}, {"0.00", "0.00"}, {"71.93", "71.93"}}
			causes := map[string]string{
				"1e5":              errAmountFormat.Error(),
				"NaN":              errAmountFormat.Error(),
				"1.234":            errAmountFraction.Error(),
				"1234567890123456": errAmountInteger.Error(),
			}
			if signed {
				states = append(states, state{"-71.93", "-71.93"})
			} else {
				causes["-1.00"] = errAmountNegative.Error()
			}
			check(t, path, path, states)

			name := path[strings.LastIndex(path, "/")+1:]
			for value, cause := range causes {
				invalid := withDeclared(t, document, path, "<"+name+">"+value+"</"+name+">")
				pdf, err := NewDanfseRenderer().Render([]byte(invalid))
				assert.EqualError(t, err, "pdf: "+declaration+path+": o valor '"+value+"' "+cause)
				assert.Nil(t, pdf)
			}
		})
	}
	assert.Equal(t, 10, covered)
}

func TestDeclaration_Repeated(t *testing.T) {
	t.Parallel()
	complete := readFixture(t, "nfse_v102_padrao.xml")
	for _, tc := range []struct{ name, parent string }{
		{"finNFSe", "infDPS"}, {"subst", "infDPS"}, {"obra", "serv"}, {"vAjusteBC", "valores"}, {"totTrib", "trib"},
	} {
		t.Run("should refuse a second "+tc.name+" (C7)", func(t *testing.T) {
			t.Parallel()
			opening := "<" + tc.name + ">"
			document := changed(t, complete, opening, "<"+tc.name+"/>"+opening)
			assertRefused(t, document, repeatedError(tc.name, lineOf(t, document, opening), tc.parent))
		})
	}
}
