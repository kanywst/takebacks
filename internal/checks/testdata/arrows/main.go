// This sample uses parts that it must not know, and asks for the time.
package main

import (
	clock "time"

	"github.com/kanywst/takebacks/internal/checks/testdata/arrows/present"
	"github.com/kanywst/takebacks/internal/plain"
)

func main() {
	_, _ = plain.New("a")
	present.Show()
	_ = clock.Now()
}
