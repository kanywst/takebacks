package cli

import (
	"fmt"
	"runtime/debug"
	"strings"

	"github.com/kanywst/takebacks/internal/safe"
)

const (
	reports = "https://github.com/kanywst/takebacks/issues\n"

	usageLines = `usage: takebacks 'COMMAND' [--ran TIME] [--json]
       echo 'COMMAND' | takebacks
`
	singleQuotes = "\nUse single quotes, so that your shell does not change the command first.\n"
	usageText    = usageLines + singleQuotes
	seeHelp      = "run takebacks --help to see how to use it\n"
	ranForms     = "use how long ago (30m, 2h, 8d, 1d12h) or when (2026-12-26T03:10)\n"

	helpText = `takebacks: can this command be undone, how, and until when?

It reads the command as text. It never runs it.

` + usageLines + `
  --ran TIME   when the command ran: how long ago (30m, 2h, 8d, 1d12h)
               or a date and time (2026-12-26T03:10)
  --json       print the answer as JSON
  --list       print the commands that it has a rule for. A rule can cover
               only some options of its command
  -h, --help   show this text
  --version    show the version

answers and exit codes:
  0  YES         can be undone, with no fixed end
  0  UNTIL       can be undone until a time
  3  IF          can be undone only if something else is true,
                 or only a part comes back
  4  NO          cannot be undone, or there is no way back to count on
  5  DON'T KNOW  not certain. This does not mean it is safe
  1  takebacks itself failed
  2  wrong usage
` + singleQuotes + `
example:
  takebacks 'gh repo archive octo/demo'

Information from vendor documentation, not a guarantee.
Report a wrong or missing rule: ` + reports
)

// usageProblem is one mistake in the call, with what to do instead.
type usageProblem struct {
	problem, help string
}

func (u usageProblem) String() string {
	return "takebacks: " + u.problem + "\n" + u.help
}

func severalArguments(count int) *usageProblem {
	return &usageProblem{
		problem: fmt.Sprintf("the command came in as %d arguments", count),
		help:    "put it in single quotes: takebacks 'COMMAND'\n",
	}
}

const notAboutIt = "This is not an answer about your command. Treat it as DON'T KNOW.\n"

func internalFailure(what string) string {
	return "takebacks: internal error: while " + what + "\n" + notAboutIt + "Report it: " + reports
}

// systemFailure is about an input or output that does not work, which is no fault
// of ours.
func systemFailure(what string) string {
	return "takebacks: failed while " + what + "\n" + notAboutIt
}

// shortened makes a part of the input safe to repeat in a message.
func shortened(text string) string { return safe.Cut(safe.WithoutPassword(text)).String() }

func versionText() string {
	version := ""
	if build, ok := debug.ReadBuildInfo(); ok {
		version = build.Main.Version
	}
	return "takebacks " + versionName(version) + "\n"
}

// versionName gives the tag without v, or devel for a build without a tag. Go
// names such a build after its commit.
func versionName(build string) string {
	version, tagged := strings.CutPrefix(build, "v")
	if !tagged || version == "" || strings.Contains(version, "+") || isAfterCommit(version) {
		return "devel"
	}
	return version
}

// isAfterCommit says whether a version ends with 14 digits for the time and 12
// signs for the commit.
func isAfterCommit(version string) bool {
	dash := strings.LastIndexByte(version, '-')
	if dash < 14 || len(version)-dash-1 != 12 {
		return false
	}
	return strings.Trim(version[dash-14:dash], "0123456789") == ""
}
