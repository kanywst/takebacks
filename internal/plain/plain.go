// Package plain holds the type for names that may be copied into a command. A
// plain name means the same to every shell, so it needs no quotes.
package plain

import "strings"

const allowed = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789._-/:@"

// Name is a plain name. Only New makes one. The zero Name is no name at all.
type Name struct {
	text string
}

// New gives the name, and false when the text is not plain: when it is empty,
// starts with - or has any other character than letters, digits and . _ - / : @
func New(text string) (Name, bool) {
	if text == "" || text[0] == '-' || strings.Trim(text, allowed) != "" {
		return Name{}, false
	}
	return Name{text: text}, true
}

func (n Name) String() string { return n.text }
