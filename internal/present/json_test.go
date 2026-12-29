package present

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kanywst/takebacks/internal/demo"
	"github.com/kanywst/takebacks/internal/engine"
	"github.com/kanywst/takebacks/internal/present/presenttest"
	"github.com/kanywst/takebacks/internal/rules"
)

// objectFor gives the JSON for a command, as a program reads it. The commands of
// demo are asked with the test rules.
func objectFor(t *testing.T, command string, ran time.Duration) presenttest.Object {
	t.Helper()
	return objectOf(t, command, answerFor(command, ran))
}

func answerFor(command string, ran time.Duration) engine.Answer {
	q := engine.Question{CommandText: command, Now: now, Zone: zone}
	if ran >= 0 {
		moment := now.Add(-ran)
		q.RanAt = &moment
	}
	catalogue := rules.Shipped()
	if strings.HasPrefix(command, "demo") {
		catalogue = demo.Second()
	}
	return engine.Ask(q, catalogue)
}

func objectOf(t *testing.T, command string, answer engine.Answer) presenttest.Object {
	t.Helper()
	outputFor(t, command, answer)
	object, err := presenttest.Read(JSON(answer))
	if err != nil {
		t.Fatalf("%s: %v", command, err)
	}
	return object
}

// The two examples of the contract, word by word.

const twoThings = `{
  "format": 1,
  "answer": "NO",
  "reason": "documented",
  "part": null,
  "first_line": "NO the documentation says it cannot be undone (never/a)",
  "results": [
    {
      "things": ["never/a"],
      "answer": "NO",
      "reason": "documented",
      "part": null,
      "condition": null,
      "period_seconds": null,
      "at_least": null,
      "until": null,
      "until_latest": null,
      "seconds_left": null,
      "check": null,
      "undo": null,
      "lost": ["the thing never/a"],
      "note": null,
      "tried": null,
      "tried_on": null,
      "tried_with": null,
      "sources": [
        {
          "claim": "it cannot be undone",
          "quote": "Things of the kind never cannot be recovered.",
          "page": "https://example.com/demo/delete",
          "checked": "2026-12-26"
        }
      ],
      "pages_read": null,
      "command_quotes": null,
      "unknown": []
    },
    {
      "things": ["month/b"],
      "answer": "UNTIL",
      "reason": "time-limit",
      "part": null,
      "condition": null,
      "period_seconds": 2592000,
      "at_least": false,
      "until": null,
      "until_latest": null,
      "seconds_left": null,
      "check": null,
      "undo": [
        {"text": null, "command": "demo restore month/b"}
      ],
      "lost": null,
      "note": null,
      "tried": "no",
      "tried_on": null,
      "tried_with": null,
      "sources": [
        {
          "claim": "it can be undone",
          "quote": "Things of the kind month can be restored for 30 days.",
          "page": "https://example.com/demo/delete",
          "checked": "2026-12-26"
        }
      ],
      "pages_read": null,
      "command_quotes": [
        {
          "command": "demo restore month/b",
          "supports": "command",
          "quote": "demo restore <thing>",
          "page": "https://example.com/demo/restore",
          "checked": "2026-12-26"
        }
      ],
      "unknown": ["until", "seconds_left"]
    }
  ],
  "report": null,
  "notice": "Information from vendor documentation, not a guarantee."
}`

// This one also shows how the lines are broken.
const notOnePlainCommand = `{
  "format": 1,
  "answer": "DON'T KNOW",
  "reason": "several-commands",
  "part": "&&",
  "first_line": "DON'T KNOW it has more than one command (&&)",
  "results": [
    {
      "things": [],
      "answer": "DON'T KNOW",
      "reason": "several-commands",
      "part": "&&",
      "condition": null,
      "period_seconds": null,
      "at_least": null,
      "until": null,
      "until_latest": null,
      "seconds_left": null,
      "check": null,
      "undo": null,
      "lost": null,
      "note": [
        {
          "text": "This does not mean it is safe. Check the documentation before you run it.",
          "command": null
        }
      ],
      "tried": null,
      "tried_on": null,
      "tried_with": null,
      "sources": null,
      "pages_read": null,
      "command_quotes": null,
      "unknown": [
        "condition",
        "period_seconds",
        "at_least",
        "until",
        "until_latest",
        "seconds_left",
        "check",
        "undo",
        "lost"
      ]
    }
  ],
  "report": null,
  "notice": null
}
`

func TestTheExamplesOfTheContract(t *testing.T) {
	compare(t, JSON(answerFor("aws s3 rm s3://my-bucket/a && echo done", notRan)), notOnePlainCommand)
	var got, want bytes.Buffer
	if err := json.Compact(&got, []byte(JSON(answerFor("demo delete never/a month/b", notRan)))); err != nil {
		t.Fatal(err)
	}
	if err := json.Compact(&want, []byte(twoThings)); err != nil {
		t.Fatal(err)
	}
	compare(t, got.String(), want.String())
}

func show[T any](value *T) any {
	if value == nil {
		return "null"
	}
	return *value
}

// These are the rows of "Known, Unknown and Not Applicable", and one more for a
// period that may start later. Now is 2026-12-26 05:10 +09:00.
func TestLimitsInTheJSON(t *testing.T) {
	const kms = "aws kms schedule-key-deletion --key-id "
	always := []string{}
	for _, test := range []struct {
		command                               string
		ran                                   time.Duration
		seconds, atLeast, until, latest, left any
		unknown                               []string
	}{
		{"demo delete week/a", notRan, int64(604800), false, "null", "null", "null", []string{"until", "seconds_left"}},
		{"demo delete some/a", notRan, int64(604800), true, "null", "null", "null", []string{"until", "seconds_left"}},
		{"demo delete setup/a", notRan, int64(3024000), false, "null", "null", "null", []string{"until", "seconds_left"}},
		{"demo delete week/a", 2 * time.Hour, int64(604800), false, "2027-01-02T03:10:00+09:00", "null", int64(597600), always},
		{"demo delete range/a", 2 * time.Hour, int64(604800), true, "2027-01-02T03:10:00+09:00", "null", int64(597600), always},
		{"demo delete later/a", 2 * time.Hour, int64(604800), true, "2027-01-02T03:10:00+09:00", "null", int64(597600), always},
		{"demo delete week/a", 7*day - 1, int64(604800), false, "2026-12-26T05:10:00+09:00", "null", int64(0), always},
		{"demo delete week/a", 8 * day, int64(604800), false, "2026-12-25T05:10:00+09:00", "null", int64(0), always},
		{"demo delete setup/a", 35 * day, int64(3024000), false, "2026-12-26T05:10:00+09:00", "null", int64(0), always},
		{"demo delete range/a", 8 * day, int64(604800), true, "2026-12-25T05:10:00+09:00", "2027-01-17T05:10:00+09:00", "null", []string{"seconds_left"}},
		{"demo delete some/a", 8 * day, int64(604800), true, "2026-12-25T05:10:00+09:00", "null", "null", []string{"until_latest", "seconds_left"}},
		{"demo delete later/a", 8 * day, int64(604800), true, "2026-12-25T05:10:00+09:00", "null", "null", []string{"until_latest", "seconds_left"}},
		// When even the longest one is over, the limit is that one.
		{kms + "1 --pending-window-in-days $DAYS", 32 * day, int64(2678400), false, "2026-12-25T05:10:00+09:00", "null", int64(0), always},
		{"demo delete fine/a", 2 * time.Hour, "null", "null", "null", "null", "null", always},
		{"demo delete never/a", 2 * time.Hour, "null", "null", "null", "null", "null", always},
		{"demo delete blind/a", 2 * time.Hour, "null", "null", "null", "null", "null", always},
		{"demo delete unknown/a", notRan, "null", "null", "null", "null", "null", []string{
			"condition", "period_seconds", "at_least", "until", "until_latest", "seconds_left", "check", "undo", "lost",
		}},
	} {
		r := objectFor(t, test.command, test.ran).Results[0]
		got := []any{show(r.PeriodSeconds), show(r.AtLeast), show(r.Until), show(r.UntilLatest), show(r.SecondsLeft)}
		want := []any{test.seconds, test.atLeast, test.until, test.latest, test.left}
		if !slices.Equal(got, want) || !slices.Equal(r.Unknown, test.unknown) || r.Unknown == nil {
			t.Errorf("%s after %v:\ngot  %v %q\nwant %v %q", test.command, test.ran, got, r.Unknown, want, test.unknown)
		}
	}
}

func TestMomentsInTheJSONNeverPromiseMore(t *testing.T) {
	ran := time.Date(2026, time.December, 26, 5, 0, 0, 999, time.UTC)
	q := engine.Question{CommandText: "demo delete week/a", RanAt: &ran, Now: ran.Add(1500 * time.Millisecond), Zone: time.UTC}
	r := objectOf(t, q.CommandText, engine.Ask(q, demo.Second())).Results[0]
	if got := show(r.Until); got != "2027-01-02T05:00:00+00:00" {
		t.Errorf("until: got %v", got)
	}
	if got := show(r.SecondsLeft); got != int64(604798) {
		t.Errorf("seconds_left: got %v", got)
	}
}

func TestThePartIsShownAsTyped(t *testing.T) {
	for command, want := range map[string]any{
		`demo close a --mode "$MODE"`:            `"$MODE"`,
		"demo delete week/a":                     "null",
		"docker volume rm":                       "null", // it is missing, so nothing was typed
		`docker volume rm ""`:                    "",
		`""`:                                     "",
		"foo " + strings.Repeat("x", 100) + " y": "foo " + strings.Repeat("x", 100),
		"docker volume rm '\x1b[2J/'":            "\x1b[2J/",
		"docker volume rm '\xff/'":               "\ufffd/",
	} {
		object := objectFor(t, command, notRan)
		if got := show(object.Part); got != want {
			t.Errorf("%q: got %q, want %q", command, got, want)
		}
	}
}

func TestSignsThatAreHiddenInTheJSON(t *testing.T) {
	const hidden = "never/<&>\u202e\u200b\x7f\u0085\U000e0001é😀"
	content := JSON(answerFor("demo delete '"+hidden+"'", notRan))
	const want = `"never/<&>\u202e\u200b\u007f\u0085\udb40\udc01é😀"`
	if !strings.Contains(content, want) {
		t.Errorf("got\n%s", content)
	}
	if got := objectFor(t, "demo delete '"+hidden+"'", notRan).Results[0].Things; !slices.Equal(got, []string{hidden}) {
		t.Errorf("got %q", got)
	}
}

func lineOf(text, command string) presenttest.Line {
	line := presenttest.Line{}
	if text != "" {
		line.Text = &text
	}
	if command != "" {
		line.Command = &command
	}
	return line
}

func sameLines(a, b []presenttest.Line) bool {
	return slices.EqualFunc(a, b, func(x, y presenttest.Line) bool {
		return show(x.Text) == show(y.Text) && show(x.Command) == show(y.Command)
	})
}

func TestChecksInTheJSON(t *testing.T) {
	check := func(text, command string, now bool) presenttest.CheckLine {
		return presenttest.CheckLine{Text: text, Command: lineOf("", command).Command, ShowsOnlyNow: now}
	}
	same := func(a, b []presenttest.CheckLine) bool {
		return (a == nil) == (b == nil) && slices.EqualFunc(a, b, func(x, y presenttest.CheckLine) bool {
			return x.Text == y.Text && show(x.Command) == show(y.Command) && x.ShowsOnlyNow == y.ShowsOnlyNow
		})
	}
	for _, test := range []struct {
		command       string
		ran           time.Duration
		before, after []presenttest.CheckLine
	}{
		{
			"demo delete today/a today/b", notRan,
			[]presenttest.CheckLine{check("is it on?", "demo describe today/a", false), check("is it on?", "demo describe today/b", false)},
			[]presenttest.CheckLine{check("is it on now?", "demo describe today/a", true), check("is it on now?", "demo describe today/b", true)},
		},
		{"demo delete setup/a", time.Hour, nil, []presenttest.CheckLine{check("was it on at the time?", "demo describe setup/a", false)}},
		{"demo delete blind/a", notRan, []presenttest.CheckLine{check("nothing can show this in advance", "", false)}, nil},
	} {
		got := objectFor(t, test.command, test.ran).Results[0].Check
		if got == nil || !same(got.Before, test.before) || !same(got.After, test.after) {
			t.Errorf("%s: got %+v", test.command, got)
		}
	}
	for _, command := range []string{"demo delete part/a", "demo delete week/a", "demo delete never/a"} {
		if got := objectFor(t, command, notRan).Results[0].Check; got != nil {
			t.Errorf("%s: got %+v", command, got)
		}
	}
}

func TestStepsNotesAndSourcesInTheJSON(t *testing.T) {
	r := objectFor(t, "demo delete support/a", notRan).Results[0]
	if !sameLines(r.Undo, []presenttest.Line{lineOf("ask the support of Demo to restore it", "")}) ||
		!slices.ContainsFunc(r.Sources, func(s struct {
			Claim   string `json:"claim"`
			Quote   string `json:"quote"`
			Page    string `json:"page"`
			Checked string `json:"checked"`
		}) bool {
			return s.Claim == "how to ask"
		}) {
		t.Errorf("a step by hand: got %+v", r)
	}
	if got := show(r.Condition); got != "the vendor's support can restore it" {
		t.Errorf("condition: got %v", got)
	}
	r = objectFor(t, "demo delete cleanup/a", notRan).Results[0]
	if !sameLines(r.Note, []presenttest.Line{lineOf("this shows when the cleanup job runs:", "demo jobs")}) {
		t.Errorf("a note with a command: got %+v", r.Note)
	}
	r = objectFor(t, "demo delete today/a", 8*day).Results[0]
	if r.Condition != nil || !sameLines(r.Undo, []presenttest.Line{lineOf("", "demo restore today/a")}) ||
		!sameLines(r.Note, []presenttest.Line{lineOf("even then, only if point-in-time recovery was on", "")}) {
		t.Errorf("what may be over: got %+v", r)
	}
	r = objectFor(t, "docker volume rm pgdata", notRan).Results[0]
	if len(r.PagesRead) != 2 || r.PagesRead[0].Page != "https://docs.docker.com/reference/cli/docker/volume/rm/" ||
		r.PagesRead[0].Read != "2026-12-27" || r.Tried != nil {
		t.Errorf("pages read: got %+v", r)
	}
	r = objectFor(t, "aws s3 rm s3://b/a", notRan).Results[0]
	supports := map[string]bool{}
	for _, quote := range r.CommandQuotes {
		supports[quote.Supports] = true
	}
	if !supports["command"] || !supports["output"] || len(supports) != 2 || show(r.Tried) != "not-on-a-real-account" {
		t.Errorf("command quotes: got %+v", r.CommandQuotes)
	}
}

func TestTriedInTheJSON(t *testing.T) {
	answer := answerFor("demo delete week/a", notRan)
	answer.Results[0].Tried = &rules.Tried{
		State: rules.TriedYes, On: rules.Date{Year: 2026, Month: time.December, Day: 26}, With: "demo 1.2",
	}
	r := objectOf(t, "demo delete week/a", answer).Results[0]
	if show(r.Tried) != "yes" || show(r.TriedOn) != "2026-12-26" || show(r.TriedWith) != "demo 1.2" {
		t.Errorf("got %v on %v with %v", show(r.Tried), show(r.TriedOn), show(r.TriedWith))
	}
}

// reasonCommands has one command for each value of the contract, with the part
// that it names.
var reasonCommands = []struct {
	reason, command string
	ran             time.Duration
	answer          string
	part            any
	isReported      bool
}{
	{"no-fixed-end", "gh repo archive octo/demo", notRan, "YES", "null", false},
	{"time-limit", kmsWeek, notRan, "UNTIL", "null", false},
	{"depends-on-setup", "aws s3 rm s3://b/a", notRan, "IF", "null", false},
	{"depends-on-someone-else", "demo delete support/a", notRan, "IF", "null", false},
	{"can-end-early", "demo delete cleanup/a", notRan, "IF", "null", false},
	{"part-is-lost", "demo delete part/a", notRan, "IF", "null", false},
	{"documented", "aws sqs purge-queue --queue-url https://sqs.example/orders", notRan, "NO", "null", false},
	{"not-mentioned", "docker volume rm pgdata", notRan, "NO", "null", false},
	{"only-a-chance", "demo delete chance/a", notRan, "NO", "null", false},
	{"time-over", kmsWeek, 8 * day, "NO", "null", false},
	{"no-rule", "foo destroy", notRan, "DON'T KNOW", "foo destroy", true},
	{"unknown-option", "aws s3 rm s3://b/a --fast", notRan, "DON'T KNOW", "--fast", true},
	{"unexpected-word", "gh repo archive octo/demo now", notRan, "DON'T KNOW", "now", true},
	{"place-option", "aws s3 rm s3://b/a --endpoint-url x", notRan, "DON'T KNOW", "--endpoint-url", true},
	{"case-not-covered", "demo delete unknown/a", notRan, "DON'T KNOW", "unknown/a", true},
	{"variable-decides", "demo close a --mode \"$MODE\"", notRan, "DON'T KNOW", `"$MODE"`, false},
	{"repeated-option", "aws kms schedule-key-deletion --key-id 1 --key-id 2", notRan, "DON'T KNOW", "--key-id", false},
	{"incomplete", "aws kms schedule-key-deletion --key-id", notRan, "DON'T KNOW", "--key-id", false},
	{"value-not-accepted", "aws kms schedule-key-deletion --pending-window-in-days 5", notRan, "DON'T KNOW", "5", false},
	{"unquoted-variable", "aws kms schedule-key-deletion --key-id $KEY", notRan, "DON'T KNOW", "$KEY", false},
	{"list-variable", `aws kms schedule-key-deletion --key-id "$@"`, notRan, "DON'T KNOW", `"$@"`, false},
	{"wildcard", "aws kms schedule-key-deletion --key-id pg*", notRan, "DON'T KNOW", "pg*", false},
	{"braces", "aws kms schedule-key-deletion --key-id {a,b}", notRan, "DON'T KNOW", "{a,b}", false},
	{"variable-as-option", `demo drop "$NAME"`, notRan, "DON'T KNOW", `"$NAME"`, false},
	{"command-in-variable", "$CMD volume rm pgdata", notRan, "DON'T KNOW", "$CMD", false},
	{"several-commands", "a && b", notRan, "DON'T KNOW", "&&", false},
	{"pipe", "a | b", notRan, "DON'T KNOW", "|", false},
	{"redirect", "a > b", notRan, "DON'T KNOW", ">", false},
	{"loop", "for a in b", notRan, "DON'T KNOW", "for", false},
	{"background-job", "a &", notRan, "DON'T KNOW", "&", false},
	{"command-substitution", "a $(b)", notRan, "DON'T KNOW", "$(", false},
	{"assignment-before", "AWS_PROFILE=prod aws s3 rm s3://b/a", notRan, "DON'T KNOW", "AWS_PROFILE", false},
	{"unclosed-quote", "a 'b", notRan, "DON'T KNOW", "'", false},
	{"other-shell-syntax", "if a", notRan, "DON'T KNOW", "if", false},
	{"other-program", "/tmp/rm x", notRan, "DON'T KNOW", "/tmp/rm", false},
	{"sudo-other-account", "sudo aws s3 rm s3://b/a", notRan, "DON'T KNOW", "sudo", false},
	{"sudo-option", "sudo -u other docker volume rm pgdata", notRan, "DON'T KNOW", "-u", false},
	{"sudo-twice", "sudo sudo docker volume rm pgdata", notRan, "DON'T KNOW", "sudo", false},
	{"may-be-over", "aws kms schedule-key-deletion --key-id 1 --pending-window-in-days $DAYS", 8 * day, "DON'T KNOW", "$DAYS", false},
}

func TestEveryReasonOfTheContract(t *testing.T) {
	var reasons []string
	for _, test := range reasonCommands {
		reasons = append(reasons, test.reason)
		object := objectFor(t, test.command, test.ran)
		if object.Reason != test.reason || object.Answer != test.answer || show(object.Part) != test.part || (object.Report != nil) != test.isReported {
			t.Errorf("%s:\ngot  %s %s %v %v\nwant %s %s %v %v", test.command,
				object.Answer, object.Reason, show(object.Part), object.Report != nil, test.answer, test.reason, test.part, test.isReported)
		}
		if object.Report != nil && *object.Report != "https://github.com/kanywst/takebacks/issues" {
			t.Errorf("%s: got the link %s", test.command, *object.Report)
		}
	}
	slices.Sort(reasons)
	inCode := slices.Concat(valuesOf(t, "../engine/answer.go", "Reason"), valuesOf(t, "../shell/command.go", "UnreadableKind"))
	slices.Sort(inCode)
	if inCode = slices.Compact(inCode); !slices.Equal(reasons, inCode) {
		t.Errorf("the contract has\n%q\nand the code has\n%q", reasons, inCode)
	}
}

// valuesOf reads the constants of a type from the code, so a new one cannot be
// forgotten here.
func valuesOf(t *testing.T, path, name string) []string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	var values []string
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.ValueSpec)
		if !ok {
			return true
		}
		if of, ok := spec.Type.(*ast.Ident); !ok || of.Name != name {
			return false
		}
		for _, value := range spec.Values {
			text, err := strconv.Unquote(value.(*ast.BasicLit).Value)
			if err != nil {
				t.Fatal(err)
			}
			values = append(values, text)
		}
		return false
	})
	return values
}

// A report is asked for as soon as one of the results may be wrong.
func TestTheReportIsAboutTheWholeOutput(t *testing.T) {
	object := objectFor(t, "demo delete never/a unknown/b", notRan)
	if object.Report == nil || object.Notice == nil || object.Part != nil || show(object.Results[1].Part) != "unknown/b" {
		t.Errorf("got %+v", object)
	}
}
