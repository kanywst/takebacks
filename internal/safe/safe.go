// Package safe holds the type for text that may be printed. A text from the
// input could otherwise change what a person sees in the terminal.
package safe

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxColumns = 40

// Text is a text without control characters and without characters that cannot
// be seen, change the direction of text or break lines. Only Make and Cut make one.
type Text struct {
	text string
}

func (t Text) String() string { return t.text }

// Make replaces every character that must not be printed by a sign such as \x1b.
func Make(text string) Text {
	made, _ := replaceSigns(text, false)
	return Text{text: made}
}

// Cut makes a text safe and keeps at most 40 columns of it. It never cuts inside
// a sign, and ... shows that something is missing.
func Cut(text string) Text {
	made, isCut := replaceSigns(text, true)
	if isCut {
		made += "..."
	}
	return Text{text: made}
}

func replaceSigns(text string, cut bool) (made string, isCut bool) {
	var b strings.Builder
	columns := 0
	for len(text) > 0 {
		r, size := utf8.DecodeRuneInString(text)
		piece := text[:size]
		switch {
		case r == utf8.RuneError && size == 1:
			piece = fmt.Sprintf(`\x%02x`, text[0])
		case mayBePrinted(r):
		case r < utf8.RuneSelf:
			piece = fmt.Sprintf(`\x%02x`, r)
		case r <= 0xffff:
			piece = fmt.Sprintf(`\u%04x`, r)
		default:
			piece = fmt.Sprintf(`\U%08x`, r)
		}
		if columns += Width(piece); cut && columns > maxColumns {
			return b.String(), true
		}
		b.WriteString(piece)
		text = text[size:]
	}
	return b.String(), false
}

func mayBePrinted(r rune) bool {
	const emptyBraille = '\u2800'
	if r < utf8.RuneSelf {
		return ' ' <= r && r <= '~'
	}
	return unicode.IsPrint(r) && r != emptyBraille &&
		!unicode.In(r, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}

// Width gives the columns of a text. A character outside ASCII counts as 2,
// because some of them are that wide.
func Width(text string) int {
	return 2*utf8.RuneCountInString(text) - asciiCount(text)
}

func asciiCount(text string) int {
	count := 0
	for i := range len(text) {
		if text[i] < utf8.RuneSelf {
			count++
		}
	}
	return count
}

// WithoutPassword puts *** in the place of everything before the @ of an address
// such as https://me:password@host. A token can stand there without a password.
func WithoutPassword(text string) string {
	var b strings.Builder
	for {
		before, rest, found := strings.Cut(text, "://")
		b.WriteString(before)
		if !found {
			return b.String()
		}
		b.WriteString("://")
		host := rest
		if end := strings.IndexFunc(rest, endsHost); end >= 0 {
			host = rest[:end]
		}
		if at := strings.LastIndexByte(host, '@'); at >= 0 {
			b.WriteString("***")
			rest = rest[at:]
		}
		text = rest
	}
}

func endsHost(r rune) bool { return strings.ContainsRune("/?#", r) || unicode.IsSpace(r) }
