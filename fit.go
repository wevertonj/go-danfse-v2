package danfse

import (
	"math"
	"strings"
	"unicode/utf8"
)

// Ajuste de texto às colunas do DANFSe conforme a NT 008/2026 v1.03.01:
//
//   - item 2.1: "a quantidade de caracteres para cada campo sugerida no item
//     2.4.5 não tem caráter obrigatório, podendo-se utilizar quantidade diversa,
//     acrescida de reticências (...), quando o campo não suportar a totalidade
//     de caracteres do texto a ser inserido";
//   - item 2.1 + 2.4: os tamanhos de fonte do item 2.4 são MÍNIMOS — encolher a
//     fonte para caber o texto não é alternativa válida.
//
// O corte é feito por largura medida na fonte corrente, e não por contagem de
// caracteres: as quantidades do item 2.4.5 pressupõem Arial/Microsoft Sans
// Serif e aqui a fonte embutida é a Liberation Sans.
const (
	// ellipsis é a reticência da NT, grafada com três pontos nos exemplos do
	// item 2.4.5 ("...Administ...", "...papel..."), não com o caractere "…".
	ellipsis = "..."

	// traco preenche o campo sem informação, conforme a nota 14 do item 2.4.5
	// da NT: "os campos sem informações no XML devem ser preenchidos com um
	// traço (-)". Não confundir com a linha inteira sem dados, que as notas 1 e
	// 6 permitem suprimir.
	traco = "-"

	// colGutter é a folga (cm) entre o fim do texto e a borda da coluna vizinha.
	colGutter = 0.15
)

// ouTraco devolve o traço da nota 14 quando o campo não veio no XML. Campo em
// branco no DANFSe impresso não se distingue de campo que o emissor deixou de
// renderizar; o traço declara que o dado não existe. Conteúdo só de espaços ou de
// caracteres invisíveis imprime igual a campo vazio, então conta como ausente.
//
// fitCell aplica isto em todo campo de conteúdo variável — os campos do
// cabeçalho, que juntam rótulo e valor na mesma célula ("Município: CCCC / CC"),
// chamam direto para não perder o rótulo.
func ouTraco(v string) string {
	if strings.TrimFunc(v, isBlank) == "" {
		return traco
	}
	return v
}

// widthTolerance (pt) absorbs the rounding of adding glyph widths one by one. It
// is far below the narrowest glyph, so it never hides a real character.
const widthTolerance = 1e-6

// textLine is a stretch of text being laid out on a single line. Widths are
// accumulated glyph by glyph (the fonts are loaded without kerning), so the cost
// follows what the line holds and never the size of the whole text.
type textLine struct {
	pdf   *pageWriter
	text  string
	start int       // byte offset where the line begins
	ends  []int     // byte offset where each character ends
	sums  []float64 // width of the line up to each character
	width float64
	exact bool // width came from gopdf over the whole line, not from the sum
}

func (l *textLine) add(end int, glyph float64) {
	if glyph > 0 {
		l.width += glyph
		l.exact = false
	}
	l.ends = append(l.ends, end)
	l.sums = append(l.sums, l.width)
}

// overflows reports whether one more glyph passes maxW, by the very comparison
// gopdf makes. The line is measured again only when the sum is too close to the
// limit to decide, and once per width, so zero-width characters do not repeat it.
func (l *textLine) overflows(glyph, maxW float64) bool {
	if !l.exact && math.Abs(l.width+glyph-maxW) <= widthTolerance {
		l.width, l.exact = l.pdf.MeasureTextWidth(l.text[l.start:l.end()]), true
	}
	return l.width+glyph > maxW
}

func (l *textLine) end() int {
	if len(l.ends) == 0 {
		return l.start
	}
	return l.ends[len(l.ends)-1]
}

func (l *textLine) breakAt(start int) {
	l.start, l.width, l.exact = start, 0, false
	l.ends, l.sums = l.ends[:0], l.sums[:0]
}

// cut returns the text up to the last character of the line that leaves room for
// the ellipsis, giving up at least drop characters.
func (l *textLine) cut(maxW float64, drop int) string {
	dots := l.pdf.MeasureTextWidth(ellipsis)
	keep := max(len(l.ends)-drop, 0)
	for keep > 0 && l.sums[keep-1]+dots > maxW-widthTolerance {
		keep--
	}
	end := l.start
	if keep > 0 {
		end = l.ends[keep-1]
	}
	return strings.TrimRightFunc(l.text[:end], isBlank) + ellipsis
}

// walkLines walks text as gopdf breaks it (by width, mid-word included) for at most
// maxLines lines of maxW points. It returns the last line reached and whether
// the text ended there, always false when the measuring fails. Zero-width
// characters take no room, so the width alone would not stop a text made of
// them: they count against maxTextChars, which no sanitized text exceeds.
func walkLines(pdf *pageWriter, text string, maxW float64, maxLines int) (*textLine, bool) {
	line := &textLine{pdf: pdf, text: text}
	lines, zeroWidth := 1, 0
	for i, r := range text {
		glyph := pdf.MeasureTextWidth(string(r))
		if pdf.err != nil {
			break
		}
		if glyph == 0 {
			if zeroWidth++; zeroWidth > maxTextChars {
				return line, false
			}
		}
		if line.overflows(glyph, maxW) {
			if lines >= maxLines {
				return line, false
			}
			lines++
			line.breakAt(i)
		}
		_, size := utf8.DecodeRuneInString(text[i:])
		line.add(i+size, glyph)
	}
	return line, pdf.err == nil
}

// truncText returns text, without the blanks at its ends, shortened with an
// ellipsis until it fits maxW points in the current font of pdf. When no
// character fits beside the ellipsis it returns "": there is no room to show the
// value.
func truncText(pdf *pageWriter, text string, maxW float64) string {
	text = strings.TrimFunc(text, isBlank)
	// The tolerance keeps whole a text exactly as wide as the cell.
	line, whole := walkLines(pdf, text, maxW+widthTolerance, 1)
	if whole {
		return text
	}
	short := line.cut(maxW, 0)
	if short == ellipsis {
		return ""
	}
	return short
}

// place is the name of a place between what comes before it, if anything, and the
// state and the country it is in. The region is the one of a place abroad: unlike
// the state of a Brazilian one, it is a text of any length.
type place struct {
	before, name, region, after string
}

const placeSeparator = " / "

func (p place) text() string {
	return joinFilled(placeSeparator, p.before, p.name, p.region, p.after)
}

// fit returns the text of the place shortened to maxW points in the current font
// of pdf. Only the name is cut: without the state and the country the reader
// could not tell where the place is. A region that takes all the room is cut in
// its turn, for the country to stay whole. When not even that is enough, the text
// is cut at its end like any other.
func (p place) fit(pdf *pageWriter, maxW float64) string {
	text := p.text()
	if fitsLine(pdf, text, maxW) {
		return truncText(pdf, text, maxW)
	}
	if p.shorten(pdf, &p.name, maxW) {
		return p.text()
	}
	if p.region == "" || p.after == "" || !fitsLine(pdf, p.after, maxW) {
		return truncText(pdf, text, maxW)
	}
	if p.shorten(pdf, &p.region, maxW) {
		return p.text()
	}
	for _, region := range []string{ellipsis, ""} {
		p.region = region
		if p.shorten(pdf, &p.name, maxW) {
			return p.text()
		}
	}
	return p.after
}

// shorten cuts part, one of the fields of p, until the text of the place fits.
// It changes nothing when there is no room even for the ellipsis.
func (p *place) shorten(pdf *pageWriter, part *string, maxW float64) bool {
	if *part == "" {
		return false
	}
	room := maxW - (pdf.MeasureTextWidth(p.text()) - pdf.MeasureTextWidth(*part))
	short := truncText(pdf, *part, room)
	if short == "" && fitsLine(pdf, ellipsis, room) {
		short = ellipsis
	}
	if short == "" {
		return false
	}
	*part = short
	return true
}

func fitsLine(pdf *pageWriter, text string, maxW float64) bool {
	_, whole := walkLines(pdf, text, maxW+widthTolerance, 1)
	return whole
}

// limitLines cuts text to the first maxLines lines of the given width (pt),
// marking the cut with the ellipsis on the last line kept. It serves the block
// fields drawn by MultiCell, which drops whatever passes the height without a
// sign.
//
// Lines are counted as MultiCell draws them: by width alone, a line break being
// one more character.
func limitLines(pdf *pageWriter, text string, width float64, maxLines int) string {
	text = strings.TrimFunc(text, isBlank)
	line, whole := walkLines(pdf, text, width, maxLines)
	if whole {
		return text
	}
	// The ellipsis replaces at least as many characters as it has, and more when
	// they are narrow: without room for it the last line would break again and
	// MultiCell would drop the end.
	return line.cut(width, len(ellipsis))
}

// countLines returns how many lines of the given width (pt) text takes when
// nothing is cut, the same ones limitLines and MultiCell count.
func countLines(pdf *pageWriter, text string, width float64) int {
	return len(pdf.SplitText(strings.TrimFunc(text, isBlank), width))
}

// fitCell escreve text na posição corrente do cursor, truncado para não passar
// de limitX (cm) — a borda da coluna vizinha ou da página. Substitui pdf.Cell
// em todo campo de conteúdo variável: gopdf não quebra nem limita o texto de
// Cell, então sem isto um valor longo invade a coluna ao lado (issue #2).
//
// Campo ausente sai com o traço da nota 14; o traço vem antes do truncamento
// porque a regra é sobre o dado que faltou no XML, não sobre o que não coube
// (nesse caso a NT manda reticências).
func fitCell(pdf *pageWriter, limitX float64, text string) {
	maxW := cmToPt(limitX-colGutter) - pdf.GetX()
	pdf.Cell(truncText(pdf, ouTraco(text), maxW))
}
