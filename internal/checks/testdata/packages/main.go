// This sample has the packages that must not be in the program.
package main

import (
	_ "log/syslog"
	_ "net/http"
	_ "os/exec"
	_ "os/user"
	_ "plugin"
)

func main() {}
