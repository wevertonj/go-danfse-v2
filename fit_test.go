package danfse

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// complementaryLines is the room of the complementary information on the full
// page.
const complementaryLines = 15

// newMeasurePdf devolve um PDF com a fonte de conteúdo carregada no tamanho
// pedido, para medir larguras de texto como o renderer faz.
func newMeasurePdf(t *testing.T, size int) *pageWriter {
	t.Helper()
	pdf := newPageWriter()
	pdf.AddTTFFont("LiberationSans", embeddedFontReg)
	pdf.SetFont("LiberationSans", "", float64(size))
	require.NoError(t, pdf.err)
	return pdf
}

func measure(t *testing.T, pdf *pageWriter, s string) float64 {
	t.Helper()
	w := pdf.MeasureTextWidth(s)
	require.NoError(t, pdf.err)
	return w
}

// TestTruncText cobre o truncamento prescrito pela NT 008/2026 v1.03.01, item 2.1:
// quando o campo não suporta o texto, usa-se quantidade menor de caracteres
// acrescida de reticências — mantendo os tamanhos de fonte do item 2.4, que são
// mínimos (nunca encolher a fonte para caber).
func TestTruncText(t *testing.T) {
	pdf := newMeasurePdf(t, 7)
	maxW := cmToPt(9.96) // largura útil do campo NOME / NOME EMPRESARIAL

	t.Run("should return short text unchanged", func(t *testing.T) {
		assert.Equal(t, "PRESTADOR DE TESTE LTDA", truncText(pdf, "PRESTADOR DE TESTE LTDA", maxW))
	})

	t.Run("should return an empty string unchanged", func(t *testing.T) {
		assert.Equal(t, "", truncText(pdf, "", maxW))
	})

	t.Run("should truncate long text with an ellipsis that fits the width", func(t *testing.T) {
		longo := strings.Repeat("EMPRESA BRASILEIRA DE SERVICOS ", 20)

		got := truncText(pdf, longo, maxW)

		assert.True(t, strings.HasSuffix(got, "..."), "should end with the NT ellipsis, got %q", got)
		assert.LessOrEqual(t, measure(t, pdf, got), maxW)
		assert.True(t, strings.HasPrefix(longo, strings.TrimSuffix(got, "...")),
			"should keep the original prefix, got %q", got)
	})

	t.Run("should not truncate the 77-character name the NT sizes the field for", func(t *testing.T) {
		// NT 2.4.5: campo xNome de 80 chars, "reticências caso supere 77 caracteres".
		nome := "Companhia Brasileira de Desenvolvimento de Sistemas e Servicos Digitais Ltda."
		require.Len(t, []rune(nome), 77)

		assert.Equal(t, nome, truncText(pdf, nome, maxW))
	})

	t.Run("should truncate a 77-character name in upper case, which is wider than the column", func(t *testing.T) {
		// A referência de 77 caracteres da NT pressupõe Microsoft Sans Serif; em
		// Liberation Sans e caixa alta (como os nomes empresariais chegam no XML)
		// 77 caracteres medem ~11,1 cm e estouram os 10,19 cm do campo. Por isso o
		// corte é por largura medida, nunca por contagem de caracteres.
		nome := "COMPANHIA BRASILEIRA DE DESENVOLVIMENTO DE SISTEMAS E SERVICOS DIGITAIS LTDA"

		got := truncText(pdf, nome, maxW)

		assert.NotEqual(t, nome, got)
		assert.LessOrEqual(t, measure(t, pdf, got), maxW)
	})

	t.Run("should keep every field width of the layout within its column", func(t *testing.T) {
		// Larguras úteis reais do grid (cm) — coluna simples, dupla e página inteira.
		for _, larguraCm := range []float64{4.83, 4.86, 4.96, 9.94, 10.05} {
			w := cmToPt(larguraCm)
			got := truncText(pdf, strings.Repeat("ABCDEFGHIJ", 200), w)
			assert.LessOrEqual(t, measure(t, pdf, got), w, "largura %.2f cm", larguraCm)
		}
	})

	t.Run("should drop the text when not even the ellipsis fits", func(t *testing.T) {
		assert.Equal(t, "", truncText(pdf, "QUALQUER COISA", 1.0))
	})

	t.Run("should keep the original text when it already fits the line budget", func(t *testing.T) {
		curto := "Inf. Cont.: contrato 4472/2026 | Totais Aproximados dos Tributos: R$ 1.234,56"

		assert.Equal(t, []string{curto}, limitLines(pdf, curto, cmToPt(20.00), complementaryLines))
	})

	t.Run("should cut the block text to the lines that fit, ending with an ellipsis", func(t *testing.T) {
		longo := strings.Repeat("informacao complementar do emitente para conferencia fiscal ", 200)

		got := limitLines(pdf, longo, cmToPt(20.00), complementaryLines)

		assertCutLines(t, pdf, longo, got, cmToPt(20.00), complementaryLines)
	})

	t.Run("should measure with the current font size", func(t *testing.T) {
		// Mesmo texto e largura, fonte maior: trunca mais cedo (nunca encolher a fonte).
		texto := strings.Repeat("MUNICIPIO ", 10)
		pdf8 := newMeasurePdf(t, 8)

		got7 := truncText(pdf, texto, cmToPt(4.98))
		got8 := truncText(pdf8, texto, cmToPt(4.98))

		assert.Less(t, len(got8), len(got7))
		assert.LessOrEqual(t, measure(t, pdf8, got8), cmToPt(4.98))
	})
}

// TestOuTraco cobre a nota 14 do item 2.4.5 da NT 008/2026 v1.03.01: "os campos
// sem informações no XML devem ser preenchidos com um traço (-)". Campo em
// branco e campo preenchido com traço são indistinguíveis para quem lê o
// DANFSe impresso — mas o branco também é indistinguível de um campo que o
// emissor deixou de renderizar.
func TestOuTraco(t *testing.T) {
	t.Run("should fill an absent value with the NT dash", func(t *testing.T) {
		assert.Equal(t, "-", ouTraco(""))
	})

	t.Run("should keep an informed value untouched", func(t *testing.T) {
		assert.Equal(t, "PRESTADOR DE TESTE LTDA", ouTraco("PRESTADOR DE TESTE LTDA"))
	})

	t.Run("should treat blank content as absent", func(t *testing.T) {
		// Espaços vindos do XML imprimem exatamente como o campo vazio.
		assert.Equal(t, "-", ouTraco("   "))
	})

	t.Run("should treat invisible characters as absent (C4)", func(t *testing.T) {
		for _, v := range []string{"\u200b", " \u200b\u00a0\n", "\u202e\u2066", "\x00\x7f", "\u2028\u0085"} {
			assert.Equal(t, "-", ouTraco(v), "%q", v)
		}
	})
}

// TestFitCell cobre a nota 14 no ponto único por onde passam os 89 campos de
// conteúdo variável do DANFSe: o campo sem dado sai com o traço, não em branco.
func TestFitCell(t *testing.T) {
	t.Run("should write the NT dash when the field has no data", func(t *testing.T) {
		pdf := newMeasurePdf(t, 7)
		pdf.SetX(cmToPt(0.40))
		x := pdf.GetX()

		fitCell(pdf, colX3, "")

		assert.InDelta(t, measure(t, pdf, "-"), pdf.GetX()-x, 0.01,
			"o cursor deve avançar a largura do traço")
	})

	t.Run("should write the informed text as it came from the XML", func(t *testing.T) {
		pdf := newMeasurePdf(t, 7)
		pdf.SetX(cmToPt(0.40))
		x := pdf.GetX()

		fitCell(pdf, colX3, "PRESTADOR DE TESTE LTDA")

		assert.InDelta(t, measure(t, pdf, "PRESTADOR DE TESTE LTDA"), pdf.GetX()-x, 0.01)
	})
}

// TestLinhasInfoCompl covers how the two elastic texts share the page (issue #2,
// part 2): the service description pushes the blocks down and the complementary
// information keeps what is left above the receipt, 8 lines at least.
func TestLinhasInfoCompl(t *testing.T) {
	lines := func(description int) int {
		return standardSheet().arrange(pageContent{descriptionLines: description}).complementaryLines
	}

	t.Run("should use every idle line when the description keeps one line", func(t *testing.T) {
		assert.Equal(t, 15, lines(1))
	})

	t.Run("should give back one line per description line", func(t *testing.T) {
		for extra := 1; extra <= maxDescriptionLines-1; extra++ {
			assert.Equal(t, 15-extra, lines(1+extra), "%d extra lines", extra)
		}
	})

	t.Run("should never drop below eight lines (C17)", func(t *testing.T) {
		assert.Equal(t, 8, lines(1000))
	})
}

func TestLineStep(t *testing.T) {
	t.Run("should be the height of a line of 7 pt, rounded up", func(t *testing.T) {
		height, err := newMeasurePdf(t, 7).gp.MeasureCellHeightByText("A")
		require.NoError(t, err)
		assert.GreaterOrEqual(t, cmToPt(lineStep), height)
		assert.InDelta(t, height, cmToPt(lineStep), cmToPt(0.0001))
	})

	t.Run("should draw every line of a paragraph, one step below the other (C17)", func(t *testing.T) {
		pdf := newMeasurePdf(t, 7)
		line := strings.Repeat("W", 40)
		width := measure(t, pdf, line) / cmToPt(1) * 1.001
		for lines := 1; lines <= 60; lines++ {
			blockContext{pdf: pdf}.paragraph(1, width, lines, strings.Repeat(line, lines))
			require.NoError(t, pdf.err)
			assert.InDelta(t, cmToPt(1+float64(lines-1)*lineStep), pdf.gp.GetY(), 1e-6, "%d lines", lines)
			assert.InDelta(t, cmToPt(textX(1))+measure(t, pdf, line), pdf.GetX(), 0.01, "%d lines: the last one is whole", lines)
		}
	})
}

// assertLines checks the lines of a text that is not cut: nothing is lost, none
// passes the width and none ends before it has to.
func assertLines(t *testing.T, pdf *pageWriter, text string, lines []string, width float64) {
	t.Helper()
	rest := text
	for i, line := range lines {
		assert.LessOrEqual(t, measure(t, pdf, line), width+1e-9, line)
		assert.Equal(t, strings.TrimSpace(line), line, "a blank at the end of the line")
		var follows bool
		rest, follows = strings.CutPrefix(rest, line)
		require.True(t, follows, "%q is not what comes next", line)
		if i == len(lines)-1 {
			break
		}
		next := strings.TrimLeft(rest, " ")
		word, _, _ := strings.Cut(next, " ")
		if next == rest || measure(t, pdf, word) > width {
			_, size := utf8.DecodeRuneInString(next) // the word is wider than a line
			word = next[:size]
		}
		gap := rest[:len(rest)-len(next)]
		assert.Greater(t, measure(t, pdf, line+gap+word), width-1e-9, "%q fits after %q", word, line)
		if next == rest {
			broken := line[strings.LastIndexByte(line, ' ')+1:] + strings.SplitN(rest, " ", 2)[0]
			assert.Greater(t, measure(t, pdf, broken), width-1e-9, "%q fits in a line", broken)
		}
		rest = next
	}
	assert.Empty(t, rest, "text lost")
}

// assertCutLines checks the lines of a text that is cut to that many.
func assertCutLines(t *testing.T, pdf *pageWriter, text string, lines []string, width float64, want int) {
	t.Helper()
	require.Len(t, lines, want)
	last, marked := strings.CutSuffix(lines[want-1], ellipsis)
	require.True(t, marked, "got %q", lines[want-1])
	assert.LessOrEqual(t, measure(t, pdf, lines[want-1]), width+1e-9)
	kept := strings.Join(append(slices.Clone(lines[:want-1]), last), "")
	assert.True(t, strings.HasPrefix(strings.ReplaceAll(text, " ", ""), strings.ReplaceAll(kept, " ", "")), "got %q", lines)
	assert.Equal(t, limitLines(pdf, text, width, math.MaxInt)[:want-1], lines[:want-1], "the cut changed the lines before it")
}

func TestTruncText_Edges(t *testing.T) {
	pdf := newMeasurePdf(t, 7)

	t.Run("should keep whole a text exactly as wide as the cell", func(t *testing.T) {
		for n := 1; n <= 150; n++ {
			text := descriptionOf(n)
			assert.Equal(t, text, truncText(pdf, text, measure(t, pdf, text)), "%d characters", n)
		}
	})

	t.Run("should cut with an ellipsis when the last character does not fit", func(t *testing.T) {
		for n := 10; n <= 150; n++ {
			text := descriptionOf(n)
			width := measure(t, pdf, text) - 0.01

			got := truncText(pdf, text, width)

			require.True(t, strings.HasSuffix(got, "..."), "%d characters: %q", n, got)
			assert.True(t, strings.HasPrefix(text, strings.TrimSuffix(got, "...")))
			assert.LessOrEqual(t, measure(t, pdf, got), width)
		}
	})

	t.Run("should show the value behind leading blanks (C4)", func(t *testing.T) {
		for _, lead := range []string{" ", "\n", "\u00a0", "\u200b"} {
			got := truncText(pdf, strings.Repeat(lead, 500)+"EMPRESA DE TESTE", cmToPt(4.83))
			assert.Equal(t, "EMPRESA DE TESTE", got, "lead %q", lead)
		}
	})

	t.Run("should not flag a cut when only trailing blanks pass the width", func(t *testing.T) {
		assert.Equal(t, "EMPRESA", truncText(pdf, "EMPRESA"+strings.Repeat(" ", 500), cmToPt(4.83)))
	})

	t.Run("should cut a text whose combining marks take no width", func(t *testing.T) {
		got := truncText(pdf, "a"+strings.Repeat("\u0301", 5000), cmToPt(4.83))

		assert.True(t, strings.HasSuffix(got, "..."))
		assert.LessOrEqual(t, utf8.RuneCountInString(got), maxTextChars+len("a..."))
	})

	t.Run("should return an empty string when the column has no width", func(t *testing.T) {
		assert.Equal(t, "", truncText(pdf, "EMPRESA", -5))
	})
}

// descriptionOf returns n characters that never end in a blank.
func descriptionOf(n int) string {
	base := "servico de consultoria, WWW iii lll 100% conforme contrato "
	text := strings.Repeat(base, n/len(base)+1)[:n]
	if strings.HasSuffix(text, " ") {
		return text[:n-1] + "x"
	}
	return text
}

func TestCountLines(t *testing.T) {
	pdf := newMeasurePdf(t, 7)
	const width = 200.0

	t.Run("should count the lines a paragraph draws", func(t *testing.T) {
		for _, size := range []int{1, 40, 60, 200, 1000} {
			text := descriptionOf(size)
			lines := countLines(pdf, text, width)
			blockContext{pdf: pdf}.paragraph(0, width/cmToPt(1), lines+5, text)
			require.NoError(t, pdf.err)
			drawn := int(math.Round(pdf.gp.GetY()/cmToPt(lineStep))) + 1
			assert.Equal(t, drawn, lines, "%d characters", size)
		}
	})

	t.Run("should not count the blanks at the ends (C4)", func(t *testing.T) {
		assert.Equal(t, 1, countLines(pdf, "servico"+strings.Repeat(" ", 1000), width))
		assert.Equal(t, 0, countLines(pdf, strings.Repeat(" ", 1000), width))
		assert.Equal(t, 0, countLines(pdf, "", width))
		assert.NoError(t, pdf.err)
	})
}

func TestLimitLines(t *testing.T) {
	pdf := newMeasurePdf(t, 7)
	const width, maxLines = 150.0, 4

	t.Run("should break between words, with no blank around the break", func(t *testing.T) {
		width := measure(t, pdf, "Inf. Obra - Có")
		assert.Equal(t, []string{"Inf. Obra -", "Cód. Obra:", "900175"},
			limitLines(pdf, "Inf. Obra - Cód. Obra: 900175", width, maxLines))
	})

	t.Run("should fill the line with a text that ends exactly at the width", func(t *testing.T) {
		const first, second = "medição da obra", "aceita em julho"
		width := measure(t, pdf, first)
		require.Less(t, measure(t, pdf, second), width)
		assert.Equal(t, []string{first}, limitLines(pdf, first, width, 1))
		assert.Equal(t, []string{first, second}, limitLines(pdf, first+" "+second, width, 2))
		assert.Equal(t, []string{"medição da", "obra aceita em", "julho"}, limitLines(pdf, first+" "+second, width-0.01, 3))
	})

	t.Run("should break by the width only the word wider than a line", func(t *testing.T) {
		key := strings.Repeat("8", 50)
		perLine := 20
		width := measure(t, pdf, key[:perLine])
		assert.Equal(t, []string{key[:20], key[20:40], key[40:]}, limitLines(pdf, key, width, maxLines))

		// It starts beside what comes before it and is followed by what comes after.
		got := limitLines(pdf, "ref. "+key+" fim", width, maxLines)
		require.Len(t, got, 3)
		assert.Equal(t, "ref. "+key+" fim", strings.Join(got, ""))
		assertLines(t, pdf, "ref. "+key+" fim", got, width)

		whole := key[:perLine]
		assert.Equal(t, []string{"ref.", whole, "fim"}, limitLines(pdf, "ref. "+whole+" fim", width, maxLines),
			"a word exactly as wide as the line is not broken")
	})

	t.Run("should end with an ellipsis what has no line left, after breaking between words", func(t *testing.T) {
		width := measure(t, pdf, "Inf. Obra - Có")
		assert.Equal(t, []string{"Inf. Obra -", "Cód. Obra..."},
			limitLines(pdf, "Inf. Obra - Cód. Obra: 900175", width, 2))
	})

	t.Run("should lose nothing nor waste a line, at any width", func(t *testing.T) {
		text := descriptionOf(500) + " " + strings.Repeat("https://example.com/", 12) + " " + descriptionOf(200)
		for w := 20.0; w < 400; w += 3.7 {
			lines := limitLines(pdf, text, w, math.MaxInt)
			assertLines(t, pdf, text, lines, w)
			assert.Equal(t, len(lines), countLines(pdf, text, w))
			assert.Equal(t, lines, limitLines(pdf, text, w, len(lines)), "width %.1f", w)
			assertCutLines(t, pdf, text, limitLines(pdf, text, w, len(lines)-1), w, len(lines)-1)
		}
	})

	t.Run("should keep whole what fills the lines and flag one character more", func(t *testing.T) {
		for name, unit := range map[string]string{
			"narrow": "i", "wide": "W", "mixed": "servico, WiW lll ", "accented": "cafe\u0301 ação ",
		} {
			t.Run(name, func(t *testing.T) {
				gap := ""
				if strings.Contains(unit, " ") {
					gap = " "
				}
				all := limitLines(pdf, strings.Repeat(unit, 500), width, math.MaxInt)
				full := strings.Join(all[:maxLines], gap)
				for countLines(pdf, full+"i", width) == maxLines {
					full += "i"
				}
				lines := limitLines(pdf, full, width, maxLines)
				require.Len(t, lines, maxLines)
				assertLines(t, pdf, full, lines, width)

				longer := full + "i"
				assertCutLines(t, pdf, longer, limitLines(pdf, longer, width, maxLines), width, maxLines)
			})
		}
	})

	t.Run("should count the same lines when one ends exactly at the width", func(t *testing.T) {
		// Adding the widths one by one rounds differently from measuring the line,
		// which only shows when the line fills the width to the last bit.
		for n := 5; n <= 80; n++ {
			line := descriptionOf(n)
			w := measure(t, pdf, line)
			text := strings.Join([]string{line, line, line, line}, " ")

			lines := limitLines(pdf, text, w, 4)

			assert.Equal(t, []string{line, line, line, line}, lines, "%d characters", n)
			assertCutLines(t, pdf, text, limitLines(pdf, text, w, 3), w, 3)
		}
	})

	t.Run("should end when not even a character fits", func(t *testing.T) {
		assert.Equal(t, []string{ellipsis}, limitLines(pdf, "QUALQUER COISA", 1, maxLines))
		assert.Equal(t, 1, countLines(pdf, "QUALQUER COISA", 1))
	})

	t.Run("should keep the text that comes after line breaks (C4)", func(t *testing.T) {
		assert.Equal(t, []string{"Consultoria"}, limitLines(pdf, strings.Repeat("\n", 8)+"Consultoria", width, maxLines))
	})
}

// TestFit_HostileText measures the cost of text that did not go through
// sanitizeText: it has to follow what the cell holds, not the size of the text.
func TestFit_HostileText(t *testing.T) {
	texts := map[string]string{
		"1 MB of text":                strings.Repeat("servico de consultoria ", 1<<20/23),
		"1 MB of spaces inside":       "a" + strings.Repeat(" ", 1<<20) + "b",
		"100 thousand U+200B":         strings.Repeat("\u200b", 100_000),
		"100 thousand U+200B inside":  "a" + strings.Repeat("\u200b", 100_000) + "b",
		"100 thousand combining mark": "a" + strings.Repeat("\u0301", 100_000),
	}
	for name, text := range texts {
		t.Run("should measure in under a second: "+name, func(t *testing.T) {
			pdf := newMeasurePdf(t, 7)
			start := time.Now()

			fitCell(pdf, colX3, text)
			cell := time.Since(start)
			got := limitLines(pdf, text, cmToPt(20.00), complementaryLines)
			total := time.Since(start)

			t.Logf("cell %v, block %v", cell, total-cell)
			assert.Less(t, total, time.Second)
			// Narrowest glyph of the font over every line, plus the zero-width ones.
			most := complementaryLines*int(cmToPt(20.00)/measure(t, pdf, "'")+1) + maxTextChars + len(ellipsis)
			assert.LessOrEqual(t, utf8.RuneCountInString(strings.Join(got, " ")), most)
		})
	}
}

func TestPlace_Fit(t *testing.T) {
	t.Parallel()
	const name = "Vila Fictícia do Sul"
	full := place{before: "020201 / 3509502", name: name, after: "SP / BR"}
	const text = "020201 / 3509502 / Vila Fictícia do Sul / SP / BR"

	t.Run("should keep the whole text in any width that takes it", func(t *testing.T) {
		pdf := newMeasurePdf(t, 7)
		width := measure(t, pdf, text)
		assert.Equal(t, text, full.fit(pdf, width))
		assert.Equal(t, text, full.fit(pdf, width+1))
	})

	t.Run("should cut only the name, and no more than the width asks for", func(t *testing.T) {
		pdf := newMeasurePdf(t, 7)
		around := measure(t, pdf, text) - measure(t, pdf, name)
		for width := measure(t, pdf, text) - 0.01; width >= around+measure(t, pdf, ellipsis); width -= 0.5 {
			got := full.fit(pdf, width)
			assert.LessOrEqual(t, measure(t, pdf, got), width)
			kept, start := strings.CutPrefix(got, "020201 / 3509502 / ")
			require.True(t, start, got)
			kept, end := strings.CutSuffix(kept, "... / SP / BR")
			require.True(t, end, got)
			require.True(t, strings.HasPrefix(name, kept), got)
			_, size := utf8.DecodeRuneInString(name[len(kept):])
			longer := place{before: full.before, name: name[:len(kept)+size] + ellipsis, after: full.after}.text()
			if name[len(kept)] != ' ' { // the blank before the ellipsis is dropped
				assert.Greater(t, measure(t, pdf, longer), width-0.01, got)
			}
		}
	})

	t.Run("should cut the end like any other text when there is no room around the name", func(t *testing.T) {
		pdf := newMeasurePdf(t, 7)
		width := measure(t, pdf, "020201 / 3509502 / SP")
		assert.Equal(t, truncText(pdf, text, width), full.fit(pdf, width))
		assert.Empty(t, full.fit(pdf, 0.1))
	})

	t.Run("should give up the name, then the region and never the country (C13)", func(t *testing.T) {
		pdf := newMeasurePdf(t, 7)
		abroad := place{name: "Montevideo", region: "Region Centro Sur del Este", after: "UY"}
		// Each text is what is left at the width it takes; a little less room gives
		// the one below.
		for _, tc := range []struct{ text, below string }{
			{"Montevideo / Region Centro Sur del Este / UY", "Montevid... / Region Centro Sur del Este / UY"},
			{"M... / Region Centro Sur del Este / UY", "... / Region Centro Sur del Este / UY"},
			{"... / Region Centro Sur del Este / UY", "Montevideo / Region Centro... / UY"},
			{"Montevideo / R... / UY", "Montevideo / ... / UY"},
			{"Montevideo / ... / UY", "Montevid... / ... / UY"},
			{"M... / ... / UY", "... / ... / UY"},
			{"... / ... / UY", "Mo... / UY"},
			{"M... / UY", "... / UY"},
			{"... / UY", "UY"},
			{"UY", ""},
		} {
			width := measure(t, pdf, tc.text)
			assert.Equal(t, tc.text, abroad.fit(pdf, width+0.01))
			assert.Equal(t, tc.below, abroad.fit(pdf, width-0.01), "just below %s", tc.text)
		}
		for width := 1000.0; width >= measure(t, pdf, "UY"); width -= 0.5 {
			long := place{name: strings.Repeat("Montevideo ", 9), region: strings.Repeat("Region ", 9), after: "UY"}
			got := long.fit(pdf, width)
			require.LessOrEqual(t, measure(t, pdf, got), width)
			require.True(t, strings.HasSuffix(got, "UY"), got)
		}
	})

	t.Run("should cut the end when the country alone does not fit", func(t *testing.T) {
		pdf := newMeasurePdf(t, 7)
		long := place{name: "Montevideo", region: "Centro Sur", after: strings.Repeat("Country ", 9)}
		width := measure(t, pdf, long.after) - 5
		assert.Equal(t, truncText(pdf, long.text(), width), long.fit(pdf, width))
	})

	t.Run("should leave no separator in the place of what is missing (C11)", func(t *testing.T) {
		pdf := newMeasurePdf(t, 7)
		for want, p := range map[string]place{
			"":                                 {},
			"020201":                           {before: "020201"},
			"Campinas":                         {name: "Campinas"},
			"US":                               {after: "US"},
			"020201 / SP":                      {before: "020201", after: "SP"},
			"Campinas / SP":                    {name: "Campinas", after: "SP"},
			"020201 / Campinas":                {before: "020201", name: "Campinas"},
			"020201 / 3509502 / Campinas / SP": {before: "020201 / 3509502", name: "Campinas", after: "SP"},
		} {
			assert.Equal(t, want, p.fit(pdf, 1000))
		}
	})
}
