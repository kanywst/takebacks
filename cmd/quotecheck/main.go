// Quotecheck looks up every quote of the rules on the page it was taken from, and
// fails when one is not there or a page could not be read. It is a program for
// the maintainer and is never released.
package main

import (
	"io"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/kanywst/takebacks/internal/quotecheck"
	"github.com/kanywst/takebacks/internal/rules"
)

func main() {
	shipped := rules.Shipped()
	os.Exit(start(quotecheck.Invocation{
		Arguments: os.Args[min(1, len(os.Args)):], // a caller can leave out even the name
		Quotes:    shipped.Quotes(),
		Pages:     shipped.PagesRead(),
	}, os.Stdout, os.Stderr))
}

// start is everything but the shipped rules and the real sites. A crash is not
// caught anywhere: Go then ends the program with exit code 2.
func start(call quotecheck.Invocation, stdout, stderr io.Writer) int {
	// Without this, a reader that is gone would end the program with another code.
	signal.Ignore(syscall.SIGPIPE)
	// Go writes bytes that a site sent to this logger.
	log.SetOutput(io.Discard)
	return quotecheck.Run(call, stdout, stderr)
}
