package danfse

import (
	"math"
	"strings"
	"unicode/utf8"

	"github.com/signintech/gopdf"
)

// Ajuste de texto às colunas do DANFSe conforme a NT 008/2026 v1.02:
//
//   - item 2.1: "a quantidade de caracteres para cada campo sugerida no item
//     2.4.5 não tem caráter obrigatório, podendo-se utilizar quantidade diversa,
//     acrescido de reticências (...), quando o campo não suportar a totalidade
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

	// traco preenche o campo sem informação, conforme a nota 12 do item 2.4.5
	// da NT: "os campos sem informações no XML devem ser preenchidos com um
	// traço (-)". Não confundir com a linha inteira sem dados, que as notas 1 e
	// 5 permitem suprimir.
	traco = "-"

	// colGutter é a folga (cm) entre o fim do texto e a borda da coluna vizinha.
	colGutter = 0.15

	// Bordas (cm) usadas como limite direito das colunas do grid.
	colX2   = 5.41
	colX3   = 10.51
	colX4   = 15.62
	colXEnd = 20.60 // margem interna direita da página
	colXQR  = 17.48 // início do quadro do QR code, na faixa da chave de acesso

	// passoLinha é o avanço vertical (cm) de uma linha de MultiCell a 7 pt,
	// medido no bloco de informações complementares (17 linhas de 22,640 a
	// 26,340 cm de yMin).
	passoLinha = 0.2313

	// maxLinhasDescServ acomoda o orçamento da NT para o xDescServ (1.297
	// chars, tabela 2.4.5) na largura útil da página (~170 chars por linha de
	// 7 pt). A descrição do serviço é elástica (item 2.1 permite mais de uma
	// linha) e desloca os blocos seguintes para baixo até este teto.
	maxLinhasDescServ = 8

	// minLinhasInfoCompl preserva o orçamento da NT para o xOutInf (1.997
	// chars): mesmo cedendo espaço à descrição, as informações complementares
	// nunca ficam com menos linhas que isto.
	minLinhasInfoCompl = 12

	// yInfoCompl e yCanhoto delimitam o bloco de informações complementares no
	// grid sem deslocamento: conteúdo em 22,68 cm e canhoto fixo em 28,10 cm
	// (o canhoto nunca desloca — o DANFSe é de página única).
	yInfoCompl = 22.68
	yCanhoto   = 28.10

	// folgaInfoCompl é o respiro (cm) entre a última linha possível das
	// informações complementares e a linha superior do canhoto.
	folgaInfoCompl = 0.10
)

// linhasInfoCompl devolve quantas linhas de 7 pt as informações complementares
// comportam depois de descerem desloc cm (o crescimento da descrição do
// serviço): o que sobra até o canhoto, nunca menos que o orçamento da NT. O
// MultiCell do gopdf descarta em silêncio as linhas que não couberem no Rect;
// cortar por esta conta é o que permite marcar a supressão com reticências
// (NT, item 2.1).
func linhasInfoCompl(desloc float64) int {
	linhas := int((yCanhoto-(yInfoCompl+desloc)-folgaInfoCompl)/passoLinha + 1e-9)
	if linhas < minLinhasInfoCompl {
		return minLinhasInfoCompl
	}
	return linhas
}

// ouTraco devolve o traço da nota 12 quando o campo não veio no XML. Campo em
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
	pdf   *gopdf.GoPdf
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
func (l *textLine) overflows(glyph, maxW float64) (bool, error) {
	if !l.exact && math.Abs(l.width+glyph-maxW) <= widthTolerance {
		w, err := l.pdf.MeasureTextWidth(l.text[l.start:l.end()])
		if err != nil {
			return false, err
		}
		l.width, l.exact = w, true
	}
	return l.width+glyph > maxW, nil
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
func (l *textLine) cut(maxW float64, drop int) (string, error) {
	dots, err := l.pdf.MeasureTextWidth(ellipsis)
	if err != nil {
		return "", err
	}
	keep := max(len(l.ends)-drop, 0)
	for keep > 0 && l.sums[keep-1]+dots > maxW-widthTolerance {
		keep--
	}
	end := l.start
	if keep > 0 {
		end = l.ends[keep-1]
	}
	return strings.TrimRightFunc(l.text[:end], isBlank) + ellipsis, nil
}

// layout walks text as gopdf breaks it (by width, mid-word included) for at most
// maxLines lines of maxW points. It returns the last line reached and whether
// the text ended there. Zero-width characters take no room, so the width alone
// would not stop a text made of them: they count against maxTextChars, which no
// sanitized text exceeds.
func layout(pdf *gopdf.GoPdf, text string, maxW float64, maxLines int) (*textLine, bool, error) {
	line := &textLine{pdf: pdf, text: text}
	lines, zeroWidth := 1, 0
	for i, r := range text {
		glyph, err := pdf.MeasureTextWidth(string(r))
		if err != nil {
			return nil, false, err
		}
		if glyph == 0 {
			if zeroWidth++; zeroWidth > maxTextChars {
				return line, false, nil
			}
		}
		over, err := line.overflows(glyph, maxW)
		if err != nil {
			return nil, false, err
		}
		if over {
			if lines >= maxLines {
				return line, false, nil
			}
			lines++
			line.breakAt(i)
		}
		_, size := utf8.DecodeRuneInString(text[i:])
		line.add(i+size, glyph)
	}
	return line, true, nil
}

// truncText returns text, without the blanks at its ends, shortened with an
// ellipsis until it fits maxW points in the current font of pdf. When no
// character fits beside the ellipsis it returns "": there is no room to show the
// value.
func truncText(pdf *gopdf.GoPdf, text string, maxW float64) string {
	text = strings.TrimFunc(text, isBlank)
	// The tolerance keeps whole a text exactly as wide as the cell.
	line, whole, err := layout(pdf, text, maxW+widthTolerance, 1)
	if err != nil || whole {
		return text
	}
	short, err := line.cut(maxW, 0)
	if err != nil {
		return text
	}
	if short == ellipsis {
		return ""
	}
	return short
}

// limitLines cuts text to the first maxLines lines of the given width (pt),
// marking the cut with the ellipsis on the last line kept. It serves the block
// fields drawn by MultiCell, which drops whatever passes the height without a
// sign.
//
// Lines are counted as MultiCell draws them: a line break in the text takes the
// width of a space there, while SplitText starts a new line at it and would count
// lines that never reach the page.
func limitLines(pdf *gopdf.GoPdf, text string, width float64, maxLines int) string {
	text = strings.TrimFunc(text, isBlank)
	line, whole, err := layout(pdf, text, width, maxLines)
	if err != nil || whole {
		return text
	}
	// The ellipsis replaces at least as many characters as it has, and more when
	// they are narrow: without room for it the last line would break again and
	// MultiCell would drop the end.
	short, err := line.cut(width, len(ellipsis))
	if err != nil {
		return text
	}
	return short
}

// fitCell escreve text na posição corrente do cursor, truncado para não passar
// de limitX (cm) — a borda da coluna vizinha ou da página. Substitui pdf.Cell
// em todo campo de conteúdo variável: gopdf não quebra nem limita o texto de
// Cell, então sem isto um valor longo invade a coluna ao lado (issue #2).
//
// Campo ausente sai com o traço da nota 12; o traço vem antes do truncamento
// porque a regra é sobre o dado que faltou no XML, não sobre o que não coube
// (nesse caso a NT manda reticências).
func fitCell(pdf *gopdf.GoPdf, limitX float64, text string) {
	maxW := cmToPt(limitX-colGutter) - pdf.GetX()
	pdf.Cell(nil, truncText(pdf, ouTraco(text), maxW))
}
