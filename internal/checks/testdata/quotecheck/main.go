// This sample stands for the start of the quote check and does what no part of it
// may do. It is only read by a test and never started.
package main

import (
	"crypto/tls"
	"net/http"
	"os"
	"syscall"

	"github.com/kanywst/takebacks/internal/checks/testdata/quotecheck/check"
)

func main() {
	_ = syscall.Exec("a", nil, nil)
	_ = os.Remove("a")
	_ = http.ListenAndServe("a", nil)
	_, _ = tls.Listen("tcp", "a", nil)
	_ = tls.Config{InsecureSkipVerify: true}
	check.Ask()
}
