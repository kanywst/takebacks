// This sample uses what the program must not use. It is only read by a test and
// never started.
package main

import (
	"context"
	old "io/ioutil"
	"net"
	harmless "os"
	"os/exec"
	"syscall"
	"unsafe"
)

//go:linkname hidden runtime.fastexprand
func hidden(int) int32

func jump()

func main() {
	_, _ = harmless.Open("a")
	_, _ = harmless.OpenFile("a", 0, 0)
	_, _ = harmless.ReadFile("a")
	_, _ = harmless.ReadDir("a")
	_ = harmless.WriteFile("a", nil, 0)
	_ = harmless.Mkdir("a", 0)
	_ = harmless.Rename("a", "b")
	_ = harmless.Remove("a")
	_ = harmless.Chmod("a", 0)
	_ = harmless.Stdout.Chmod(0)
	_ = harmless.DirFS("a")
	root, _ := harmless.OpenRoot("a")
	_, _ = root.Create("a")
	_, _ = harmless.StartProcess("a", nil, &harmless.ProcAttr{})
	_, _ = old.ReadFile("a")
	_, _ = net.Dial("tcp", "a")
	_ = exec.Command("a").Run()
	_ = syscall.Kill(0, syscall.SIGTERM)
	_ = context.Background()
	_ = unsafe.Pointer(nil)
	_ = hidden(1)
	jump()
}
