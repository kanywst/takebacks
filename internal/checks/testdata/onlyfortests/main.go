// This sample is a program with the two packages that are only for tests, and it
// writes JSON outside the part for it.
package main

import (
	"encoding/json"
	"os"

	"github.com/kanywst/takebacks/internal/demo"
	"github.com/kanywst/takebacks/internal/present/presenttest"
)

func main() {
	_ = demo.First()
	_ = json.NewEncoder(os.Stdout).Encode(presenttest.FirstLine("a"))
}
