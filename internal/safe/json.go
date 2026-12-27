package safe

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// JSON writes every sign that must not be printed as a JSON escape. It takes a
// finished JSON: such a sign can stand only inside a text there, because all
// around the texts is ASCII. So the meaning stays. A line break is kept.
func JSON(finished string) string {
	var b strings.Builder
	done := 0
	for i := 0; i < len(finished); {
		if c := finished[i]; c == '\n' || ' ' <= c && c <= '~' {
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(finished[i:])
		if !mayBePrinted(r) || r == utf8.RuneError && size == 1 {
			b.WriteString(finished[done:i])
			b.WriteString(escape(r))
			done = i + size
		}
		i += size
	}
	b.WriteString(finished[done:])
	return b.String()
}

func escape(r rune) string {
	if r <= 0xffff {
		return fmt.Sprintf(`\u%04x`, r)
	}
	r -= 0x10000 // JSON writes such a sign as two halves of UTF-16
	return fmt.Sprintf(`\u%04x\u%04x`, 0xd800+r>>10, 0xdc00+r&0x3ff)
}
