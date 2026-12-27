// Package presenttest holds checks of the two forms of output, for the tests of
// more than one package. The program does not use it.
package presenttest

import "strings"

// FirstLine gives the first line of a text output as one line, also when it was
// too long and goes on below.
func FirstLine(text string) string {
	paragraph, _, _ := strings.Cut(text, "\n\n")
	return oneLine(paragraph)
}

// oneLine joins broken lines. A break takes the place of the spaces around it, so
// the rest is compared with single spaces as well.
func oneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}
