package danfse

import (
	"runtime"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
)

func TestSanitizeText(t *testing.T) {
	cases := []struct {
		name, in, want string
	}{
		{"should keep clean text (C4)", "Serviço de consultoria nº 1", "Serviço de consultoria nº 1"},
		{"should keep an empty text empty (C4)", "", ""},
		{"should turn line breaks and tabs into a space (C4)", "a\nb\rc\r\nd\te", "a b c d e"},
		{"should turn vertical tab and form feed into a space (C4)", "a\vb\fc", "a b c"},
		{"should turn U+0085, U+2028 and U+2029 into a space (C4)", "a\u0085b\u2028c\u2029d", "a b c d"},
		{"should turn any Unicode space into a plain one (C4)", "a\u00a0b\u2003c\u202fd\u3000e", "a b c d e"},
		{"should collapse mixed spaces into one (C4)", "a \u00a0\t\n  b", "a b"},
		{"should drop the zero-width space without splitting the word (C4)", "con\u200bsulta\ufeff", "consulta"},
		{"should collapse spaces around a dropped character (C4)", "a \u200b b", "a b"},
		{"should drop bidirectional marks (C4)", "\u202eabc\u202c\u2066def\u2069\u200f", "abcdef"},
		{"should drop control characters (C4)", "a\x00b\x1bc\x7fd\u009fe", "abcde"},
		{"should replace each invalid UTF-8 byte with U+FFFD (C4)", "a\xff\xfeb\xc3", "a\ufffd\ufffdb\ufffd"},
		{"should keep combining marks (C4)", "cafe\u0301", "cafe\u0301"},
		{"should drop the variation selector of an emoji (C4)", "a \u263a\ufe0f b", "a \u263a b"},
		{"should drop the supplementary variation selectors (C4)", "\u845b\U000e0100", "\u845b"},
		{"should leave nothing of a text made only of variation selectors (C4)", "\ufe0f \U000e0100", ""},
		{"should trim the ends (C4)", " \n\u00a0abc\t\u200b ", "abc"},
		{"should leave nothing of a text made only of blanks (C4)", " \t\n\u00a0\u200b\u202e\x00 ", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := sanitizeText(tc.in)

			assert.Equal(t, tc.want, got)
			assert.Equal(t, got, sanitizeText(got), "a second pass must change nothing")
		})
	}
}

func TestSanitizeText_Ceiling(t *testing.T) {
	t.Run("should keep 2,000 characters whole, counted in characters and not bytes (C4)", func(t *testing.T) {
		text := strings.Repeat("ç", 2000)
		assert.Equal(t, text, sanitizeText(text))
	})

	t.Run("should cut the 2,001st character and flag it inside the ceiling (C4)", func(t *testing.T) {
		assert.Equal(t, strings.Repeat("ç", 1997)+"...", sanitizeText(strings.Repeat("ç", 2001)))
	})

	t.Run("should count after collapsing and trimming (C4)", func(t *testing.T) {
		text := strings.Repeat("a", 1998) + " b"
		padded := "  " + strings.Repeat("a", 1998) + strings.Repeat("\n\u200b", 5000) + "b  "
		assert.Equal(t, text, sanitizeText(padded))
	})

	t.Run("should not leave a space before the ellipsis (C4)", func(t *testing.T) {
		text := strings.Repeat("a", 1996) + " " + strings.Repeat("b", 50)
		assert.Equal(t, strings.Repeat("a", 1996)+"...", sanitizeText(text))
	})

	t.Run("should cut when only the space would fit (C4)", func(t *testing.T) {
		text := strings.Repeat("a", 1999) + " b"
		assert.Equal(t, strings.Repeat("a", 1997)+"...", sanitizeText(text))
	})
}

func TestSanitizeText_HostileText(t *testing.T) {
	texts := map[string]string{
		"1 MB of text":                 strings.Repeat("servico de consultoria ", 1<<20/23),
		"1 MB of spaces":               strings.Repeat(" ", 1<<20),
		"100 thousand U+200B":          strings.Repeat("\u200b", 100_000),
		"100 thousand combining marks": strings.Repeat("\u0301", 100_000),
	}
	for name, text := range texts {
		t.Run("should be cheap and stay under the ceiling (C4): "+name, func(t *testing.T) {
			start := time.Now()
			got := sanitizeText(text)
			elapsed := time.Since(start)

			t.Logf("%v", elapsed)
			assert.Less(t, elapsed, time.Second)
			assert.LessOrEqual(t, utf8.RuneCountInString(got), 2000)
		})
	}

	t.Run("should copy only what it returns (C4)", func(t *testing.T) {
		text := strings.Repeat("a ", 1<<19)
		var before, after runtime.MemStats

		runtime.ReadMemStats(&before)
		got := sanitizeText(text)
		runtime.ReadMemStats(&after)

		assert.Equal(t, 2000, utf8.RuneCountInString(got))
		assert.Less(t, after.TotalAlloc-before.TotalAlloc, uint64(64<<10))
	})
}
