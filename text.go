package danfse

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// maxTextChars is the most characters a single field may bring into the
// document: the 1,997 the technical note grants the longest field plus the
// ellipsis.
const maxTextChars = 2000

// sanitizeText prepares text read from the XML to be measured and drawn on one
// flow: invalid UTF-8 becomes U+FFFD (one per byte), every run of white space
// becomes a single plain space, invisible characters are removed and the ends
// are trimmed. A result longer than maxTextChars is cut to that size, ellipsis
// included.
//
// The ceiling needs its own ellipsis because the complementary information
// block has room for more than maxTextChars: a silent cut there would read as
// the end of the text.
func sanitizeText(text string) string {
	var out strings.Builder
	out.Grow(min(len(text), maxTextChars))

	chars, cut := 0, 0 // cut: end of the last character that leaves room for the ellipsis
	pendingSpace := false
	for _, r := range text {
		if unicode.IsSpace(r) {
			pendingSpace = chars > 0
			continue
		}
		if isInvisible(r) {
			continue
		}
		needed := 1
		if pendingSpace {
			needed = 2
		}
		if chars+needed > maxTextChars {
			return out.String()[:cut] + ellipsis
		}
		if pendingSpace {
			out.WriteByte(' ')
			pendingSpace = false
		}
		out.WriteRune(r)
		chars += needed
		if chars <= maxTextChars-utf8.RuneCountInString(ellipsis) {
			cut = out.Len()
		}
	}
	return out.String()
}

// isInvisible reports control (Cc) and format (Cf) characters, among them the
// zero-width space and the bidirectional marks, and the variation selectors,
// which only choose the look of the character before them. The white space of
// category Cc (tab, line breaks, U+0085) is also reported: test unicode.IsSpace
// first where the difference matters.
func isInvisible(r rune) bool {
	return unicode.In(r, unicode.Cc, unicode.Cf, unicode.Variation_Selector)
}

// isBlank reports the characters that leave no mark on the page.
func isBlank(r rune) bool {
	return unicode.IsSpace(r) || isInvisible(r)
}
