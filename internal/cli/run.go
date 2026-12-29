// Package cli is one call of takebacks, from the arguments to the exit code.
package cli

import (
	"errors"
	"fmt"
	"io"
	"runtime"
	"strings"
	"time"

	"github.com/kanywst/takebacks/internal/engine"
	"github.com/kanywst/takebacks/internal/present"
	"github.com/kanywst/takebacks/internal/rules"
	"github.com/kanywst/takebacks/internal/safe"
)

const (
	exitInternalFailure = 1
	exitWrongUsage      = 2
)

// Invocation is what the system handed over. Nothing else is ever asked for.
type Invocation struct {
	Arguments        []string // without the name of the program
	StandardInput    io.Reader
	InputIsTerminal  bool
	OutputIsTerminal bool
	Now              time.Time
	Zone             *time.Location
	NoColor          string // the variable NO_COLOR
	TerminalKind     string // the variable TERM
}

// steps are the parts that a call goes through. Tests replace them by parts that
// fail on purpose.
type steps struct {
	ask   func(engine.Question, rules.Catalogue) engine.Answer
	text  func(answer engine.Answer, colour bool) string
	json  func(answer engine.Answer) string
	rules func() rules.Catalogue
}

func shippedSteps() steps {
	return steps{ask: engine.Ask, text: present.Answer, json: present.JSON, rules: rules.Shipped}
}

// Run answers one call and gives the exit code. An answer goes to stdout and a
// problem to stderr, never both.
func Run(inv Invocation, stdout, stderr io.Writer) int {
	return shippedSteps().run(inv, stdout, stderr)
}

func (s steps) run(inv Invocation, stdout, stderr io.Writer) (code int) {
	doing := "reading"
	fail := func(message func(what string) string, detail string) int {
		// When this cannot be written either, only the exit code is left.
		_, _ = io.WriteString(stderr, message(doing+" ("+detail+")"))
		return exitInternalFailure
	}
	defer func() {
		// The text of the crash may hold a part of the command, so it is not shown.
		if recover() != nil {
			code = fail(internalFailure, placeOfCrash())
		}
	}()

	c, wrong, err := readCall(inv)
	switch {
	case err != nil:
		return fail(systemFailure, cause(err))
	case wrong != nil:
		_, _ = io.WriteString(stderr, wrong.String())
		return exitWrongUsage
	}
	output := c.onlyText
	switch {
	case c.onlyList:
		doing = "writing"
		output = listOfCommands(s.rules())
	case output == "":
		doing = "deciding"
		answer := s.ask(c.question, s.rules())
		doing = "writing"
		// This is the only place that looks at the form, so nothing else can depend
		// on it.
		if c.asJSON {
			output = s.json(answer)
		} else {
			output = s.text(answer, inv.OutputIsTerminal && inv.NoColor == "" && inv.TerminalKind != "dumb")
		}
		var known bool
		if code, known = exitCode(answer.Results[0].Verdict); !known {
			panic("there is no exit code for this answer")
		}
	}
	doing = "writing"
	if err := writeAll(stdout, output); err != nil {
		return fail(systemFailure, cause(err))
	}
	return code
}

// listOfCommands gives the name of every command with a rule, each on its own
// line. The catalogue has them from A to Z.
func listOfCommands(c rules.Catalogue) string {
	var list strings.Builder
	for _, rule := range c.All() {
		list.WriteString(rule.CommandName + "\n")
	}
	return list.String()
}

// exitCode gives the code of an answer. Everything else is an internal failure.
func exitCode(v engine.Verdict) (code int, known bool) {
	switch v {
	case engine.Yes, engine.Until:
		return 0, true
	case engine.If:
		return 3, true
	case engine.No:
		return 4, true
	case engine.DontKnow:
		return 5, true
	}
	return exitInternalFailure, false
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

// placeOfCrash gives the place in our code where a panic started, as a path
// inside the project. It must be called while the panic is being recovered.
func placeOfCrash() string {
	const module = "github.com/kanywst/takebacks/"
	callers := make([]uintptr, 64)
	frames := runtime.CallersFrames(callers[:runtime.Callers(1, callers)])
	for crashed := false; ; {
		frame, more := frames.Next()
		name, ours := strings.CutPrefix(frame.Function, module)
		if crashed && ours {
			folder := name[:strings.LastIndexByte(name, '/')+1]
			part, _, _ := strings.Cut(name[len(folder):], ".")
			file := frame.File[strings.LastIndexByte(frame.File, '/')+1:]
			return fmt.Sprintf("%s%s/%s:%d", folder, part, file, frame.Line)
		}
		crashed = crashed || frame.Function == "runtime.gopanic"
		if !more {
			return "place not known"
		}
	}
}
