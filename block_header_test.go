package danfse_test

import (
	"fmt"
	"html"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wevertonj/go-danfse-v2"
)

// Where the texts of the right side of the header are (cm).
const (
	headerRight       = 15.62
	municipalityTop   = 0.30
	municipalityTop2  = 0.62
	generatorTop      = 0.97
	environmentTop    = 1.22
	headerBottom      = 1.46
	headerTextLimit   = 20.60
	verificationStart = "https://www.nfse.gov.br/ConsultaPublica/?tpc=1&chave="
)

func rendered(t *testing.T, invoice string) []byte {
	t.Helper()
	pdf, err := danfse.NewDanfseRenderer().Render([]byte(invoice))
	require.NoError(t, err)
	return pdf
}

// pdfFile writes the document to a new directory, where the tools of poppler
// may leave their results.
func pdfFile(t *testing.T, pdf []byte) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "danfse.pdf")
	require.NoError(t, os.WriteFile(file, pdf, 0o600))
	return file
}

func readPNG(t *testing.T, name string) image.Image {
	t.Helper()
	file, err := os.Open(name)
	require.NoError(t, err)
	defer func() { assert.NoError(t, file.Close()) }()
	picture, err := png.Decode(file)
	require.NoError(t, err)
	return picture
}

func isDark(picture image.Image, x, y int) bool {
	red, green, blue, _ := picture.At(x, y).RGBA()
	return red < 0x6000 && green < 0x6000 && blue < 0x6000
}

// textStyle is how a text is printed. The size is in thirds of a point.
type textStyle struct {
	size  string
	color string
	bold  bool
}

// printedStyles returns the style of each text of the page.
func printedStyles(t *testing.T, pdf []byte) map[string]textStyle {
	t.Helper()
	out, err := exec.Command("pdftohtml", "-xml", "-stdout", "-i", "-zoom", "3", pdfFile(t, pdf)).Output()
	require.NoError(t, err, "pdftohtml is required: install the poppler-utils package")
	fonts := map[string]textStyle{}
	for _, m := range regexp.MustCompile(`<fontspec id="(\d+)" size="(\d+)" family="LiberationSans[^"]*" color="([^"]+)"/>`).FindAllStringSubmatch(string(out), -1) {
		fonts[m[1]] = textStyle{size: m[2], color: m[3]}
	}
	styles := map[string]textStyle{}
	for _, m := range regexp.MustCompile(`<text [^>]*font="(\d+)">(<b>)?([^<]*)`).FindAllStringSubmatch(string(out), -1) {
		style, known := fonts[m[1]]
		require.True(t, known, "%q is not in Liberation Sans", m[3])
		style.bold = m[2] != ""
		styles[strings.TrimSpace(html.UnescapeString(m[3]))] = style
	}
	return styles
}

func rightCell(words []palavra, top float64) string { return cellAt(words, top, headerRight, 21) }

func TestHeader_Titles(t *testing.T) {
	t.Parallel()
	words := pdfWords(t, []byte(fixture(t, "nfse_v102_padrao.xml")))
	for _, title := range []struct {
		text string
		top  float64
	}{{"DANFSe v2.1", 0.35}, {"Documento Auxiliar da NFS-e", 0.65}} {
		t.Run("should centre "+title.text+" in its frame (C25)", func(t *testing.T) {
			var line []palavra
			for _, word := range words {
				if word.xMin > 5.41 && word.xMax < 15.60 && word.yMin > title.top-0.08 && word.yMin < title.top {
					line = append(line, word)
				}
			}
			require.NotEmpty(t, line)
			assert.Equal(t, title.text, linhaEm(line, title.top-0.05))
			assert.InDelta(t, 5.41+10.19/2, (line[0].xMin+line[len(line)-1].xMax)/2, 0.05)
		})
	}

	t.Run("should label the access key as the official model does", func(t *testing.T) {
		assert.Equal(t, "CHAVE DE ACESSO DA NFS-e", cellAt(words, 1.55, 0.40, headerRight))
	})
}

func TestHeader_Styles(t *testing.T) {
	t.Parallel()
	const black = "#000000"
	invoice := replaced(t, fixture(t, "mock_danfse.xml"), "<tpAmb>1<", "<tpAmb>2<")
	styles := printedStyles(t, rendered(t, invoice))

	want := map[string]textStyle{
		"DANFSe v2.1":                                      {"27", black, true},
		"Documento Auxiliar da NFS-e":                      {"27", black, true},
		"NFS-e SEM VALIDADE JURÍDICA":                      {"27", "#ff0000", true},
		"Município: São Paulo / SP":                        {"24", black, false},
		"Ambiente Gerador: Sefin Nacional NFS-e":           {"18", black, false},
		"Tipo de Ambiente: Homologação":                    {"18", black, false},
		"A autenticidade desta NFS-e pode ser verificada":  {"18", black, false},
		"pela leitura deste código QR ou pela consulta da": {"18", black, false},
		"chave de acesso no portal nacional da NFS-e":      {"18", black, false},
	}
	for text, style := range want {
		t.Run("should print "+text+" in its size and colour (C24, C25)", func(t *testing.T) {
			require.Contains(t, styles, text)
			assert.Equal(t, style, styles[text])
		})
	}

	t.Run("should print in red nothing but the notice (C25)", func(t *testing.T) {
		for text, style := range styles {
			if text != "NFS-e SEM VALIDADE JURÍDICA" {
				assert.Equal(t, black, style.color, text)
			}
		}
	})
}

func TestHeader_Environment(t *testing.T) {
	t.Parallel()
	mock := fixture(t, "mock_danfse.xml")
	for _, tc := range []struct{ element, shown string }{
		{"<ambGer>1</ambGer>", "Sistema Próprio do Município"},
		{"<ambGer>2</ambGer>", "Sefin Nacional NFS-e"},
		{"<ambGer>7</ambGer>", "7"},
		{"<ambGer> </ambGer>", "-"},
		{"", "-"},
	} {
		t.Run(fmt.Sprintf("should describe the generator %q as %q (C11, C14)", tc.element, tc.shown), func(t *testing.T) {
			t.Parallel()
			invoice := strings.Replace(mock, "<ambGer>2</ambGer>", tc.element, 1)
			assert.Equal(t, "Ambiente Gerador: "+tc.shown, rightCell(pdfWords(t, []byte(invoice)), generatorTop))
		})
	}
	t.Run("should cut a long unknown generator at the end of the page (C11, C16)", func(t *testing.T) {
		t.Parallel()
		words := pdfWords(t, []byte(replaced(t, mock, "<ambGer>2<", "<ambGer>"+strings.Repeat("7", 200)+"<")))
		assert.Regexp(t, `^Ambiente Gerador: 7+\.\.\.$`, rightCell(words, generatorTop))
		var end float64
		for _, word := range words {
			if strings.HasPrefix(word.texto, "777") {
				end = max(end, word.xMax)
			}
		}
		assert.LessOrEqual(t, end, headerTextLimit)
		assert.Greater(t, end, headerTextLimit-0.40, "the line is not used up to its end")
	})
	for code, shown := range map[string]string{"1": "Produção", "2": "Homologação"} {
		t.Run("should describe the environment "+code+" (C14)", func(t *testing.T) {
			t.Parallel()
			invoice := strings.Replace(mock, "<tpAmb>1<", "<tpAmb>"+code+"<", 1)
			words := pdfWords(t, []byte(invoice))
			assert.Equal(t, "Tipo de Ambiente: "+shown, rightCell(words, environmentTop))
			notice := linhaEm(slices.DeleteFunc(slices.Clone(words), func(word palavra) bool {
				return word.xMin < 5.41 || word.xMax > 15.60
			}), 0.90)
			assert.Equal(t, map[string]string{"1": "", "2": "NFS-e SEM VALIDADE JURÍDICA"}[code], notice, "C9")
		})
	}
}

// TestHeader_NoticeInk looks at the pixels, since the box of a text is higher
// than its ink and does not hold the accent of a capital.
func TestHeader_NoticeInk(t *testing.T) {
	t.Parallel()
	const dotsPerCm = 300 / 2.54
	file := pdfFile(t, rendered(t, replaced(t, fixture(t, "mock_danfse.xml"), "<tpAmb>1<", "<tpAmb>2<")))
	page := strings.TrimSuffix(file, ".pdf")
	out, err := exec.Command("pdftoppm", "-r", "300", "-H", "200", "-singlefile", "-png", file, page).CombinedOutput()
	require.NoError(t, err, "pdftoppm is required: install the poppler-utils package\n%s", out)
	picture := readPNG(t, page+".png")

	var red image.Rectangle
	titleBottom := 0
	for y := 0; float64(y) < headerBottom*dotsPerCm; y++ {
		for x := range picture.Bounds().Dx() {
			r, g, _, _ := picture.At(x, y).RGBA()
			if r > 0xc000 && g < 0x6000 {
				red = red.Union(image.Rect(x, y, x+1, y+1))
			}
			if left := float64(x) / dotsPerCm; left > 5.41 && left < 15.60 && isDark(picture, x, y) {
				titleBottom = y
			}
		}
	}
	require.False(t, red.Empty(), "the notice has no red ink")
	require.Greater(t, float64(titleBottom), 0.80*dotsPerCm, "the second line of the title was not found")

	t.Run("should keep the notice below the title and inside its frame (C9, C25)", func(t *testing.T) {
		assert.Greater(t, red.Min.Y, titleBottom)
		assert.Less(t, float64(red.Max.Y)/dotsPerCm, headerBottom-0.05)
		assert.Greater(t, float64(red.Min.X)/dotsPerCm, 5.41)
		assert.Less(t, float64(red.Max.X)/dotsPerCm, 5.41+10.19)
	})
}

func TestHeader_Municipality(t *testing.T) {
	t.Parallel()
	mock := fixture(t, "mock_danfse.xml")
	for _, tc := range []struct{ name, municipality, uf, first, second string }{
		{"one line", "Campinas", "SP", "Município: Campinas / SP", ""},
		{"an absent name", "", "SP", "Município: - / SP", ""},
		{"a blank name", " ", "SP", "Município: - / SP", ""},
		{"two lines", "São José do Vale do Rio Preto", "RJ", "Município: São José do Vale do Rio", "Preto / RJ"},
		{"a name that fits without the UF", "Santa Cruz do Sudoeste", "PR", "Município: Santa Cruz do", "Sudoeste / PR"},
		{
			"a name longer than two lines", "Vila Bela da Santíssima Trindade do Sul do Estado de Mato Grosso", "MT",
			"Município: Vila Bela da Santíssima", "Trindade do Sul do Estado de... / MT",
		},
		{"a single long word", strings.Repeat("Abcde", 12), "SP", "Município:", "AbcdeAbcdeAbcdeAbcdeAbcd... / SP"},
	} {
		t.Run("should print the municipality with "+tc.name+" (C25)", func(t *testing.T) {
			t.Parallel()
			invoice := replaced(t, mock, "<xLocEmi>São Paulo<", "<xLocEmi>"+tc.municipality+"<")
			if tc.uf != "SP" {
				invoice = replaced(t, invoice, "<UF>SP<", "<UF>"+tc.uf+"<")
			}
			assertMunicipality(t, pdfWords(t, []byte(invoice)), tc.first, tc.second)
		})
	}

	t.Run("should keep in the first line a word that ends where the line does (C25)", func(t *testing.T) {
		t.Parallel()
		const space = 0.078 // of 8 pt
		words := pdfWords(t, []byte(replaced(t, mock, "<xLocEmi>São Paulo<", "<xLocEmi>São José do Vale do Verde Paulista<")))
		assertMunicipality(t, words, "Município: São José do Vale do Verde", "Paulista / SP")
		last := slices.IndexFunc(words, func(word palavra) bool { return word.texto == "Verde" })
		require.GreaterOrEqual(t, last, 0)
		assert.Greater(t, words[last].xMax+space, headerTextLimit-0.15, "there is room for the space after the word")
	})

	t.Run("should cut a UF that leaves no room for the name (C16)", func(t *testing.T) {
		t.Parallel()
		words := pdfWords(t, []byte(replaced(t, mock, "<UF>SP<", "<UF>"+strings.Repeat("S", 200)+"<")))
		second := rightCell(words, municipalityTop2)
		assert.Regexp(t, `^Paulo / S+\.\.\.$`, second)
		assertMunicipality(t, words, "Município: São", second)
	})
}

// assertMunicipality checks the two lines, that they stay in the column and that
// the generator keeps its place below them.
func assertMunicipality(t *testing.T, words []palavra, first, second string) {
	t.Helper()
	assert.Equal(t, first, rightCell(words, municipalityTop))
	assert.Equal(t, second, rightCell(words, municipalityTop2))
	assert.Equal(t, "Ambiente Gerador: Sefin Nacional NFS-e", rightCell(words, generatorTop))
	var bottom, end, generator float64
	for _, word := range words {
		switch {
		case word.xMin < headerRight-0.05 || word.yMin > headerBottom:
			continue
		case word.texto == "Ambiente" && generator == 0:
			generator = word.yMin
		case word.yMin < 0.80:
			bottom = max(bottom, word.yMax)
			if word.yMin > 0.45 {
				end = max(end, word.xMax)
			}
		}
		assert.LessOrEqual(t, word.xMax, headerTextLimit, word.texto)
	}
	if strings.Contains(second, "...") {
		assert.Greater(t, end, headerTextLimit-0.50, "the second line is not used up to its end")
	}
	assert.Less(t, bottom, generator, "the municipality is over the generator")
}

func TestHeader_MunicipalityByNationalCode(t *testing.T) {
	t.Parallel()
	const code = "<cTribNac>010101<"
	mock := fixture(t, "mock_danfse.xml")
	withoutUF := replaced(t, replaced(t, mock, "<UF>SP</UF>", ""), "<cMun>3550308<", "<cMun>9999999<")

	for name, invoice := range map[string]string{"with": mock, "without": withoutUF} {
		for _, special := range []string{"990101", "99.01.01", " 99.01.01 "} {
			t.Run("should not print the municipality of the code '"+special+"' "+name+" a UF (C21, C25)", func(t *testing.T) {
				t.Parallel()
				words := pdfWords(t, []byte(replaced(t, invoice, code, "<cTribNac>"+special+"<")))
				assert.Equal(t, "Operação Não Sujeita ao ISSQN", rightCell(words, municipalityTop))
				assert.Empty(t, rightCell(words, municipalityTop2))
				assert.Equal(t, "Tipo de Ambiente: Produção", rightCell(words, specialEnvironmentTop))
			})
		}
	}

	for _, standard := range []string{"010101", "099001", ""} {
		t.Run("should print the municipality of the code '"+standard+"' (C21, C25)", func(t *testing.T) {
			t.Parallel()
			invoice := strings.Replace(mock, code, "<cTribNac>"+standard+"<", 1)
			assertMunicipality(t, pdfWords(t, []byte(invoice)), "Município: São Paulo / SP", "")
		})
		t.Run("should refuse the code '"+standard+"' without a UF to print (C10)", func(t *testing.T) {
			t.Parallel()
			assertRenderRefused(t, "pdf: infNFSe/emit/enderNac/UF: UF do emitente ausente ou vazia, e o cMun '9999999' não corresponde a nenhuma UF; informe a UF ou um cMun com os 7 dígitos do IBGE",
				strings.Replace(withoutUF, code, "<cTribNac>"+standard+"<", 1))
		})
	}
}

func TestHeader_Authenticity(t *testing.T) {
	t.Parallel()
	words := pdfWords(t, []byte(fixture(t, "nfse_v102_padrao.xml")))
	t.Run("should print the three lines of the official model below the QR code (C25)", func(t *testing.T) {
		for i, line := range []string{
			"A autenticidade desta NFS-e pode ser verificada",
			"pela leitura deste código QR ou pela consulta da",
			"chave de acesso no portal nacional da NFS-e",
		} {
			top := 3.36 + float64(i)*0.20
			printed := wordsBetween(words, top-0.05, top+0.05)
			printed = slices.DeleteFunc(printed, func(word palavra) bool { return word.xMin < headerRight })
			require.NotEmpty(t, printed)
			assert.Equal(t, line, cellAt(printed, printed[0].yMin+0.04, headerRight, 21))
			assert.InDelta(t, 15.80, printed[0].xMin, 0.05)
			assert.LessOrEqual(t, printed[len(printed)-1].xMax, 15.80+4.72)
		}
	})
}

func TestHeader_QRCode(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ fixture, key string }{
		{"mock_danfse.xml", "355030826048BJSEBRKWX5Z541700000000000459123847291"},
		{"nfse_v102_padrao.xml", "42054072298765432000198000000000120726120001273510"},
	} {
		pdf := rendered(t, fixture(t, tc.fixture))

		t.Run("should lead to the consultation of the invoice of "+tc.fixture+" (C6)", func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, verificationStart+tc.key, readQRCode(t, qrImage(t, pdf)))
		})

		t.Run("should draw the QR code of "+tc.fixture+" with 1.52 cm at 17.48, 1.67 (C25)", func(t *testing.T) {
			t.Parallel()
			images := drawnNumbers(t, drawingOf(t, pdf), `\s`+drawnNumber+` 0 0\s+`+drawnNumber+` `+drawnNumber+` `+drawnNumber+` cm /I`)
			require.Len(t, images, 2)
			width, height := images[1][0], pdfPageHeight/ptPerCm-images[1][1]
			left, bottom := images[1][2], images[1][3]
			assert.InDelta(t, 1.52, width, 0.002)
			assert.InDelta(t, 1.52, height, 0.002)
			assert.InDelta(t, 17.48, left, 0.002)
			assert.InDelta(t, 1.67, pdfPageHeight/ptPerCm-bottom-height, 0.002)

			// The side is the one of the symbol only when the image has no margin.
			picture := qrImage(t, pdf)
			end := picture.Bounds().Max.X - 1
			assert.True(t, isDark(picture, 0, 0) && isDark(picture, end, 0) && isDark(picture, 0, end), "margin around the symbol")
		})
	}
}

// qrImage takes out of the document the only square image it has.
func qrImage(t *testing.T, pdf []byte) image.Image {
	t.Helper()
	file := pdfFile(t, pdf)
	out, err := exec.Command("pdfimages", "-png", file, strings.TrimSuffix(file, ".pdf")).CombinedOutput()
	require.NoError(t, err, "pdfimages is required: install the poppler-utils package\n%s", out)
	names, err := filepath.Glob(filepath.Join(filepath.Dir(file), "*.png"))
	require.NoError(t, err)
	var found []image.Image
	for _, name := range names {
		if picture := readPNG(t, name); picture.Bounds().Dx() == picture.Bounds().Dy() {
			found = append(found, picture)
		}
	}
	require.Len(t, found, 1)
	return found[0]
}

// qrBlocks has, by version, how many blocks the level M has and the data
// codewords of each one (ISO/IEC 18004, table 9).
var qrBlocks = map[int][2]int{4: {2, 32}, 5: {2, 43}, 6: {4, 27}}

var qrMasks = [...]func(x, y int) bool{
	func(x, y int) bool { return (x+y)%2 == 0 },
	func(_, y int) bool { return y%2 == 0 },
	func(x, _ int) bool { return x%3 == 0 },
	func(x, y int) bool { return (x+y)%3 == 0 },
	func(x, y int) bool { return (x/3+y/2)%2 == 0 },
	func(x, y int) bool { return x*y%2+x*y%3 == 0 },
	func(x, y int) bool { return (x*y%2+x*y%3)%2 == 0 },
	func(x, y int) bool { return ((x+y)%2+x*y%3)%2 == 0 },
}

// readQRCode returns the content of the symbol that fills the image. It reads
// what this document needs, versions 4 to 6 of the level M, without correcting
// errors.
func readQRCode(t *testing.T, picture image.Image) string {
	t.Helper()
	side, finder := picture.Bounds().Dx(), 0
	for finder < side && isDark(picture, finder, 0) {
		finder++
	}
	require.NotZero(t, finder, "no finder pattern in the corner")
	version := (7*side/finder - 17 + 2) / 4 // the finder pattern has 7 modules
	size := 17 + 4*version
	blocks, known := qrBlocks[version]
	require.True(t, known, "version %d is not read", version)
	module := func(x, y int) bool { return isDark(picture, (2*x+1)*side/(2*size), (2*y+1)*side/(2*size)) }

	// The first five bits of the format, on row 8, have the level and the mask.
	format := 0
	for x := range 5 {
		format <<= 1
		if module(x, 8) {
			format |= 1
		}
	}
	format ^= 0b10101
	require.Zero(t, format>>3, "the level is not M")
	mask := qrMasks[format&7]

	// The patterns of these versions: three corners, timing and one alignment.
	reserved := func(x, y int) bool {
		corner := (x < 9 && y < 9) || (x >= size-8 && y < 9) || (x < 9 && y >= size-8)
		alignment := x >= size-9 && x <= size-5 && y >= size-9 && y <= size-5
		return corner || alignment || x == 6 || y == 6
	}
	// Pairs of columns from the right, going up and down by turns.
	var stream []bool
	for right, up := size-1, true; right > 0; right, up = right-2, !up {
		if right == 6 {
			right--
		}
		for i := range size {
			y := i
			if up {
				y = size - 1 - i
			}
			for _, x := range []int{right, right - 1} {
				if !reserved(x, y) {
					stream = append(stream, module(x, y) != mask(x, y))
				}
			}
		}
	}

	// The codewords of the blocks take turns in the stream.
	var bits []bool
	for block := range blocks[0] {
		for i := range blocks[1] {
			start := 8 * (i*blocks[0] + block)
			bits = append(bits, stream[start:start+8]...)
		}
	}
	return readQRSegments(t, bits)
}

func readQRSegments(t *testing.T, bits []bool) string {
	t.Helper()
	const alphanumeric = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ $%*+-./:"
	take := func(count int) int {
		require.GreaterOrEqual(t, len(bits), count, "the content ends in the middle")
		value := 0
		for _, bit := range bits[:count] {
			value <<= 1
			if bit {
				value |= 1
			}
		}
		bits = bits[count:]
		return value
	}
	var content strings.Builder
	for len(bits) >= 4 {
		switch mode := take(4); mode {
		case 0:
			return content.String()
		case 1:
			count := take(10)
			for ; count > 0; count -= 3 {
				digits := min(count, 3)
				fmt.Fprintf(&content, "%0*d", digits, take(3*digits+1))
			}
		case 2:
			count := take(9)
			for ; count > 1; count -= 2 {
				pair := take(11)
				content.WriteByte(alphanumeric[pair/45])
				content.WriteByte(alphanumeric[pair%45])
			}
			if count == 1 {
				content.WriteByte(alphanumeric[take(6)])
			}
		case 4:
			for range take(8) {
				content.WriteByte(byte(take(8)))
			}
		default:
			require.Fail(t, "unknown mode", "%d", mode)
		}
	}
	return content.String()
}
