package present

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/kanywst/takebacks/internal/demo"
	"github.com/kanywst/takebacks/internal/engine"
	"github.com/kanywst/takebacks/internal/present/presenttest"
)

func askSecond(t *testing.T, command string, ran time.Duration) string {
	t.Helper()
	q := engine.Question{CommandText: command, Now: now, Zone: zone}
	if ran >= 0 {
		moment := now.Add(-ran)
		q.RanAt = &moment
	}
	return outputFor(t, command, engine.Ask(q, demo.Second()))
}

func TestFirstLinesOfOpenWordsAndHarderAnswers(t *testing.T) {
	const kms = "aws kms schedule-key-deletion "
	const window = kms + "--key-id 1234 --pending-window-in-days "
	for _, test := range []struct {
		command string
		ran     time.Duration
		want    string
	}{
		{window + "$DAYS", notRan, "UNTIL at least 7 days after you run it"},
		{window + "$DAYS", 2 * time.Hour, "UNTIL at least 2027-01-02 03:10 +09:00 (6 days 22 hours left)"},
		{window + "$DAYS", 8 * day, "DON'T KNOW it may be over, or last until 2027-01-17 05:10 +09:00 ($DAYS)"},
		{window + `"$DAYS"`, 8 * day, "DON'T KNOW it may be over, or last until 2027-01-17 05:10 +09:00 ($DAYS)"},
		{window + "$DAYS", 30 * day, "NO the time to undo it ended 2026-12-26 05:10 +09:00 (just now)"},
		{kms + `--pending-window-in-days 30 --key-id "$KEY"`, notRan, "UNTIL 30 days after you run it"},
		{kms + `--pending-window-in-days 30 --key-id "$KEY"`, 31 * day, "DON'T KNOW it may be over: the 30 days may have started later ($KEY)"},
		{kms + "--pending-window-in-days 30 --key-id $KEY", notRan, "DON'T KNOW $KEY has no quotes and could add options"},
		{kms + `--pending-window-in-days 30 --key-id "alias/$KEY"`, notRan, `DON'T KNOW "alias/$KEY" is not the kind of name this command needs`},
		{kms + "--key-id mrk-1234", notRan, "UNTIL at least 30 days after you run it"},
		{kms + "--key-id mrk-1234", 31 * day, "DON'T KNOW it may be over: the 30 days may have started later"},
		{"$CMD volume rm pgdata", notRan, "DON'T KNOW the command itself is in $CMD"},
		{"docker volume rm pgdata cache", notRan, "NO way back is mentioned in the documentation"},
		{`aws s3 rm "$URL"`, notRan, `DON'T KNOW "$URL" stands alone and could be an option`},
		{`aws s3 rm "$@"`, notRan, `DON'T KNOW "$@" can become several words and add options`},
		{"aws s3 rm pg*", notRan, "DON'T KNOW pg* is a wildcard and could add options"},
		{"aws s3 rm {a,b}", notRan, "DON'T KNOW {a,b} has braces and could add options"},
		{"aws --foo s3 rm s3://b/a", notRan, `DON'T KNOW the option --foo is not in any rule for "aws"`},
		{"aws s3 rm --foo s3://b/a", notRan, `DON'T KNOW the option --foo is not in the rule for "aws s3 rm"`},
		{"gh repo archive $REPO", notRan, "DON'T KNOW the answer depends on $REPO"},
		{"gh repo archive octo/demo $FLAGS", notRan, `DON'T KNOW "$FLAGS" is not expected after "gh repo archive octo/demo"`},
		{`gh repo archive octo/demo "$FLAGS"`, notRan, `DON'T KNOW "$FLAGS" is not expected after "gh repo archive octo/demo"`},

		{"demo delete setup/a", notRan, "IF point-in-time recovery was on, until 35 days after you run it"},
		{"demo delete setup/a", 2 * time.Hour, "IF point-in-time recovery was on, until 2027-01-30 03:10 +09:00 (34 days 22 hours left)"},
		{"demo delete today/a", notRan, "IF point-in-time recovery was on, until at least 7 days after you run it"},
		{"demo delete support/a", notRan, "IF the vendor's support can restore it, until 14 days after you run it"},
		{"demo delete cleanup/a", notRan, "IF the cleanup job has not removed it yet"},
		{"demo delete part/a", notRan, "IF you can do without its access list"},
		{"demo delete some/a", 400 * day, "DON'T KNOW it may be over: only the shortest period, 7 days, is known"},
		{"demo delete range/a", 8 * day, "DON'T KNOW it may be over, or last until 2027-01-17 05:10 +09:00"},
		{"demo delete unknown/a", notRan, `DON'T KNOW the rule does not cover "unknown/a"`},
		{`demo close a --mode "$MODE"`, notRan, "DON'T KNOW the answer depends on $MODE"},
		{"demo close a --mode $MODE", notRan, "DON'T KNOW $MODE has no quotes and could add options"},

		// The thing comes last when the results do not say the same.
		{"demo delete never/a unknown/b", notRan, "NO the documentation says it cannot be undone (never/a)"},
		{"demo delete month/b week/a", notRan, "UNTIL 7 days after you run it (week/a)"},
		{"demo delete never/a never/b never/c week/d", notRan, "NO the documentation says it cannot be undone (never/a, never/b and never/c)"},
		{"demo delete week/a week/b", notRan, "UNTIL 7 days after you run it"},
		{"demo delete some/a range/b", 8 * day, "DON'T KNOW it may be over: only the shortest period, 7 days, is known (some/a)"},
		{`demo delete fine/a "$X"`, notRan, `DON'T KNOW the answer depends on $X ("$X")`},
	} {
		askFor := ask
		if strings.HasPrefix(test.command, "demo") {
			askFor = askSecond
		}
		if got := presenttest.FirstLine(askFor(t, test.command, test.ran)); got != test.want {
			t.Errorf("%s after %v:\ngot  %s\nwant %s", test.command, test.ran, got, test.want)
		}
	}
}

func TestResultsThatDiffer(t *testing.T) {
	compare(t, askSecond(t, "demo delete month/b never/a", notRan), `
NO the documentation says it cannot be undone (never/a)

never/a:

  lost    the thing never/a
  source  it cannot be undone:
          "Things of the kind never cannot be recovered."
          https://example.com/demo/delete
          checked 2026-12-26

month/b: UNTIL 30 days after you run it

  undo    demo restore month/b
  tried   no
  source  it can be undone:
          "Things of the kind month can be restored for 30 days."
          https://example.com/demo/delete
          checked 2026-12-26

Already ran it? Add --ran 2h to see the time left.

Information from vendor documentation, not a guarantee.
`)
}

func TestThingsThatDifferOnlyInTheirNames(t *testing.T) {
	compare(t, askSecond(t, "demo delete setup/a setup/b", 2*time.Hour), `
IF point-in-time recovery was on, until 2027-01-30 03:10 +09:00 (34 days 22
  hours left)

  check   was it on at the time?
          demo describe setup/a
          demo describe setup/b
  undo    demo restore setup/a
          demo restore setup/b
  lost    the things setup/a and setup/b
  tried   no
  source  it can be undone if recovery was on:
          "With point-in-time recovery, things of the kind setup can be
          restored for 35 days."
          https://example.com/demo/delete
          checked 2026-12-26

          it can be undone:
          "With point-in-time recovery, things of the kind setup can be
          restored for 35 days."
          https://example.com/demo/delete
          checked 2026-12-26

          lost if recovery was off:
          "Without it, a deleted thing is gone."
          https://example.com/demo/delete
          checked 2026-12-26

Information from vendor documentation, not a guarantee.
`)
	before := askSecond(t, "demo delete setup/a setup/b", notRan)
	const want = `
  check   before you run it: is it on?
          demo describe setup/a
          demo describe setup/b
          already ran it: was it on at the time?
          demo describe setup/a
          demo describe setup/b
  undo  `
	if !strings.Contains(before, want) {
		t.Errorf("got\n%s", before)
	}
}

func TestAResultWithoutAnAnswerAmongOthers(t *testing.T) {
	got := askSecond(t, "demo delete never/a unknown/b other/c", notRan)
	const want = `
never/a:

  lost    the thing never/a
`
	const last = `
unknown/b and other/c: DON'T KNOW the rule does not cover "unknown/b"

  This does not mean it is safe. Check the documentation before you run it.
  Report a wrong rule: https://github.com/kanywst/takebacks/issues

Information from vendor documentation, not a guarantee.
`
	if !strings.Contains(got, want) || !strings.HasSuffix(got, last) {
		t.Errorf("got\n%s", got)
	}
}

// Two results can have the same first line and other rows.
func TestResultsWithTheSameFirstLineHaveNoBrackets(t *testing.T) {
	answer := engine.Answer{Results: []engine.ThingResult{
		{Verdict: engine.Yes, Reason: engine.NoFixedEnd, Things: []string{"a"}, Notes: []engine.Shown{{Text: "one"}}},
		{Verdict: engine.Yes, Reason: engine.NoFixedEnd, Things: []string{"b"}, Notes: []engine.Shown{{Text: "two"}}},
	}}
	compare(t, output(t, answer), `
YES no fixed end

a:

  note    one

b: YES no fixed end

  note    two
`)
	coloured := Answer(answer, true)
	if strings.Count(coloured, "\x1b[") != 2 || !strings.HasPrefix(coloured, "\x1b[1;32mYES\x1b[0m") {
		t.Errorf("only the first word has a colour: %q", coloured)
	}
}

func TestWhatMayBeOver(t *testing.T) {
	compare(t, askSecond(t, "demo delete today/a", 8*day), `
DON'T KNOW it may be over: only the shortest period, 7 days, is known

  undo    try it now, it may still work:
          demo restore today/a
  note    even then, only if point-in-time recovery was on
  tried   no
  source  it can be undone if recovery was on:
          "With point-in-time recovery, things of the kind today can be
          restored for at least 7 days."
          https://example.com/demo/delete
          checked 2026-12-26

          it can be undone:
          "With point-in-time recovery, things of the kind today can be
          restored for at least 7 days."
          https://example.com/demo/delete
          checked 2026-12-26

Information from vendor documentation, not a guarantee.
`)
}

func TestChecksThatNothingCanAnswer(t *testing.T) {
	for _, test := range []struct {
		command string
		ran     time.Duration
		want    string
	}{
		{"demo delete blind/a", notRan, "  check   nothing can show this in advance\n  undo"},
		{"demo delete blind/a", day, "  check   nothing can show this any more\n  undo"},
		{"demo delete usual/a", notRan, "  check   before you run it: is it on?\n          demo describe usual/a\n          already ran it: nothing can show this any more\n  undo"},
		{"demo delete today/a today/b", day, "  check   is it on now?\n          demo describe today/a\n          demo describe today/b\n" +
			"          this shows the setting now, not when the command ran\n  undo"},
		{"demo delete support/a support/b", day, "  undo    ask the support of Demo to restore it\n  tried"},
		{"demo delete cleanup/a cleanup/b", day, "  note    this shows when the cleanup job runs:\n          demo jobs\n  tried"},
	} {
		if got := askSecond(t, test.command, test.ran); !strings.Contains(got, test.want) {
			t.Errorf("%s: got\n%s\nwant\n%s", test.command, got, test.want)
		}
	}
}

func TestManyAndLongNames(t *testing.T) {
	long := strings.Repeat("v", 60)
	cut := long[:40] + "..."
	got := ask(t, "docker volume rm "+long+"1 pgdata "+long+"2", notRan)
	if want := " lost everything in the volumes " + cut + ", pgdata and " + cut + " source "; !strings.Contains(strings.Join(strings.Fields(got), " "), want) {
		t.Errorf("got\n%s", got)
	}
	got = askSecond(t, "demo delete never/"+long+" week/a", notRan)
	if want := "(never/" + long[:34] + "...)"; !strings.Contains(presenttest.FirstLine(got), want) {
		t.Errorf("got\n%s", got)
	}
	got = ask(t, `aws kms schedule-key-deletion --key-id 1 --pending-window-in-days "${`+long+`}"`, notRan)
	if want := "\n  note    ${" + long[:38] + "... is not known here. 7 days\n          is the shortest period AWS accepts.\n"; !strings.Contains(got, want) {
		t.Errorf("got\n%s", got)
	}
	// The check of every output looks at the width of all these lines.
	var names strings.Builder
	for i := range 700 {
		fmt.Fprintf(&names, " week/abcdefgh%d never/ijklmnop%d", i, i)
	}
	askSecond(t, "demo delete"+names.String()+" month/last", notRan)
}

func TestSignsThatAreHiddenInNames(t *testing.T) {
	got := askSecond(t, "demo delete 'never/\x1b[2J' week/a", notRan)
	if !strings.Contains(got, `(never/\x1b[2J)`) || !strings.Contains(got, "\nnever/\\x1b[2J:\n") {
		t.Errorf("got\n%s", got)
	}
}
