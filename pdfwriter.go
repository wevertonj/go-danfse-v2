package danfse

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/signintech/gopdf"
)

// missingGlyph stands for the characters the fonts of the document do not have.
const missingGlyph = '□'

// pageWriter draws the page and is the only way to gopdf. It keeps the first
// error, with the part of the document being drawn, and ignores every call after
// it: the blocks draw without checking and Bytes tells how it went.
type pageWriter struct {
	gp   *gopdf.GoPdf
	part string
	err  error
}

func newPageWriter() *pageWriter {
	p := &pageWriter{gp: &gopdf.GoPdf{}}
	p.gp.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	p.gp.AddPage()
	return p
}

// begin names, as the reader of the DANFSe sees it, the part drawn from here on.
func (p *pageWriter) begin(part string) *pageWriter {
	p.part = part
	return p
}

// fail records an error that already tells its own cause.
func (p *pageWriter) fail(err error) {
	if p.err == nil {
		p.err = err
	}
}

// check records the error of a gopdf call, if any.
func (p *pageWriter) check(err error) {
	if err != nil {
		p.fail(fmt.Errorf("pdf: falha ao gerar o DANFSe (%s): %w; atualize a biblioteca e, se continuar, informe esta mensagem a quem a mantém", p.part, err))
	}
}

// Bytes returns the finished document, or the first error and no document.
// gopdf swallows the error of writing each object, so that one never gets here.
func (p *pageWriter) Bytes() ([]byte, error) {
	var buf bytes.Buffer
	if p.err == nil {
		p.begin("escrita do PDF")
		_, err := p.gp.WriteTo(&buf)
		p.check(err)
	}
	if p.err != nil {
		return nil, p.err
	}
	return buf.Bytes(), nil
}

func (p *pageWriter) AddTTFFont(family string, data []byte) {
	p.begin("fonte " + family)
	if p.err == nil {
		p.check(p.gp.AddTTFFontByReader(family, bytes.NewReader(data)))
	}
}

func (p *pageWriter) SetFont(family, style string, size float64) {
	if p.err == nil {
		p.check(p.gp.SetFont(family, style, size))
	}
}

// drawable swaps what the current font cannot draw for missingGlyph. The hook
// gopdf has for this, OnGlyphNotFoundSubstitute, is not called for characters
// the font lists without a glyph, such as U+203B.
func (p *pageWriter) drawable(text string) string {
	return strings.Map(func(r rune) rune {
		found, err := p.gp.IsCurrFontContainGlyph(r)
		p.check(err)
		if !found {
			return missingGlyph
		}
		return r
	}, text)
}

func (p *pageWriter) Cell(text string) {
	text = p.drawable(text)
	if p.err == nil {
		p.check(p.gp.Cell(nil, text))
	}
}

func (p *pageWriter) CenteredCell(w, h float64, text string) {
	text = p.drawable(text)
	if p.err == nil {
		p.check(p.gp.CellWithOption(&gopdf.Rect{W: w, H: h}, text, gopdf.CellOption{Align: gopdf.Center | gopdf.Top}))
	}
}

// MultiCell breaks text in lines of width w. gopdf swallows the error of drawing
// each line, so that one never gets here; it checks the whole text before.
func (p *pageWriter) MultiCell(w, h float64, text string) {
	text = p.drawable(text)
	if p.err == nil {
		p.check(p.gp.MultiCell(&gopdf.Rect{W: w, H: h}, text))
	}
}

// SplitText returns the lines of text, none when it is empty or on failure.
func (p *pageWriter) SplitText(text string, width float64) []string {
	text = p.drawable(text)
	if p.err != nil || text == "" { // gopdf takes an empty text for an error
		return nil
	}
	lines, err := p.gp.SplitText(text, width)
	p.check(err)
	return lines
}

// MeasureTextWidth returns 0 on failure: who decides by the width checks err.
func (p *pageWriter) MeasureTextWidth(text string) float64 {
	text = p.drawable(text)
	if p.err != nil {
		return 0
	}
	width, err := p.gp.MeasureTextWidth(text)
	p.check(err)
	return width
}

func (p *pageWriter) Image(data []byte, x, y, w, h float64) {
	holder, err := gopdf.ImageHolderByBytes(data)
	p.check(err)
	if p.err == nil {
		p.check(p.gp.ImageByHolder(holder, x, y, &gopdf.Rect{W: w, H: h}))
	}
}

// RectFromUpperLeftWithStyle fills the rectangle with style "F" and outlines it
// with "D". The gopdf method of this name discards the error.
func (p *pageWriter) RectFromUpperLeftWithStyle(x, y, w, h float64, style string) {
	paint := gopdf.DrawPaintStyle
	if style == "F" {
		paint = gopdf.FillPaintStyle
	}
	if p.err == nil {
		p.check(p.gp.RectFromUpperLeftWithOpts(gopdf.DrawableRectOptions{
			Rect: gopdf.Rect{W: w, H: h}, X: x, Y: y, PaintStyle: paint,
		}))
	}
}

func (p *pageWriter) Line(x1, y1, x2, y2 float64) {
	if p.err == nil {
		p.gp.Line(x1, y1, x2, y2)
	}
}

func (p *pageWriter) SetLineWidth(width float64) {
	if p.err == nil {
		p.gp.SetLineWidth(width)
	}
}

func (p *pageWriter) SetFillColor(r, g, b uint8) {
	if p.err == nil {
		p.gp.SetFillColor(r, g, b)
	}
}

func (p *pageWriter) SetTextColor(r, g, b uint8) {
	if p.err == nil {
		p.gp.SetTextColor(r, g, b)
	}
}

func (p *pageWriter) SetTextColorCMYK(c, m, y, k uint8) {
	if p.err == nil {
		p.gp.SetTextColorCMYK(c, m, y, k)
	}
}

func (p *pageWriter) Rotate(angle, x, y float64) {
	if p.err == nil {
		p.gp.Rotate(angle, x, y)
	}
}

func (p *pageWriter) RotateReset() {
	if p.err == nil {
		p.gp.RotateReset()
	}
}

func (p *pageWriter) GetX() float64 { return p.gp.GetX() }

func (p *pageWriter) SetX(x float64) {
	if p.err == nil {
		p.gp.SetX(x)
	}
}

func (p *pageWriter) SetY(y float64) {
	if p.err == nil {
		p.gp.SetY(y)
	}
}

func (p *pageWriter) SetXY(x, y float64) {
	if p.err == nil {
		p.gp.SetXY(x, y)
	}
}
