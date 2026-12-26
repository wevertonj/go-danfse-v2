package danfse

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	taxGroup    = "infNFSe/IBSCBS"
	amountGroup = "infNFSe/valores"
)

// notPrintedGroups are the groups of totCIBS that no cell of the page shows.
// gTribCompraGov repeats names of the ones that do, with other values.
const notPrintedGroups = "<gTribRegular><pAliqEfeRegIBSUF>91.01</pAliqEfeRegIBSUF><vTribRegIBSUF>91.02</vTribRegIBSUF></gTribRegular>" +
	"<gTribCompraGov><pIBSUF>92.01</pIBSUF><vIBSUF>92.02</vIBSUF><pIBSMun>92.03</pIBSMun><vIBSMun>92.04</vIBSMun>" +
	"<pCBS>92.05</pCBS><vCBS>92.06</vCBS></gTribCompraGov>"

// inGroup applies edit to the content of a group of infNFSe, and only there:
// the DPS has groups and elements of the same names.
func inGroup(t *testing.T, document, group string, edit func(content string) string) string {
	t.Helper()
	name := strings.TrimPrefix(group, "infNFSe/")
	issuer, rest, found := strings.Cut(document, "</emit>")
	require.True(t, found)
	before, rest, found := strings.Cut(rest, "<"+name+">")
	require.True(t, found)
	require.NotContains(t, before, "<DPS")
	end := strings.Index(rest, "</"+name+">")
	if group == taxGroup { // it has a group called valores, but none called IBSCBS
		require.Less(t, end, strings.Index(rest, "<DPS"))
	}
	require.Positive(t, end)
	return issuer + "</emit>" + before + "<" + name + ">" + edit(rest[:end]) + rest[end:]
}

// withElement replaces the whole element called name inside a group of infNFSe.
func withElement(t *testing.T, document, group, name, element string) string {
	t.Helper()
	return inGroup(t, document, group, func(content string) string {
		before, rest, found := strings.Cut(content, "<"+name+">")
		require.True(t, found, name)
		_, after, found := strings.Cut(rest, "</"+name+">")
		require.True(t, found, name)
		require.NotContains(t, after, "<"+name+">", "the name has to be unique in the group")
		return before + element + after
	})
}

// completeInvoice is the v1.02 fixture with the optional field it lacks.
func completeInvoice(t *testing.T) string {
	t.Helper()
	return inGroup(t, readFixture(t, "nfse_v102_padrao.xml"), taxGroup, func(content string) string {
		return changed(t, content, "<vCalcAjusteBCIBSCBS>",
			"<vCalcAjusteBCLocImoveis>350.00</vCalcAjusteBCLocImoveis><vCalcAjusteBCIBSCBS>")
	})
}

// completeGroup is what completeInvoice has in infNFSe/IBSCBS.
func completeGroup() NFSeIBSCBSNode {
	var group NFSeIBSCBSNode
	group.CLocalidadeIncid = "3509502"
	group.XLocalidadeIncid = "Campinas"
	group.Valores.VBC = "8293.25"
	group.Valores.VCalcAjusteBCLocImoveis = "350.00"
	group.Valores.VCalcAjusteBCIBSCBS = "400.00"
	group.Valores.VReceitaBrutaSN = "9100.00"
	group.Valores.UF.PIBSUF = "0.10"
	group.Valores.UF.PRedAliqUF = "40.00"
	group.Valores.UF.PAliqEfetUF = "0.06"
	group.Valores.Mun.PIBSMun = "0.20"
	group.Valores.Mun.PRedAliqMun = "50.00"
	group.Valores.Mun.PAliqEfetMun = "0.10"
	group.Valores.Fed.PCBS = "0.90"
	group.Valores.Fed.PRedAliqCBS = "30.00"
	group.Valores.Fed.PAliqEfetCBS = "0.63"
	group.TotCIBS.VTotNF = "7657.50"
	group.TotCIBS.GIBS.VIBSTot = "13.27"
	group.TotCIBS.GIBS.GIBSUFTot.VIBSUF = "4.98"
	group.TotCIBS.GIBS.GIBSMunTot.VIBSMun = "8.29"
	group.TotCIBS.GCBS.VCBS = "52.25"
	group.TotCIBS.GTribSN.PIBSSN = "0.15"
	group.TotCIBS.GTribSN.VIBSSN = "13.65"
	group.TotCIBS.GTribSN.PCBSSN = "1.20"
	group.TotCIBS.GTribSN.VCBSSN = "109.20"
	return group
}

func parsed(t *testing.T, document string) InfNFSeNode {
	t.Helper()
	nfse, err := ParseXML([]byte(document))
	require.NoError(t, err)
	return nfse.InfNFSe
}

func TestInvoiceIBSCBS_Read(t *testing.T) {
	t.Parallel()
	complete := completeInvoice(t)

	t.Run("should read the complete group", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, completeGroup(), parsed(t, complete).IBSCBS)
		assertAccepted(t, complete)
	})

	t.Run("should read a group that has only what the schema requires", func(t *testing.T) {
		t.Parallel()
		var want NFSeIBSCBSNode
		want.TotCIBS.VTotNF = "7657.50"
		document := inGroup(t, complete, taxGroup, func(string) string {
			return "<totCIBS><vTotNF>7657.50</vTotNF></totCIBS>"
		})
		assert.Equal(t, want, parsed(t, document).IBSCBS)
		assertAccepted(t, document)
	})

	t.Run("should read amounts that have only what the schema requires", func(t *testing.T) {
		t.Parallel()
		want := completeGroup()
		want.Valores.VBC, want.Valores.VCalcAjusteBCLocImoveis = "", ""
		want.Valores.VCalcAjusteBCIBSCBS, want.Valores.VReceitaBrutaSN = "", ""
		want.Valores.UF.PRedAliqUF, want.Valores.Mun.PRedAliqMun, want.Valores.Fed.PRedAliqCBS = "", "", ""
		document := withElement(t, complete, taxGroup, "valores", "<valores>"+
			"<uf><pIBSUF>0.10</pIBSUF><pAliqEfetUF>0.06</pAliqEfetUF></uf>"+
			"<mun><pIBSMun>0.20</pIBSMun><pAliqEfetMun>0.10</pAliqEfetMun></mun>"+
			"<fed><pCBS>0.90</pCBS><pAliqEfetCBS>0.63</pAliqEfetCBS></fed></valores>")
		assert.Equal(t, want, parsed(t, document).IBSCBS)
		assertAccepted(t, document)
	})

	t.Run("should read nothing when the group is absent or empty", func(t *testing.T) {
		t.Parallel()
		empty := inGroup(t, complete, taxGroup, func(string) string { return "" })
		for _, document := range []string{empty, changed(t, empty, "<IBSCBS></IBSCBS>", "")} {
			got := parsed(t, document)
			assert.Zero(t, got.IBSCBS)
			assert.Equal(t, "020201", got.DPS.InfDPS.IBSCBS.CIndOp)
			assertAccepted(t, document)
		}
	})

	for name, clear := range map[string]func(group *NFSeIBSCBSNode){
		"valores":    func(group *NFSeIBSCBSNode) { group.Valores = NFSeIBSCBSNode{}.Valores },
		"uf":         func(group *NFSeIBSCBSNode) { group.Valores.UF = NFSeIBSCBSNode{}.Valores.UF },
		"mun":        func(group *NFSeIBSCBSNode) { group.Valores.Mun = NFSeIBSCBSNode{}.Valores.Mun },
		"fed":        func(group *NFSeIBSCBSNode) { group.Valores.Fed = NFSeIBSCBSNode{}.Valores.Fed },
		"gIBS":       func(group *NFSeIBSCBSNode) { group.TotCIBS.GIBS = NFSeIBSCBSNode{}.TotCIBS.GIBS },
		"gIBSUFTot":  func(group *NFSeIBSCBSNode) { group.TotCIBS.GIBS.GIBSUFTot.VIBSUF = "" },
		"gIBSMunTot": func(group *NFSeIBSCBSNode) { group.TotCIBS.GIBS.GIBSMunTot.VIBSMun = "" },
		"gCBS":       func(group *NFSeIBSCBSNode) { group.TotCIBS.GCBS.VCBS = "" },
		"gTribSN":    func(group *NFSeIBSCBSNode) { group.TotCIBS.GTribSN = NFSeIBSCBSNode{}.TotCIBS.GTribSN },
	} {
		t.Run("should keep the rest when "+name+" is absent or empty (C1)", func(t *testing.T) {
			t.Parallel()
			want := completeGroup()
			clear(&want)
			for _, element := range []string{"", "<" + name + "/>"} {
				document := withElement(t, complete, taxGroup, name, element)
				assert.Equal(t, want, parsed(t, document).IBSCBS)
				assertAccepted(t, document)
			}
		})
	}

	t.Run("should not take values from the groups the page does not show", func(t *testing.T) {
		t.Parallel()
		document := inGroup(t, complete, taxGroup, func(content string) string {
			content = changed(t, content, "</vIBSTot>",
				"</vIBSTot><gIBSCredPres><pCredPresIBS>93.01</pCredPresIBS><vCredPresIBS>93.02</vCredPresIBS></gIBSCredPres>")
			content = changed(t, content, "<vIBSUF>", "<vDifUF>93.03</vDifUF><vIBSUF>")
			content = changed(t, content, "<vIBSMun>", "<vDifMun>93.04</vDifMun><vIBSMun>")
			content = changed(t, content, "<vCBS>",
				"<gCBSCredPres><pCredPresCBS>93.05</pCredPresCBS><vCredPresCBS>93.06</vCredPresCBS></gCBSCredPres><vDifCBS>93.07</vDifCBS><vCBS>")
			return changed(t, content, "</gCBS>", "</gCBS>"+notPrintedGroups)
		})
		assert.Equal(t, completeGroup(), parsed(t, document).IBSCBS)
		// Without the group that is read, the other one must not stand in for it.
		want := completeGroup()
		want.TotCIBS.GCBS.VCBS = ""
		assert.Equal(t, want, parsed(t, withElement(t, document, taxGroup, "gCBS", "")).IBSCBS)
	})

	t.Run("should keep the group of the DPS apart from the one of the invoice (C2)", func(t *testing.T) {
		t.Parallel()
		const older = "<cLocalidadeIncid>1000001</cLocalidadeIncid><xLocalidadeIncid>Older City</xLocalidadeIncid>" +
			"<totCIBS><vTotNF>1.01</vTotNF><gIBS><vIBSTot>1.02</vIBSTot></gIBS></totCIBS><cIndOp>020201</cIndOp>"
		got := parsed(t, changed(t, complete, "<cIndOp>020201</cIndOp>", older))

		assert.Equal(t, completeGroup(), got.IBSCBS)
		assert.Equal(t, "1000001", got.DPS.InfDPS.IBSCBS.CLocalidadeIncid)
		assert.Equal(t, "Older City", got.DPS.InfDPS.IBSCBS.XLocalidadeIncid)
		assert.Equal(t, "1.01", got.DPS.InfDPS.IBSCBS.TotCIBS.VTotNF)
		assert.Equal(t, "1.02", got.DPS.InfDPS.IBSCBS.TotCIBS.GIBS.VIBSTot)
	})
}

func TestInvoiceAmounts_Read(t *testing.T) {
	t.Parallel()
	complete := completeInvoice(t)
	want := Valores{
		VCalcAjusteBCISSQN: "1200.00", TpBM: "2", VCalcBM: "800.00", VBC: "7200.00",
		PAliqAplic: "5.00", VISSQN: "360.00", VTotalRet: "1642.50", VLiq: "7657.50",
	}

	t.Run("should read the complete group", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, want, parsed(t, complete).Valores)
	})

	t.Run("should read a group that has only what the schema requires", func(t *testing.T) {
		t.Parallel()
		document := inGroup(t, complete, amountGroup, func(string) string { return "<vLiq>7657.50</vLiq>" })
		assert.Equal(t, Valores{VLiq: "7657.50"}, parsed(t, document).Valores)
		assertAccepted(t, document)
	})

	t.Run("should keep the older name of the adjustment apart (C2)", func(t *testing.T) {
		t.Parallel()
		both := want
		both.VCalcDR = "77.00"
		document := inGroup(t, complete, amountGroup, func(content string) string {
			return "<vCalcDR>77.00</vCalcDR>" + content
		})
		assert.Equal(t, both, parsed(t, document).Valores)
	})
}

// TestInvoiceDecimals_States goes through each new amount and percentage.
func TestInvoiceDecimals_States(t *testing.T) {
	t.Parallel()
	complete := completeInvoice(t)

	covered := 0
	for _, path := range decimalPaths {
		group := taxGroup
		if path == "infNFSe/valores/vCalcAjusteBCISSQN" {
			group = amountGroup
		} else if !strings.HasPrefix(path, taxGroup+"/") {
			continue
		}
		// The current invoice does not bring the older names.
		if strings.HasSuffix(path, "/vCalcReeRepRes") || strings.HasSuffix(path, "/vCalcDedRedIBSCBS") {
			continue
		}
		covered++
		name := path[strings.LastIndex(path, "/")+1:]

		t.Run("should read, tell absent from zero and refuse an invalid "+path+" (C3, C10)", func(t *testing.T) {
			t.Parallel()
			// values lists the text of every field by its path.
			values := func(info InfNFSeNode) map[string]string {
				all := map[string]string{}
				for _, field := range leavesOf(t, &NFSe{InfNFSe: info}) {
					all[field.path] = field.value.String()
				}
				return all
			}
			for _, state := range []struct{ element, want string }{
				{"", ""},
				{"<" + name + "></" + name + ">", ""},
				{"<" + name + ">0.00</" + name + ">", "0.00"},
				{"<" + name + ">71.93</" + name + ">", "71.93"},
			} {
				document := withElement(t, complete, group, name, state.element)
				want := values(parsed(t, complete))
				require.NotEmpty(t, want[path])
				want[path] = state.want

				nfse, err := ParseXML([]byte(document))
				require.NoError(t, err)
				require.NoError(t, normalizeInvoice(nfse))
				assert.Equal(t, want, values(nfse.InfNFSe), state.element)
			}

			for value, cause := range map[string]string{
				"1e5":              errAmountFormat.Error(),
				"-1.00":            errAmountNegative.Error(),
				"1.234":            errAmountFraction.Error(),
				"1234567890123456": errAmountInteger.Error(),
			} {
				nfse, err := ParseXML([]byte(withElement(t, complete, group, name, "<"+name+">"+value+"</"+name+">")))
				require.NoError(t, err)
				assert.EqualError(t, normalizeInvoice(nfse), path+": o valor '"+value+"' "+cause)
			}
		})
	}
	assert.Equal(t, 23, covered)
}

func TestInvoiceIBSCBS_Refusal(t *testing.T) {
	t.Parallel()
	complete := completeInvoice(t)
	render := func(document string) error {
		pdf, err := NewDanfseRenderer().Render([]byte(document))
		assert.Nil(t, pdf)
		return err
	}

	t.Run("should refuse to draw an invalid amount (C3, C10)", func(t *testing.T) {
		t.Parallel()
		assert.EqualError(t, render(withElement(t, complete, taxGroup, "vIBSSN", "<vIBSSN>NaN</vIBSSN>")),
			"pdf: infNFSe/IBSCBS/totCIBS/gTribSN/vIBSSN: o valor 'NaN' "+errAmountFormat.Error())
	})

	t.Run("should refuse to draw an invalid percentage (C3, C10)", func(t *testing.T) {
		t.Parallel()
		assert.EqualError(t, render(withElement(t, complete, taxGroup, "pIBSSN", "<pIBSSN>12,5%</pIBSSN>")),
			"pdf: infNFSe/IBSCBS/totCIBS/gTribSN/pIBSSN: o valor '12,5%' "+errAmountFormat.Error())
	})

	t.Run("should draw an invoice whose unused reducer is not an amount (C3)", func(t *testing.T) {
		t.Parallel()
		document := inGroup(t, complete, taxGroup, func(content string) string {
			return changed(t, content, "</xLocalidadeIncid>", "</xLocalidadeIncid><pRedutor>12,5%</pRedutor>")
		})
		assertAccepted(t, document)
	})

	t.Run("should refuse a second group or a second amount (C7)", func(t *testing.T) {
		t.Parallel()
		groups := changed(t, complete, "<DPS versao", "<IBSCBS></IBSCBS><DPS versao")
		assert.EqualError(t, render(groups),
			"pdf: "+repeatedError("IBSCBS", lineOf(t, groups, "<IBSCBS></IBSCBS>"), "infNFSe"))

		amounts := withElement(t, complete, taxGroup, "vCBSSN", "<vCBSSN>1.00</vCBSSN><vCBSSN>2.00</vCBSSN>")
		assert.EqualError(t, render(amounts),
			"pdf: "+repeatedError("vCBSSN", lineOf(t, amounts, "<vCBSSN>2.00"), "gTribSN"))
	})
}

func TestInvoiceTexts(t *testing.T) {
	t.Parallel()
	complete := completeInvoice(t)

	for _, tc := range []struct {
		element string
		filled  string
		field   func(info *InfNFSeNode) *string
	}{
		{"<xTribMun>Reforma de edificação não residencial.</xTribMun>", "Reforma de edificação não residencial.",
			func(info *InfNFSeNode) *string { return &info.XTribMun }},
		{"<xNBS>Serviços de construção de edificações não residenciais.</xNBS>", "Serviços de construção de edificações não residenciais.",
			func(info *InfNFSeNode) *string { return &info.XNBS }},
		{"<xOutInf>Nota sujeita à fiscalização do município de incidência.</xOutInf>", "Nota sujeita à fiscalização do município de incidência.",
			func(info *InfNFSeNode) *string { return &info.XOutInf }},
		{"<cLocalidadeIncid>3509502</cLocalidadeIncid>", "3509502",
			func(info *InfNFSeNode) *string { return &info.IBSCBS.CLocalidadeIncid }},
		{"<xLocalidadeIncid>Campinas</xLocalidadeIncid>", "Campinas",
			func(info *InfNFSeNode) *string { return &info.IBSCBS.XLocalidadeIncid }},
	} {
		name := tc.element[1:strings.Index(tc.element, ">")]
		t.Run("should read, sanitize and limit "+name+" (C4)", func(t *testing.T) {
			t.Parallel()
			original := parsed(t, complete)
			require.Equal(t, tc.filled, *tc.field(&original))

			for _, state := range []struct{ element, want string }{
				{"", ""},
				{"<" + name + "></" + name + ">", ""},
				{"<" + name + "> \n\t </" + name + ">", ""},
				{"<" + name + ">\n one\u200b\ttwo </" + name + ">", "one two"},
				{"<" + name + ">" + strings.Repeat("x", 2001) + "</" + name + ">", strings.Repeat("x", 1997) + "..."},
			} {
				nfse, err := ParseXML([]byte(changed(t, complete, tc.element, state.element)))
				require.NoError(t, err)
				require.NoError(t, normalizeInvoice(nfse))
				assert.Equal(t, state.want, *tc.field(&nfse.InfNFSe))

				*tc.field(&nfse.InfNFSe) = tc.filled
				assert.Equal(t, original, nfse.InfNFSe, "no other field may change")
			}
		})
	}

	t.Run("should keep the information of the municipality apart from the older position (C2)", func(t *testing.T) {
		t.Parallel()
		got := parsed(t, changed(t, complete, "<xInfComp>", "<xOutInf>older position</xOutInf><xInfComp>"))
		assert.Equal(t, "Nota sujeita à fiscalização do município de incidência.", got.XOutInf)
		assert.Equal(t, "older position", got.DPS.InfDPS.Serv.InfoCompl.XOutInf)

		old := parsed(t, readFixture(t, "mock_danfse_textos_longos.xml"))
		assert.Empty(t, old.XOutInf)
		assert.NotEmpty(t, old.DPS.InfDPS.Serv.InfoCompl.XOutInf)
	})
}
