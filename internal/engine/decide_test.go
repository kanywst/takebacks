package engine

import (
	"slices"
	"testing"
	"time"

	"github.com/kanywst/takebacks/internal/rules"
)

const (
	day      = 24 * time.Hour
	kmsWeek  = "aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days 7"
	s3Object = "aws s3 rm s3://my-bucket/report.csv"
)

func TestTheAnswerFollowsFromTheOutcome(t *testing.T) {
	tests := []struct {
		command           string
		verdict           Verdict
		reason, condition string
		losses            []string
	}{
		{"demo delete a/b", Yes, "no-fixed-end", "", nil},
		{"demo delete a/b --mode slow", Yes, "no-fixed-end", "", nil},
		{"demo delete a/b --final", No, "documented", "", []string{"the thing a/b"}},
		{"demo delete a/b --mode fast", No, "only-a-chance", "", []string{"all of it"}},
		// The first condition in the order of the reasons counts, not in that of the rule.
		{"demo delete setup/b", If, "depends-on-setup", "the bin was on", []string{"its history"}},
		{"demo delete support/b", If, "depends-on-someone-else", "the vendor's support can restore it", nil},
		{"demo delete job/b", If, "can-end-early", "the cleanup job has not removed it yet", []string{"its history"}},
		{"demo delete part/b", If, "part-is-lost", "you can do without its history", []string{"its history"}},
		{"demo delete unsure/b", DontKnow, "case-not-covered", "", nil},
		{"demo delete gap/b", DontKnow, "case-not-covered", "", nil},
		{"demo delete a/gap", DontKnow, "case-not-covered", "", nil},
	}
	for _, test := range tests {
		t.Run(test.command, func(t *testing.T) {
			answer := askDemo(test.command, nil)
			got := onlyResult(t, answer)
			if got.Verdict != test.verdict || string(got.Reason) != test.reason || got.Condition != test.condition {
				t.Errorf("got %v %q %q", got.Verdict, got.Reason, got.Condition)
			}
			if !slices.Equal(got.Losses, test.losses) {
				t.Errorf("losses: got %q, want %q", got.Losses, test.losses)
			}
			if len(got.Things) != 1 || answer.RuleName != "demo delete" {
				t.Errorf("things %q, rule %q", got.Things, answer.RuleName)
			}
		})
	}
	if got := onlyResult(t, askDemo("demo delete unsure/b", nil)).Part; got != "unsure/b" {
		t.Errorf("case-not-covered has to name the thing, got %q", got)
	}
}

func TestTheFiveCommands(t *testing.T) {
	tests := []struct {
		command string
		verdict Verdict
		reason  string
		undo    []string
		losses  []string
	}{
		{"gh repo archive octo/demo", Yes, "no-fixed-end", []string{"gh repo unarchive octo/demo"}, nil},
		{"gh repo archive -y https://example.com/octo/demo", Yes, "no-fixed-end", []string{"gh repo unarchive https://example.com/octo/demo"}, nil},
		{"gh repo archive", Yes, "no-fixed-end", []string{"gh repo unarchive"}, nil},
		{kmsWeek, Until, "time-limit", []string{"aws kms cancel-key-deletion --key-id 1234", "aws kms enable-key --key-id 1234"}, nil},
		{
			s3Object, If, "depends-on-setup",
			[]string{"aws s3api delete-object --bucket my-bucket --key report.csv --version-id <delete-marker-version>"},
			[]string{"the file, if versioning was off", `the latest content, if versioning was suspended and that content had the version ID "null"`},
		},
		{"aws sqs purge-queue --queue-url https://sqs.example/orders", No, "documented", nil, []string{"every message in the queue"}},
		{"docker volume rm pgdata", No, "not-mentioned", nil, []string{"everything in the volume pgdata"}},
	}
	for _, test := range tests {
		t.Run(test.command, func(t *testing.T) {
			got := onlyResult(t, askShipped(test.command, nil))
			if got.Verdict != test.verdict || string(got.Reason) != test.reason {
				t.Errorf("got %v %q", got.Verdict, got.Reason)
			}
			var undo []string
			for _, step := range got.UndoSteps {
				undo = append(undo, step.Command)
			}
			if !slices.Equal(undo, test.undo) || !slices.Equal(got.Losses, test.losses) {
				t.Errorf("undo %q\nlosses %q", undo, got.Losses)
			}
			if (got.Tried != nil) != (test.undo != nil) {
				t.Errorf("tried has to be there exactly when undo steps are shown: %v", got.Tried)
			}
			if (len(got.PagesRead) > 0) != (test.reason == "not-mentioned") {
				t.Errorf("pages read: %v", got.PagesRead)
			}
		})
	}
}

func TestTheKeyOfAnARN(t *testing.T) {
	const arn = "arn:aws:kms:eu-west-1:111122223333:key/"
	multi := onlyResult(t, askShipped("aws kms schedule-key-deletion --key-id "+arn+"mrk-1234", nil))
	if multi.Verdict != Until || multi.Limit == nil || *multi.Limit != (Limit{Period: 30 * day, AtLeast: true, MayStartLater: true}) {
		t.Errorf("a multi-Region key: got %v %q %+v", multi.Verdict, multi.Reason, multi.Limit)
	}
	got := onlyResult(t, askShipped("aws kms schedule-key-deletion --key-id "+arn+"1234", nil))
	if got.Verdict != Until || got.UndoSteps[1].Command != "aws kms enable-key --key-id "+arn+"1234" {
		t.Errorf("got %+v", got)
	}
}

func TestThePeriod(t *testing.T) {
	for command, want := range map[string]time.Duration{
		"aws kms schedule-key-deletion --key-id 1234": 30 * day,
		kmsWeek: 7 * day,
		"aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days 30":  30 * day,
		"aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days=8":   8 * day,
		"aws kms schedule-key-deletion --key-id 1234 --debug --region eu-west-1  ": 30 * day,
	} {
		got := onlyResult(t, askShipped(command, nil))
		if got.Limit == nil || got.Limit.Period != want || got.Limit.End != nil || got.Limit.Left != nil {
			t.Errorf("%s: got %+v", command, got.Limit)
		}
		if !slices.Equal(got.Unknown, []Fact{"until", "seconds_left"}) {
			t.Errorf("%s: unknown %q", command, got.Unknown)
		}
	}
}

func TestTheEndOfTheTime(t *testing.T) {
	for _, limited := range []struct {
		command string
		period  time.Duration
		before  Verdict
	}{
		{"aws secretsmanager delete-secret --secret-id db --recovery-window-in-days 7", 7 * day, Until},
		{"demo delete setup/b", 35 * day, If},
		{"demo delete support/b", 14 * day, If},
	} {
		ask := askDemo
		if limited.before == Until {
			ask = askShipped
		}
		for _, test := range []struct {
			name    string
			ran     time.Duration
			verdict Verdict
		}{
			{"just now", 0, limited.before},
			{"one minute before the end", limited.period - time.Minute, limited.before},
			{"one nanosecond before the end", limited.period - 1, limited.before},
			{"at the end", limited.period, No},
			{"one minute after the end", limited.period + time.Minute, No},
		} {
			t.Run(limited.command+" "+test.name, func(t *testing.T) {
				got := onlyResult(t, ask(limited.command, ago(test.ran)))
				if got.Verdict != test.verdict {
					t.Fatalf("got %v %q", got.Verdict, got.Reason)
				}
				if *got.Limit.Left != limited.period-test.ran || !got.Limit.End.Equal(now.Add(limited.period-test.ran)) {
					t.Errorf("left %v, end %v", *got.Limit.Left, got.Limit.End)
				}
				if len(got.Unknown) != 0 {
					t.Errorf("unknown %q", got.Unknown)
				}
				if test.verdict == No && (got.Reason != "time-over" || got.UndoSteps != nil || got.Tried != nil || got.Checks != nil || got.Condition != "") {
					t.Errorf("got %+v", got)
				}
			})
		}
	}
}

func TestTheEndIsInTheZoneOfTheQuestion(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	ran := time.Date(2026, time.March, 27, 12, 0, 0, 0, time.UTC)
	answer := Ask(Question{CommandText: kmsWeek, RanAt: &ran, Now: ran, Zone: berlin}, rules.Shipped())
	if got := onlyResult(t, answer).Limit.End.Format(time.RFC3339); got != "2026-04-03T14:00:00+02:00" {
		t.Errorf("got %s", got)
	}
}

func headings(result ThingResult) []string {
	var all []string
	for _, source := range result.Sources {
		if len(all) == 0 || all[len(all)-1] != source.Claim {
			all = append(all, source.Claim)
		}
	}
	return all
}

func noteTexts(result ThingResult) []string {
	var all []string
	for _, note := range result.Notes {
		all = append(all, note.Text)
	}
	return all
}

func TestWhatIsShownFitsTheMoment(t *testing.T) {
	const (
		unfinished = "until both steps are done, anything that uses the key fails"
		late       = `AWS can take up to 24 hours longer to delete the key. "DeletionDate" in this is the real time:`
		imported   = "an asymmetric or HMAC key is an exception if you imported its key material and still have it: its data may still be usable"
	)
	before := onlyResult(t, askShipped(kmsWeek, ago(2*time.Hour)))
	if got := headings(before); !slices.Equal(got, []string{"it can be undone", "the period", "the deletion can come later", "the key has to be enabled again"}) {
		t.Errorf("sources before the end: %q", got)
	}
	if got := noteTexts(before); !slices.Equal(got, []string{unfinished, late}) || before.Losses != nil {
		t.Errorf("before the end: notes %q, losses %q", got, before.Losses)
	}
	after := onlyResult(t, askShipped(kmsWeek, ago(8*day)))
	if got := headings(after); !slices.Equal(got, []string{"it can be undone", "the period", "the deletion can come later", "what is lost when the time is over"}) {
		t.Errorf("sources after the end: %q", got)
	}
	if got := noteTexts(after); !slices.Equal(got, []string{imported}) || !slices.Equal(after.Losses, []string{"the key, and any data that only this key can decrypt"}) {
		t.Errorf("after the end: notes %q, losses %q", got, after.Losses)
	}

	job := onlyResult(t, askDemo("demo delete job/b", nil))
	want := []Shown{{Text: "the cleanup job:", Command: "demo jobs"}, {Text: "say when it ran"}}
	if !slices.Equal(job.Notes, want) {
		t.Errorf("got %+v", job.Notes)
	}
	if got := onlyResult(t, askDemo("demo delete job/b", ago(0))).Notes; !slices.Equal(got, want[:1]) {
		t.Errorf("with --ran: got %+v", got)
	}
}

func TestChecksFitTheMoment(t *testing.T) {
	first := Shown{Text: `is the status "Enabled"?`, Command: "aws s3api get-bucket-versioning --bucket my-bucket", Moment: rules.BeforeRun}
	second := Shown{
		Text:    `is the version you want under "Versions"? a delete marker alone is not enough`,
		Command: "aws s3api list-object-versions --bucket my-bucket --prefix report.csv", Moment: rules.AfterRun,
	}
	if got := onlyResult(t, askShipped(s3Object, nil)).Checks; !slices.Equal(got, []Shown{first, second}) {
		t.Errorf("got %+v", got)
	}
	if got := onlyResult(t, askShipped(s3Object, ago(2*time.Hour))).Checks; !slices.Equal(got, []Shown{second}) {
		t.Errorf("with --ran: got %+v", got)
	}
	got := onlyResult(t, askDemo("demo delete setup/b", ago(time.Hour))).Checks
	if !slices.Equal(got, []Shown{{Text: "is the bin still on?", Command: "demo bin --now", Moment: rules.AfterRun, ShowsOnlyNow: true}}) {
		t.Errorf("got %+v", got)
	}
}

func TestSourcesAreGroupedAndEachQuoteStandsOnce(t *testing.T) {
	sources := onlyResult(t, askShipped("docker volume rm pgdata", nil)).Sources
	if len(sources) != 1 || sources[0].Claim != "what the command does" || sources[0].Evidence.Quote != "Remove one or more volumes" {
		t.Errorf("got %+v", sources)
	}
	// The step by hand brings its own quote.
	if got := headings(onlyResult(t, askDemo("demo delete a/b", nil))); !slices.Equal(got, []string{"it can be undone", "how to confirm it"}) {
		t.Errorf("got %q", got)
	}
	quotes := onlyResult(t, askShipped(s3Object, nil)).CommandQuotes
	if len(quotes) != 7 {
		t.Fatalf("got %d command quotes, want 4 of commands and 3 of their output", len(quotes))
	}
	if quotes[0].Command != "aws s3api get-bucket-versioning --bucket my-bucket" || quotes[0].ForOutput || !quotes[1].ForOutput {
		t.Errorf("got %+v", quotes[:2])
	}
}

func TestOldQuotesAreNamed(t *testing.T) {
	const note = "checked more than 180 days ago, so this may be out of date"
	for name, change := range map[string]func(*rules.Outcome, rules.Date){
		"a quote":             func(o *rules.Outcome, d rules.Date) { o.Claims[0].Evidence[0].CheckedOn = d },
		"a page read":         func(o *rules.Outcome, d rules.Date) { o.PagesRead = []rules.PageRead{{Page: "https://x", ReadOn: d}} },
		"the quote of a step": func(o *rules.Outcome, d rules.Date) { o.UndoSteps[1].Evidence.CheckedOn = d },
		"a command quote":     func(o *rules.Outcome, d rules.Date) { o.UndoSteps[0].Command.CommandEvidence.CheckedOn = d },
		"a quote of an output": func(o *rules.Outcome, d rules.Date) {
			command := reading("demo list")
			command.OutputEvidence.CheckedOn = d
			o.Notes = []rules.Note{{Text: "see", Command: command, ShownWhen: rules.NoteAlways}}
		},
	} {
		// 180 days before 2026-12-26 is 2026-06-29.
		for checked, want := range map[int]bool{29: false, 28: true} {
			rule := demoDelete()
			outcome := &rule.Outcomes[len(rule.Outcomes)-1]
			change(outcome, rules.Date{Year: 2026, Month: time.June, Day: checked})
			got := onlyResult(t, Ask(Question{CommandText: "demo delete a/b", Now: now, Zone: zone}, rules.New(rule)))
			if got.Verdict != Yes {
				t.Errorf("%s: the answer changed to %v", name, got.Verdict)
			}
			texts := noteTexts(got)
			if has := len(texts) > 0 && texts[len(texts)-1] == note; has != want {
				t.Errorf("%s, checked on June %d: notes %q, want the note: %v", name, checked, texts, want)
			}
		}
	}
	// The local date counts. In UTC it is still the day before.
	rule := demoDelete()
	rule.Outcomes[len(rule.Outcomes)-1].Claims[0].Evidence[0].CheckedOn = rules.Date{Year: 2026, Month: time.June, Day: 28}
	question := Question{CommandText: "demo delete a/b", Now: now, Zone: time.UTC}
	if got := noteTexts(onlyResult(t, Ask(question, rules.New(rule)))); len(got) != 0 {
		t.Errorf("in UTC: got %q", got)
	}
}

func TestNothingIsSharedBetweenTwoAnswers(t *testing.T) {
	first := onlyResult(t, askShipped(s3Object+" --region eu-west-1", ago(time.Hour)))
	first.Notes[0].Command, first.Losses[0] = "changed", "changed"
	second := onlyResult(t, askShipped(s3Object, nil))
	if second.Notes[0].Command != "aws s3api get-bucket-lifecycle-configuration --bucket my-bucket" || second.Losses[0] == "changed" {
		t.Errorf("got %+v", second)
	}
}
