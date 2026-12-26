package danfse

import (
	"fmt"
	"maps"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	propertyPath    = "IBSCBS/imovel"
	leasePath       = propertyPath + "/gLocacao"
	unitPath        = propertyPath + "/gUnidImob"
	goodsPath       = "IBSCBS/bensMoveis"
	condominiumPath = "IBSCBS/condominios"
	chargePath      = condominiumPath + "/gCobranca"
	discountPath    = condominiumPath + "/gDesconto"
)

// specialTexts is what the special fixture has in the groups of this file, by
// the path relative to infDPS.
func specialTexts() map[string]string {
	return map[string]string{
		"indDest":                        "0",
		"IBSCBS/cIndOp":                  "020201",
		"IBSCBS/valores/trib/CST":        "200",
		"IBSCBS/valores/trib/cClassTrib": "200027",
		propertyPath + "/cMun":           "4113700",
		leasePath + "/pCopropriedade":    "50.00",
		leasePath + "/vTotOper":          "12000.00",
		leasePath + "/vDescIncondTot":    "400.00",
		leasePath + "/vDescCondTot":      "200.00",
		leasePath + "/dVencOrig":         "2026-12-20",
		unitPath + "[1]/inscImobFisc":    "IMOB-0301-9",
		unitPath + "[1]/cCIB":            "FICT0301",
		unitPath + "[2]/end/CEP":         "86010000",
		unitPath + "[2]/end/xLgr":        "AVENIDA DOS CAFEZAIS IMAGINARIOS",
		unitPath + "[2]/end/nro":         "2050",
		unitPath + "[2]/end/xCpl":        "SALA 302",
		unitPath + "[2]/end/xBairro":     "CENTRO HISTORICO FICTICIO",
		goodsPath + "[1]/cNCMBemMovel":   "94033000",
		goodsPath + "[1]/xNCMBemMovel":   "Estação de trabalho de madeira.",
		goodsPath + "[1]/qtdNCMBemMovel": "12",
		goodsPath + "[2]/cNCMBemMovel":   "84713012",
		goodsPath + "[2]/xNCMBemMovel":   "Computador portátil.",
		goodsPath + "[2]/qtdNCMBemMovel": "4",
		condominiumPath + "/dVencOrig":   "2026-12-15",
		chargePath + "[1]/tpCobranca":    "01",
		chargePath + "[1]/vCobranca":     "4500.00",
		chargePath + "[2]/tpCobranca":    "05",
		chargePath + "[2]/vCobranca":     "900.00",
		chargePath + "[3]/tpCobranca":    "99",
		chargePath + "[3]/xTpCobranca":   "Pintura da fachada.",
		chargePath + "[3]/vCobranca":     "600.00",
		discountPath + "[1]/tpDesconto":  "1",
		discountPath + "[1]/xTpDesconto": "Abatimento do conselho.",
		discountPath + "[1]/vDesconto":   "200.00",
		discountPath + "[2]/tpDesconto":  "2",
		discountPath + "[2]/xTpDesconto": "Pagamento em dia.",
		discountPath + "[2]/vDesconto":   "100.00",
	}
}

func lastName(path string) string {
	return path[strings.LastIndex(path, "/")+1:]
}

// withList replaces every item of a list of the special fixture, whose items
// follow one another and whose name appears nowhere else.
func withList(t *testing.T, document, name, items string) string {
	t.Helper()
	closing := "</" + name + ">"
	start, end := strings.Index(document, "<"+name+">"), strings.LastIndex(document, closing)
	require.Positive(t, start)
	require.Greater(t, end, start)
	return document[:start] + items + document[end+len(closing):]
}

func TestSpecial_Read(t *testing.T) {
	t.Parallel()
	complete := readFixture(t, "nfse_v102_especial.xml")

	t.Run("should read from the special invoice what the page shows and nothing else", func(t *testing.T) {
		t.Parallel()
		got := map[string]string{}
		for path, value := range readTexts(t, complete) {
			name, declared := strings.CutPrefix(path, declaration)
			if declared && (name == "indDest" || strings.HasPrefix(name, "IBSCBS/")) {
				got[name] = value
			}
		}
		assert.Equal(t, specialTexts(), got)
		assertAccepted(t, complete)
	})

	t.Run("should have a service code of the special page (C21)", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, "990301", readTexts(t, complete)[declaration+"serv/cServ/cTribNac"])
	})

	for _, tc := range []struct {
		name, element string
		want          map[string]string
	}{
		{"by its property code", "<gUnidImob><cCIB>FICT0777</cCIB></gUnidImob>",
			map[string]string{unitPath + "[1]/cCIB": "FICT0777"}},
		{"by its address, without a complement", "<gUnidImob><end><CEP>86020000</CEP><xLgr>RUA NOVA</xLgr><nro>9</nro>" +
			"<xBairro>CENTRO</xBairro></end></gUnidImob>",
			map[string]string{unitPath + "[1]/end/CEP": "86020000", unitPath + "[1]/end/xLgr": "RUA NOVA",
				unitPath + "[1]/end/nro": "9", unitPath + "[1]/end/xBairro": "CENTRO"}},
		{"without any field", "<gUnidImob/><gUnidImob><end/></gUnidImob>", nil},
	} {
		t.Run("should read a unit "+tc.name, func(t *testing.T) {
			t.Parallel()
			document := withList(t, complete, "gUnidImob", tc.element)
			assert.Equal(t, declaredWith(readTexts(t, complete), unitPath, tc.want), readTexts(t, document))
			assertAccepted(t, document)
		})
	}

	for _, path := range []string{
		propertyPath, leasePath, condominiumPath, "IBSCBS/valores", "IBSCBS/valores/trib", "IBSCBS",
	} {
		t.Run("should keep the rest when "+path+" is absent or empty (C1, C11)", func(t *testing.T) {
			t.Parallel()
			want := declaredWith(readTexts(t, complete), path, nil)
			for _, element := range []string{"", "<" + lastName(path) + "/>"} {
				document := withDeclared(t, complete, path, element)
				assert.Equal(t, want, readTexts(t, document))
				assertAccepted(t, document)
			}
		})
	}

	for _, path := range []string{unitPath, goodsPath, chargePath, discountPath} {
		t.Run("should keep the rest when the list "+path+" is absent or empty (C1, C11)", func(t *testing.T) {
			t.Parallel()
			want := declaredWith(readTexts(t, complete), path, nil)
			for _, items := range []string{"", "<" + lastName(path) + "/>"} {
				document := withList(t, complete, lastName(path), items)
				assert.Equal(t, want, readTexts(t, document))
				assertAccepted(t, document)
			}
		})
	}

	t.Run("should keep the classification of gIBSCBS apart (C2)", func(t *testing.T) {
		t.Parallel()
		got := readTexts(t, changed(t, complete, "<gIBSCBS/>", "<gIBSCBS><cClassTrib>000001</cClassTrib></gIBSCBS>"))
		assert.Equal(t, "200027", got[declaration+"IBSCBS/valores/trib/cClassTrib"])
		assert.Equal(t, "000001", got[declaration+"IBSCBS/valores/trib/gIBSCBS/cClassTrib"])
	})

	t.Run("should draw an invoice whose unused amounts are malformed (C3)", func(t *testing.T) {
		t.Parallel()
		document := changed(t, complete, "<vDetCobranca>3000.00<", "<vDetCobranca>12,5%<")
		document = changed(t, document, "<vAjusteBCLocImoveis>300.00<", "<vAjusteBCLocImoveis>12,5%<")
		assert.Equal(t, readTexts(t, complete), readTexts(t, document))
		assertAccepted(t, document)
	})
}

func TestSpecial_Lists(t *testing.T) {
	t.Parallel()
	complete := readFixture(t, "nfse_v102_especial.xml")

	for _, tc := range []struct {
		path string
		size int
		// item is the element at position i and what is read from it.
		item func(i int) (string, map[string]string)
		// amount is the decimal field of the item, if it has one.
		amount string
	}{
		{path: unitPath, size: 99, item: func(i int) (string, map[string]string) {
			if i%2 == 0 {
				return fmt.Sprintf("<gUnidImob><end><CEP>%08d</CEP><xLgr> Rua\n%d </xLgr></end></gUnidImob>", i, i),
					map[string]string{"end/CEP": fmt.Sprintf("%08d", i), "end/xLgr": fmt.Sprintf("Rua %d", i)}
			}
			return fmt.Sprintf("<gUnidImob><inscImobFisc> I\u200b%d </inscImobFisc><cCIB>C%07d</cCIB></gUnidImob>", i, i),
				map[string]string{"inscImobFisc": fmt.Sprintf("I%d", i), "cCIB": fmt.Sprintf("C%07d", i)}
		}},
		{path: goodsPath, size: 1000, item: func(i int) (string, map[string]string) {
			return fmt.Sprintf("<bensMoveis><cNCMBemMovel>%08d</cNCMBemMovel><xNCMBemMovel> Bem\u200b\n%d </xNCMBemMovel>"+
					"<qtdNCMBemMovel>%d</qtdNCMBemMovel></bensMoveis>", i, i, i%999+1),
				map[string]string{"cNCMBemMovel": fmt.Sprintf("%08d", i), "xNCMBemMovel": fmt.Sprintf("Bem %d", i),
					"qtdNCMBemMovel": fmt.Sprint(i%999 + 1)}
		}},
		{path: chargePath, size: 20, amount: "vCobranca", item: func(i int) (string, map[string]string) {
			return fmt.Sprintf("<gCobranca><tpCobranca>99</tpCobranca><xTpCobranca> Taxa\u200b\n%d </xTpCobranca>"+
					"<vCobranca>%d.00</vCobranca></gCobranca>", i, i),
				map[string]string{"tpCobranca": "99", "xTpCobranca": fmt.Sprintf("Taxa %d", i), "vCobranca": fmt.Sprintf("%d.00", i)}
		}},
		{path: discountPath, size: 10, amount: "vDesconto", item: func(i int) (string, map[string]string) {
			return fmt.Sprintf("<gDesconto><tpDesconto>%d</tpDesconto><xTpDesconto> Desconto\u200b\n%d </xTpDesconto>"+
					"<vDesconto>%d.00</vDesconto></gDesconto>", i%2+1, i, i),
				map[string]string{"tpDesconto": fmt.Sprint(i%2 + 1), "xTpDesconto": fmt.Sprintf("Desconto %d", i),
					"vDesconto": fmt.Sprintf("%d.00", i)}
		}},
	} {
		var items strings.Builder
		want := map[string]string{}
		for i := 1; i <= tc.size; i++ {
			element, texts := tc.item(i)
			items.WriteString(element)
			for name, text := range texts {
				want[fmt.Sprintf("%s[%d]/%s", tc.path, i, name)] = text
			}
		}
		document := withList(t, complete, lastName(tc.path), items.String())

		t.Run(fmt.Sprintf("should read and sanitize %d items of %s in order (C4, C7)", tc.size, tc.path), func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, declaredWith(readTexts(t, complete), tc.path, want), readTexts(t, document))
			assertAccepted(t, document)
		})

		if tc.amount == "" {
			continue
		}
		t.Run("should refuse an invalid amount in the last item of "+tc.path+" (C3, C10)", func(t *testing.T) {
			t.Parallel()
			valid := fmt.Sprintf("<%s>%d.00<", tc.amount, tc.size)
			_, err := NewDanfseRenderer().Render([]byte(changed(t, document, valid, "<"+tc.amount+">1e5<")))
			assert.EqualError(t, err, fmt.Sprintf("pdf: %s%s[%d]/%s: o valor '1e5' %s",
				declaration, tc.path, tc.size, tc.amount, errAmountFormat))
		})
	}
}

// TestSpecial_FieldStates goes through each new field, in the element that the
// fixture has it.
func TestSpecial_FieldStates(t *testing.T) {
	t.Parallel()
	complete := readFixture(t, "nfse_v102_especial.xml")
	original := readTexts(t, complete)
	position := regexp.MustCompile(`\[\d+\]`)
	decimals := map[string]bool{}
	for _, path := range decimalPaths {
		decimals[position.ReplaceAllString(path, "")] = true
	}

	covered := 0
	for path, value := range specialTexts() {
		decimal := decimals[declaration+position.ReplaceAllString(path, "")]
		if decimal {
			covered++
		}
		t.Run("should read each state of "+path+" (C3, C4)", func(t *testing.T) {
			t.Parallel()
			name := lastName(path)
			element := "<" + name + ">" + value + "</" + name + ">"
			require.Equal(t, 1, strings.Count(complete, element))
			with := func(content string) string {
				return changed(t, complete, element, "<"+name+">"+content+"</"+name+">")
			}

			states := map[string]string{"": "", " \n\t ": ""}
			if decimal {
				maps.Copy(states, map[string]string{"0.00": "0.00", "71.93": "71.93"})
			} else {
				maps.Copy(states, map[string]string{
					"\n one\u200b\ttwo ":      "one two",
					strings.Repeat("x", 2001): strings.Repeat("x", 1997) + "...",
				})
			}
			for content, read := range states {
				want := maps.Clone(original)
				want[declaration+path] = read
				if read == "" {
					delete(want, declaration+path)
				}
				assert.Equal(t, want, readTexts(t, with(content)), "%q", content)
			}
			absent := maps.Clone(original)
			delete(absent, declaration+path)
			assert.Equal(t, absent, readTexts(t, changed(t, complete, element, "")))

			if !decimal {
				return
			}
			for content, cause := range map[string]error{
				"1e5": errAmountFormat, "NaN": errAmountFormat, "-1.00": errAmountNegative,
				"1.234": errAmountFraction, "1234567890123456": errAmountInteger,
			} {
				pdf, err := NewDanfseRenderer().Render([]byte(with(content)))
				assert.EqualError(t, err, fmt.Sprintf("pdf: %s%s: o valor '%s' %s", declaration, path, content, cause))
				assert.Nil(t, pdf)
			}
		})
	}
	assert.Equal(t, 9, covered, "4 of the lease, 3 charges and 2 discounts")
}

func TestSpecial_Repeated(t *testing.T) {
	t.Parallel()
	complete := readFixture(t, "nfse_v102_especial.xml")
	for _, tc := range []struct{ element, name, parent string }{
		{"<indDest>0</indDest>", "indDest", "infDPS"},
		{"<imovel>", "imovel", "IBSCBS"},
		{"<gLocacao>", "gLocacao", "imovel"},
		{"<cCIB>FICT0301</cCIB>", "cCIB", "gUnidImob"},
		{"<CEP>86010000</CEP>", "CEP", "end"},
		{"<condominios>", "condominios", "IBSCBS"},
		{"<vCobranca>600.00</vCobranca>", "vCobranca", "gCobranca"},
		{"<cClassTrib>200027</cClassTrib>", "cClassTrib", "trib"},
	} {
		t.Run("should refuse a second "+tc.name+" in "+tc.parent+" (C7)", func(t *testing.T) {
			t.Parallel()
			document := changed(t, complete, tc.element, "<"+tc.name+"/>\n"+tc.element)
			assertRefused(t, document, repeatedError(tc.name, lineOf(t, document, tc.element), tc.parent))
		})
	}
}
