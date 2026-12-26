package danfse_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wevertonj/go-danfse-v2"
)

const (
	condominiumTitle = "OPERAÇÕES DE CONDOMÍNIOS"
	condominiumDate  = "<dVencOrig>2026-12-15</dVencOrig>"
)

func chargeList(lines ...[3]string) printedList {
	return printedList{
		labels: [3]string{"Tipo(s) de Cobrança", "Descrição do(s) Tipo(s) de Cobrança", "Valor da(s) Cobrança(s)"},
		height: 0.65,
		lines:  lines,
	}
}

func discountList(lines ...[3]string) printedList {
	return printedList{
		labels: [3]string{"Tipo(s) de Desconto", "Descrição do(s) Tipo(s) de Desconto", "Valor do(s) Desconto(s)"},
		height: 0.64,
		lines:  lines,
	}
}

func condominiumShown(top float64, date string, lists ...printedList) printedBlock {
	return printedBlock{title: condominiumTitle, top: top, titleHeight: 0.65, date: date, lists: lists}
}

// condominiumInvoice is the fixture with another content in the group of the
// condominium and without the other lists.
func condominiumInvoice(t *testing.T, content string) string {
	t.Helper()
	invoice := withoutGroup(t, withoutGroup(t, fixture(t, "nfse_v102_especial.xml"), "imovel"), "bensMoveis")
	return withGroup(t, invoice, "condominios", content)
}

func charge(code, text, value string) string {
	return "<gCobranca><tpCobranca>" + code + "</tpCobranca><xTpCobranca>" + text + "</xTpCobranca><vCobranca>" + value + "</vCobranca></gCobranca>"
}

func discount(code, text, value string) string {
	return "<gDesconto><tpDesconto>" + code + "</tpDesconto><xTpDesconto>" + text + "</xTpDesconto><vDesconto>" + value + "</vDesconto></gDesconto>"
}

// numberedCharges returns charges and what each of them prints.
func numberedCharges(count int) (elements string, shown [][3]string) {
	var out strings.Builder
	for i := 1; i <= count; i++ {
		out.WriteString(charge("99", fmt.Sprintf("Taxa %d", i), fmt.Sprintf("%d.50", i)))
		shown = append(shown, [3]string{"Outra Cobrança", fmt.Sprintf("Taxa %d", i), fmt.Sprintf("R$ %d,50", i)})
	}
	return out.String(), shown
}

// numberedDiscounts is the same for the discounts, of both types in turns.
func numberedDiscounts(count int) (elements string, shown [][3]string) {
	var out strings.Builder
	names := []string{"Desconto Incondicionado", "Desconto Condicionado"}
	for i := 1; i <= count; i++ {
		out.WriteString(discount(fmt.Sprint(2-i%2), fmt.Sprintf("Abatimento %d", i), fmt.Sprintf("%d.05", i)))
		shown = append(shown, [3]string{names[(i+1)%2], fmt.Sprintf("Abatimento %d", i), fmt.Sprintf("R$ %d,05", i)})
	}
	return out.String(), shown
}

func TestCondominium_Positions(t *testing.T) {
	t.Parallel()
	pdf := rendered(t, fixture(t, "nfse_v102_especial.xml"))

	t.Run("should print every field of the fixture as in the model (C14, C16, C22)", func(t *testing.T) {
		condominiumShown(18.34-1.63+2*descriptionStep, // the second unit and the second good
			"15/12/2026",
			chargeList(
				[3]string{"Condomínio Ordinário", "-", "R$ 4.500,00"},
				[3]string{"Fundo de Reserva", "-", "R$ 900,00"},
				[3]string{"Outra Cobrança", "Pintura da fachada.", "R$ 600,00"},
			),
			discountList(
				[3]string{"Desconto Incondicionado", "Abatimento do conselho.", "R$ 200,00"},
				[3]string{"Desconto Condicionado", "Pagamento em dia.", "R$ 100,00"},
			),
		).assertIn(t, pdf)
	})

	t.Run("should print title, labels and values in their styles (C16, C24)", func(t *testing.T) {
		styles := printedStyles(t, pdf)
		assert.Equal(t, textStyle{"21", "#000000", true}, styles[condominiumTitle])
		for _, list := range []printedList{chargeList(), discountList()} {
			for _, label := range list.labels {
				assert.Equal(t, textStyle{"18", "#000000", true}, styles[label], label)
			}
		}
		for _, value := range []string{"15/12/2026", "Condomínio Ordinário", "Pintura da fachada.", "R$ 4.500,00", "Pagamento em dia."} {
			assert.Equal(t, textStyle{"21", "#000000", false}, styles[value], value)
		}
	})
}

func TestCondominium_Records(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ charges, discounts int }{{1, 1}, {5, 5}, {6, 6}, {5, 6}, {6, 5}, {5, 0}, {6, 0}, {0, 5}, {0, 6}, {99, 99}} {
		t.Run(fmt.Sprintf("should print a line for each of %d charges and %d discounts, five at most (C22)", tc.charges, tc.discounts), func(t *testing.T) {
			t.Parallel()
			charges, chargesShown := numberedCharges(tc.charges)
			discounts, discountsShown := numberedDiscounts(tc.discounts)
			if tc.charges > 5 {
				chargesShown = append(chargesShown[:5:5], moreLine)
			}
			if tc.discounts > 5 {
				discountsShown = append(discountsShown[:5:5], moreLine)
			}
			var lists []printedList
			if tc.charges > 0 {
				lists = append(lists, chargeList(chargesShown...))
			}
			if tc.discounts > 0 {
				lists = append(lists, discountList(discountsShown...))
			}
			condominiumShown(firstListTop, "15/12/2026", lists...).assertIn(t, rendered(t, condominiumInvoice(t, condominiumDate+charges+discounts)))
		})
	}

	for name, tc := range map[string]struct {
		content string
		lists   []printedList
	}{
		"every known charge": {
			charge("01", "", "1") + charge("02", "", "1") + charge("03", "", "1") + charge("04", "", "1") + charge("05", "", "1"),
			[]printedList{chargeList(
				[3]string{"Condomínio Ordinário", "-", "R$ 1,00"}, [3]string{"Condomínio Privativo", "-", "R$ 1,00"},
				[3]string{"Fundo De Promoção E Propaganda (FPP)", "-", "R$ 1,00"},
				[3]string{"Impostos e Taxas", "-", "R$ 1,00"}, [3]string{"Fundo de Reserva", "-", "R$ 1,00"},
			)},
		},
		"codes out of the domains": {
			charge("99", "A", "1") + charge("77", "B", "2") + charge("1", "C", "3") + discount("3", "D", "4") + discount("01", "E", "5"),
			[]printedList{
				chargeList([3]string{"Outra Cobrança", "A", "R$ 1,00"}, [3]string{"77", "B", "R$ 2,00"}, [3]string{"1", "C", "R$ 3,00"}),
				discountList([3]string{"3", "D", "R$ 4,00"}, [3]string{"01", "E", "R$ 5,00"}),
			},
		},
		"records with fields missing": {
			charge("", "Sem tipo", "1") + "<gCobranca/>" + charge("05", " \u200b", "") + charge("", "", "0.00") +
				discount("", "", "2") + "<gDesconto/>" + discount("2", "", ""),
			[]printedList{
				chargeList([3]string{"-", "Sem tipo", "R$ 1,00"}, [3]string{"-", "-", "-"}, [3]string{"Fundo de Reserva", "-", "-"}, [3]string{"-", "-", "R$ 0,00"}),
				discountList([3]string{"-", "-", "R$ 2,00"}, [3]string{"-", "-", "-"}, [3]string{"Desconto Condicionado", "-", "-"}),
			},
		},
	} {
		t.Run("should keep the three columns of each record in one line with "+name+" (C11, C14, C22)", func(t *testing.T) {
			t.Parallel()
			condominiumShown(firstListTop, "15/12/2026", tc.lists...).assertIn(t, rendered(t, condominiumInvoice(t, condominiumDate+tc.content)))
		})
	}
}

func TestCondominium_Rows(t *testing.T) {
	t.Parallel()
	oneCharge, chargeShown := numberedCharges(1)
	oneDiscount, discountShown := numberedDiscounts(1)
	charges, discounts := chargeList(chargeShown...), discountList(discountShown...)
	blankCharges, blankDiscounts := strings.Repeat(charge(" ", "\u200b", ""), 6), strings.Repeat(discount("", " ", " "), 6)
	for name, tc := range map[string]struct {
		content, date string
		lists         []printedList
	}{
		"only the date":              {condominiumDate, "15/12/2026", nil},
		"a date in another format":   {"<dVencOrig>15/12/26</dVencOrig>", "15/12/26", nil},
		"records of blanks":          {condominiumDate + blankCharges + blankDiscounts, "15/12/2026", nil},
		"only a charge":              {oneCharge, "-", []printedList{charges}},
		"only a discount":            {oneDiscount, "-", []printedList{discounts}},
		"no date":                    {oneCharge + oneDiscount, "-", []printedList{charges, discounts}},
		"charges of blanks":          {condominiumDate + blankCharges + oneDiscount, "15/12/2026", []printedList{discounts}},
		"discounts of blanks":        {condominiumDate + oneCharge + blankDiscounts, "15/12/2026", []printedList{charges}},
		"blanks and a filled charge": {"<gCobranca/>" + oneCharge, "-", []printedList{chargeList([3]string{"-", "-", "-"}, chargeShown[0])}},
	} {
		t.Run("should print only the rows that have something with "+name+" (C11, C22)", func(t *testing.T) {
			t.Parallel()
			condominiumShown(firstListTop, tc.date, tc.lists...).assertIn(t, rendered(t, condominiumInvoice(t, tc.content)))
		})
	}

	for name, group := range map[string]string{
		"no group": "", "an empty group": "<condominios/>",
		"nothing but blanks": "<condominios><dVencOrig> </dVencOrig>" + blankCharges + blankDiscounts + "</condominios>",
	} {
		t.Run("should leave nothing in the place of the block with "+name+" (C17, C22)", func(t *testing.T) {
			t.Parallel()
			words := wordsOf(t, rendered(t, replaced(t, condominiumInvoice(t, ""), "<condominios></condominios>", group)))
			for _, text := range []string{"CONDOMÍNIOS", "Data de Vencimento", "Cobrança", "Desconto(s)"} {
				assert.NotContains(t, joined(words), text)
			}
			assertTextAt(t, words, "TRIBUTAÇÃO FEDERAL (EXCETO CBS)", 0.40, firstListTop+0.07, 5.41)
		})
	}
}

func TestCondominium_LongTexts(t *testing.T) {
	t.Parallel()
	for name, long := range longCells {
		t.Run("should cut every text before the next column: "+name+" (C16, C24)", func(t *testing.T) {
			t.Parallel()
			const largest, shown = "999999999999999.99", "R$ 999.999.999.999.999,99"
			words := wordsOf(t, rendered(t, condominiumInvoice(t, "<dVencOrig>"+long+"</dVencOrig>"+
				charge(long, long, largest)+charge("01", "A", "1")+discount(long, long, largest)+discount("2", "B", "2"))))
			assertCutCell(t, words, long, 15.62, firstListTop+0.37, 20.60)
			top := firstListTop + 0.65 + 0.37
			for _, second := range [][3]string{{"Condomínio Ordinário", "A", "R$ 1,00"}, {"Desconto Condicionado", "B", "R$ 2,00"}} {
				assertCutCell(t, words, long, 0.40, top, 5.41)
				assertCutCell(t, words, long, 5.41, top, 15.62)
				assertTextAt(t, words, shown, 15.62, top, 20.60)
				for column, cell := range listCells {
					assertTextAt(t, words, second[column], cell.x, top+descriptionStep, cell.limit)
				}
				top += 0.65 + descriptionStep
			}
			assertNoOverlap(t, words)
		})
	}
}

func TestCondominium_RefusedAmounts(t *testing.T) {
	t.Parallel()
	const format = "não é um número decimal; use só algarismos de 0 a 9, com ponto antes das casas decimais (ex.: 1234.56)"
	for _, position := range []int{1, 6} {
		for _, list := range []struct {
			name, value string
			record      func(code, text, value string) string
		}{{"gCobranca", "vCobranca", charge}, {"gDesconto", "vDesconto", discount}} {
			t.Run(fmt.Sprintf("should refuse an invalid %s in the record %d (C3, C10)", list.value, position), func(t *testing.T) {
				t.Parallel()
				content := strings.Repeat(list.record("1", "A", "1.00"), position-1) + list.record("1", "A", "1,00")
				assertRenderRefused(t, fmt.Sprintf(
					"pdf: infNFSe/DPS/infDPS/IBSCBS/condominios/%s[%d]/%s: o valor '1,00' %s", list.name, position, list.value, format),
					condominiumInvoice(t, content))
			})
		}
	}
}

func TestCondominium_LackOfLines(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ records, lines, shown int }{{6, 6, 5}, {6, 5, 4}, {5, 4, 3}, {6, 2, 1}, {6, 1, 0}, {1, 1, 1}} {
		t.Run(fmt.Sprintf("should print %d of %d charges and discounts in %d lines each (C17)", tc.shown, tc.records, tc.lines), func(t *testing.T) {
			t.Parallel()
			charges, chargesShown := numberedCharges(tc.records)
			discounts, discountsShown := numberedDiscounts(tc.records)
			chargesShown, discountsShown = chargesShown[:tc.shown:tc.shown], discountsShown[:tc.shown:tc.shown]
			if tc.shown < tc.records {
				chargesShown, discountsShown = append(chargesShown, moreLine), append(discountsShown, moreLine)
			}
			pdf, err := danfse.RenderChanged([]byte(condominiumInvoice(t, charges+discounts)), danfse.PageChange{ListLines: tc.lines})
			require.NoError(t, err)
			condominiumShown(firstListTop, "-", chargeList(chargesShown...), discountList(discountsShown...)).assertIn(t, pdf)
		})
	}
}

func TestCondominium_HugeLists(t *testing.T) {
	t.Parallel()
	t.Run("should draw the first five of 10,000 charges and of 10,000 discounts (C5, C22)", func(t *testing.T) {
		t.Parallel()
		charges, chargesShown := numberedCharges(10_000)
		discounts, discountsShown := numberedDiscounts(10_000)
		invoice := condominiumInvoice(t, charges+discounts)
		start := time.Now()
		pdf := rendered(t, invoice)
		elapsed := time.Since(start)
		t.Logf("20,000 records in %s", elapsed)
		assert.Less(t, elapsed, 60*time.Second)
		condominiumShown(firstListTop, "-", chargeList(append(chargesShown[:5:5], moreLine)...),
			discountList(append(discountsShown[:5:5], moreLine)...)).assertIn(t, pdf)
	})
}
