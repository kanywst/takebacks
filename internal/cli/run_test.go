package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/kanywst/takebacks/internal/engine"
	"github.com/kanywst/takebacks/internal/present/presenttest"
	"github.com/kanywst/takebacks/internal/rules"
)

const (
	link    = "https://github.com/kanywst/takebacks/issues"
	kmsWeek = "aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days 7"
	archive = "gh repo archive octo/demo"

	usage = `usage: takebacks 'COMMAND' [--ran TIME] [--json]
       echo 'COMMAND' | takebacks

Use single quotes, so that your shell does not change the command first.
`
	forms    = "use how long ago (30m, 2h, 8d, 1d12h) or when (2026-12-26T03:10)\n"
	helpTip  = "run takebacks --help to see how to use it\n"
	quoteTip = "put it in single quotes: takebacks 'COMMAND'\n"
)

// call is a call from a terminal at 2026-12-26 05:10 +09:00. The output does not
// go to the terminal.
func call(arguments ...string) Invocation {
	zone := time.FixedZone("", 9*60*60)
	return Invocation{
		Arguments: arguments, StandardInput: iotest.ErrReader(errors.New("it was read")), InputIsTerminal: true,
		Now: time.Date(2026, time.December, 26, 5, 10, 0, 0, zone), Zone: zone, TerminalKind: "xterm",
	}
}

func piped(input string, arguments ...string) Invocation {
	c := call(arguments...)
	c.StandardInput, c.InputIsTerminal = strings.NewReader(input), false
	return c
}

type result struct {
	code           int
	stdout, stderr string
}

func (c Invocation) run(t testing.TB) result {
	t.Helper()
	return c.runWith(t, shippedSteps())
}

func (c Invocation) runWith(t testing.TB, parts steps) result {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := parts.run(c, &stdout, &stderr)
	r := result{code, stdout.String(), stderr.String()}
	r.check(t, c)
	return r
}

func (c Invocation) runBoth(t *testing.T) result {
	t.Helper()
	return c.runBothWith(t, shippedSteps())
}

// runBothWith runs a call as it is and with --json. The exit code and the streams
// have to be the same, and both forms have to say the same.
func (c Invocation) runBothWith(t *testing.T, parts steps) result {
	t.Helper()
	r := c.runWith(t, parts)
	command := strings.Join(c.Arguments, " ")
	if input, ok := c.StandardInput.(*strings.Reader); ok {
		var typed strings.Builder
		if _, err := io.Copy(&typed, io.NewSectionReader(input, 0, input.Size())); err != nil {
			t.Fatal(err)
		}
		command = typed.String()
		c.StandardInput = strings.NewReader(command)
	}
	c.Arguments = append(slices.Clone(c.Arguments), "--json")
	asJSON := c.runWith(t, parts)
	switch {
	case asJSON.code != r.code || asJSON.stderr != r.stderr || (asJSON.stdout == "") != (r.stdout == ""):
		t.Errorf("%.80q: got %d %q, and without --json %d %q", c.Arguments, asJSON.code, asJSON.stderr, r.code, r.stderr)
	case r.stdout != "" && !c.OutputIsTerminal:
		presenttest.CheckOutput(t, presenttest.Output{Command: command, Text: r.stdout, JSON: asJSON.stdout})
	}
	return r
}

// check holds for every run, whatever the input is.
func (r result) check(t testing.TB, c Invocation) {
	t.Helper()
	answered := r.code == 0 || r.code == 3 || r.code == 4 || r.code == 5
	if answered != (r.stdout != "") || answered != (r.stderr == "") {
		t.Errorf("exit code %d with %q on standard output and %q on standard error", r.code, r.stdout, r.stderr)
	}
	if !answered && r.code != 1 && r.code != 2 {
		t.Errorf("there is no exit code %d", r.code)
	}
	for _, output := range []string{r.stdout, r.stderr} {
		if !c.OutputIsTerminal {
			checkText(t, output)
		}
	}
}

func checkText(t testing.TB, output string) {
	t.Helper()
	if !utf8.ValidString(output) {
		t.Errorf("not valid UTF-8: %q", output)
	}
	for _, r := range output {
		if r != '\n' && (unicode.In(r, unicode.C, unicode.Zl, unicode.Zp, unicode.Other_Default_Ignorable_Code_Point) || r == '\u2800') {
			t.Errorf("%U must not be printed: %q", r, output)
			break
		}
	}
	if strings.HasPrefix(output, "{\n") {
		return // the JSON is for programs, so its lines may be long
	}
	for line := range strings.Lines(output) {
		line = strings.TrimSuffix(line, "\n")
		if width := columns(line); width > 80 && !isCommandOrLink(line) {
			t.Errorf("%d columns: %q", width, line)
		}
	}
}

// columns counts by itself and not with the code that breaks the lines.
func columns(line string) int {
	width := 0
	for _, r := range line {
		width++
		if r > '~' {
			width++
		}
	}
	return width
}

// shownTools are all tools that the rules have.
var shownTools = []string{"aws", "gh", "docker", "git", "npm", "rm", "kubectl", "helm", "terraform", "gcloud", "bq", "az", "railway", "demo"}

var startOfCommandOrLink = regexp.MustCompile(`^((` + strings.Join(shownTools, "|") + `) |https://)`)

// labels stand before the rows of an answer, in the first ten columns.
var labels = []string{"", "check", "undo", "lost", "note", "tried", "source"}

// isCommandOrLink looks only at rows, because the first line of an answer may
// quote the input and go on in the next line.
func isCommandOrLink(line string) bool {
	return len(line) > 10 && slices.Contains(labels, strings.TrimSpace(line[:10])) && startOfCommandOrLink.MatchString(line[10:])
}

func TestWhichLinesAreCommandsOrLinks(t *testing.T) {
	for line, want := range map[string]bool{
		"  undo    git reflog":                  true,
		"          rm x":                        true,
		"          https://example.com/a":       true,
		"  lost    what rm removes":             false,
		`  "aws s3 rm s3://demo/a\x10..." is x`: false,
	} {
		if got := isCommandOrLink(line); got != want {
			t.Errorf("%q: got %t", line, got)
		}
	}
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	return line
}

func TestTheAnswerDecidesTheExitCode(t *testing.T) {
	for _, test := range []struct {
		command, first string
		code           int
	}{
		{archive, "YES no fixed end", 0},
		{kmsWeek, "UNTIL 7 days after you run it", 0},
		{"aws s3 rm s3://my-bucket/report.csv", "IF versioning was on for the bucket", 3},
		{"aws sqs purge-queue --queue-url https://sqs.example/orders", "NO the documentation says it cannot be undone", 4},
		{"docker volume rm pgdata", "NO way back is mentioned in the documentation", 4},
		{"foo destroy everything", `DON'T KNOW no rule for "foo destroy"`, 5},
		{archive + " --fast", `DON'T KNOW the option --fast is not in the rule for "gh repo archive"`, 5},
		{`rm -rf "$HOME"/*`, onlyChance, 4},
	} {
		r := call(test.command).runBoth(t)
		if r.code != test.code || firstLine(r.stdout) != test.first {
			t.Errorf("%s: got %d %q", test.command, r.code, firstLine(r.stdout))
		}
		if input := piped(test.command).run(t); input != r {
			t.Errorf("%s: through standard input it gives %+v", test.command, input)
		}
		if again := call(test.command).run(t); again != r {
			t.Errorf("%s: the second run gives %+v", test.command, again)
		}
	}
	for _, verdict := range []engine.Verdict{engine.Yes + 1, -1} {
		if code, ok := exitCode(verdict); ok || code != 1 {
			t.Errorf("%d: got %d, want 1", verdict, code)
		}
	}
}

func TestWrongUsage(t *testing.T) {
	long := strings.Repeat("x", 65536)
	for name, test := range map[string]struct {
		call Invocation
		want string
	}{
		"no command":                   {call(), "no command given\n" + usage},
		"an empty argument":            {call(""), "no command given\n" + usage},
		"white space":                  {call(" \t\r\n"), "no command given\n" + usage},
		"empty input":                  {piped(""), "no command given\n" + usage},
		"input of white space":         {piped("\n \n"), "no command given\n" + usage},
		"only --ran":                   {call("--ran", "2h"), "no command given\n" + usage},
		"no quotes":                    {call("aws", "s3", "rm", "s3://my-bucket/report.csv"), "the command came in as 4 arguments\n" + quoteTip},
		"no quotes, with an option":    {call("aws", "s3", "rm", "x", "--fast"), "the command came in as 5 arguments\n" + quoteTip},
		"no quotes, with --ran":        {call("gh", "repo", "--ran", "2h", "archive"), "the command came in as 3 arguments\n" + quoteTip},
		"an unknown option":            {call("--rna"), "unknown option --rna\n" + helpTip},
		"a shortened option":           {call(archive, "--jso"), "unknown option --jso\n" + helpTip},
		"a wrong option in front":      {call("--jsn", archive), "unknown option --jsn\n" + helpTip},
		"a wrong option after --ran":   {call(archive, "--ran", "-2h"), "--ran needs a value\n" + forms},
		"a wrong name for --ran":       {call(archive, "--rn", "2h"), "unknown option --rn\n" + helpTip},
		"the same in front":            {call("--rn", "2h", archive), "unknown option --rn\n" + helpTip},
		"a file after an option":       {call("rm", "-r", "a", "my file"), "the command came in as 4 arguments\n" + quoteTip},
		"only the file has a space":    {call("rm", "-rf", "my file"), "the command came in as 3 arguments\n" + quoteTip},
		"options of one word":          {call("ls", "--all"), "the command came in as 2 arguments\n" + quoteTip},
		"a file with a space":          {call("rm", "my file", "-f"), "the command came in as 3 arguments\n" + quoteTip},
		"a short option":               {call("-j"), "unknown option -j\n" + helpTip},
		"-h and more":                  {call("-h", archive), "-h works only by itself\n" + helpTip},
		"--ran twice":                  {call(archive, "--ran", "2h", "--ran=3h"), "--ran is given twice\n" + helpTip},
		"--ran at the end":             {call(archive, "--ran"), "--ran needs a value\n" + forms},
		"--ran without text":           {call(archive, "--ran="), "--ran needs a value\n" + forms},
		"--ran with an empty text":     {call(archive, "--ran", ""), "--ran needs a value\n" + forms},
		"--ran before an option":       {call(archive, "--ran", "--ran=2h"), "--ran needs a value\n" + forms},
		"--ran that cannot be read":    {call(archive, "--ran", "yesterday"), "cannot read --ran \"yesterday\"\n" + forms},
		"--ran in the future":          {call(archive, "--ran", "2027-01-01T00:00"), "--ran \"2027-01-01T00:00\" is in the future\n" + forms},
		"--help and more":              {call("--help", archive), "--help works only by itself\n" + helpTip},
		"--version and more":           {call(archive, "--ran", "2h", "--version"), "--version works only by itself\n" + helpTip},
		"--help twice":                 {call("--help", "--help"), "--help works only by itself\n" + helpTip},
		"an argument that is too long": {call(long + "x"), "the command is longer than 64 KiB\ngive one command at a time\n"},
		"input that is too long":       {piped(long + "x"), "the command is longer than 64 KiB\ngive one command at a time\n"},
		"control characters":           {call(archive, "--ran", "\x1b[2J\u202e"), "cannot read --ran \"\\x1b[2J\\u202e\"\n" + forms},
		"a long value":                 {call(archive, "--ran", long), "cannot read --ran \"" + long[:40] + "...\"\n" + forms},
		"a long option":                {call("--" + long), "unknown option --" + long[:38] + "...\n" + helpTip},
	} {
		t.Run(name, func(t *testing.T) {
			if r := test.call.runBoth(t); r.code != 2 || r.stderr != "takebacks: "+test.want {
				t.Errorf("got %d\n%s\nwant\ntakebacks: %s", r.code, r.stderr, test.want)
			}
		})
	}
}

func TestTheOptionForJSON(t *testing.T) {
	want := call(archive, "--json").run(t)
	if want.code != 0 || !strings.HasPrefix(want.stdout, "{\n  \"format\": 1,\n  \"answer\": \"YES\",\n") {
		t.Errorf("got %d %q", want.code, want.stdout)
	}
	inTerminal := call(archive, "--json")
	inTerminal.OutputIsTerminal = true
	for name, c := range map[string]Invocation{
		"before the command": call("--json", archive), "with standard input": piped(archive, "--json"),
		"with --ran": call(archive, "--ran", "2h", "--json"), "before --ran": call("--json", "--ran=2h", archive),
		"in a terminal": inTerminal, // without colour
	} {
		if got := c.run(t); got != want {
			t.Errorf("%s: got %d %q", name, got.code, got.stdout+got.stderr)
		}
	}
	for want, arguments := range map[string][]string{
		"--json is given twice":              {"--json", archive, "--json"},
		"--json takes no value":              {archive, "--json=yes"},
		"--ran needs a value":                {archive, "--ran", "--json"},
		"--help works only by itself":        {"--help", "--json"},
		"--version works only by itself":     {"--json", "--version"},
		"no command given":                   {"--json"},
		"unknown option --JSON":              {"--JSON", "--json"},
		"the command came in as 2 arguments": {"a", "--json", "b"},
		"cannot read --ran \"--json\"":       {archive, "--ran=--json"},
		"the command is longer than 64 KiB":  {strings.Repeat("x", 65537), "--json"},
		"--ran is given twice":               {archive, "--ran=1h", "--ran=2h", "--json", "--json"},
		"unknown option --json-please":       {"--json-please"},
	} {
		if r := call(arguments...).run(t); r.code != 2 || firstLine(r.stderr) != "takebacks: "+want {
			t.Errorf("%.80q: got %d %q, want %q", arguments, r.code, firstLine(r.stderr), want)
		}
	}
	for _, arguments := range [][]string{{"--json", archive, "--json"}, {archive, "--json="}} {
		if r := call(arguments...).run(t); !strings.HasSuffix(r.stderr, "\n"+helpTip) {
			t.Errorf("%q: got %q", arguments, r.stderr)
		}
	}
}

func TestOnlyTheFirstProblemIsReported(t *testing.T) {
	long := strings.Repeat("x", 65537)
	for _, test := range []struct {
		arguments []string
		want      string
	}{
		{[]string{"--rna", "--help", "--ran"}, "--help works only by itself"},
		{[]string{"--rna", "--ran"}, "unknown option --rna"},
		{[]string{"a", "b", "--rna", "--ran"}, "the command came in as 3 arguments"},
		{[]string{"a", "b", "--ran"}, "--ran needs a value"},
		{[]string{"a", "b", "--ran=1d", "--ran=2d"}, "--ran is given twice"},
		{[]string{"a", long, "--ran=x"}, "the command came in as 2 arguments"},
		{[]string{"", "--ran=x"}, "no command given"},
		{[]string{long, "--ran=x"}, "the command is longer than 64 KiB"},
	} {
		if r := call(test.arguments...).run(t); firstLine(r.stderr) != "takebacks: "+test.want {
			t.Errorf("%.40q: got %q", test.arguments, firstLine(r.stderr))
		}
	}
}

func TestTheLongestCommandThatIsAllowed(t *testing.T) {
	const start = "aws s3 rm s3://my-bucket/"
	command := start + strings.Repeat("k", 65536-len(start))
	for _, c := range []Invocation{call(command), piped(command)} {
		if r := c.run(t); r.code != 3 {
			t.Errorf("got %d", r.code)
		}
	}
}

// counting notes how much was read.
type counting struct {
	io.Reader
	read int
}

func (c *counting) Read(p []byte) (int, error) {
	n, err := c.Reader.Read(p)
	c.read += n
	return n, err
}

func TestStandardInputIsReadOnlyWhenItIsNeeded(t *testing.T) {
	endless := &counting{Reader: zeroes{}}
	c := call()
	c.StandardInput, c.InputIsTerminal = endless, false
	if r := c.run(t); r.code != 2 || endless.read != 65537 {
		t.Errorf("got %d after %d bytes", r.code, endless.read)
	}
	for _, arguments := range [][]string{{archive}, {"--help"}, {"--version"}, {"a", "b"}, {"--rna"}} {
		untouched := &counting{Reader: strings.NewReader("docker volume rm x")}
		c := call(arguments...)
		c.StandardInput, c.InputIsTerminal = untouched, false
		if c.run(t); untouched.read != 0 {
			t.Errorf("%q: standard input was read", arguments)
		}
	}
}

type zeroes struct{}

func (zeroes) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

func TestHelpAndVersion(t *testing.T) {
	const help = `takebacks: can this command be undone, how, and until when?

It reads the command as text. It never runs it.

usage: takebacks 'COMMAND' [--ran TIME] [--json]
       echo 'COMMAND' | takebacks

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

Use single quotes, so that your shell does not change the command first.

example:
  takebacks 'gh repo archive octo/demo'

Information from vendor documentation, not a guarantee.
Report a wrong or missing rule: https://github.com/kanywst/takebacks/issues
`
	for _, option := range []string{"--help", "-h"} {
		c := call(option)
		c.OutputIsTerminal = true
		if r := c.run(t); r.code != 0 || r.stdout != help {
			t.Errorf("%s: got %d\n%s", option, r.code, r.stdout)
		}
	}
	if r := call("--version").run(t); r.code != 0 || !regexp.MustCompile(`^takebacks (devel|\d+\.\d+\.\d+)\n$`).MatchString(r.stdout) {
		t.Errorf("got %d %q", r.code, r.stdout)
	}
	for _, option := range []string{"--help", "--version"} {
		if r := piped(option + "\n").run(t); r.code != 5 || firstLine(r.stdout) != `DON'T KNOW no rule for "`+option+`"` {
			t.Errorf("%s on standard input: got %d %q", option, r.code, firstLine(r.stdout))
		}
	}
	for build, want := range map[string]string{
		"v0.1.0": "0.1.0", "v1.22.3": "1.22.3", "v0.2.0-rc.1": "0.2.0-rc.1",
		"": "devel", "(devel)": "devel", "v0.1.0+dirty": "devel", "v": "devel",
		"v0.0.0-20261227031500-0123456789ab": "devel", "v0.1.1-0.20261227031500-0123456789ab+dirty": "devel",
		"v0.1.1-0.20261227031500-0123456789ab": "devel",
	} {
		if got := versionName(build); got != want {
			t.Errorf("%q: got %q, want %q", build, got, want)
		}
	}
}

func TestColourOnlyInATerminal(t *testing.T) {
	for _, command := range []string{archive, kmsWeek, "aws s3 rm s3://b/a", "docker volume rm x", "foo"} {
		plain := call(command).run(t).stdout
		c := call(command)
		c.OutputIsTerminal = true
		coloured := c.run(t).stdout
		word := regexp.MustCompile("^\x1b\\[1;3[123]m(YES|UNTIL|IF|NO|DON'T KNOW)\x1b\\[0m ")
		if !word.MatchString(coloured) || word.ReplaceAllString(coloured, "$1 ") != plain {
			t.Errorf("%s: got %q", command, firstLine(coloured))
		}
		for _, change := range []func(*Invocation){
			func(c *Invocation) { c.NoColor = "1" },
			func(c *Invocation) { c.TerminalKind = "dumb" },
			func(c *Invocation) { c.OutputIsTerminal = false },
		} {
			c := call(command)
			c.OutputIsTerminal = true
			change(&c)
			if got := c.run(t).stdout; got != plain {
				t.Errorf("%s: got %q", command, firstLine(got))
			}
		}
	}
	c := call("a", "b")
	c.OutputIsTerminal = true
	if r := c.run(t); strings.Contains(r.stderr, "\x1b") {
		t.Errorf("a message has colour: %q", r.stderr)
	}
}

const (
	ofTheSystem = "This is not an answer about your command. Treat it as DON'T KNOW.\n"
	notAnAnswer = ofTheSystem + "Report it: " + link + "\n"
)

func TestACrashIsAnInternalFailure(t *testing.T) {
	const secret = "prod-secret"
	broken := rules.Rule{
		CommandName: "demo delete", VendorTool: "demo",
		Things:   rules.ThingSource{TakenFrom: rules.Words, Min: 1, Patterns: []string{"<name>"}},
		Outcomes: []rules.Outcome{{AppliesWhen: []rules.Test{{}}}},
	}
	const here = `internal/cli/run_test\.go`
	// The same crash in both functions that write.
	writes := func(s *steps, write func(engine.Answer) string) {
		s.text = func(a engine.Answer, _ bool) string { return write(a) }
		s.json = write
	}
	for name, test := range map[string]struct {
		change func(*steps)
		want   string
	}{
		"in the rules": {
			func(s *steps) { s.rules = func() rules.Catalogue { panic("rules") } },
			"while deciding \\(" + here,
		},
		"in the engine": {
			func(s *steps) { s.rules = func() rules.Catalogue { return rules.New(broken) } },
			`while deciding \(internal/engine/decide\.go`,
		},
		"in the output": {
			func(s *steps) {
				s.ask = func(engine.Question, rules.Catalogue) engine.Answer {
					return engine.Answer{Results: []engine.ThingResult{{Verdict: engine.Yes, Reason: engine.NoRule}}}
				}
			},
			`while writing \(internal/present/firstline\.go`,
		},
		"with the text in the crash": {
			func(s *steps) {
				s.ask = func(q engine.Question, _ rules.Catalogue) engine.Answer { panic(q.CommandText) }
			},
			"while deciding \\(" + here,
		},
		"in the library": {
			func(s *steps) {
				writes(s, func(engine.Answer) string { return strings.Repeat("x", -1) })
			},
			"while writing \\(" + here,
		},
		"with an error of the runtime": {
			func(s *steps) {
				writes(s, func(a engine.Answer) string { return a.Results[len(secret)].Part })
			},
			"while writing \\(" + here,
		},
		"with a verdict that does not exist": {
			func(s *steps) {
				s.ask = func(engine.Question, rules.Catalogue) engine.Answer {
					return engine.Answer{Results: []engine.ThingResult{{Verdict: 99}}}
				}
				writes(s, func(engine.Answer) string { return "YES\n" })
			},
			`while writing \(internal/cli/run\.go`,
		},
	} {
		for _, arguments := range [][]string{{"demo delete " + secret}, {"demo delete " + secret, "--json"}} {
			t.Run(fmt.Sprintf("%s, %d arguments", name, len(arguments)), func(t *testing.T) {
				var stdout, stderr bytes.Buffer
				parts := shippedSteps()
				test.change(&parts)
				code := parts.run(call(arguments...), &stdout, &stderr)
				want := regexp.MustCompile(`^takebacks: internal error: ` + test.want + `:\d+\)\n` + regexp.QuoteMeta(notAnAnswer) + `$`)
				if code != 1 || stdout.Len() > 0 || !want.MatchString(stderr.String()) {
					t.Errorf("got %d, %q\n%s", code, stdout.String(), stderr.String())
				}
				if strings.Contains(stderr.String(), secret) {
					t.Error("the message repeats the command")
				}
			})
		}
	}
}

func TestInputThatCannotBeRead(t *testing.T) {
	c := call()
	c.InputIsTerminal = false
	if r := c.runBoth(t); r.code != 1 || r.stderr != "takebacks: failed while reading (it was read)\n"+ofTheSystem {
		t.Errorf("got %d\n%s", r.code, r.stderr)
	}
}

// halfWriter takes only a part and says nothing about it.
type halfWriter struct{}

func (halfWriter) Write(p []byte) (int, error) { return len(p) / 2, nil }

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("the disk is full") }

func TestAnOutputThatFails(t *testing.T) {
	for _, arguments := range [][]string{{archive}, {archive, "--json"}, {"foo"}, {"foo", "--json"}, {"--help"}, {"--version"}} {
		var stderr bytes.Buffer
		if code := Run(call(arguments...), brokenWriter{}, &stderr); code != 1 ||
			stderr.String() != "takebacks: failed while writing (the disk is full)\n"+ofTheSystem {
			t.Errorf("%q: got %d\n%s", arguments, code, stderr.String())
		}
		stderr.Reset()
		if code := Run(call(arguments...), halfWriter{}, &stderr); code != 1 || !strings.Contains(stderr.String(), "while writing (short write)") {
			t.Errorf("%q: got %d\n%s", arguments, code, stderr.String())
		}
		if code := Run(call(arguments...), brokenWriter{}, brokenWriter{}); code != 1 {
			t.Errorf("%q: got %d, want 1", arguments, code)
		}
	}
	if code := Run(call(), brokenWriter{}, brokenWriter{}); code != 2 {
		t.Errorf("wrong usage: got %d, want 2", code)
	}
}
