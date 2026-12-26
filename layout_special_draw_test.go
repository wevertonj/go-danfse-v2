package danfse_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	specialEnvironmentTop = 0.90
	outsideISSQN          = "Operação Não Sujeita ao ISSQN"
)

// specialInvoice is nfse_v102_padrao.xml, which has the four parties, with a
// national code of the DANFSe Especial and without the real estate, which is one
// of the blocks that only this model has.
func specialInvoice(t *testing.T) string {
	t.Helper()
	return withoutGroup(t, replaced(t, fixture(t, "nfse_v102_padrao.xml"), nationalCode, "<cTribNac>99.01.01</cTribNac>"), "imovel")
}

// specialParties are the blocks of the parties of the DANFSe Especial.
func specialParties() []partyBlock {
	titles := map[string]string{"prest": "FORNECEDOR", "toma": "ADQUIRENTE"}
	parties := slices.Clone(partyBlocks)
	for i, party := range parties {
		if title, renamed := titles[party.group]; renamed {
			parties[i].title = title
		}
		fields := slices.DeleteFunc(slices.Clone(party.fields), func(field partyField) bool { return field.name == "IM" })
		fields[0].limit = 15.62 // nothing between the document and the phone
		parties[i].fields = fields
	}
	return parties
}

func joined(words []palavra) string { return strings.Join(texts(words), " ") }

func TestSpecial_Header(t *testing.T) {
	t.Parallel()
	for environment, tc := range map[string]struct{ shown, notice string }{
		"1": {"Produção", ""},
		"2": {"Homologação", "NFS-e SEM VALIDADE JURÍDICA"},
	} {
		invoice := replaced(t, specialInvoice(t), "<tpAmb>1<", "<tpAmb> "+environment+" <")
		words := pdfWords(t, []byte(invoice))

		t.Run("should print the titles and the notice of the environment "+environment+" in the middle (C9, C25)", func(t *testing.T) {
			for _, line := range []struct {
				text string
				top  float64
			}{{"DANFSe Especial v1.0", 0.35}, {"Documento Auxiliar da NFS-e", 0.65}, {tc.notice, 0.95}} {
				var cell []palavra
				for _, word := range words {
					if word.xMin > 5.41 && word.xMax < 15.60 && word.yMin > line.top-0.08 && word.yMin < line.top {
						cell = append(cell, word)
					}
				}
				slices.SortFunc(cell, func(a, b palavra) int { return int(1000 * (a.xMin - b.xMin)) })
				assert.Equal(t, line.text, joined(cell))
				if len(cell) > 0 {
					assert.InDelta(t, 5.41+10.19/2, (cell[0].xMin+cell[len(cell)-1].xMax)/2, 0.05, line.text)
				}
			}
		})

		t.Run("should print the ISSQN sentence and the environment "+environment+" alone at the right (C22, C25)", func(t *testing.T) {
			var right []palavra
			for _, word := range words {
				if word.xMin > headerRight-0.05 && word.yMin < headerBottom {
					right = append(right, word)
				}
			}
			require.NotEmpty(t, right)
			require.Equal(t, outsideISSQN+" Tipo de Ambiente: "+tc.shown, joined(right), "in the order they are drawn")
			for i, word := range right {
				top := specialEnvironmentTop
				if i < len(strings.Fields(outsideISSQN)) {
					top = 0.30
				}
				assert.InDelta(t, top, word.yMin, 0.05, word.texto)
				assert.LessOrEqual(t, word.xMax, headerTextLimit)
			}
			for _, first := range []int{0, len(strings.Fields(outsideISSQN))} {
				assert.InDelta(t, headerRight, right[first].xMin, 0.05, right[first].texto)
			}
			assert.NotContains(t, joined(words), "Município: ")
			assert.NotContains(t, joined(words), "Ambiente Gerador")
		})
	}

	t.Run("should print the header in its sizes and colours (C24, C25)", func(t *testing.T) {
		t.Parallel()
		styles := printedStyles(t, rendered(t, replaced(t, specialInvoice(t), "<tpAmb>1<", "<tpAmb>2<")))
		for text, style := range map[string]textStyle{
			"DANFSe Especial v1.0":          {"27", "#000000", true},
			"Documento Auxiliar da NFS-e":   {"27", "#000000", true},
			"NFS-e SEM VALIDADE JURÍDICA":   {"27", "#ff0000", true},
			outsideISSQN:                    {"24", "#000000", false},
			"Tipo de Ambiente: Homologação": {"18", "#000000", false},
		} {
			require.Contains(t, styles, text)
			assert.Equal(t, style, styles[text], text)
		}
	})
}

func TestSpecial_ModelByNationalCode(t *testing.T) {
	t.Parallel()
	for code, special := range map[string]bool{
		"99.01.01": true, "99.05.01": true, " 99.01.01 ": true, "990301": true, "09.90.01": false, "01.99.01": false, "": false,
	} {
		t.Run("should print the model of the code '"+code+"' (C21)", func(t *testing.T) {
			t.Parallel()
			page := joined(pdfWords(t, []byte(replaced(t, fixture(t, "nfse_v102_padrao.xml"), nationalCode, "<cTribNac>"+code+"</cTribNac>"))))
			assert.Equal(t, special, strings.Contains(page, "DANFSe Especial v1.0"))
			assert.Equal(t, !special, strings.Contains(page, "DANFSe v2.1"))
			assert.Equal(t, !special, strings.Contains(page, "PRESTADOR / FORNECEDOR"))
			assert.Equal(t, !special, strings.Contains(page, "TRIBUTAÇÃO MUNICIPAL (ISSQN)"))
		})
	}
}

func TestSpecial_Parties(t *testing.T) {
	t.Parallel()
	words := pdfWords(t, []byte(specialInvoice(t)))

	t.Run("should print the parties of the model, without the municipal registration (C16, C22)", func(t *testing.T) {
		for _, party := range specialParties() {
			party.assertBlock(t, words, 0, nil)
		}
		page := joined(words)
		assert.NotContains(t, page, "Indicador Municipal")
		for _, registration := range []string{"4412087", "778899", "556677"} {
			assert.Contains(t, fixture(t, "nfse_v102_padrao.xml"), "<IM>"+registration+"</IM>")
			assert.NotContains(t, page, registration)
		}
		assert.NotContains(t, page, "PRESTADOR")
		assert.NotContains(t, page, "TOMADOR /")
	})

	t.Run("should print the sentences of the absent parties and move up the others (C17, C22)", func(t *testing.T) {
		t.Parallel()
		invoice := specialInvoice(t)
		for _, party := range specialParties()[1:] {
			invoice = withoutGroup(t, invoice, party.group)
		}
		words := pdfWords(t, []byte(invoice))
		specialParties()[0].assertBlock(t, words, 0, nil)
		for i, sentence := range []string{takerSentence, recipientSentence, intermediarySentence} {
			top := 6.93 + float64(i)*0.32
			assertCentered(t, sentence, wordsBetween(words, top, top+0.32))
		}
		assertTextAt(t, words, "OPERAÇÃO / FORNECIMENTO", 0.40, 7.89+0.07, 5.41)
	})

	t.Run("should print the fixture of the model, whose recipient is the acquirer (C22)", func(t *testing.T) {
		t.Parallel()
		words := pdfWords(t, []byte(fixture(t, "nfse_v102_especial.xml")))
		assertTextAt(t, words, "FORNECEDOR", 0.40, 4.34+0.07, 5.41)
		assertTextAt(t, words, "LOCADORA FICTICIA DO PARANA LTDA", 0.40, 4.99+0.37, 10.51)
		assertTextAt(t, words, "ADQUIRENTE", 0.40, 6.93+0.07, 5.41)
		assertTextAt(t, words, "ADQUIRENTE FICTICIA DE SOUZA", 0.40, 7.57+0.37, 10.51)
		assertCentered(t, sameAsTakerSentence, wordsBetween(words, 8.87, 9.19))
		assertTextAt(t, words, "INTERMEDIÁRIO DA OPERAÇÃO", 0.40, 9.19+0.07, 5.41)
		for _, registration := range []string{"5521098", "330144", "889900"} {
			assert.NotContains(t, joined(words), registration)
		}
		assertNoOverlap(t, words)
	})
}

func TestSpecial_Blocks(t *testing.T) {
	t.Parallel()
	for _, code := range []string{"1", "4"} {
		invoice := specialInvoice(t)
		if code != "1" { // the one of the fixture
			invoice = replaced(t, invoice, "<tribISSQN>1<", "<tribISSQN>"+code+"<")
		}

		t.Run("should print neither the block nor the sentence of the ISSQN with tribISSQN "+code+" (C21, C22)", func(t *testing.T) {
			t.Parallel()
			words := pdfWords(t, []byte(invoice))
			assert.NotContains(t, joined(words), "TRIBUTAÇÃO MUNICIPAL")
			assert.NotContains(t, joined(words), "NÃO SUJEITA AO ISSQN")
			assert.NotContains(t, joined(words), "BC ISSQN")
			for title, top := range map[string]float64{
				"OPERAÇÃO / FORNECIMENTO": 12.75, "TRIBUTAÇÃO FEDERAL (EXCETO CBS)": 15.10, "TRIBUTAÇÃO IBS / CBS": 16.40,
				"SIMPLES NACIONAL": 18.99, "VALOR TOTAL DA NFS-e": 20.29, "INFORMAÇÕES COMPLEMENTARES": 21.66,
			} {
				assertTextAt(t, words, title, 0.40, top+0.07, 5.41)
			}
			assertNoOverlap(t, words)
		})

		t.Run("should draw a line on top of each block with tribISSQN "+code+" (C16)", func(t *testing.T) {
			t.Parallel()
			tops, vertical := drawnLineTops(t, pageDrawing(t, []byte(invoice)))
			assert.InDeltaSlice(t, []float64{
				1.48, 4.34, 6.93, 8.87, 10.82, 12.75, 15.10, 16.40, 18.99, 20.29, 21.66, 28.14, 28.81,
			}, tops, 0.002)
			assert.Equal(t, 4, vertical)
		})
	}

	t.Run("should be a single page", func(t *testing.T) {
		t.Parallel()
		assertSinglePage(t, rendered(t, fixture(t, "nfse_v102_especial.xml")))
	})
}
