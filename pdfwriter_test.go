package danfse

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/signintech/gopdf"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const gopdfPath = "github.com/signintech/gopdf"

func drawingError(part, cause string) string {
	return "pdf: falha ao gerar o DANFSe (" + part + "): " + cause +
		"; atualize a biblioteca e, se continuar, informe esta mensagem a quem a mantém"
}

func readMock(t *testing.T) []byte {
	t.Helper()
	content, err := os.ReadFile("testdata/mock_danfse.xml")
	require.NoError(t, err)
	return content
}

// failedWriter returns a writer with the content font in use and an error kept.
func failedWriter(t *testing.T) *pageWriter {
	t.Helper()
	pdf := newMeasurePdf(t, 7)
	pdf.begin("first").check(assert.AnError)
	return pdf
}

func TestPageWriter_FirstError(t *testing.T) {
	t.Run("should keep the first error with the part being drawn (C30)", func(t *testing.T) {
		pdf := newPageWriter()

		pdf.begin("first").SetFont("absent", "", 7)
		pdf.begin("second").AddTTFFont("LiberationSans", []byte("not a font"))
		pdf.fail(assert.AnError)
		data, err := pdf.Bytes()

		assert.Nil(t, data)
		require.EqualError(t, err, drawingError("first", gopdf.ErrMissingFontFamily.Error()))
		assert.ErrorIs(t, err, gopdf.ErrMissingFontFamily)
	})

	t.Run("should keep the text of an error that tells its own cause (C30)", func(t *testing.T) {
		pdf := newPageWriter()

		pdf.begin("first").fail(assert.AnError)
		pdf.SetFont("absent", "", 7)
		_, err := pdf.Bytes()

		assert.Equal(t, assert.AnError, err)
	})
}

func TestPageWriter_NothingDrawnAfterError(t *testing.T) {
	t.Parallel()
	calls := map[string]func(*pageWriter){
		"AddTTFFont":                 func(p *pageWriter) { p.AddTTFFont("other", embeddedFontBold) },
		"Cell":                       func(p *pageWriter) { p.Cell("XYZ") },
		"CenteredCell":               func(p *pageWriter) { p.CenteredCell(50, 10, "XYZ") },
		"Image":                      func(p *pageWriter) { p.Image(embeddedLogo, 10, 10, 50, 50) },
		"Line":                       func(p *pageWriter) { p.Line(1, 2, 3, 4) },
		"MeasureTextWidth":           func(p *pageWriter) { assert.Zero(t, p.MeasureTextWidth("XYZ")) },
		"MultiCell":                  func(p *pageWriter) { p.MultiCell(50, 50, "XYZ") },
		"RectFromUpperLeftWithStyle": func(p *pageWriter) { p.RectFromUpperLeftWithStyle(1, 2, 3, 4, "F") },
		"Rotate":                     func(p *pageWriter) { p.Rotate(45, 10, 10) },
		"RotateReset":                func(p *pageWriter) { p.RotateReset() },
		"SetFillColor":               func(p *pageWriter) { p.SetFillColor(1, 2, 3) },
		"SetFont":                    func(p *pageWriter) { p.SetFont("LiberationSans", "", 30) },
		"SetLineWidth":               func(p *pageWriter) { p.SetLineWidth(9) },
		"SetTextColor":               func(p *pageWriter) { p.SetTextColor(1, 2, 3) },
		"SetTextColorCMYK":           func(p *pageWriter) { p.SetTextColorCMYK(1, 2, 3, 4) },
		"SetX":                       func(p *pageWriter) { p.SetX(99) },
		"SetXY":                      func(p *pageWriter) { p.SetXY(99, 99) },
		"SetY":                       func(p *pageWriter) { p.SetY(99) },
		"SplitText":                  func(p *pageWriter) { assert.Empty(t, p.SplitText("XYZ", 50)) },
	}
	// The probe goes straight to gopdf: it shows a color, font or position that
	// changed without drawing.
	page := func(p *pageWriter) []byte {
		require.NoError(t, p.gp.Cell(nil, "probe"))
		var buf bytes.Buffer
		_, err := p.gp.WriteTo(&buf)
		require.NoError(t, err)
		return buf.Bytes()
	}
	untouched := page(failedWriter(t))

	writer := reflect.TypeFor[*pageWriter]()
	for i := range writer.NumMethod() {
		name := writer.Method(i).Name
		if name == "Bytes" || name == "GetX" {
			continue // neither changes the page
		}
		t.Run("should ignore "+name+" after an error (C30)", func(t *testing.T) {
			require.Contains(t, calls, name)
			pdf := failedWriter(t)

			calls[name](pdf)

			assert.ErrorIs(t, pdf.err, assert.AnError)
			assert.True(t, bytes.Equal(untouched, page(pdf)), "the page changed")
		})
	}
}

func TestPageWriter_PartNames(t *testing.T) {
	t.Parallel()
	nfse, err := ParseXML(readMock(t))
	require.NoError(t, err)
	parts := map[string]func(blockContext){
		"marca d'água":                        func(b blockContext) { drawMarcaDagua(b.pdf, "CANCELADA") },
		"cabeçalho":                           func(b blockContext) { drawHeaderBlock(b, embeddedLogo) },
		"CHAVE DE ACESSO DA NFS-e":            func(b blockContext) { drawAccessKeyBlock(b, numericKey) },
		"NÚMERO DA NFS-e / EMITENTE DA NFS-e": drawIdentificationBlock,
		"PRESTADOR / FORNECEDOR":              drawProviderBlock,
		"TOMADOR / ADQUIRENTE":                drawTakerBlock,
		"DESTINATÁRIO DA OPERAÇÃO":            drawRecipientBlock,
		"INTERMEDIÁRIO DA OPERAÇÃO":           drawIntermediaryBlock,
		"SERVIÇO PRESTADO":                    drawServiceBlock,
		"OPERAÇÃO / FORNECIMENTO":             drawOperationBlock,
		"IMÓVEIS OBJETO DA OPERAÇÃO":          drawPropertyBlock,
		"BENS MÓVEIS OBJETO DA OPERAÇÃO":      drawGoodsBlock,
		"OPERAÇÕES DE CONDOMÍNIOS":            drawCondominiumBlock,
		"TRIBUTAÇÃO MUNICIPAL (ISSQN)":        drawISSQNBlock,
		"TRIBUTAÇÃO FEDERAL (EXCETO CBS)":     drawFederalBlock,
		"TRIBUTAÇÃO IBS / CBS":                drawIBSCBSBlock,
		"SIMPLES NACIONAL":                    drawSimplesBlock,
		"VALOR TOTAL DA NFS-e":                drawTotalsBlock,
		"INFORMAÇÕES COMPLEMENTARES":          drawComplementaryBlock,
		"canhoto":                             drawReceiptBlock,
	}
	// The rows of both models, for every part to have something to draw.
	page := standardSheet().arrange(pageContent{})
	maps.Copy(page.rows, specialSheet().arrange(pageContent{}).rows)
	for part, draw := range parts {
		t.Run("should name "+part+" when its font is not loaded (C30)", func(t *testing.T) {
			pdf := newPageWriter()

			draw(blockContext{pdf: pdf, nfse: nfse, page: page})
			data, err := pdf.Bytes()

			assert.Nil(t, data)
			require.EqualError(t, err, drawingError(part, gopdf.ErrMissingFontFamily.Error()))
		})
	}
}

func TestPageWriter_CollapsedPartNames(t *testing.T) {
	t.Parallel()
	page := standardSheet().arrange(pageContent{absentBlocks: map[blockID]bool{
		blockTaker: true, blockRecipient: true, blockIntermediary: true, blockISSQN: true,
	}})
	for part, draw := range map[string]func(blockContext){
		"TOMADOR / ADQUIRENTE":         drawTakerBlock,
		"DESTINATÁRIO DA OPERAÇÃO":     drawRecipientBlock,
		"INTERMEDIÁRIO DA OPERAÇÃO":    drawIntermediaryBlock,
		"TRIBUTAÇÃO MUNICIPAL (ISSQN)": drawISSQNBlock,
	} {
		t.Run("should name "+part+" when the font of its sentence is not loaded (C30)", func(t *testing.T) {
			pdf := newPageWriter()

			draw(blockContext{pdf: pdf, nfse: &NFSe{}, page: page})
			data, err := pdf.Bytes()

			assert.Nil(t, data)
			require.EqualError(t, err, drawingError(part, gopdf.ErrMissingFontFamily.Error()))
		})
	}
}

func TestRender_DrawingError(t *testing.T) {
	t.Parallel()
	broken := []byte("neither font nor image")
	refuse := func(t *testing.T, change func(*renderer), xmlData []byte) error {
		t.Helper()
		r := &renderer{fontRegData: embeddedFontReg, fontBoldData: embeddedFontBold, logoData: embeddedLogo}
		change(r)
		data, err := r.Render(xmlData)
		assert.Nil(t, data)
		require.Error(t, err)
		return err
	}

	for name, c := range map[string]struct {
		part   string
		change func(*renderer)
	}{
		"a broken logo":         {"cabeçalho", func(r *renderer) { r.logoData = broken }},
		"no logo":               {"cabeçalho", func(r *renderer) { r.logoData = nil }},
		"a broken regular font": {"fonte LiberationSans", func(r *renderer) { r.fontRegData = broken }},
		"a broken bold font":    {"fonte LiberationSans-Bold", func(r *renderer) { r.fontBoldData = broken }},
		"no font":               {"fonte LiberationSans", func(r *renderer) { r.fontRegData, r.fontBoldData = nil, nil }},
	} {
		t.Run("should return the error and no document with "+name+" (C30)", func(t *testing.T) {
			t.Parallel()
			err := refuse(t, c.change, readMock(t))

			cause := reflect.ValueOf(err).MethodByName("Unwrap").Call(nil)[0].Interface().(error)
			assert.EqualError(t, err, drawingError(c.part, cause.Error()))
		})
	}

	withoutUF := regexp.MustCompile(`<UF>[^<]*</UF>`).ReplaceAll(readMock(t), nil)
	withoutUF = regexp.MustCompile(`<cMun>[^<]*</cMun>`).ReplaceAll(withoutUF, []byte("<cMun>9999999</cMun>"))

	t.Run("should keep the text of the UF error (C30)", func(t *testing.T) {
		t.Parallel()
		err := refuse(t, func(*renderer) {}, withoutUF)

		assert.EqualError(t, err, "pdf: infNFSe/emit/enderNac/UF: UF do emitente ausente ou vazia, e o cMun '9999999' não corresponde a nenhuma UF; informe a UF ou um cMun com os 7 dígitos do IBGE")
	})

	t.Run("should return the first of two errors (C30)", func(t *testing.T) {
		t.Parallel()
		err := refuse(t, func(r *renderer) { r.logoData = broken }, withoutUF)

		assert.ErrorContains(t, err, "(cabeçalho)")
	})
}

func TestFit_MeasuringFailure(t *testing.T) {
	t.Run("should end without passing the text for one that fits (C30)", func(t *testing.T) {
		text := strings.Repeat("servico de consultoria ", 1<<20/23)
		pdf := failedWriter(t)
		start := time.Now()

		for _, width := range []float64{cmToPt(20.00), 0} {
			for _, long := range []string{"short", text} {
				assert.Empty(t, truncText(pdf, long, width))
				assert.Equal(t, ellipsis, limitLines(pdf, long, width, 4))
			}
		}
		assert.Empty(t, pdf.SplitText(text, 0))
		fitCell(pdf, 0, text)

		assert.Less(t, time.Since(start), time.Second)
		assert.ErrorIs(t, pdf.err, assert.AnError)
	})
}

func TestSplitText_Empty(t *testing.T) {
	t.Run("should not take an absent description for a failure (C30)", func(t *testing.T) {
		pdf := newMeasurePdf(t, 7)

		assert.Empty(t, pdf.SplitText("", 50))
		assert.NoError(t, pdf.err)
	})
}

// TestMissingGlyph covers the characters no font of the document has: U+203B is
// listed by the fonts without a glyph, the others are not listed.
func TestMissingGlyph(t *testing.T) {
	t.Parallel()
	const box = string(missingGlyph)

	t.Run("should have the glyph of the substitute in both fonts (C31)", func(t *testing.T) {
		t.Parallel()
		for family, data := range map[string][]byte{"regular": embeddedFontReg, "bold": embeddedFontBold} {
			pdf := newPageWriter()
			pdf.AddTTFFont(family, data)
			pdf.SetFont(family, "", 7)
			require.NoError(t, pdf.err)

			found, err := pdf.gp.IsCurrFontContainGlyph(missingGlyph)

			require.NoError(t, err)
			assert.True(t, found, family)
			assert.Positive(t, pdf.MeasureTextWidth(box), family)
		}
	})

	t.Run("should measure the width of the substitute (C31)", func(t *testing.T) {
		t.Parallel()
		pdf := newMeasurePdf(t, 7)
		for _, char := range []string{"中", "\U0001F600", "\uFFFD", "※"} {
			assert.InDelta(t, measure(t, pdf, box), measure(t, pdf, char), 1e-9, "%q", char)
		}
	})

	t.Run("should keep a long Chinese name inside a narrow column (C31)", func(t *testing.T) {
		t.Parallel()
		pdf := newMeasurePdf(t, 7)
		pdf.SetX(cmToPt(0.40))
		name := strings.Repeat("上海服务有限公司", 30)

		cut := truncText(pdf, name, cmToPt(colX2-colGutter)-pdf.GetX())
		fitCell(pdf, colX2, name)

		require.True(t, strings.HasSuffix(cut, ellipsis), "got %q", cut)
		drawn := strings.Repeat(box, utf8.RuneCountInString(cut)-len(ellipsis)) + ellipsis
		assert.InDelta(t, measure(t, pdf, drawn), pdf.GetX()-cmToPt(0.40), 1e-6)
		assert.LessOrEqual(t, pdf.GetX(), cmToPt(colX2-colGutter))
	})

	t.Run("should break lines by the width of the substitute (C31)", func(t *testing.T) {
		t.Parallel()
		pdf := newMeasurePdf(t, 7)
		const width, maxLines = 150.0, 4

		got := limitLines(pdf, strings.Repeat("服务", 500), width, maxLines)

		assert.True(t, strings.HasSuffix(got, ellipsis))
		assert.Equal(t, maxLines, drawnLines(t, pdf, got, width))
		assert.Len(t, pdf.SplitText(got, width), maxLines)
	})

	t.Run("should print the substitute in the document, inside the column (C31)", func(t *testing.T) {
		t.Parallel()
		out := issuerWords(t, strings.Repeat("上海※", 60))

		word := regexp.MustCompile(`xMax="([\d.]+)"[^>]*>(□+)\.\.\.<`).FindSubmatch(out)
		require.NotNil(t, word, "the name should come out as substitutes and an ellipsis")
		right, err := strconv.ParseFloat(string(word[1]), 64)
		require.NoError(t, err)
		assert.LessOrEqual(t, right, cmToPt(colX3-colGutter)+0.01)
		assert.NotRegexp(t, `[上海※]`, string(out))
	})

	t.Run("should print an emoji and its variation selector as one substitute (C31)", func(t *testing.T) {
		t.Parallel()
		out := issuerWords(t, "A\U0001F6E0\uFE0FB C\u263A\uFE0FD")

		assert.Contains(t, string(out), ">A□B<")
		assert.Contains(t, string(out), ">C\u263AD<", "the font has this one")
	})
}

// issuerWords renders the mock with name as the issuer and returns the words of
// the document with their positions.
func issuerWords(t *testing.T, name string) []byte {
	t.Helper()
	original := readMock(t)
	field := regexp.MustCompile(`(<emit>[\s\S]*?<xNome>)[^<]*`)
	xmlData := field.ReplaceAll(original, []byte("${1}"+name))
	require.NotEqual(t, original, xmlData)
	pdf, err := NewDanfseRenderer().Render(xmlData)
	require.NoError(t, err)

	file := filepath.Join(t.TempDir(), "danfse.pdf")
	require.NoError(t, os.WriteFile(file, pdf, 0o600))
	_, err = exec.LookPath("pdftotext")
	require.NoError(t, err, "pdftotext (poppler-utils) is required")
	out, err := exec.Command("pdftotext", "-bbox", file, "-").Output()
	require.NoError(t, err)
	return out
}

// TestSource_GopdfOnlyInPageWriter also looks for the gopdf document inside the
// writer: a block could draw on it, past the guard, without importing gopdf.
func TestSource_GopdfOnlyInPageWriter(t *testing.T) {
	t.Parallel()
	var importers, bypasses []string
	require.NoError(t, filepath.WalkDir(".", func(path string, _ fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			if spec.Path.Value == strconv.Quote(gopdfPath) {
				importers = append(importers, path)
			}
		}
		if path == "pdfwriter.go" {
			return nil
		}
		ast.Inspect(file, func(node ast.Node) bool {
			if selector, ok := node.(*ast.SelectorExpr); ok && selector.Sel.Name == "gp" {
				bypasses = append(bypasses, fset.Position(selector.Pos()).String())
			}
			return true
		})
		return nil
	}))

	assert.Equal(t, []string{"pdfwriter.go"}, importers, "every drawing goes through pageWriter (C30)")
	assert.Empty(t, bypasses, "only pageWriter reaches its gopdf document (C30)")
}

// TestSource_NoGopdfErrorDiscarded reads pdfwriter.go: the result of a gopdf
// call can only be thrown away when the method has none, and the error of the
// others goes to check. The document is only the owner of a method call: kept
// in a variable, its calls would escape this reading.
func TestSource_NoGopdfErrorDiscarded(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "pdfwriter.go", nil, 0)
	require.NoError(t, err)

	document := reflect.TypeFor[*gopdf.GoPdf]()
	errorType := reflect.TypeFor[error]()
	// fallible names the gopdf method or function called, when it returns an error.
	fallible := func(node ast.Node) string {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return ""
		}
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return ""
		}
		name := selector.Sel.Name
		switch owner := selector.X.(type) {
		case *ast.SelectorExpr:
			if owner.Sel.Name != "gp" {
				return ""
			}
			require.NotEqual(t, "RectFromUpperLeftWithStyle", name, "gopdf discards the error inside it")
			method, found := document.MethodByName(name)
			require.True(t, found, name)
			if n := method.Type.NumOut(); n > 0 && method.Type.Out(n-1) == errorType {
				return name
			}
		case *ast.Ident:
			if owner.Name == "gopdf" {
				return name
			}
		}
		return ""
	}

	owners, uses := 0, 0
	ast.Inspect(file, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.CallExpr:
			if method, ok := n.Fun.(*ast.SelectorExpr); ok {
				if owner, ok := method.X.(*ast.SelectorExpr); ok && owner.Sel.Name == "gp" {
					owners++
				}
			}
		case *ast.SelectorExpr:
			if n.Sel.Name == "gp" {
				uses++
			}
		}
		return true
	})
	require.Positive(t, uses)
	assert.Equal(t, uses, owners, "gp only appears as the owner of a method call (C30)")

	total, checked := 0, 0
	ast.Inspect(file, func(node ast.Node) bool {
		if fallible(node) != "" {
			total++
		}
		switch n := node.(type) {
		case *ast.CallExpr: // p.check(p.gp.X(…))
			if selector, ok := n.Fun.(*ast.SelectorExpr); ok && selector.Sel.Name == "check" && fallible(n.Args[0]) != "" {
				checked++
			}
		case *ast.BlockStmt: // …, err := p.gp.X(…) and p.check(err) right after it
			for i, stmt := range n.List {
				assign, ok := stmt.(*ast.AssignStmt)
				if !ok || fallible(assign.Rhs[0]) == "" || i+1 == len(n.List) {
					continue
				}
				last, ok := assign.Lhs[len(assign.Lhs)-1].(*ast.Ident)
				require.True(t, ok)
				next, ok := n.List[i+1].(*ast.ExprStmt)
				if !ok || last.Name == "_" {
					continue
				}
				call, ok := next.X.(*ast.CallExpr)
				if !ok || len(call.Args) != 1 {
					continue
				}
				selector, isSelector := call.Fun.(*ast.SelectorExpr)
				argument, isIdent := call.Args[0].(*ast.Ident)
				if isSelector && isIdent && selector.Sel.Name == "check" && argument.Name == last.Name {
					checked++
				}
			}
		}
		return true
	})

	require.Positive(t, total)
	assert.Equal(t, total, checked, "every gopdf error goes to check (C30)")
}
