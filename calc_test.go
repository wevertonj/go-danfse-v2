package danfse

import (
	"maps"
	"math"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Paths of what the calculations read, by the names the layout gives them.
const (
	pathPeriod          = declaration + "dCompet"
	pathCSLL            = declaration + "valores/trib/tribFed/vRetCSLL"
	pathPIS             = declaration + "valores/trib/tribFed/piscofins/vPis"
	pathCOFINS          = declaration + "valores/trib/tribFed/piscofins/vCofins"
	pathRetention       = declaration + "valores/trib/tribFed/piscofins/tpRetPisCofins"
	pathDiscount        = declaration + "valores/vDescCondIncond/vDescIncond"
	pathDeclaredAdjust  = declaration + "valores/vAjusteBC/vAjusteBCISSQN"
	pathForeignTrade    = declaration + "valores/vAjusteBC/vAjusteBCIBSCBSComExt"
	pathOlderDeclared   = declaration + "valores/vDedRed/vDR"
	pathOperation       = declaration + "IBSCBS/cIndOp"
	pathCalculatedISSQN = "infNFSe/valores/vCalcAjusteBCISSQN"
	pathOlderCalculated = "infNFSe/valores/vCalcDR"
	pathISSQN           = "infNFSe/valores/vISSQN"
	pathNet             = "infNFSe/valores/vLiq"
	pathBaseAdjust      = "infNFSe/IBSCBS/valores/vCalcAjusteBCIBSCBS"
	pathRentAdjust      = "infNFSe/IBSCBS/valores/vCalcAjusteBCLocImoveis"
	pathIBS             = "infNFSe/IBSCBS/totCIBS/gIBS/vIBSTot"
	pathCBS             = "infNFSe/IBSCBS/totCIBS/gCBS/vCBS"
	pathTotal           = "infNFSe/IBSCBS/totCIBS/vTotNF"
)

// calculated reads an invoice with the given texts the way Render does and
// calculates it.
func calculated(t *testing.T, texts map[string]string) calculation {
	t.Helper()
	return calculatedFrom(t, documentOf(texts))
}

func calculatedFrom(t *testing.T, document string) calculation {
	t.Helper()
	nfse, err := ParseXML([]byte(document))
	require.NoError(t, err)
	require.NoError(t, normalizeInvoice(nfse))
	result, err := calculate(nfse)
	require.NoError(t, err)
	return result
}

// present lists the results that have a value, as they are printed.
func present(result calculation) map[string]string {
	all := map[string]string{
		"retained":       result.socialContributionsRetained.String(),
		"PIS":            result.ownPIS.String(),
		"COFINS":         result.ownCOFINS.String(),
		"ISSQN":          result.issqnAdjustments.String(),
		"base":           result.baseAdjustments.String(),
		"base (special)": result.baseAdjustmentsSpecial.String(),
		"IBS/CBS":        result.ibsCBSTotal.String(),
		"net":            result.netWithIBSCBS.String(),
	}
	maps.DeleteFunc(all, func(_, text string) bool { return text == "-" })
	return all
}

func TestCalculate_SocialContributions(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		code, csll, pis, cofins                string
		wantRetained, wantOwnPIS, wantOwnCOFIN string
	}{
		{"1", "1.01", "20.02", "300.03", "R$ 321,06", "R$ 0,00", "R$ 0,00"},
		{"1", "1.01", "", "", "R$ 1,01", "R$ 0,00", "R$ 0,00"},
		{"1", "", "20.02", "", "R$ 20,02", "R$ 0,00", "R$ 0,00"},
		{"1", "", "", "300.03", "R$ 300,03", "R$ 0,00", "R$ 0,00"},
		{"1", "0.00", "", "", "R$ 0,00", "R$ 0,00", "R$ 0,00"},
		{"1", "", "", "", "-", "R$ 0,00", "R$ 0,00"},
		{"0", "1.01", "20.02", "300.03", "R$ 1,01", "R$ 20,02", "R$ 300,03"},
		{"2", "1.01", "20.02", "300.03", "R$ 1,01", "R$ 20,02", "R$ 300,03"},
		{"3", "1.01", "20.02", "300.03", "R$ 1,01", "R$ 20,02", "R$ 300,03"},
		{"4", "1.01", "20.02", "300.03", "R$ 1,01", "R$ 20,02", "R$ 300,03"},
		{"5", "1.01", "20.02", "300.03", "R$ 1,01", "R$ 20,02", "R$ 300,03"},
		{"6", "1.01", "20.02", "300.03", "R$ 1,01", "R$ 20,02", "R$ 300,03"},
		{"7", "1.01", "20.02", "300.03", "R$ 1,01", "R$ 20,02", "R$ 300,03"},
		{"8", "1.01", "20.02", "300.03", "R$ 1,01", "R$ 20,02", "R$ 300,03"},
		{"9", "1.01", "20.02", "300.03", "R$ 1,01", "R$ 20,02", "R$ 300,03"},
		{"", "1.01", "20.02", "300.03", "R$ 1,01", "R$ 20,02", "R$ 300,03"},
		{"4", "", "20.02", "", "-", "R$ 20,02", "-"},
		{"4", "", "", "300.03", "-", "-", "R$ 300,03"},
		{"4", "0", "0", "0", "R$ 0,00", "R$ 0,00", "R$ 0,00"},
		{"4", "", "", "", "-", "-", "-"},
	} {
		t.Run("should follow the code '"+tc.code+"' with "+tc.csll+"/"+tc.pis+"/"+tc.cofins+" (C18)", func(t *testing.T) {
			t.Parallel()
			result := calculated(t, map[string]string{
				pathRetention: tc.code, pathCSLL: tc.csll, pathPIS: tc.pis, pathCOFINS: tc.cofins,
			})

			assert.Equal(t, tc.wantRetained, result.socialContributionsRetained.String())
			assert.Equal(t, tc.wantOwnPIS, result.ownPIS.String())
			assert.Equal(t, tc.wantOwnCOFIN, result.ownCOFINS.String())
		})
	}
}

func TestCalculate_PISCOFINSRow(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		date string
		want bool
	}{
		{"2025-06-15", true},
		{"2026-12-31", true},
		{"2027-01-01", false},
		{"2028-02-29", false},
		{"", true},
		{"2027-02-30", true},
		{"01/01/2027", true},
		{"2027-1-1", true},
		{"2027-01-01T00:00:00-03:00", true},
	} {
		t.Run("should decide the row for the date '"+tc.date+"' (C18)", func(t *testing.T) {
			t.Parallel()
			result := calculated(t, map[string]string{pathPeriod: tc.date})
			assert.Equal(t, tc.want, result.pisCOFINSRow)
		})
	}
}

func TestCalculate_ISSQNAdjustments(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		texts map[string]string
		want  string
	}{
		{"both current amounts", map[string]string{pathDeclaredAdjust: "1.01", pathCalculatedISSQN: "20.02"}, "R$ 21,03"},
		{"only the declared one", map[string]string{pathDeclaredAdjust: "1.01"}, "R$ 1,01"},
		{"only the calculated one", map[string]string{pathCalculatedISSQN: "20.02"}, "R$ 20,02"},
		{"only the older declared one", map[string]string{pathOlderDeclared: "300.03"}, "R$ 300,03"},
		{"only the older calculated one", map[string]string{pathOlderCalculated: "4000.04"}, "R$ 4.000,04"},
		{"both older amounts, which are alternatives", map[string]string{pathOlderDeclared: "300.03", pathOlderCalculated: "4000.04"}, "R$ 4.000,04"},
		{"an older calculated amount of zero", map[string]string{pathOlderDeclared: "300.03", pathOlderCalculated: "0.00"}, "R$ 0,00"},
		{"a blank older calculated amount", map[string]string{pathOlderDeclared: "300.03", pathOlderCalculated: blankText}, "R$ 300,03"},
		{"the current calculated amount beside the older one",
			map[string]string{pathOlderDeclared: "300.03", pathOlderCalculated: "4000.04", pathCalculatedISSQN: "20.02"}, "R$ 20,02"},
		{"the current declared amount beside both calculated ones",
			map[string]string{pathDeclaredAdjust: "100", pathCalculatedISSQN: "50", pathOlderCalculated: "50"}, "R$ 150,00"},
		{"the current declared amount beside the older calculated one",
			map[string]string{pathDeclaredAdjust: "100", pathOlderCalculated: "50"}, "R$ 150,00"},
		{"the current declared amount beside both older ones",
			map[string]string{pathDeclaredAdjust: "100", pathOlderDeclared: "100", pathOlderCalculated: "50"}, "R$ 150,00"},
		{"zeros", map[string]string{pathDeclaredAdjust: "0", pathCalculatedISSQN: "0.00"}, "R$ 0,00"},
		{"none", nil, "-"},
	} {
		t.Run("should total "+tc.name+" (C18, C19)", func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, calculated(t, tc.texts).issqnAdjustments.String())
		})
	}
}

func TestCalculate_BaseAdjustments(t *testing.T) {
	t.Parallel()
	whole := map[string]string{
		pathDiscount: "1.01", pathBaseAdjust: "20.02", pathISSQN: "300.03", pathPIS: "4000.04",
		pathCOFINS: "50000.05", pathForeignTrade: "600000.06", pathRentAdjust: "7000000.07",
	}

	for _, tc := range []struct {
		name              string
		changes           map[string]string
		standard, special string
	}{
		{"every amount", nil, "R$ 654.321,21", "R$ 7.654.021,25"},
		{"PIS and COFINS even when retained", map[string]string{pathRetention: "1"}, "R$ 654.321,21", "R$ 7.654.021,25"},
		{"PIS and COFINS after the last period that has their row", map[string]string{pathPeriod: "2027-01-01"}, "R$ 654.321,21", "R$ 7.654.021,25"},
		{"a negative amount that leaves a positive result", map[string]string{pathForeignTrade: "-0.15"}, "R$ 54.321,00", "R$ 7.054.021,04"},
		{"a negative amount that turns only the standard result", map[string]string{pathForeignTrade: "-600000.06"}, "R$ 545.678,91", "R$ 6.454.021,13"},
		{"a negative amount that turns both results", map[string]string{pathForeignTrade: "-8000000.00"}, "R$ 7.945.678,85", "R$ 945.978,81"},
		{"no discount", map[string]string{pathDiscount: ""}, "R$ 654.320,20", "R$ 7.654.020,24"},
		{"the discount of the older group left out",
			map[string]string{pathDiscount: "", declaration + "IBSCBS/valores/vDescIncond": "9.09"}, "R$ 654.320,20", "R$ 7.654.020,24"},
		{"no ISSQN", map[string]string{pathISSQN: ""}, "R$ 654.021,18", "R$ 7.654.021,25"},
		{"no rent", map[string]string{pathRentAdjust: ""}, "R$ 654.321,21", "R$ 654.021,18"},
	} {
		t.Run("should add up "+tc.name+", without the sign (C18)", func(t *testing.T) {
			t.Parallel()
			texts := maps.Clone(whole)
			maps.Copy(texts, tc.changes)
			result := calculated(t, texts)

			assert.Equal(t, tc.standard, result.baseAdjustments.String())
			assert.Equal(t, tc.special, result.baseAdjustmentsSpecial.String())
		})
	}

	t.Run("should print a lone negative amount without the sign (C18)", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, map[string]string{"base": "R$ 100,00", "base (special)": "R$ 100,00"},
			present(calculated(t, map[string]string{pathForeignTrade: "-100.00"})))
	})
}

func TestCalculate_Totals(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name          string
		texts         map[string]string
		wantTax, want string
	}{
		{"the group and every total", map[string]string{pathOperation: "100301", pathIBS: "1.01", pathCBS: "20.02", pathTotal: "300.03", pathNet: "4000.04"}, "R$ 21,03", "R$ 300,03"},
		{"the group without the total", map[string]string{pathOperation: "100301", pathNet: "4000.04"}, "-", "-"},
		{"the group and a total of zero", map[string]string{pathOperation: "100301", pathTotal: "0.00", pathNet: "4000.04"}, "-", "R$ 0,00"},
		{"no group", map[string]string{pathNet: "4000.04"}, "-", "R$ 4.000,04"},
		{"no group, whatever the invoice totals", map[string]string{pathTotal: "300.03", pathNet: "4000.04"}, "-", "R$ 4.000,04"},
		{"a blank group", map[string]string{pathOperation: blankText, pathTotal: "300.03", pathNet: "4000.04"}, "-", "R$ 4.000,04"},
		{"no group and no net amount", map[string]string{pathTotal: "300.03"}, "-", "-"},
		{"the totals of the older position", map[string]string{
			declaration + "IBSCBS/totCIBS/gIBS/vIBSTot": "1.01", declaration + "IBSCBS/totCIBS/gCBS/vCBS": "20.02",
			declaration + "IBSCBS/totCIBS/vTotNF": "300.03", pathNet: "4000.04"}, "R$ 21,03", "R$ 300,03"},
	} {
		t.Run("should give the totals with "+tc.name+" (C18)", func(t *testing.T) {
			t.Parallel()
			result := calculated(t, tc.texts)

			assert.Equal(t, tc.wantTax, result.ibsCBSTotal.String())
			assert.Equal(t, tc.want, result.netWithIBSCBS.String())
		})
	}
}

func TestCalculate_Fixtures(t *testing.T) {
	t.Parallel()

	for name, want := range map[string]map[string]string{
		"nfse_v102_padrao.xml": {
			"retained": "R$ 95,00", "PIS": "R$ 61,75", "COFINS": "R$ 285,00", "ISSQN": "R$ 1.500,00",
			"base": "R$ 1.506,75", "base (special)": "R$ 1.146,75", "IBS/CBS": "R$ 65,52", "net": "R$ 7.657,50",
		},
		"nfse_v102_especial.xml": {
			"retained": "R$ 58,00", "PIS": "R$ 37,70", "COFINS": "R$ 174,00",
			"base": "R$ 411,70", "base (special)": "R$ 561,70", "IBS/CBS": "R$ 19,57", "net": "R$ 4.917,00",
		},
	} {
		t.Run("should calculate "+name+" (C18)", func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, want, present(calculatedFrom(t, readFixture(t, name))))
		})
	}
}

// Every amount of the invoice is given alone, so that one read in the place of
// another shows, and so does one that should not enter any calculation.
func TestCalculate_LoneAmounts(t *testing.T) {
	t.Parallel()
	results := map[string][]string{
		pathCSLL:            {"retained"},
		pathPIS:             {"PIS", "base", "base (special)"},
		pathCOFINS:          {"COFINS", "base", "base (special)"},
		pathDeclaredAdjust:  {"ISSQN"},
		pathCalculatedISSQN: {"ISSQN"},
		pathOlderDeclared:   {"ISSQN"},
		pathOlderCalculated: {"ISSQN"},
		pathDiscount:        {"base", "base (special)"},
		pathBaseAdjust:      {"base", "base (special)"},
		pathISSQN:           {"base"},
		pathForeignTrade:    {"base", "base (special)"},
		pathRentAdjust:      {"base (special)"},
		pathIBS:             {"IBS/CBS"},
		pathCBS:             {"IBS/CBS"},
		pathNet:             {"net"},

		"infNFSe/IBSCBS/valores/vCalcReeRepRes":       {"base", "base (special)"},
		"infNFSe/IBSCBS/valores/vCalcDedRedIBSCBS":    {"base (special)"},
		declaration + "IBSCBS/valores/vCalcReeRepRes": {"base", "base (special)"},
		declaration + "IBSCBS/totCIBS/gIBS/vIBSTot":   {"IBS/CBS"},
		declaration + "IBSCBS/totCIBS/gCBS/vCBS":      {"IBS/CBS"},
		declaration + "IBSCBS/totCIBS/vTotNF":         {"net"},
	}
	for path := range results {
		require.Contains(t, decimalPaths, path)
	}

	for _, path := range decimalPaths {
		t.Run("should use "+path+" only where it belongs (C18)", func(t *testing.T) {
			t.Parallel()
			for text, printed := range map[string]string{"7.07": "R$ 7,07", "0": "R$ 0,00"} {
				want := map[string]string{}
				for _, name := range results[path] {
					want[name] = printed
				}
				assert.Equal(t, want, present(calculated(t, map[string]string{path: text})))
			}
		})
	}

	t.Run("should give no value to an invoice without amounts (C11, C18)", func(t *testing.T) {
		t.Parallel()
		assert.Empty(t, present(calculated(t, nil)))
	})
}

func TestCalculate_Refusal(t *testing.T) {
	t.Parallel()
	read := []string{
		pathCSLL, pathPIS, pathCOFINS, pathDiscount, pathDeclaredAdjust, pathForeignTrade, pathCalculatedISSQN,
		pathISSQN, pathNet, pathBaseAdjust, pathRentAdjust, pathIBS, pathCBS, pathTotal,
	}
	calculateUnchecked := func(t *testing.T, path, text string) error {
		nfse, err := ParseXML([]byte(documentOf(map[string]string{path: text})))
		require.NoError(t, err)
		result, err := calculate(nfse)
		if err != nil {
			assert.Equal(t, calculation{}, result)
		}
		return err
	}

	for _, path := range read {
		t.Run("should name "+path+" when it cannot be read (C10)", func(t *testing.T) {
			t.Parallel()
			require.EqualError(t, calculateUnchecked(t, path, "1e5"), path+": o valor '1e5' "+formatCause)
		})

		t.Run("should take the sign of "+path+" only where the layout has one (C3)", func(t *testing.T) {
			t.Parallel()
			err := calculateUnchecked(t, path, "-1.00")
			if path == pathForeignTrade {
				require.NoError(t, err)
				return
			}
			require.EqualError(t, err, path+": o valor '-1.00' "+negativeCause)
		})
	}

	t.Run("should name the amounts whose sum overflows (C3, C10)", func(t *testing.T) {
		t.Parallel()
		_, err := total(
			term{"infNFSe/valores/vISSQN", amount{math.MaxInt64, true}},
			term{"infNFSe/valores/vLiq", amount{1, true}},
		)
		require.EqualError(t, err, "infNFSe/valores/vISSQN + infNFSe/valores/vLiq: "+
			"a soma dos valores passa do limite que a biblioteca calcula; confira os valores informados")
	})

	t.Run("should add up the largest amounts of the layout (C3)", func(t *testing.T) {
		t.Parallel()
		texts := map[string]string{}
		for _, path := range slices.Concat(read, []string{pathOperation}) {
			texts[path] = "999999999999999.99"
		}
		texts[pathOperation] = "100301"
		result := calculated(t, texts)

		assert.Equal(t, "R$ 5.999.999.999.999.999,94", result.baseAdjustments.String())
		assert.Equal(t, "R$ 5.999.999.999.999.999,94", result.baseAdjustmentsSpecial.String())
	})
}
