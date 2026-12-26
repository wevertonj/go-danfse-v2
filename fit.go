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
// is far below the narrowest glyph, so it never hides a real character, and keeps
// whole a text exactly as wide as its line.
const widthTolerance = 1e-6

// textLine is the beginning of a text being laid out on a single line. Widths are
// accumulated glyph by glyph (the fonts are loaded without kerning), so the cost
// follows what the line holds and never the size of the whole text.
type textLine struct {
	pdf   *pageWriter
	text  string
	ends  []int     // byte offset where each character ends
	sums  []float64 // width of the line up to each character
	width float64
	full  bool // the character after the line does not fit in the width
}

func (l *textLine) add(end int, glyph float64) {
	l.width += glyph
	l.ends = append(l.ends, end)
	l.sums = append(l.sums, l.width)
}

func (l *textLine) end() int {
	if len(l.ends) == 0 {
		return 0
	}
	return l.ends[len(l.ends)-1]
}

// cut returns the text up to the last character of the line that leaves room for
// the ellipsis, giving up at least drop characters.
func (l *textLine) cut(maxW float64, drop int) string {
	dots := l.pdf.MeasureTextWidth(ellipsis)
	keep := max(len(l.ends)-drop, 0)
	for keep > 0 && l.sums[keep-1]+dots > maxW-widthTolerance {
		keep--
	}
	end := 0
	if keep > 0 {
		end = l.ends[keep-1]
	}
	return strings.TrimRightFunc(l.text[:end], isBlank) + ellipsis
}

// wrap tells where a full line ends: at its last space or, when the word there is
// wider than a whole line, in the middle of the word.
func (l *textLine) wrap(maxW float64) int {
	end := l.end()
	space := strings.LastIndexByte(l.text[:end], ' ')
	if l.text[end] == ' ' || space < 0 {
		return end
	}
	word, _, _ := strings.Cut(l.text[space+1:], " ")
	if _, whole := walkLine(l.pdf, word, maxW); !whole {
		return end
	}
	return space
}

// walkLine fills one line of maxW points with the characters of text, wherever
// that ends. It returns the line and whether the text ended there, always false
// when the measuring fails. Zero-width characters take no room, so the width
// alone would not stop a text made of them: they count against maxTextChars,
// which no sanitized text exceeds.
func walkLine(pdf *pageWriter, text string, maxW float64) (*textLine, bool) {
	line := &textLine{pdf: pdf, text: text}
	zeroWidth := 0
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
		if line.width+glyph > maxW+widthTolerance {
			line.full = true
			return line, false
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
	line, whole := walkLine(pdf, text, maxW)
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
	_, whole := walkLine(pdf, text, maxW)
	return whole
}

// limitLines breaks text between words into lines of the given width (pt), at most
// maxLines of them, marking what is left out with the ellipsis on the last one. The
// spaces at a break are in no line. It is the only rule for the texts that paragraph
// draws: what is counted is what is drawn.
func limitLines(pdf *pageWriter, text string, width float64, maxLines int) []string {
	text = strings.TrimFunc(text, isBlank)
	var lines []string
	for text != "" {
		line, whole := walkLine(pdf, text, width)
		if whole {
			return append(lines, text)
		}
		// A line that takes nothing would never end the text.
		if !line.full || line.end() == 0 || len(lines)+1 >= maxLines {
			// The ellipsis takes the place of at least as many characters as it has.
			return append(lines, line.cut(width, len(ellipsis)))
		}
		end := line.wrap(width)
		lines = append(lines, strings.TrimRight(text[:end], " "))
		text = strings.TrimLeft(text[end:], " ")
	}
	return lines
}

// countLines returns how many lines of the given width (pt) text takes when
// nothing is cut.
func countLines(pdf *pageWriter, text string, width float64) int {
	return len(limitLines(pdf, text, width, math.MaxInt))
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
