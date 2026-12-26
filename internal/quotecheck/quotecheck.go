package quotecheck

import (
	"errors"
	"io"

	"github.com/kanywst/takebacks/internal/quotecheck/fetch"
	"github.com/kanywst/takebacks/internal/rules"
	"github.com/kanywst/takebacks/internal/safe"
)

const (
	exitGood     = 0 // every quote was found and every page was read
	exitNotGood  = 1
	exitCouldNot = 2 // also the code of a crash, which is not caught
)

// Invocation is what one call of the program is given.
type Invocation struct {
	Arguments []string // without the name of the program
	Quotes    []rules.QuoteUse
	Pages     []rules.PageUse
	Sites     fetch.Way
}

// Run looks up all quotes and gives the exit code. The report goes to stdout, and
// what kept it from being made goes to stderr.
func Run(call Invocation, stdout, stderr io.Writer) int {
	fail := func(message string) int {
		// When this cannot be written either, only the exit code is left.
		_, _ = io.WriteString(stderr, "quotecheck: "+message+"\n")
		return exitCouldNot
	}
	if len(call.Arguments) > 0 {
		return fail("it takes no arguments\nusage: quotecheck")
	}
	if len(call.Quotes) == 0 {
		return fail("there is no quote in the rules")
	}
	report := lookUp(newReport(call.Quotes, call.Pages), call.Sites)
	if err := writeAll(stdout, report.text()); err != nil {
		return fail("the report could not be written: " + cause(err))
	}
	if report.passes() {
		return exitGood
	}
	return exitNotGood
}

func writeAll(w io.Writer, text string) error {
	n, err := io.WriteString(w, text)
	if err == nil && n < len(text) {
		err = io.ErrShortWrite
	}
	return err
}

// cause gives what the system says, without the operation and the path.
func cause(err error) string {
	for inner := err; inner != nil; inner = errors.Unwrap(inner) {
		err = inner
	}
	return safe.Cut(err.Error()).String()
}
