// Package text turns the HTML of a page into the text that a reader sees, and
// looks for a quote in it.
package text

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Plain gives the form in which quotes and pages are compared. Typographic quote
// marks become plain ones, signs that nobody sees vanish, and every run of white
// space becomes one space, with none at the ends.
func Plain(text string) string {
	var b strings.Builder
	b.Grow(len(text))
	space := false
	for _, r := range text {
		switch r {
		case '\u2018', '\u2019', '\u201a', '\u201b':
			r = '\''
		case '\u201c', '\u201d', '\u201e', '\u201f':
			r = '"'
		case '\u200b', '\u2060', '\ufeff', '\u00ad':
			continue
		}
		if unicode.IsSpace(r) {
			space = true
			continue
		}
		if space && b.Len() > 0 {
			b.WriteByte(' ')
		}
		space = false
		b.WriteRune(r)
	}
	return b.String()
}

// Has says whether a quote stands in a text that is in its plain form. It has to
// stand there as a whole: "30 days" is not in "130 days".
func Has(text, quote string) bool {
	quote = Plain(quote)
	if quote == "" {
		return false
	}
	first, size := utf8.DecodeRuneInString(quote)
	last, _ := utf8.DecodeLastRuneInString(quote)
	for from := 0; ; {
		at := strings.Index(text[from:], quote)
		if at < 0 {
			return false
		}
		start := from + at
		before, _ := utf8.DecodeLastRuneInString(text[:start])
		after, _ := utf8.DecodeRuneInString(text[start+len(quote):])
		isPartOfMore := isWordSign(first) && goesOn(before) || isWordSign(last) && goesOn(after)
		if !isPartOfMore {
			return true
		}
		from = start + size
	}
}

// goesOn says whether a sign next to a quote belongs to the same word or name.
// At the ends of the text, the sign is utf8.RuneError.
func goesOn(r rune) bool { return isWordSign(r) || r == '-' || r == '_' }

// isWordSign counts an accent as well, because it makes the letter in front of
// it another letter.
func isWordSign(r rune) bool { return unicode.In(r, unicode.L, unicode.Nd, unicode.M) }
