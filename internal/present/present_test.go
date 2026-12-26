package present

import (
	"strings"
	"testing"
	"time"

	"github.com/kanywst/takebacks/internal/engine"
	"github.com/kanywst/takebacks/internal/rules"
)

func firstLine(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	return line
}

func TestFirstLinesOfDontKnow(t *testing.T) {
	const kms = "aws kms schedule-key-deletion "
	for command, want := range map[string]string{
		"foo destroy":                            `no rule for "foo destroy"`,
		"--help":                                 `no rule for "--help"`,
		"aws s3 rm s3://b/a --fast":              `the option --fast is not in the rule for "aws s3 rm"`,
		"gh repo archive octo/demo now":          `"now" is not expected after "gh repo archive octo/demo"`,
		"aws s3 rm s3://b/a --endpoint-url x":    `--endpoint-url may lead to another place`,
		kms + "--key-id mrk-1234":                `the rule does not cover "mrk-1234"`,
		kms + "--key-id 1 --key-id 2":            `--key-id is given twice`,
		kms + "--key-id":                         `--key-id has no value`,
		kms:                                      `the command needs --key-id`,
		"docker volume rm":                       `the command names no volume`,
		kms + "--pending-window-in-days 5":       `"5" is not a value that --pending-window-in-days accepts`,
		"aws s3 rm s3://my-bucket":               `"s3://my-bucket" is not the kind of name this command needs`,
		"$CMD x":                                 `the command itself is in $CMD`,
		"a && b":                                 `it has more than one command (&&)`,
		"a; b":                                   `it has more than one command (;)`,
		"a\nb":                                   `it has more than one command (a line break)`,
		"a | b":                                  `it has a pipe (|)`,
		"a > b":                                  `it has a redirect (>)`,
		"for a in b":                             `it has a loop (for)`,
		"a &":                                    `it runs in the background (&)`,
		"a $(b)":                                 `it has a command inside the command ($( ))`,
		"a `b`":                                  "it has a command inside the command (` `)",
		"AWS_PROFILE=prod aws s3 rm s3://b/a":    `it sets AWS_PROFILE before the command`,
		"a 'b":                                   `a quote is not closed`,
		"if a":                                   `it is not one plain command (if)`,
		"/tmp/rm -rf build":                      `"/tmp/rm" may be another program than rm`,
		"sudo aws s3 rm s3://b/a":                `sudo may make aws act on another account`,
		"sudo -u other docker volume rm pgdata":  `sudo is given with "-u"`,
		"sudo sudo docker volume rm pgdata":      `sudo is given twice`,
		kms + `--pending-window-in-days $DAYS`:   `this version cannot judge "$DAYS" yet`,
		kms + `--pending-window-in-days "$DAYS"`: `this version cannot judge "$DAYS" yet`,
		"aws s3 rm 's3://x;reboot/a'":            `this version cannot judge "s3://x;reboot/a" yet`,
		"docker volume rm pgdata cache":          `this version cannot judge "cache" yet`,
		"aws --region eu-west-1 s3 rm s3://b/a":  `this version cannot judge "--region" yet`,
		"docker volume rm '\x1b[2J'":             `this version cannot judge "\x1b[2J" yet`,
		"foo\u202e \xff":                         `no rule for "foo\u202e \xff"`,
		"/tmp/ x":                                `"/tmp/" may be another program`,
		"docker volume rm " + "'x y'":            `this version cannot judge "x y" yet`,
		strings.Repeat("=", 41) + " x":           `no rule for "` + strings.Repeat("=", 40) + `..."`,
	} {
		if got := firstLine(ask(t, command, notRan)); got != "DON'T KNOW "+want {
			t.Errorf("%q: got\n%s, want\nDON'T KNOW %s", command, got, want)
		}
	}
}

func TestReportsAreAskedForOnlyWhenARuleMayBeAtFault(t *testing.T) {
	for command, want := range map[string]string{
		"foo destroy":                                     "Report a missing rule: ",
		"aws s3 rm s3://b/a --fast":                       "Report a wrong rule: ",
		"gh repo archive octo/demo now":                   "Report a wrong rule: ",
		"aws s3 rm s3://b/a --endpoint-url x":             "Report a wrong rule: ",
		"aws kms schedule-key-deletion --key-id mrk-1234": "Report a wrong rule: ",
		"docker volume rm $X":                             "",
		"docker volume rm":                                "",
		"a | b":                                           "",
		"/tmp/rm x":                                       "",
	} {
		text := ask(t, command, notRan)
		if !strings.Contains(text, "  This does not mean it is safe. Check the documentation before you run it.\n") {
			t.Errorf("%q: it does not say that it is not safe", command)
		}
		if want == "" && strings.Contains(text, "Report") || !strings.Contains(text, want) {
			t.Errorf("%q: got\n%s", command, text)
		}
		if strings.Contains(text, "guarantee") {
			t.Errorf("%q: there is no source, so there is no notice", command)
		}
	}
}

func limited(verdict engine.Verdict, reason engine.Reason, period time.Duration, left time.Duration) engine.Answer {
	end := now.Add(left)
	return engine.Answer{RanGiven: true, Results: []engine.ThingResult{{
		Verdict: verdict, Reason: reason, Limit: &engine.Limit{Period: period, End: &end, Left: &left},
	}}}
}

func TestTimesNeverPromiseMore(t *testing.T) {
	const day = 24 * time.Hour
	for left, want := range map[time.Duration]string{
		6*day + 22*time.Hour + 30*time.Minute: "(6 days 22 hours left)",
		6*day + 59*time.Minute:                "(6 days left)",
		day:                                   "(1 day left)",
		day + time.Hour:                       "(1 day 1 hour left)",
		day - 1:                               "(23 hours 59 minutes left)",
		35 * time.Minute:                      "(35 minutes left)",
		2*time.Minute - 1:                     "(1 minute left)",
		time.Minute - 1:                       "(less than 1 minute left)",
		1:                                     "(less than 1 minute left)",
	} {
		if got := firstLine(output(t, limited(engine.Until, engine.TimeLimit, day, left))); !strings.HasSuffix(got, want) {
			t.Errorf("%v: got %q, want %q", left, got, want)
		}
	}
	for ended, want := range map[time.Duration]string{
		0:                           "(just now)",
		time.Minute - 1:             "(just now)",
		time.Minute:                 "(1 minute ago)",
		day + 5*time.Hour:           "(1 day 5 hours ago)",
		400*day + 59*time.Minute:    "(400 days ago)",
		2*time.Hour + 1*time.Second: "(2 hours ago)",
	} {
		if got := firstLine(output(t, limited(engine.No, engine.TimeOver, day, -ended))); !strings.HasSuffix(got, want) {
			t.Errorf("%v: got %q, want %q", ended, got, want)
		}
	}
	// The end is cut to the minute and never rounded up.
	got := firstLine(output(t, limited(engine.Until, engine.TimeLimit, day, 59*time.Second)))
	if got != "UNTIL 2026-12-26 05:10 +09:00 (less than 1 minute left)" {
		t.Errorf("got %q", got)
	}
}

func TestPeriods(t *testing.T) {
	for period, want := range map[time.Duration]string{
		7 * 24 * time.Hour: "7 days", 24 * time.Hour: "1 day", 48 * time.Hour: "2 days", 36 * time.Hour: "36 hours",
		time.Hour: "1 hour", 90 * time.Minute: "90 minutes", time.Minute: "1 minute",
	} {
		answer := engine.Answer{Results: []engine.ThingResult{{Verdict: engine.Until, Reason: engine.TimeLimit, Limit: &engine.Limit{Period: period}}}}
		text := output(t, answer)
		if got := firstLine(text); got != "UNTIL "+want+" after you run it" {
			t.Errorf("%v: got %q", period, got)
		}
		if !strings.Contains(text, "\n\nAlready ran it? Add --ran 2h to see the time left.\n") {
			t.Errorf("%v: got %q", period, text)
		}
	}
}

func TestConditionsWithALimit(t *testing.T) {
	setup := engine.ThingResult{Verdict: engine.If, Reason: engine.DependsOnSetup, Condition: "point-in-time recovery was on"}
	setup.Limit = &engine.Limit{Period: 35 * 24 * time.Hour}
	got := output(t, engine.Answer{Results: []engine.ThingResult{setup}})
	compare(t, got, `
IF point-in-time recovery was on, until 35 days after you run it

Already ran it? Add --ran 2h to see the time left.
`)
	left := 35*24*time.Hour - 2*time.Hour
	end := now.Add(left)
	setup.Limit.End, setup.Limit.Left = &end, &left
	// 87 columns, so it goes on in the next line.
	compare(t, output(t, engine.Answer{RanGiven: true, Results: []engine.ThingResult{setup}}), `
IF point-in-time recovery was on, until 2027-01-30 03:10 +09:00 (34 days 22
  hours left)
`)
	support := engine.ThingResult{Verdict: engine.If, Reason: engine.DependsOnSomeoneElse, Condition: "the vendor's support can restore it"}
	support.Limit = &engine.Limit{Period: 14 * 24 * time.Hour}
	want := "IF the vendor's support can restore it, until 14 days after you run it"
	if got := firstLine(output(t, engine.Answer{Results: []engine.ThingResult{support}})); got != want {
		t.Errorf("got %q", got)
	}
}

func TestLongFirstLinesGoOnBelow(t *testing.T) {
	got := ask(t, "aws kms schedule-key-deletion --key 1234", notRan)
	if !strings.HasPrefix(got, "DON'T KNOW the option --key is not in the rule for \"aws kms\n  schedule-key-deletion\"\n\n") {
		t.Errorf("got\n%s", got)
	}
	long := strings.Repeat("x", 100)
	got = ask(t, "gh repo archive "+long+" "+long, notRan)
	want := "DON'T KNOW \"" + long[:40] + "...\" is not expected after\n  \"gh repo archive " + long[:24] + "...\"\n\n"
	if !strings.HasPrefix(got, want) {
		t.Errorf("got\n%s", got)
	}
}

func TestChecksThatShowNothingOrOnlyToday(t *testing.T) {
	result := engine.ThingResult{Verdict: engine.If, Reason: engine.CanEndEarly, Condition: "the cleanup job has not removed it yet"}
	result.Checks = []engine.Shown{
		{Text: "nothing can show this in advance", Moment: rules.BeforeRun},
		{Text: "is the job on?", Command: "demo jobs", Moment: rules.AfterRun, ShowsOnlyNow: true},
	}
	result.Notes = []engine.Shown{{Text: "the cleanup job:", Command: "demo jobs --list"}, {Text: "one more"}}
	compare(t, output(t, engine.Answer{Results: []engine.ThingResult{result}}), `
IF the cleanup job has not removed it yet

  check   before you run it: nothing can show this in advance
          already ran it: is the job on?
          demo jobs
          this shows the setting now, not when the command ran
  note    the cleanup job:
          demo jobs --list
          one more
`)
	result.Checks = []engine.Shown{{Text: "nothing can show this any more", Moment: rules.AfterRun}}
	result.Notes = nil
	compare(t, output(t, engine.Answer{RanGiven: true, Results: []engine.ThingResult{result}}), `
IF the cleanup job has not removed it yet

  check   nothing can show this any more
`)
}

func TestTriedSaysWhatWasDone(t *testing.T) {
	for want, tried := range map[string]rules.Tried{
		"yes, on 2026-12-26 with git 2.52.0": {
			State: rules.TriedYes, On: rules.Date{Year: 2026, Month: time.December, Day: 26}, With: "git 2.52.0",
		},
		"no":                        {State: rules.TriedNo},
		"no, not on a real account": {State: rules.NotOnARealAccount},
	} {
		compare(t, output(t, engine.Answer{Results: []engine.ThingResult{{
			Verdict: engine.Yes, Reason: engine.NoFixedEnd, Tried: &tried,
			UndoSteps: []engine.Shown{{Command: "demo restore a"}, {Text: "confirm it on the settings page"}},
		}}}), `
YES no fixed end

  undo    demo restore a
          confirm it on the settings page
  tried   `+want+`

Information from vendor documentation, not a guarantee.
`)
	}
}

func TestOnlyAChance(t *testing.T) {
	answer := engine.Answer{Results: []engine.ThingResult{{Verdict: engine.No, Reason: engine.OnlyAChance}}}
	compare(t, output(t, answer), "NO dependable way back, only a chance to recover some of it\n")
}

func TestLongNamesAreCutInTheTextButNotInCommands(t *testing.T) {
	key := "backups/" + strings.Repeat("a-long-name/", 20) + "report.csv"
	text := ask(t, "aws s3 rm s3://my-bucket/"+key, notRan)
	if !strings.Contains(text, "--key "+key+" --version-id") || !strings.Contains(text, "--prefix "+key+"\n") {
		t.Errorf("a command was cut:\n%s", text)
	}
	arn := "arn:aws:kms:eu-west-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab"
	text = ask(t, "aws kms schedule-key-deletion --key-id "+arn, notRan)
	if !strings.Contains(text, "  undo    aws kms cancel-key-deletion --key-id "+arn+"\n") {
		t.Errorf("a command was cut:\n%s", text)
	}
	volume := strings.Repeat("v", 41)
	text = ask(t, "docker volume rm "+volume, notRan)
	if !strings.Contains(text, "  lost    everything in the volume "+volume[:40]+"...\n") {
		t.Errorf("got\n%s", text)
	}
}

func TestOnlyTheAnswerWordIsColoured(t *testing.T) {
	for command, code := range map[string]string{
		"gh repo archive octo/demo": "\x1b[1;32mYES\x1b[0m",
		kmsWeek:                     "\x1b[1;32mUNTIL\x1b[0m",
		"aws s3 rm s3://b/a":        "\x1b[1;33mIF\x1b[0m",
		"docker volume rm pgdata":   "\x1b[1;31mNO\x1b[0m",
		"foo":                       "\x1b[1;33mDON'T KNOW\x1b[0m",
	} {
		answer := engine.Ask(engine.Question{CommandText: command, Now: now, Zone: zone}, rules.Shipped())
		coloured, plain := Answer(answer, true), Answer(answer, false)
		if !strings.HasPrefix(coloured, code+" ") {
			t.Errorf("%s: got %q", command, firstLine(coloured))
		}
		word := strings.TrimSuffix(code[len("\x1b[1;32m"):], "\x1b[0m")
		if strings.Replace(coloured, code, word, 1) != plain || strings.Contains(plain, "\x1b") {
			t.Errorf("%s: the outputs differ in more than the colour", command)
		}
	}
}

func TestAnAnswerThatIsNotCompleteIsNeverShown(t *testing.T) {
	for name, answer := range map[string]engine.Answer{
		"no result":          {},
		"no reason":          {Results: []engine.ThingResult{{}}},
		"a verdict too many": {Results: []engine.ThingResult{{Verdict: engine.Yes + 1, Reason: engine.NoFixedEnd}}},
		"another verdict":    {Results: []engine.ThingResult{{Verdict: engine.Yes, Reason: engine.NoRule}}},
		"a limit is missing": {Results: []engine.ThingResult{{Verdict: engine.Until, Reason: engine.TimeLimit}}},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("it was shown")
				}
			}()
			Answer(answer, false)
		})
	}
}
