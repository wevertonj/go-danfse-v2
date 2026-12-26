package danfse_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wevertonj/go-danfse-v2"
)

// The heights and the columns of this file come from the table of item 3.4.1 of
// NT 008/2026 v1.03.01, with its typing errors corrected, and the texts from the
// picture of annex II.

const (
	specialKey         = "41069022298765432000350000000000031826120000741837"
	specialReplacedKey = "41069022298765432000350000000000030126120000729588"

	specialUnitsTop     = 16.40
	specialGoodsTop     = 17.69
	specialChargesTop   = 18.99
	specialDiscountsTop = 19.64
	specialInfoTextTop  = 27.25
	receiptRowEnd       = 28.81

	specialItemsText = "Inf. Cont.: Aluguel de dezembro de 2026. | NFS-e Subst.: " + specialReplacedKey +
		" | Doc. Ref.: Contrato 77/2026 | Doc. Tec.: ART-2026-7702 | Núm. Ped.: PED-9120 | Item Ped.: 1, 2"
	specialTotals = "Totais Aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: 13,45% ; Estaduais: 0,03% ; Municipais: 0,06%"
)

// specialModel shares with the DANFSe Padrão only the rows that are the same.
var specialModel = pageModel{
	titles: map[float64]string{0.35: "DANFSe Especial v1.0", 0.65: "Documento Auxiliar da NFS-e"},
	fixed:  fixedTexts,
	rows: slices.Concat(modelRows[:4], []modelRow{
		{top: 4.34, title: true, labels: [4]string{"FORNECEDOR", "CNPJ / CPF / NIF", noField, "Telefone"}},
		{top: 4.99, labels: [4]string{"Nome / Nome Empresarial", "", "Município / Sigla UF", "Código IBGE / CEP"}},
		{top: 5.62, labels: [4]string{"Endereço", "", "E-mail"}},
		{top: 6.28, labels: [4]string{"Simples Nacional na Data de Competência", "Regime de Apuração Tributária pelo SN", "", "Reg. Apur. Tributária pelo SN para IBS/CBS"}},

		{top: 6.93, title: true, labels: [4]string{"ADQUIRENTE", "CNPJ / CPF / NIF", noField, "Telefone"}},
		{top: 7.57, labels: [4]string{"Nome / Nome Empresarial", "", "Município / Sigla UF", "Código IBGE / CEP"}},
		{top: 8.22, labels: [4]string{"Endereço", "", "E-mail"}},

		{top: 8.87, title: true, labels: [4]string{"DESTINATÁRIO DA OPERAÇÃO", "CNPJ / CPF / NIF", noField, "Telefone"}},
		{top: 9.52, labels: [4]string{"Nome / Nome Empresarial", "", "Município / Sigla UF", "Código IBGE / CEP"}},
		{top: 10.16, labels: [4]string{"Endereço", "", "E-mail"}},

		{top: 10.82, title: true, labels: [4]string{"INTERMEDIÁRIO DA OPERAÇÃO", "CNPJ / CPF / NIF", noField, "Telefone"}},
		{top: 11.46, labels: [4]string{"Nome / Nome Empresarial", "", "Município / Sigla UF", "Código IBGE / CEP"}},
		{top: 12.11, labels: [4]string{"Endereço", "", "E-mail"}},

		{top: 12.75, title: true, labels: [4]string{"OPERAÇÃO / FORNECIMENTO", "Código de Tributação Nacional", "Código da NBS", "Local da Operação / Sigla UF / País"}},
		{top: 13.80, labels: [4]string{"Código da Atividade do Simples Nacional"}},
		{top: descriptionTop, labels: [4]string{"Descrição da Operação"}},

		{top: 15.10, title: true, labels: [4]string{"IMÓVEIS OBJETO DA OPERAÇÃO", "Código IBGE / Município / Sigla UF", "", "Data de Vencimento Original"}},
		{top: 15.75, labels: [4]string{"Percentual de Copropriedade", "Valor Total da Operação com Bem Imóvel", "Valor Total do Desconto Incondicionado", "Valor Total do Desconto Condicionado"}},
		{top: specialUnitsTop, labels: [4]string{"CIB(s) / Endereço(s)", "", "", "Inscrição(ões) Imobiliária(s)"}},

		{top: 17.05, title: true, labels: [4]string{"BENS MÓVEIS OBJETO DA OPERAÇÃO"}},
		{top: specialGoodsTop, labels: [4]string{"Código NCM do(s) Bem(ns) Móvel(is)", "Descrição do(s) Bem(ns) Móvel(is)", "", "Quantidade do(s) Bem(ns) Móvel(is)"}},

		{top: 18.34, title: true, labels: [4]string{"OPERAÇÕES DE CONDOMÍNIOS", noField, noField, "Data de Vencimento Original"}},
		{top: specialChargesTop, labels: [4]string{"Tipo(s) de Cobrança", "Descrição do(s) Tipo(s) de Cobrança", "", "Valor da(s) Cobrança(s)"}},
		{top: specialDiscountsTop, labels: [4]string{"Tipo(s) de Desconto", "Descrição do(s) Tipo(s) de Desconto", "", "Valor do(s) Desconto(s)"}},

		{top: 20.28, title: true, labels: [4]string{"TRIBUTAÇÃO FEDERAL (EXCETO CBS)", "IRRF", "Contribuição Previdenciária - Retida", "Contribuições Sociais – Retidas"}},
		{top: 20.94, labels: [4]string{"PIS - Débito Apuração Própria", "COFINS - Débito Apuração Própria", "Descrição Contrib. Sociais – Retidas"}},

		{top: 21.58, title: true, labels: [4]string{"TRIBUTAÇÃO IBS / CBS", "CST / cClassTrib", "Indicador de Operação / Código IBGE Incidência / Município Incidência / Sigla UF"}},
		{top: 22.22, labels: [4]string{"Ajustes da Base de Cálculo", "Base de Cálculo Após Ajustes", "Red. Alíquota IBS / Red. Alíquota CBS", "Alíquota – IBS UF / IBS Mun"}},
		{top: 22.87, labels: [4]string{"Alíq. Efetiva Municipal – IBS", "Valor Apurado Municipal – IBS", "Alíq. Efetiva Estadual – IBS", "Valor Apurado Estadual – IBS"}},
		{top: 23.52, labels: [4]string{"Valor Total Apurado – IBS", "Alíquota - CBS", "Alíquota Efetiva – CBS", "Valor Total Apurado – CBS"}},

		{top: 24.17, title: true, labels: [4]string{"SIMPLES NACIONAL", "Receita Bruta no Simples Nacional"}},
		{top: 24.82, labels: [4]string{"Alíq. Total do IBS no Simples Nacional", "Valor Apurado do IBS no Simples Nacional", "Alíq. da CBS no Simples Nacional", "Valor Apurado da CBS no Simples Nacional"}},

		{top: 25.47, title: true, labels: [4]string{"VALOR TOTAL DA NFS-e", "VALOR DA OPER. / FORNECIMENTO", "Desconto Incondicionado", "Desconto Condicionado"}},
		{top: 26.15, labels: [4]string{"Total das Retenções Federais", "VALOR LÍQUIDO DA NFS-e", "Total do IBS/CBS", "VALOR LÍQUIDO DA NFS-e + IBS/CBS"}},

		{top: 26.84, title: true, labels: [4]string{"INFORMAÇÕES COMPLEMENTARES"}},
	}),
}

// specialTops returns where a page without the rows gone, and with these lines
// after the first one in others, puts each row.
func specialTops(gone []float64, lines map[float64]int) func(top float64) (float64, bool) {
	return func(top float64) (float64, bool) {
		moved := top
		for i, row := range specialModel.rows {
			if row.top >= top {
				break
			}
			if slices.Contains(gone, row.top) {
				moved -= specialModel.rows[i+1].top - row.top
			}
			moved += float64(lines[row.top]) * descriptionStep
		}
		return moved, !slices.Contains(gone, top)
	}
}

// specialPage is nfse_v102_especial.xml with the four parties and lists of these
// numbers of records.
func specialPage(t *testing.T, units, goods, charges, discounts int) string {
	t.Helper()
	recipient := regexp.MustCompile(`(?s)<dest>.*</dest>`).FindString(fixture(t, "nfse_v102_padrao.xml"))
	require.NotEmpty(t, recipient)
	unitElements, _ := numberedUnits(units)
	goodElements, _ := numberedGoods(goods)
	chargeElements, _ := numberedCharges(charges)
	discountElements, _ := numberedDiscounts(discounts)

	invoice := replaced(t, fixture(t, "nfse_v102_especial.xml"), "<indDest>0</indDest>", "<indDest>1</indDest>"+recipient)
	invoice = withGroup(t, invoice, "imovel", leaseCode+fullLease+unitElements)
	invoice = replaced(t, withGroup(t, invoice, "bensMoveis", ""), "<bensMoveis></bensMoveis>", goodElements)
	return withGroup(t, invoice, "condominios", condominiumDate+chargeElements+discountElements)
}

// worstPage has all the lists with more records than the page shows and the long
// texts at the limits of the layout.
func worstPage(t *testing.T) string {
	t.Helper()
	invoice := withGroup(t, specialPage(t, 6, 11, 6, 6), "xInfComp", strings.Repeat("contrato ", 222)+"xy")
	return string(comXDescServ([]byte(invoice), strings.Repeat("Locação de sala ", 81)+"abcd"))
}

var worstGone = []float64{8.22, 10.16, 12.11}

// worstTops is where the worst page puts its rows: without the addresses of three
// parties nor the receipt, and with 4 lines in each list.
var worstTops = specialTops(worstGone, map[float64]int{
	specialUnitsTop: 3, specialGoodsTop: 3, specialChargesTop: 3, specialDiscountsTop: 3,
})

// assertWorstPage checks every row that the worst page has, that it is one, and
// that no other address is on it.
func assertWorstPage(t *testing.T, pdf []byte, words []palavra) {
	t.Helper()
	assertSinglePage(t, pdf)
	assertNoOverlap(t, words)
	model := specialModel
	model.fixed = fixedTexts[:3] // without the receipt
	model.rows = slices.DeleteFunc(slices.Clone(model.rows), func(row modelRow) bool { return slices.Contains(worstGone, row.top) })
	model.assertOn(t, words, worstTops)
	for _, label := range []string{"Endereço", "E-mail"} {
		count := 0
		for _, word := range words {
			if word.texto == label {
				count++
			}
		}
		assert.Equal(t, 1, count, "only the %s of the supplier", label)
	}
	assert.NotContains(t, joined(words), "CIENTIFICAÇÃO")
}

func TestRenderSpecial_FullPage(t *testing.T) {
	t.Parallel()
	pdf := rendered(t, specialPage(t, 1, 1, 1, 1))
	words := wordsOf(t, pdf)

	t.Run("should print every label of the model in its column and at its height, in a single page (C16, C17, C22)", func(t *testing.T) {
		assertSinglePage(t, pdf)
		specialModel.assertOn(t, words, fullTops)
		assertNoOverlap(t, words)
	})

	t.Run("should print the amounts under the labels that are of this model (C18, C22)", func(t *testing.T) {
		for _, cell := range []modelText{
			{"R$ 561,70", 0.40, 22.22, 5.41}, // 411,70 of the DANFSe Padrão and the 150,00 of the leases
			{"R$ 5.438,30", 5.41, 22.22, 10.51},
			{"R$ 6.000,00", 5.41, 25.47, 10.51},
			{"R$ 200,00", 10.51, 25.47, 15.62},
			{"R$ 100,00", 15.62, 25.47, textEnd},
			{"R$ 783,00", 0.40, 26.15, 5.41},
			{"R$ 4.917,00", 5.41, 26.15, 10.51},
			{"R$ 19,57", 10.51, 26.15, 15.62},
			{"R$ 4.917,00", 15.62, 26.15, textEnd},
			{"318 / " + specialKey, 10.61, receiptRowTop, 20.70},
		} {
			assertTextAt(t, words, cell.text, cell.x, cell.top+valueInset, cell.limit)
		}
	})

	t.Run("should print whole what fits in the 3 lines of the minimum (C17, C22)", func(t *testing.T) {
		lines := infoLines(t, words, specialInfoTextTop, receiptRowTop)
		assert.Equal(t, withoutBlanks(specialItemsText+specialTotals), strings.Join(lines, ""))
		assert.NotContains(t, joined(words), "(...)")
	})
}

func TestRenderSpecial_Border(t *testing.T) {
	t.Parallel()
	t.Run("should leave from 0.15 to 0.20 cm between the border and each edge of the paper (C16)", func(t *testing.T) {
		assertBorderMargin(t, rendered(t, fixture(t, "nfse_v102_especial.xml")))
	})
}

func TestRenderSpecial_WholeWords(t *testing.T) {
	t.Parallel()
	// The recipient that is the acquirer frees 1.63 cm, and the lists take 5 lines.
	const up, down = 1.63, 5 * infoStep
	t.Run("should break no word of the complementary information (C16)", func(t *testing.T) {
		t.Parallel()
		words := pdfWords(t, []byte(fixture(t, "nfse_v102_especial.xml")))
		assertWholeWords(t, words, specialInfoTextTop-up+down, 2, specialItemsText)
	})

	t.Run("should break no word of a description of many lines (C16)", func(t *testing.T) {
		t.Parallel()
		words := pdfWords(t, comXDescServ([]byte(fixture(t, "nfse_v102_especial.xml")), longDescription))
		assertWholeWords(t, words, descriptionTop-up+valueInset, 2, longDescription)
	})
}

func TestRenderSpecial_NothingLost(t *testing.T) {
	t.Parallel()
	invoice := fixture(t, "nfse_v102_especial.xml")
	pdf := rendered(t, invoice)
	words := wordsOf(t, pdf)
	page := joined(words)

	t.Run("should print whole every text of an invoice with little to show (C17)", func(t *testing.T) {
		assertSinglePage(t, pdf)
		assertNoOverlap(t, words)
		assert.NotContains(t, page, "(...)")
		assert.Contains(t, page, "Locação de duas salas comerciais mobiliadas, com repasse das taxas do condomínio, conforme contrato 77/2026.")
		for _, text := range []string{
			"adquirente@souza.example", "contato@imobiliaria.example", "IMOB-0301-9", "Computador portátil.",
			"Pintura da fachada.", "Pagamento em dia.", "CIENTIFICAÇÃO",
		} {
			assert.Contains(t, page, text)
		}
		// The recipient that is the acquirer frees 1.63 cm, and the lists take 5 lines.
		lines := infoLines(t, words, specialInfoTextTop-1.63+5*descriptionStep, receiptRowTop)
		assert.Equal(t, withoutBlanks(specialItemsText+specialTotals), strings.Join(lines, ""))
	})

	t.Run("should leave out the text of the city, which this model does not have (C22)", func(t *testing.T) {
		assert.Contains(t, invoice, "Texto do município, que o DANFSe Especial não imprime.")
		assert.NotContains(t, page, "Texto do município")
		assert.NotContains(t, page, "Mun.:")
	})
}

func TestRenderSpecial_DescriptionThatPartlyFits(t *testing.T) {
	t.Parallel()
	t.Run("should print the 3 lines that fit of a description of 640 characters and lose nothing else (C17)", func(t *testing.T) {
		text := strings.Repeat("Locação ", 80)
		pdf := rendered(t, string(comXDescServ([]byte(fixture(t, "nfse_v102_especial.xml")), text)))
		words := wordsOf(t, pdf)
		assertSinglePage(t, pdf)
		assertNoOverlap(t, words)

		top := descriptionTop - 1.63 + valueInset
		lines := textLines(t, words, top, top+3*descriptionStep, textEnd)
		require.Len(t, lines, 3)
		kept, cut := strings.CutSuffix(strings.Join(lines, ""), "...")
		assert.True(t, cut, lines[2])
		assert.True(t, strings.HasPrefix(withoutBlanks(text), kept), kept)
		assertTextAt(t, words, propertyTitle, 0.40, propertyTop+2*descriptionStep+labelInset, 5.41)

		lines = infoLines(t, words, specialInfoTextTop-1.63+7*descriptionStep, receiptRowTop)
		assert.Len(t, lines, 3)
		assert.Equal(t, withoutBlanks(specialItemsText+specialTotals), strings.Join(lines, ""))
		page := joined(words)
		assert.NotContains(t, page, "(...)")
		for _, kept := range []string{"adquirente@souza.example", "contato@imobiliaria.example", "CIENTIFICAÇÃO"} {
			assert.Contains(t, page, kept)
		}
	})
}

func TestRenderSpecial_WorstPage(t *testing.T) {
	t.Parallel()
	pdf := rendered(t, worstPage(t))
	words := wordsOf(t, pdf)

	t.Run("should keep every block in a single page, without the addresses nor the receipt (C16, C17)", func(t *testing.T) {
		assertWorstPage(t, pdf, words)
		assert.Contains(t, joined(words), "contato@locadora.example", "the supplier keeps its address")
		for _, gone := range []string{"adquirente@souza.example", "billing@recipient.example", "contato@imobiliaria.example"} {
			assert.NotContains(t, joined(words), gone)
		}
	})

	t.Run("should end each list with what tells there are more (C17, C22)", func(t *testing.T) {
		_, units := numberedUnits(3)
		_, goods := numberedGoods(3)
		_, charges := numberedCharges(3)
		_, discounts := numberedDiscounts(3)
		top, _ := worstTops(specialUnitsTop)
		for line, unit := range append(units, more) {
			y := top + valueInset + float64(line)*descriptionStep
			assertTextAt(t, words, unit[0], 0.40, y, 15.62)
			assertTextAt(t, words, unit[1], 15.62, y, textEnd)
		}
		for listTop, records := range map[float64][][3]string{
			specialGoodsTop: goods, specialChargesTop: charges, specialDiscountsTop: discounts,
		} {
			top, _ := worstTops(listTop)
			for line, record := range append(records, moreLine) {
				for column, cell := range listCells {
					assertTextAt(t, words, record[column], cell.x, top+valueInset+float64(line)*descriptionStep, cell.limit)
				}
			}
		}
	})

	t.Run("should cut the description to a line and the text of the issuer to what is left of 3 (C17, C22)", func(t *testing.T) {
		top, _ := worstTops(descriptionTop)
		description := textLines(t, words, top+valueInset, top+valueInset+descriptionStep, textEnd)
		require.Len(t, description, 1)
		assert.True(t, strings.HasPrefix(description[0], "LocaçãodesalaLocação"), description[0])
		assert.True(t, strings.HasSuffix(description[0], "..."), description[0])

		top, _ = worstTops(specialInfoTextTop)
		lines := infoLines(t, words, top, receiptRowEnd)
		require.Len(t, lines, 3)
		assert.Equal(t, withoutBlanks(specialTotals), lines[2])
		assert.Regexp(t, `^Inf\.Cont\.:(contrato)+[a-z]*\.\.\.\|NFS-eSubst\.:`+specialReplacedKey, lines[0]+lines[1])
		assert.True(t, strings.HasSuffix(lines[0]+lines[1], withoutBlanks("| Doc. Tec.: ART-2026-7702 | Núm. Ped.: PED-9120 | Item Ped.: 1, 2")), lines[1])
	})
}

func TestRenderSpecial_TextsAtTheLimit(t *testing.T) {
	t.Parallel()
	invoice := widest(t, specialPage(t, 6, 11, 6, 6), map[string]string{
		"tpAmb": "1", "nNFSe": "8888888888888", "UF": "WW", "cPais": "WW", "cPaisResult": "WW",
		"cTribNac":      "99" + strings.Repeat("W", 1998),
		"cLocPrestacao": "3509502", "cLocalidadeIncid": "3509502",
	})
	pdf := rendered(t, invoice)
	words := wordsOf(t, pdf)

	t.Run("should keep the page of the worst case with every field at its limit (C16, C17, C24)", func(t *testing.T) {
		assertWorstPage(t, pdf, words)
		top, _ := worstTops(specialInfoTextTop)
		for _, word := range words {
			assert.LessOrEqual(t, word.yMax, top+3*descriptionStep+0.05, "%q is under the information", word.texto)
		}
		for _, listTop := range []float64{specialUnitsTop, specialGoodsTop, specialChargesTop, specialDiscountsTop} {
			top, _ := worstTops(listTop)
			assertTextAt(t, words, "(...)", 0.40, top+valueInset+3*descriptionStep, 5.41)
		}
	})
}

func TestRenderSpecial_ListBlocks(t *testing.T) {
	t.Parallel()
	bare := func(t *testing.T, groups ...string) string {
		invoice := fixture(t, "nfse_v102_especial.xml")
		for _, group := range groups {
			invoice = withoutGroup(t, invoice, group)
		}
		return invoice
	}

	t.Run("should print the operation of a condominium without the lease nor the goods (C17, C22)", func(t *testing.T) {
		t.Parallel()
		units, unitsShown := numberedUnits(2)
		charges, chargesShown := numberedCharges(6)
		discounts, discountsShown := numberedDiscounts(6)
		invoice := withGroup(t, bare(t, "bensMoveis"), "imovel", leaseCode+units)
		pdf := rendered(t, withGroup(t, invoice, "condominios", condominiumDate+charges+discounts))

		assertProperty(t, pdf, propertyShown{"4113700 / Londrina / PR", "-", nil, unitsShown})
		condominiumShown(propertyTop+leaseRowHeight+unitsRowHeight+descriptionStep, "15/12/2026",
			chargeList(append(chargesShown[:5:5], moreLine)...),
			discountList(append(discountsShown[:5:5], moreLine)...)).assertIn(t, pdf)
		page := joined(wordsOf(t, pdf))
		assert.NotContains(t, page, goodsTitle)
		assert.Contains(t, page, "contato@imobiliaria.example")
		assert.Contains(t, page, "CIENTIFICAÇÃO")
	})

	t.Run("should print an operation without any of the three blocks (C17, C22)", func(t *testing.T) {
		t.Parallel()
		pdf := rendered(t, bare(t, "imovel", "bensMoveis", "condominios"))
		words := wordsOf(t, pdf)
		assertSinglePage(t, pdf)
		assertNoOverlap(t, words)
		page := joined(words)
		for _, absent := range []string{propertyTitle, goodsTitle, condominiumTitle, "(...)", "Tipo(s)", "Vencimento"} {
			assert.NotContains(t, page, absent)
		}
		const up = 1.63 + 20.28 - 15.10
		assertTextAt(t, words, "TRIBUTAÇÃO FEDERAL (EXCETO CBS)", 0.40, 20.28-up+labelInset, 5.41)
		assertTextAt(t, words, "VALOR DA OPER. / FORNECIMENTO", 5.41, 25.47-up+labelInset, 10.51)
		assert.Equal(t, withoutBlanks(specialItemsText+specialTotals),
			strings.Join(infoLines(t, words, specialInfoTextTop-up, receiptRowTop), ""))
	})
}

func TestRenderSpecial_Watermark(t *testing.T) {
	t.Parallel()
	for file, stamp := range map[string]string{"evento_cancelamento.xml": "CANCELADA", "evento_substituicao.xml": "SUBSTITUÍDA"} {
		t.Run("should stamp "+stamp+" on the worst page, with nothing else changed, and tell the test environment (C9, C23)", func(t *testing.T) {
			t.Parallel()
			invoice := []byte(replaced(t, worstPage(t), "<tpAmb>1<", "<tpAmb>2<"))
			event := []byte(strings.ReplaceAll(fixture(t, file), invoiceKey, specialKey))
			require.Contains(t, string(event), specialKey)
			pdf, err := danfse.NewDanfseRenderer().Render(invoice, event)
			require.NoError(t, err)

			assertSinglePage(t, pdf)
			text := pdfRawText(t, invoice, event)
			assert.Contains(t, text, stamp)
			assert.Contains(t, text, "NFS-e SEM VALIDADE JURÍDICA")
			assert.NotContains(t, pdfRawText(t, invoice), stamp)
			stamped := wordsOf(t, pdf)
			for _, word := range pdfWords(t, invoice) {
				assert.Contains(t, stamped, word)
			}
		})
	}
}

func TestComplementary_SpecialItems(t *testing.T) {
	t.Parallel()
	composed := func(t *testing.T, content info, lines int) danfse.ComposedInfo {
		t.Helper()
		invoice := replaced(t, content.invoice(t), nationalCode, "<cTribNac>990101</cTribNac>")
		got, err := danfse.ComposeInfo([]byte(invoice), lines)
		require.NoError(t, err)
		return got
	}
	const others = "NFS-e Subst.: " + substitutedKey + " | Doc. Ref.: Contrato 58 | Doc. Tec.: ART-5501 | Núm. Ped.: PED-7710 | Item Ped.: 10, 20"

	t.Run("should have the six items of this model in order, and no work, estate, registration, event or text of the city (C22)", func(t *testing.T) {
		t.Parallel()
		got := composed(t, everyItem.with("Aluguel", ""), noLimit)
		assert.Equal(t, "Inf. Cont.: Aluguel | "+others, got.Text)
		assert.Equal(t, noTotals, got.Totals)
	})

	t.Run("should have no text with only what this model leaves out (C22)", func(t *testing.T) {
		t.Parallel()
		left := everyItem.with("", "")
		left.infoCompl, left.subst = "<xOutInf>Antiga</xOutInf>", ""
		assert.Empty(t, composed(t, left, noLimit).Text)
	})

	t.Run("should shorten the text of the issuer to 2,000 characters in all and keep the others whole (C22)", func(t *testing.T) {
		t.Parallel()
		got := composed(t, everyItem.with(strings.Repeat("x", 2000), ""), noLimit)
		assert.Equal(t, 2000, utf8.RuneCountInString(got.Text))
		assert.True(t, strings.HasSuffix(got.Text, "x... | "+others), got.Text)
	})

	t.Run("should shorten the text of the issuer to the 3 lines of the minimum and keep the others whole (C17, C22)", func(t *testing.T) {
		t.Parallel()
		got := composed(t, everyItem.with(strings.Repeat("x", 2000), ""), 3)
		assert.Equal(t, 3, got.TextLines+got.TotalsLines)
		assert.Regexp(t, `^Inf\. Cont\.: x+\.\.\. \| `+regexp.QuoteMeta(others)+`$`, got.Text)
	})

	t.Run("should cut the end of the others only after the text of the issuer left (C17, C22)", func(t *testing.T) {
		t.Parallel()
		for name, issuer := range map[string]string{"with": "Aluguel", "without": ""} {
			long := everyItem.with(issuer, "")
			long.infoCompl = "<docRef>" + strings.Repeat("y", 1000) + "</docRef>"
			got := composed(t, long, 3)
			assert.Regexp(t, `^NFS-e Subst\.: \d{50} \| Doc\. Ref\.: y+\.\.\.$`, got.Text, "%s a text of the issuer", name)
			assert.Equal(t, 2, got.TextLines)
		}
	})
}

// TestRenderSpecial_Hostile measures time, so it does not run in parallel.
func TestRenderSpecial_Hostile(t *testing.T) {
	marks := "a" + strings.Repeat("\u0301", 1998) + "b"
	accented := withGroup(t, worstPage(t), "xInfComp", marks)
	accented = string(comXDescServ([]byte(accented), marks))
	for _, list := range []struct{ old, text string }{
		{`<xNCMBemMovel>[^<]*<`, "<xNCMBemMovel>" + marks + "<"},
		{`<xTpCobranca>[^<]*<`, "<xTpCobranca>" + marks + "<"},
		{`<xTpDesconto>[^<]*<`, "<xTpDesconto>" + marks + "<"},
		{`<xLgr>[^<]*<`, "<xLgr>" + marks + "<"},
	} {
		accented = regexp.MustCompile(list.old).ReplaceAllLiteralString(accented, list.text)
	}

	for name, invoice := range map[string]string{
		"1,998 combining marks in each text": accented,
		"lists of almost 4 MiB":              specialPage(t, 8300, 8300, 8300, 8300),
	} {
		t.Run("should draw the worst page with "+name+" in a short time (C5)", func(t *testing.T) {
			require.Less(t, len(invoice), 4<<20)
			start := time.Now()
			pdf := rendered(t, invoice)
			elapsed := time.Since(start)
			t.Logf("%d bytes in %s", len(invoice), elapsed)
			assert.Less(t, elapsed, 10*time.Second)
			assertWorstPage(t, pdf, wordsOf(t, pdf))
		})
	}
}
