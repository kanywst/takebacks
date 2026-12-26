// This sample writes a file, starts a program and opens a connection. The test
// that watches the built program has to find all three. It does no harm: the file
// is in the folder of the test, the program does nothing, and nobody listens.
package main

import (
	"net"
	"os"
	"os/exec"
	"time"
)

func main() {
	_ = os.WriteFile("proof", nil, 0o600)
	_ = exec.Command("/bin/true").Run()
	_, _ = net.DialTimeout("tcp", "127.0.0.1:9", time.Second)
}
