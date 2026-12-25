package danfse_test

import (
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const sameAsTakerSentence = "O DESTINATÁRIO É O PRÓPRIO TOMADOR/ADQUIRENTE DA OPERAÇÃO"

// partyField is a cell of one of the four blocks. The top is the one of its row
// on the full page, and the limit is where the next column in use starts (cm).
type partyField struct {
	name          string
	x, top, limit float64
	label         string
	shown         string // what nfse_v102_padrao.xml has there
}

// partyBlock has the cells of a block, which goes from top to end on the full
// page.
type partyBlock struct {
	group, title string
	top, end     float64
	sentence     string // of the absent block
	fields       []partyField
}

var partyBlocks = []partyBlock{
	{
		group: "prest", title: "PRESTADOR / FORNECEDOR", top: 4.34, end: 6.93,
		fields: []partyField{
			{"document", 5.41, 4.34, 10.51, "CNPJ / CPF / NIF", "98.765.432/0001-98"},
			{"IM", 10.51, 4.34, 15.62, "Indicador Municipal (Inscrição)", "4412087"},
			{"phone", 15.62, 4.34, 20.60, "Telefone", "(48) 3000-0002"},
			{"name", 0.40, 4.99, 10.51, "Nome / Nome Empresarial", "CONSTRUTORA FICTICIA DO SUL LTDA"},
			{"city", 10.51, 4.99, 15.62, "Município / Sigla UF", "Florianópolis / SC"},
			{"code", 15.62, 4.99, 20.60, "Código IBGE / CEP", "4205407 / 88.010-000"},
			{"address", 0.40, 5.62, 10.51, "Endereço", "RUA DAS FIGUEIRAS INVENTADAS, 250, SALA 1204, CENTRO"},
			{"email", 10.51, 5.62, 20.60, "E-mail", "contato@prestador.example"},
			{"opSimpNac", 0.40, 6.28, 5.41, "Simples Nacional na Data de Competência", "Optante - Microempresa ou Empresa de P..."},
			{"regApTribSN", 5.41, 6.28, 15.62, "Regime de Apuração Tributária pelo SN", "Regime de apuração dos tributos federais e municipal pelo SN"},
			{"regApIBSCBSSN", 15.62, 6.28, 20.60, "Reg. Apur. Tributária pelo SN para IBS/CBS", "CBS apurada pelo SN e IBS apurado pelo..."},
		},
	},
	{
		group: "toma", title: "TOMADOR / ADQUIRENTE", top: 6.93, end: 8.87, sentence: takerSentence,
		fields: []partyField{
			{"document", 5.41, 6.93, 10.51, "CNPJ / CPF / NIF", "12.ABC.345/01DE-35"},
			{"IM", 10.51, 6.93, 15.62, "Indicador Municipal (Inscrição)", "778899"},
			{"phone", 15.62, 6.93, 20.60, "Telefone", "(41) 3000-0003"},
			{"name", 0.40, 7.57, 10.51, "Nome / Nome Empresarial", "TOMADORA FICTICIA DE EVENTOS SA"},
			{"city", 10.51, 7.57, 15.62, "Município / Sigla UF", "Curitiba / PR"},
			{"code", 15.62, 7.57, 20.60, "Código IBGE / CEP", "4106902 / 80.010-000"},
			{"address", 0.40, 8.22, 10.51, "Endereço", "AVENIDA DOS PINHEIROS IMAGINARIOS, 1800, ANDAR 7, BATEL"},
			{"email", 10.51, 8.22, 20.60, "E-mail", "compras@tomadora.example"},
		},
	},
	{
		group: "dest", title: "DESTINATÁRIO DA OPERAÇÃO", top: 8.87, end: 10.82, sentence: recipientSentence,
		fields: []partyField{
			// The model has nothing in the third column: up to the phone, there can
			// be no other text.
			{"document", 5.41, 8.87, 15.62, "CNPJ / CPF / NIF", "US-FICT-000417"},
			{"phone", 15.62, 8.87, 20.60, "Telefone", "12175550104"},
			{"name", 0.40, 9.52, 10.51, "Nome / Nome Empresarial", "FICTITIOUS EVENTS INC"},
			{"city", 10.51, 9.52, 15.62, "Município / Sigla UF", "Springfield / Illinois / US"},
			{"code", 15.62, 9.52, 20.60, "Código IBGE / CEP", "62704"},
			{"address", 0.40, 10.16, 10.51, "Endereço", "IMAGINARY STREET, 742, SUITE 5, DOWNTOWN"},
			{"email", 10.51, 10.16, 20.60, "E-mail", "billing@recipient.example"},
		},
	},
	{
		group: "interm", title: "INTERMEDIÁRIO DA OPERAÇÃO", top: 10.82, end: 12.75, sentence: intermediarySentence,
		fields: []partyField{
			{"document", 5.41, 10.82, 10.51, "CNPJ / CPF / NIF", "529.982.247-25"},
			{"IM", 10.51, 10.82, 15.62, "Indicador Municipal (Inscrição)", "556677"},
			{"phone", 15.62, 10.82, 20.60, "Telefone", "(11) 3000-0004"},
			{"name", 0.40, 11.46, 10.51, "Nome / Nome Empresarial", "INTERMEDIARIO FICTICIO DA SILVA"},
			{"city", 10.51, 11.46, 15.62, "Município / Sigla UF", "São Paulo / SP"},
			{"code", 15.62, 11.46, 20.60, "Código IBGE / CEP", "3550308 / 01.001-000"},
			{"address", 0.40, 12.11, 10.51, "Endereço", "PRACA DOS CORRETORES INVENTADOS, 33, CONJUNTO 41, SE"},
			{"email", 10.51, 12.11, 20.60, "E-mail", "contato@intermediario.example"},
		},
	},
}

// assertTextAt checks a whole text: where it starts and that it ends before the
// limit of its column.
func assertTextAt(t *testing.T, words []palavra, want string, x, top, limit float64) {
	t.Helper()
	got, cell := identificationField{x: x, limit: limit}.textAt(words, top)
	if !assert.Equal(t, want, got, "at %.2f, %.2f", x, top) || len(cell) == 0 {
		return
	}
	assert.InDelta(t, x, cell[0].xMin, 0.05, want)
	assert.InDelta(t, top, capitalsTop(cell[0]), 0.05, want)
	assert.LessOrEqual(t, cell[len(cell)-1].xMax, limit, want)
}

// assertBlock checks the title and every cell of the block, moved up. The values
// that shown does not have are the ones of the fixture.
func (p partyBlock) assertBlock(t *testing.T, words []palavra, up float64, shown map[string]string) {
	t.Helper()
	assertTextAt(t, words, p.title, 0.40, p.top-up+0.07, 5.41)
	for _, field := range p.fields {
		want, given := shown[field.name]
		if !given {
			want = field.shown
		}
		assertTextAt(t, words, field.label, field.x, field.top-up+0.07, field.limit)
		assertTextAt(t, words, want, field.x, field.top-up+0.37, field.limit)
	}
}

// withoutGroup takes the group out of the document, tags included.
func withoutGroup(t *testing.T, document, name string) string {
	t.Helper()
	return replaced(t, withGroup(t, document, name, ""), "<"+name+"></"+name+">", "")
}

// withParties gives the same content to the four parties.
func withParties(t *testing.T, content string) string {
	t.Helper()
	invoice := withParty(t, "prest", content)
	for _, party := range partyBlocks[1:] {
		invoice = withGroup(t, invoice, party.group, content)
	}
	return invoice
}

func TestParties_Positions(t *testing.T) {
	t.Parallel()
	pdf := rendered(t, fixture(t, "nfse_v102_padrao.xml"))
	words := wordsOf(t, pdf)
	for _, party := range partyBlocks {
		t.Run("should print the title, the labels and the values of "+party.group+" as in the model (C16)", func(t *testing.T) {
			party.assertBlock(t, words, 0, nil)
		})
	}

	t.Run("should print titles, labels and values in their styles (C16, C24)", func(t *testing.T) {
		styles := printedStyles(t, pdf)
		// pdftohtml joins cells of the same style that are close to each other.
		assertStyle := func(want textStyle, text string) {
			found := false
			for printed, style := range styles {
				if strings.Contains(printed, text) && !strings.HasPrefix(printed, "Município: ") { // of the header
					found = true
					assert.Equal(t, want, style, printed)
				}
			}
			assert.True(t, found, text)
		}
		for _, party := range partyBlocks {
			assertStyle(textStyle{"21", "#000000", true}, party.title)
			for _, field := range party.fields {
				assertStyle(textStyle{"18", "#000000", true}, field.label)
				assertStyle(textStyle{"21", "#000000", false}, field.shown)
			}
		}
	})
}

func TestParties_Documents(t *testing.T) {
	t.Parallel()
	for _, document := range []struct{ element, shown string }{
		{"<CNPJ>11222333000181</CNPJ>", "11.222.333/0001-81"},
		{"<CNPJ>12ABC34501DE35</CNPJ>", "12.ABC.345/01DE-35"},
		{"<CPF>12345678909</CPF>", "123.456.789-09"},
		{"<NIF>UY-FICT 99.1</NIF>", "UY-FICT 99.1"},
		{"<cNaoNIF>1</cNaoNIF>", "Dispensado do NIF"},
	} {
		t.Run("should print "+document.element+" in the four blocks at once, in its cell (C12)", func(t *testing.T) {
			t.Parallel()
			words := pdfWords(t, []byte(withParties(t, document.element)))
			for _, party := range partyBlocks {
				shown := map[string]string{"document": document.shown, "opSimpNac": "Não Optante"}
				for _, field := range party.fields {
					if _, given := shown[field.name]; !given {
						shown[field.name] = "-"
					}
				}
				party.assertBlock(t, words, 0, shown)
			}
		})
	}
}

func TestParties_ForeignAddress(t *testing.T) {
	t.Parallel()
	t.Run("should print a foreign address and its phone in the cells of the four blocks (C13)", func(t *testing.T) {
		t.Parallel()
		words := pdfWords(t, []byte(withParties(t,
			"<NIF>UY-1</NIF><IM>77</IM><xNome>PARTY NAME</xNome>"+foreignEnd+"<fone>59820000000</fone><email>a@party.example</email>")))
		for _, party := range partyBlocks {
			party.assertBlock(t, words, 0, map[string]string{
				"document": "UY-1", "IM": "77", "phone": "59820000000", "name": "PARTY NAME",
				"city": "Montevideo / Centro Sur / UY", "code": "11000-A",
				"address": "CALLE UNO, 5, PISO 2, CENTRO", "email": "a@party.example",
				"opSimpNac": "Não Optante", "regApTribSN": "-", "regApIBSCBSSN": "-",
			})
		}
	})
}

// assertParties checks the four blocks and the title of the next one. The groups
// in sentences are a single line of 0.32 cm, and what is below them moves up.
func assertParties(t *testing.T, words []palavra, sentences map[string]string) {
	t.Helper()
	up := 0.0
	for _, party := range partyBlocks {
		sentence, single := sentences[party.group]
		if !single {
			party.assertBlock(t, words, up, nil)
			continue
		}
		line := wordsBetween(words, party.top-up, party.top-up+0.32)
		assertCentered(t, sentence, line)
		for _, word := range line {
			assert.InDelta(t, party.top-up+0.07, capitalsTop(word), 0.05, word.texto)
		}
		up += party.end - party.top - 0.32
	}
	assertTextAt(t, words, "SERVIÇO PRESTADO", 0.40, 12.75-up+0.07, 5.41)
}

func TestParties_Absent(t *testing.T) {
	t.Parallel()
	optional := partyBlocks[1:]
	for combination := 1; combination < 1<<len(optional); combination++ {
		invoice := fixture(t, "nfse_v102_padrao.xml")
		sentences := map[string]string{}
		for i, party := range optional {
			if combination&(1<<i) != 0 {
				invoice = withoutGroup(t, invoice, party.group)
				sentences[party.group] = party.sentence
			}
		}
		name := strings.Join(slices.Sorted(maps.Keys(sentences)), ", ")
		t.Run("should leave a single line for each absent party and move up the others: "+name+" (C12, C17)", func(t *testing.T) {
			t.Parallel()
			assertParties(t, pdfWords(t, []byte(invoice)), sentences)
		})
	}

	t.Run("should print the cells of a provider that brings nothing (C11, C12, C15)", func(t *testing.T) {
		t.Parallel()
		words := pdfWords(t, []byte(withGroup(t, fixture(t, "nfse_v102_padrao.xml"), "prest", "")))
		dashes := map[string]string{}
		for _, field := range partyBlocks[0].fields {
			dashes[field.name] = "-"
		}
		partyBlocks[0].assertBlock(t, words, 0, dashes)
	})
}

func TestParties_Regimes(t *testing.T) {
	t.Parallel()
	inFixture := map[string]string{
		"opSimpNac": "<opSimpNac>3</opSimpNac>", "regApTribSN": "<regApTribSN>1</regApTribSN>", "regApIBSCBSSN": "<regApIBSCBSSN>2</regApIBSCBSSN>",
	}
	type regime struct{ element, code, shown string }
	cases := []regime{
		{"opSimpNac", "1", "Não Optante"},
		{"opSimpNac", "2", "Optante - Microempreendedor Individual (..."},
		{"opSimpNac", "4", "Optante Pendente"},
		{"regApTribSN", "2", "Regime de apuração dos tributos federais pelo SN e o ISSQN pela NFS-e conforme resp..."},
		{"regApTribSN", "3", "Regime de apuração dos tributos federais e municipal pela NFS-e conforme respectivas l..."},
		{"regApIBSCBSSN", "1", "IBS e CBS apurados pelo SN"},
		{"regApIBSCBSSN", "3", "IBS e CBS apurados pelo regime regular"},
	}
	for element := range inFixture {
		cases = append(cases, regime{element, "", "-"}, regime{element, " ", "-"}, regime{element, "9", "9"})
	}
	for _, tc := range cases {
		t.Run("should print "+tc.element+" '"+tc.code+"' as "+tc.shown+" and keep the other regimes (C11, C14)", func(t *testing.T) {
			t.Parallel()
			invoice := replaced(t, fixture(t, "nfse_v102_padrao.xml"), inFixture[tc.element], "<"+tc.element+">"+tc.code+"</"+tc.element+">")
			partyBlocks[0].assertBlock(t, pdfWords(t, []byte(invoice)), 0, map[string]string{tc.element: tc.shown})
		})
	}
	for element, inInvoice := range inFixture {
		t.Run("should print a dash when there is no "+element+" (C11)", func(t *testing.T) {
			t.Parallel()
			invoice := replaced(t, fixture(t, "nfse_v102_padrao.xml"), inInvoice, "")
			partyBlocks[0].assertBlock(t, pdfWords(t, []byte(invoice)), 0, map[string]string{element: "-"})
		})
	}
}

func TestParties_LongTexts(t *testing.T) {
	t.Parallel()
	for name, long := range map[string]string{
		"one word": strings.Repeat("W", 300), "narrow letters": strings.Repeat("il", 200), "many words": strings.Repeat("Abc de ", 60),
	} {
		t.Run("should cut every field of the four blocks inside its column: "+name+" (C16, C24)", func(t *testing.T) {
			t.Parallel()
			invoice := withParties(t, "<NIF>"+long+"</NIF><IM>"+long+"</IM><xNome>"+long+"</xNome><end><endExt><cPais>UY</cPais><cEndPost>"+long+
				"</cEndPost><xCidade>"+long+"</xCidade></endExt><xLgr>"+long+"</xLgr></end><fone>"+long+"</fone><email>"+long+"</email>")
			invoice = replaced(t, invoice, regimes, "<regTrib><opSimpNac>"+long+"</opSimpNac><regApTribSN>"+long+
				"</regApTribSN><regApIBSCBSSN>"+long+"</regApIBSCBSSN></regTrib>")
			words := pdfWords(t, []byte(invoice))
			for _, party := range partyBlocks {
				for _, field := range party.fields {
					limit := field.limit
					if party.group == "dest" && field.name == "document" {
						limit = 10.51
					}
					got, cell := identificationField{x: field.x, limit: field.limit}.textAt(words, field.top+0.37)
					where := party.group + " " + field.name
					require.NotEmpty(t, cell, where)
					ending := "..."
					if field.name == "city" {
						ending += " / UY"
					}
					assert.True(t, strings.HasSuffix(got, ending), "%s: %s", where, got)
					assert.Equal(t, 1, strings.Count(got, "..."), "%s: %s", where, got)
					assert.True(t, strings.HasPrefix(long, strings.TrimSuffix(got, ending)), "%s: %s", where, got)
					assert.InDelta(t, field.x, cell[0].xMin, 0.05, where)
					end := cell[len(cell)-1].xMax
					assert.LessOrEqual(t, end, limit-0.10, where)
					assert.Greater(t, end, limit-0.60, "%s: the column is not used up to its end", where)
				}
			}
		})
	}
}

func TestParties_RecipientIndicator(t *testing.T) {
	t.Parallel()
	const indicator = "<indDest>1</indDest>"
	invoice := fixture(t, "nfse_v102_padrao.xml")
	dest := regexp.MustCompile(`(?s)<dest>.*</dest>`).FindString(invoice)
	require.NotEmpty(t, dest)
	bare := replaced(t, replaced(t, invoice, dest, ""), indicator, "")
	// build writes what each position has: in the DPS, before the intermediary,
	// and in its IBSCBS group, as older documents do.
	build := func(t *testing.T, current, older string) []byte {
		t.Helper()
		require.Equal(t, 1, strings.Count(bare, "<interm>"))
		require.Equal(t, 1, strings.Count(bare, "<indFinal>"))
		return []byte(strings.NewReplacer("<interm>", current+"<interm>", "<indFinal>", older+"<indFinal>").Replace(bare))
	}

	for _, state := range []struct{ name, element string }{
		{"0", "<indDest>0</indDest>"},
		{"0 between blanks", "<indDest> 0 </indDest>"},
		{"1", indicator},
		{"absent", ""},
		{"empty", "<indDest></indDest>"},
		{"outside the domain", "<indDest>7</indDest>"},
	} {
		for name, recipient := range map[string]string{"with": dest, "without": ""} {
			sentences := map[string]string{}
			switch {
			case strings.HasPrefix(state.name, "0"):
				sentences["dest"] = sameAsTakerSentence
			case recipient == "":
				sentences["dest"] = recipientSentence
			}
			for position, document := range map[string][]byte{
				"current": build(t, state.element+recipient, ""),
				"older":   build(t, "", state.element+recipient),
			} {
				t.Run("should follow the indicator "+state.name+" "+name+" a recipient in the "+position+" position (C17, C19)", func(t *testing.T) {
					t.Parallel()
					assertParties(t, pdfWords(t, document), sentences)
				})
			}
		}
	}

	for _, tc := range []struct{ name, current, older, sentence string }{
		{"the older 0 over the current recipient", dest, "<indDest>0</indDest>", sameAsTakerSentence},
		{"the current 0 over the older recipient", "<indDest>0</indDest>", dest, sameAsTakerSentence},
		{"the current 1 and not the older 0", indicator + dest, "<indDest>0</indDest>", ""},
		{"the current 0 and not the older 1", "<indDest>0</indDest>", indicator + dest, sameAsTakerSentence},
	} {
		t.Run("should follow "+tc.name+" (C19)", func(t *testing.T) {
			t.Parallel()
			sentences := map[string]string{}
			if tc.sentence != "" {
				sentences["dest"] = tc.sentence
			}
			assertParties(t, pdfWords(t, build(t, tc.current, tc.older)), sentences)
		})
	}

	for taker, change := range map[string]func(document []byte) string{
		"without a taker":           func(document []byte) string { return withoutGroup(t, string(document), "toma") },
		"with a taker without data": func(document []byte) string { return withGroup(t, string(document), "toma", "") },
		"with a taker of blanks": func(document []byte) string {
			return withGroup(t, string(document), "toma", "<CNPJ> </CNPJ><xNome> </xNome>")
		},
		"with only a taker's e-mail": func(document []byte) string {
			return withGroup(t, string(document), "toma", "<email>a@taker.example</email>")
		},
	} {
		for name, recipient := range map[string]string{"print the recipient": dest, "tell that there is no recipient": ""} {
			sentences := map[string]string{"toma": takerSentence}
			if recipient == "" {
				sentences["dest"] = recipientSentence
			}
			for position, document := range map[string]string{
				"current": change(build(t, "<indDest>0</indDest>"+recipient, "")),
				"older":   change(build(t, "", "<indDest>0</indDest>"+recipient)),
			} {
				t.Run("should "+name+" when the "+position+" indicator is 0 "+taker+" (C12, C17)", func(t *testing.T) {
					t.Parallel()
					assertParties(t, pdfWords(t, []byte(document)), sentences)
				})
			}
		}
	}

	t.Run("should not print what the ignored recipient has", func(t *testing.T) {
		t.Parallel()
		text := pdfRawText(t, build(t, "<indDest>0</indDest>"+dest, ""))
		for _, field := range partyBlocks[2].fields {
			assert.NotContains(t, text, field.shown)
		}
	})
}

func TestParties_ProviderAndIssuer(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		document string
		shown    map[string]string
	}{
		"complete the cells from an issuer that is the provider": {"98765432000198", map[string]string{
			"phone": "(48) 3000-0001", "email": "fiscal@emitente.example",
		}},
		"leave dashes in the cells when the issuer is another": {"11222333000181", map[string]string{
			"document": "11.222.333/0001-81", "IM": "-", "phone": "-", "name": "-", "city": "-", "code": "-", "address": "-", "email": "-",
		}},
	} {
		t.Run("should "+name+" (C15)", func(t *testing.T) {
			t.Parallel()
			words := pdfWords(t, []byte(withParty(t, "prest", "<CNPJ>"+tc.document+"</CNPJ>")))
			shown := map[string]string{"opSimpNac": "Não Optante", "regApTribSN": "-", "regApIBSCBSSN": "-"}
			maps.Copy(shown, tc.shown)
			partyBlocks[0].assertBlock(t, words, 0, shown)
		})
	}
}
