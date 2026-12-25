package danfse

import (
	"math"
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

		assert.Equal(t, curto, limitLines(pdf, curto, cmToPt(20.00), complementaryLines))
	})

	t.Run("should cut the block text to the lines that fit, ending with an ellipsis", func(t *testing.T) {
		longo := strings.Repeat("informacao complementar do emitente para conferencia fiscal ", 200)

		got := limitLines(pdf, longo, cmToPt(20.00), complementaryLines)

		assert.True(t, strings.HasSuffix(got, "..."))
		assert.True(t, strings.HasPrefix(longo, strings.TrimSuffix(got, "...")),
			"should keep the original text, without re-joining the split lines")
		linhas := pdf.SplitText(got, cmToPt(20.00))
		require.NoError(t, pdf.err)
		assert.LessOrEqual(t, len(linhas), complementaryLines)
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
	t.Run("should be the height of a line of MultiCell, rounded up", func(t *testing.T) {
		height, err := newMeasurePdf(t, 7).gp.MeasureCellHeightByText("A")
		require.NoError(t, err)
		assert.GreaterOrEqual(t, cmToPt(lineStep), height)
		assert.InDelta(t, height, cmToPt(lineStep), cmToPt(0.0001))
	})

	t.Run("should leave room for the last line of a paragraph (C17)", func(t *testing.T) {
		pdf := newMeasurePdf(t, 7)
		height, err := pdf.gp.MeasureCellHeightByText("A")
		require.NoError(t, err)
		line := strings.Repeat("W", 40)
		width := measure(t, pdf, line) / cmToPt(1) * 1.001
		for lines := 1; lines <= 60; lines++ {
			blockContext{pdf: pdf}.paragraph(0, width, lines, strings.Repeat(line, lines))
			require.NoError(t, pdf.err)
			assert.InDelta(t, float64(lines)*height, pdf.gp.GetY(), 0.01, "%d lines", lines)
		}
	})
}

// drawnLines draws text with MultiCell at the given width, with height to spare,
// and returns how many lines reached the page.
func drawnLines(t *testing.T, pdf *pageWriter, text string, width float64) int {
	t.Helper()
	height, err := pdf.gp.MeasureCellHeightByText("A")
	require.NoError(t, err)
	pdf.SetXY(0, 0)
	pdf.MultiCell(width, 1e6, text)
	require.NoError(t, pdf.err)
	return int(math.Round(pdf.gp.GetY() / height))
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

	t.Run("should count the lines MultiCell draws", func(t *testing.T) {
		for _, size := range []int{1, 40, 60, 200, 1000} {
			text := descriptionOf(size)
			assert.Equal(t, drawnLines(t, pdf, text, width), countLines(pdf, text, width), "%d characters", size)
		}
	})

	t.Run("should not count the blanks at the ends (C4)", func(t *testing.T) {
		assert.Equal(t, 1, countLines(pdf, "servico"+strings.Repeat(" ", 1000), width))
		assert.Equal(t, 0, countLines(pdf, strings.Repeat(" ", 1000), width))
	})
}

func TestLimitLines(t *testing.T) {
	pdf := newMeasurePdf(t, 7)
	const width, maxLines = 150.0, 4

	t.Run("should keep whole what fills the lines and flag one character more", func(t *testing.T) {
		for name, unit := range map[string]string{
			"narrow": "i", "wide": "W", "mixed": "servico, WiW lll ", "accented": "cafe\u0301 ação ",
		} {
			t.Run(name, func(t *testing.T) {
				lines := pdf.SplitText(strings.Repeat(unit, 500), width)
				require.NoError(t, pdf.err)
				full := strings.TrimSpace(strings.Join(lines[:maxLines], ""))
				require.Equal(t, maxLines, drawnLines(t, pdf, full, width))

				assert.Equal(t, full, limitLines(pdf, full, width, maxLines))

				longer := full + "WW"
				got := limitLines(pdf, longer, width, maxLines)
				require.True(t, strings.HasSuffix(got, "..."), "got %q", got)
				assert.True(t, strings.HasPrefix(longer, strings.TrimSuffix(got, "...")))
				assert.Equal(t, maxLines, drawnLines(t, pdf, got, width),
					"the ellipsis must be on the last line drawn")
			})
		}
	})

	t.Run("should count the same lines MultiCell draws, at any width", func(t *testing.T) {
		text := descriptionOf(500)
		for w := 60.0; w < 400; w += 31.7 {
			lines := drawnLines(t, pdf, text, w)
			assert.Equal(t, text, limitLines(pdf, text, w, lines), "width %.1f", w)

			got := limitLines(pdf, text, w, lines-1)
			assert.True(t, strings.HasSuffix(got, "..."), "width %.1f", w)
			assert.Equal(t, lines-1, drawnLines(t, pdf, got, w), "width %.1f", w)
		}
	})

	t.Run("should agree with MultiCell when a line ends exactly at the width", func(t *testing.T) {
		// Adding the widths one by one rounds differently from measuring the line,
		// which only shows when the line fills the width to the last bit.
		for n := 5; n <= 80; n++ {
			w := measure(t, pdf, descriptionOf(n))
			text := strings.Repeat(descriptionOf(n), 4)
			lines := drawnLines(t, pdf, text, w)

			assert.Equal(t, text, limitLines(pdf, text, w, lines), "%d characters", n)
			assert.NotEqual(t, text, limitLines(pdf, text, w, lines-1), "%d characters", n)
		}
	})

	t.Run("should keep the text that comes after line breaks (C4)", func(t *testing.T) {
		assert.Equal(t, "Consultoria", limitLines(pdf, strings.Repeat("\n", 8)+"Consultoria", width, maxLines))
	})

	t.Run("should not lose letters of full lines separated by line breaks (C4)", func(t *testing.T) {
		line := strings.Repeat("W", 20)
		width := measure(t, pdf, line)
		text := strings.Join([]string{line, line, line, line}, "\n")

		got := limitLines(pdf, text, width, maxLines)

		assert.True(t, strings.HasSuffix(got, "..."), "got %q", got)
		assert.Equal(t, maxLines, drawnLines(t, pdf, got, width))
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
			assert.LessOrEqual(t, utf8.RuneCountInString(got), most)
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
