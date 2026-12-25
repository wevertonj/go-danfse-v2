package danfse

import (
	"bytes"
	"encoding/xml"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/skip2/go-qrcode"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	numericKey      = "35503082212345678000199000000045912326047000012347"
	alphanumericKey = "3550308228BJSEBRKWX5Z54000000045912326047000012347"
	randomPartKey   = "355030822123456780001990000000459123260470000A1Z97"

	absentKeyError = "chave de acesso (infNFSe/@Id) ausente ou vazia; informe NFS seguido dos 50 caracteres da chave"
	prefixKeyError = "sem o prefixo NFS; informe NFS, em maiúsculas, seguido dos 50 caracteres da chave"
	charKeyError   = "fora do formato; use algarismos de 0 a 9 e, só nas posições 10 a 23 e 46 a 49, também letras maiúsculas de A a Z"
)

func sizeKeyError(quoted, count string) string {
	return "chave de acesso (infNFSe/@Id) " + quoted + " com " + count +
		" caracteres depois do prefixo NFS; informe exatamente 50"
}

func charError(quoted, position string) string {
	return "chave de acesso (infNFSe/@Id) " + quoted + " com o caractere da posição " + position + " " + charKeyError
}

func blankPrefixError(quoted string) string {
	return "chave de acesso (infNFSe/@Id) " + quoted +
		" com espaço ou caractere invisível antes do prefixo NFS ou dentro dele; remova-o"
}

func blankKeyError(quoted, position string) string {
	return "chave de acesso (infNFSe/@Id) " + quoted +
		" com espaço ou caractere invisível na posição " + position + " da chave; remova-o"
}

var invalidIDs = []struct {
	name, id, want string
}{
	{"an empty Id", "", absentKeyError},
	{"a blank Id", " \t\n", absentKeyError},
	{"an Id without the prefix", numericKey,
		"chave de acesso (infNFSe/@Id) '3550308221234567800019900000004591232...' " + prefixKeyError},
	{"a lower-case prefix", "nfs" + numericKey,
		"chave de acesso (infNFSe/@Id) 'nfs3550308221234567800019900000004591...' " + prefixKeyError},
	{"a space before the prefix", " NFS" + numericKey,
		blankPrefixError("'NFS3550308221234567800019900000004591...'")},
	{"a zero-width space before the prefix", "\u200bNFS" + numericKey,
		blankPrefixError("'NFS3550308221234567800019900000004591...'")},
	{"a zero-width space inside the prefix", "N\u200bFS" + numericKey,
		blankPrefixError("'NFS3550308221234567800019900000004591...'")},
	{"a space in the middle of the key", "NFS" + numericKey[:25] + " " + numericKey[26:],
		blankKeyError("'NFS3550308221234567800019900 00004591...'", "26")},
	{"the prefix alone", "NFS", sizeKeyError("'NFS'", "0")},
	{"a query string", "NFS1&x=http://evil", sizeKeyError("'NFS1&x=http://evil'", "15")},
	{"49 characters", "NFS" + numericKey[:49],
		sizeKeyError("'NFS3550308221234567800019900000004591...'", "49")},
	{"51 characters", "NFS" + numericKey + "0",
		sizeKeyError("'NFS3550308221234567800019900000004591...'", "51")},
	{"a space after the key", "NFS" + numericKey + " ",
		sizeKeyError("'NFS3550308221234567800019900000004591...'", "51")},
	{"a repeated prefix", "NFSNFS" + numericKey,
		sizeKeyError("'NFSNFS3550308221234567800019900000004...'", "53")},
	{"a repeated prefix in 50 characters", "NFSNFS" + numericKey[:47],
		charError("'NFSNFS3550308221234567800019900000004...'", "1")},
	{"a lower-case letter", "NFS" + strings.ToLower(alphanumericKey),
		charError("'NFS3550308228bjsebrkwx5z5400000004591...'", "11")},
	{"a query string in 50 characters", "NFS" + numericKey[:12] + "&x=http://evil" + numericKey[26:],
		charError("'NFS355030822123&x=http://evil00004591...'", "13")},
	{"a letter in the check digit", "NFS" + numericKey[:49] + "A",
		charError("'NFS3550308221234567800019900000004591...'", "50")},
	{"a non-ASCII digit", "NFS" + "٣" + numericKey[1:],
		charError("'NFS٣550308221234567800019900000004591...'", "1")},
	{"an invisible character", "NFS" + "\u200b" + numericKey[1:],
		blankKeyError("'NFS5503082212345678000199000000045912...'", "1")},
}

func TestParseAccessKey(t *testing.T) {
	for name, key := range map[string]string{
		"a numeric key":                         numericKey,
		"a key with an alphanumeric CNPJ":       alphanumericKey,
		"a key with letters in its random part": randomPartKey,
	} {
		t.Run("should accept "+name+" (C6)", func(t *testing.T) {
			got, err := parseAccessKey("NFS" + key)

			require.NoError(t, err)
			assert.Equal(t, key, got)
		})
	}

	for _, tc := range invalidIDs {
		t.Run("should refuse "+tc.name+" (C6, C10)", func(t *testing.T) {
			got, err := parseAccessKey(tc.id)

			require.EqualError(t, err, tc.want)
			assert.Empty(t, got)
		})
	}

	t.Run("should agree with the official pattern at every position (C6)", func(t *testing.T) {
		pattern := regexp.MustCompile(`^[0-9]{9}[0-9A-Z]{14}[0-9]{22}[0-9A-Z]{4}[0-9]$`)
		for i := range len(numericKey) {
			for _, char := range []string{"/", "0", "9", ":", "@", "A", "Z", "[", "`", "a", "z"} {
				key := numericKey[:i] + char + numericKey[i+1:]

				_, err := parseAccessKey("NFS" + key)

				assert.Equal(t, pattern.MatchString(key), err == nil, "key %q", key)
			}
		}
	})

	t.Run("should keep the error short when the Id is huge (C10)", func(t *testing.T) {
		for _, id := range []string{
			strings.Repeat("9", 5_000_000),
			"NFS" + strings.Repeat("9", 5_000_000),
		} {
			_, err := parseAccessKey(id)

			require.Error(t, err)
			assert.Less(t, utf8.RuneCountInString(err.Error()), 200)
		}
	})
}

func TestQuoteReceived(t *testing.T) {
	for _, tc := range []struct {
		name, text, want string
	}{
		{"keep a short value", "abc", "'abc'"},
		{"keep 40 characters whole", strings.Repeat("ç", 40), "'" + strings.Repeat("ç", 40) + "'"},
		{"cut 41 characters to 40, ellipsis included", strings.Repeat("ç", 41), "'" + strings.Repeat("ç", 37) + "...'"},
		{"cut a value past the text ceiling", strings.Repeat("x", 5000), "'" + strings.Repeat("x", 37) + "...'"},
		{"sanitize before cutting", "a\r\n\x1b[31m\u202eb\xff", "'a [31mb\uFFFD'"},
	} {
		t.Run("should "+tc.name+" (C10)", func(t *testing.T) {
			assert.Equal(t, tc.want, quoteReceived(tc.text))
		})
	}
}

func TestVerificationURL(t *testing.T) {
	for _, tc := range []struct {
		name, key, want string
	}{
		{"a numeric key", numericKey,
			"https://www.nfse.gov.br/ConsultaPublica/?tpc=1&chave=35503082212345678000199000000045912326047000012347"},
		{"a key with an alphanumeric CNPJ", alphanumericKey,
			"https://www.nfse.gov.br/ConsultaPublica/?tpc=1&chave=3550308228BJSEBRKWX5Z54000000045912326047000012347"},
		{"a text that would change the query", "1&x=http://evil",
			"https://www.nfse.gov.br/ConsultaPublica/?tpc=1&chave=1%26x%3Dhttp%3A%2F%2Fevil"},
	} {
		t.Run("should build the address for "+tc.name+" (C6)", func(t *testing.T) {
			assert.Equal(t, tc.want, verificationURL(tc.key))
		})
	}
}

// withID returns the mock invoice carrying id instead of its own.
func withID(t *testing.T, id string) []byte {
	t.Helper()
	mock, err := os.ReadFile("testdata/mock_danfse.xml")
	require.NoError(t, err)
	var escaped bytes.Buffer
	require.NoError(t, xml.EscapeText(&escaped, []byte(id)))
	changed := strings.Replace(string(mock),
		`<infNFSe Id="NFS355030826048BJSEBRKWX5Z541700000000000459123847291"`,
		`<infNFSe Id="`+escaped.String()+`"`, 1)
	require.NotEqual(t, string(mock), changed)
	return []byte(changed)
}

func TestRender_AccessKey(t *testing.T) {
	t.Parallel()
	for _, tc := range invalidIDs {
		t.Run("should refuse "+tc.name+" (C6, C10)", func(t *testing.T) {
			t.Parallel()
			pdf, err := NewDanfseRenderer().Render(withID(t, tc.id))

			require.EqualError(t, err, "pdf: "+tc.want)
			assert.Nil(t, pdf)
		})
	}

	t.Run("should refuse an invoice without the Id attribute (C6)", func(t *testing.T) {
		t.Parallel()
		without := strings.Replace(string(withID(t, "")), `<infNFSe Id=""`, `<infNFSe`, 1)
		require.NotContains(t, without, `<infNFSe Id`)

		pdf, err := NewDanfseRenderer().Render([]byte(without))

		require.EqualError(t, err, "pdf: "+absentKeyError)
		assert.Nil(t, pdf)
	})

	t.Run("should refuse the key before reading the events (C6)", func(t *testing.T) {
		t.Parallel()
		_, err := NewDanfseRenderer().Render(withID(t, ""), []byte("not xml"))

		require.EqualError(t, err, "pdf: "+absentKeyError)
	})

	for name, key := range map[string]string{
		"a numeric key":                   numericKey,
		"a key with an alphanumeric CNPJ": alphanumericKey,
	} {
		t.Run("should draw the QR code of the verification address for "+name+" (C6)", func(t *testing.T) {
			t.Parallel()
			pdf, err := NewDanfseRenderer().Render(withID(t, "NFS"+key))
			require.NoError(t, err)

			expected, err := qrcode.New("https://www.nfse.gov.br/ConsultaPublica/?tpc=1&chave="+key, qrcode.Medium)
			require.NoError(t, err)
			expected.DisableBorder = true

			assert.True(t, hasImage(t, pdf, expected.Image(256)), "should carry the QR code of the address")
		})
	}
}

// hasImage reports whether one of the images of the document has exactly the
// pixels of want.
func hasImage(t *testing.T, pdf []byte, want image.Image) bool {
	t.Helper()
	_, err := exec.LookPath("pdfimages")
	require.NoError(t, err, "pdfimages (poppler-utils) is required")
	dir := t.TempDir()
	file := filepath.Join(dir, "danfse.pdf")
	require.NoError(t, os.WriteFile(file, pdf, 0o600))
	require.NoError(t, exec.Command("pdfimages", "-png", file, filepath.Join(dir, "img")).Run())
	names, err := filepath.Glob(filepath.Join(dir, "img-*.png"))
	require.NoError(t, err)
	require.NotEmpty(t, names)

	for _, name := range names {
		content, err := os.ReadFile(name)
		require.NoError(t, err)
		got, err := png.Decode(bytes.NewReader(content))
		require.NoError(t, err)
		if samePixels(got, want) {
			return true
		}
	}
	return false
}

func samePixels(a, b image.Image) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	for y := a.Bounds().Min.Y; y < a.Bounds().Max.Y; y++ {
		for x := a.Bounds().Min.X; x < a.Bounds().Max.X; x++ {
			r1, g1, b1, _ := a.At(x, y).RGBA()
			r2, g2, b2, _ := b.At(x, y).RGBA()
			if r1 != r2 || g1 != g2 || b1 != b2 {
				return false
			}
		}
	}
	return true
}

func TestDrawAccessKeyBlock(t *testing.T) {
	t.Run("should fail when the address overflows the QR code capacity", func(t *testing.T) {
		pdf := newMeasurePdf(t, 7)
		pdf.AddTTFFont("LiberationSans-Bold", embeddedFontBold)

		drawAccessKeyBlock(blockContext{pdf: pdf, nfse: &NFSe{}}, strings.Repeat("1", 6000))

		require.ErrorContains(t, pdf.err, "pdf: qrcode: ")
	})
}
