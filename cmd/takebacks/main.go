// Takebacks says whether one destructive command can be undone, how, and until
// when. It reads the command as text and never runs it.
package main

import (
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kanywst/takebacks/internal/cli"
)

func main() {
	// Without this, a reader that is gone would end the program without a message.
	signal.Ignore(syscall.SIGPIPE)
	os.Exit(cli.Run(cli.Invocation{
		Arguments:        os.Args[min(1, len(os.Args)):], // a caller can leave out even the name
		StandardInput:    os.Stdin,
		InputIsTerminal:  isTerminal(os.Stdin),
		OutputIsTerminal: isTerminal(os.Stdout),
		Now:              time.Now(),
		Zone:             time.Local,
		NoColor:          os.Getenv("NO_COLOR"),
		TerminalKind:     os.Getenv("TERM"),
	}, os.Stdout, os.Stderr))
}

// isTerminal also takes other devices for a terminal, such as the null device.
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
