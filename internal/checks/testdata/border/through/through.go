// Package through is a sample of a package that knows the quote check.
package through

import (
	"io"

	"github.com/kanywst/takebacks/internal/quotecheck"
)

// Run starts the quote check.
func Run() { quotecheck.Run(quotecheck.Invocation{}, io.Discard, io.Discard) }
