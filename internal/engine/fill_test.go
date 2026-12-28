package engine

import (
	"slices"
	"testing"
	"time"

	"github.com/kanywst/takebacks/internal/demo"
	"github.com/kanywst/takebacks/internal/rules"
)

func undoCommands(r ThingResult) []string {
	var all []string
	for _, step := range r.UndoSteps {
		if step.Command != "" {
			all = append(all, step.Command)
		}
	}
	return all
}

func TestWhatCannotBeCopiedIsAPlaceholder(t *testing.T) {
	const deleteObject = " --version-id <delete-marker-version>"
	for _, test := range []struct {
		ask     func(string, *time.Time) Answer
		command string
		undo    []string
	}{
		{askShipped, "aws s3 rm 's3://x;reboot/a'", []string{"aws s3api delete-object --bucket <bucket> --key a" + deleteObject}},
		{askShipped, `aws s3 rm "s3://b/$KEY"`, []string{"aws s3api delete-object --bucket b --key <key>" + deleteObject}},
		{askShipped, `aws s3 rm "s3://$B/a"`, []string{"aws s3api delete-object --bucket <bucket> --key <key>" + deleteObject}},
		{askShipped, "aws s3 rm s3://b/-a", []string{"aws s3api delete-object --bucket b --key <key>" + deleteObject}},
		{askShipped, "aws s3 rm s3://b/a --region 'x;y'", []string{"aws s3api delete-object --bucket b --key a" + deleteObject + " --region <region>"}},
		{askShipped, `aws --profile "$P" s3 rm s3://b/a --region eu`, []string{
			"aws s3api delete-object --bucket b --key a" + deleteObject + " --profile <profile> --region eu",
		}},
		{askShipped, kms + `--key-id "$KEY"`, []string{"aws kms cancel-key-deletion --key-id <key>", "aws kms enable-key --key-id <key>"}},
		{askShipped, `gh repo archive "$REPO"`, []string{"gh repo unarchive <repository>"}},
		{askShipped, "gh repo archive 'octo/x y'", []string{"gh repo unarchive <repository>"}},

		// An option before the subcommand stays there.
		{askSecond, "demo -C ../site delete week/a", []string{"demo -C ../site restore week/a"}},
		{askSecond, `demo -C "$DIR" delete week/a`, []string{"demo -C <folder> restore week/a"}},
		{askSecond, "demo -C ../site --place north delete week/a", []string{"demo -C ../site restore week/a --place north"}},
		{askSecond, `demo --place "a b" delete week/a`, []string{"demo restore week/a --place <place>"}},

		// What comes after a placeholder would name a file, so it is one too.
		{askDemo, "demo delete 'a;b/c'", []string{"demo restore <kind> <name> --as slow"}},
		{askDemo, "demo delete 'a/c;d'", []string{"demo restore a <name> --as slow"}},
		{askDemo, "demo delete -- --force/a", []string{"demo restore <kind> <name> --as slow"}},
	} {
		if got := undoCommands(onlyResult(t, test.ask(test.command, nil))); !slices.Equal(got, test.undo) {
			t.Errorf("%s:\ngot  %q\nwant %q", test.command, got, test.undo)
		}
	}
}

// The AWS CLI looks at the finished word, and at what follows the = in it.
func TestTheFinishedWordDecidesWhatAWSReplaces(t *testing.T) {
	for _, test := range []struct{ tool, text, name, want string }{
		{"aws", "aws get --in <name>", "FiLe:///etc/hosts", "aws get --in <name>"},
		{"aws", "aws get --in=<name>", "file:///etc/hosts", "aws get --in=<name>"},
		{"aws", "aws get --in file:<name>", "//etc/hosts", "aws get --in file:<name>"},
		{"aws", "aws get --in=ht<name>", "tp://x", "aws get --in=ht<name>"},
		{"aws", "aws get --in x<name>", "file:///etc/hosts", "aws get --in xfile:///etc/hosts"},
		{"gh", "gh get --in <name>", "file:///etc/hosts", "gh get --in file:///etc/hosts"},
	} {
		rule := rules.Rule{
			CommandName: test.tool + " put", VendorTool: test.tool,
			Things: rules.ThingSource{Kind: "thing", TakenFrom: rules.Words, Min: 1, Max: 1, Patterns: []string{"<name...>"}},
			Outcomes: []rules.Outcome{{WayBack: rules.Full, UndoSteps: []rules.UndoStep{{Command: &rules.CommandTemplate{
				Text: test.text, Placeholders: []rules.Placeholder{{Name: "<name>", FilledFrom: rules.ThingPart, Source: "name"}},
			}}}}},
		}
		question := Question{CommandText: test.tool + " put " + test.name, Now: now, Zone: zone}
		if got := undoCommands(Ask(question, rules.New(rule)).Results[0]); !slices.Equal(got, []string{test.want}) {
			t.Errorf("%s with %s: got %q, want %q", test.text, test.name, got, test.want)
		}
	}
}

func TestChecksThatNothingCanAnswer(t *testing.T) {
	const inAdvance, anyMore = "nothing can show this in advance", "nothing can show this any more"
	describe := func(text, thing string, moment rules.Moment) Shown {
		return Shown{Text: text, Command: "demo describe " + thing, Moment: moment}
	}
	for _, test := range []struct {
		command string
		ran     *time.Time
		want    []Shown
	}{
		{"demo delete blind/a", nil, []Shown{{Text: inAdvance, Moment: rules.BeforeRun}}},
		{"demo delete blind/a", ago(time.Hour), []Shown{{Text: anyMore, Moment: rules.AfterRun}}},
		{"demo delete cleanup/a", nil, []Shown{{Text: inAdvance, Moment: rules.BeforeRun}}},
		{"demo delete usual/a", nil, []Shown{describe("is it on?", "usual/a", rules.BeforeRun), {Text: anyMore, Moment: rules.AfterRun}}},
		{"demo delete usual/a", ago(time.Hour), []Shown{{Text: anyMore, Moment: rules.AfterRun}}},
		{"demo delete part/a", nil, nil},
		{"demo delete today/a", ago(time.Hour), []Shown{{
			Text: "is it on now?", Command: "demo describe today/a", Moment: rules.AfterRun, ShowsOnlyNow: true,
		}}},
		{"demo delete setup/a setup/b", nil, []Shown{
			describe("is it on?", "setup/a", rules.BeforeRun), describe("is it on?", "setup/b", rules.BeforeRun),
			describe("was it on at the time?", "setup/a", rules.AfterRun), describe("was it on at the time?", "setup/b", rules.AfterRun),
		}},
	} {
		if got := onlyResult(t, askSecond(test.command, test.ran)).Checks; !slices.Equal(got, test.want) {
			t.Errorf("%s: got %+v\nwant %+v", test.command, got, test.want)
		}
	}
}

func TestConditions(t *testing.T) {
	for command, want := range map[string]ThingResult{
		"demo delete setup/a":   {Reason: DependsOnSetup, Condition: "point-in-time recovery was on", Losses: []string{"the thing setup/a"}},
		"demo delete support/a": {Reason: DependsOnSomeoneElse, Condition: "the vendor's support can restore it"},
		"demo delete cleanup/a": {Reason: CanEndEarly, Condition: "the cleanup job has not removed it yet"},
		"demo delete part/a":    {Reason: PartIsLost, Condition: "you can do without its access list", Losses: []string{"its access list"}},
	} {
		got := onlyResult(t, askSecond(command, nil))
		if got.Verdict != If || got.Reason != want.Reason || got.Condition != want.Condition || !slices.Equal(got.Losses, want.Losses) {
			t.Errorf("%s: got %v %q %q, losses %q", command, got.Verdict, got.Reason, got.Condition, got.Losses)
		}
	}
}

func TestNotesAndTheirOrder(t *testing.T) {
	const (
		window     = kms + "--key-id 1234 --pending-window-in-days "
		unfinished = "until both steps are done, anything that uses the key fails"
		late       = `AWS can take up to 24 hours longer to delete the key. "DeletionDate" in this is the real time:`
		imported   = "an asymmetric or HMAC key is an exception if you imported its key material and still have it: its data may still be usable"
		later      = `a multi-Region primary key may have more time: its waiting period starts when its last replica key is deleted. "DeletionDate" is missing until then`
		nobody     = "until then, nobody can use it"
	)
	for _, test := range []struct {
		ask     func(string, *time.Time) Answer
		command string
		ran     *time.Time
		want    []string
	}{
		{askShipped, window + "$DAYS", nil, []string{"$DAYS is not known here. 7 days is the shortest period AWS accepts.", unfinished, late}},
		{askShipped, window + `"$DAYS"`, ago(day), []string{"$DAYS is not known here. 7 days is the shortest period AWS accepts.", unfinished, late}},
		{askShipped, window + "$DAYS", ago(8 * day), []string{"$DAYS is not known here. AWS accepts 7 to 30 days.", unfinished, late}},
		{askShipped, window + "$DAYS", ago(31 * day), []string{"$DAYS is not known here. 30 days is the longest period AWS accepts.", imported}},
		{askShipped, kms + "--key-id mrk-1", nil, []string{unfinished, late, later}},
		{askShipped, kms + `--key-id "$KEY"`, nil, []string{unfinished, late, later}},
		{askSecond, "demo expire --name a", nil, []string{nobody}},
		{askSecond, "demo expire --name a", ago(30 * day), []string{"its name can be used again now"}},
		{askSecond, "demo expire --name a --days=$D", ago(9 * day), []string{"$D is not known here. Demo accepts 7 to 30 days.", nobody}},
		{askSecond, "demo delete today/a", ago(8 * day), []string{"even then, only if point-in-time recovery was on"}},

		// The usual period changes nothing but its notes.
		{askSecond, "demo delete usual/a", nil, []string{"demo keeps it for 30 days by default. A setting can make that shorter"}},
		{askSecond, "demo delete usual/a", ago(30*day - time.Second), []string{"demo's default of 30 days has not passed yet. A setting can make it shorter"}},
		{askSecond, "demo delete usual/a", ago(30 * day), []string{"demo's default of 30 days has passed, so it may be gone"}},
	} {
		got := onlyResult(t, test.ask(test.command, test.ran))
		if !slices.Equal(noteTexts(got), test.want) {
			t.Errorf("%s: got %q\nwant %q", test.command, noteTexts(got), test.want)
		}
	}
	if got := onlyResult(t, askSecond("demo delete usual/a", ago(400*day))); got.Verdict != If || got.Limit != nil {
		t.Errorf("a usual period is no limit: got %v %+v", got.Verdict, got.Limit)
	}
	// The one about old quotes comes last.
	half := now.Add(200 * day)
	ran := half.Add(-8 * day)
	question := Question{CommandText: "demo delete today/a", RanAt: &ran, Now: half, Zone: zone}
	want := []string{"even then, only if point-in-time recovery was on", "checked more than 180 days ago, so this may be out of date"}
	if got := noteTexts(onlyResult(t, Ask(question, demo.Second()))); !slices.Equal(got, want) {
		t.Errorf("got %q", got)
	}
}

func TestWhatMayBeOverStillShowsTheWayBack(t *testing.T) {
	for _, command := range []string{"demo delete some/a", "demo delete today/a"} {
		before, after := onlyResult(t, askSecond(command, ago(day))), onlyResult(t, askSecond(command, ago(8*day)))
		if after.Reason != MayBeOver || after.Condition != "" || after.Checks != nil || after.Losses != nil {
			t.Errorf("%s: got %+v", command, after)
		}
		if !slices.Equal(after.UndoSteps, before.UndoSteps) || after.Tried == nil || !slices.Equal(after.Sources, before.Sources) {
			t.Errorf("%s: the way back is another one: %+v", command, after)
		}
	}
}

func TestLossesNameAllThingsOrNone(t *testing.T) {
	for command, want := range map[string]string{
		"docker volume rm pgdata":             "everything in the volume pgdata",
		"docker volume rm pgdata cache":       "everything in the volumes pgdata and cache",
		"docker volume rm c a b":              "everything in the volumes c, a and b",
		"docker volume rm pgdata 'x;y'":       "everything in the volumes",
		"docker volume rm 'x;y'":              "everything in the volumes",
		"docker volume rm $NAME":              "everything in the volumes",
		`docker volume rm pgdata "$NAME"`:     "everything in the volumes",
		`docker volume rm -f -- pgdata cache`: "everything in the volumes pgdata and cache",
	} {
		got := onlyResult(t, askShipped(command, nil))
		if got.Reason != NotMentioned || !slices.Equal(got.Losses, []string{want}) {
			t.Errorf("%s: got %q, losses %q, want %q", command, got.Reason, got.Losses, want)
		}
	}
}

// grouped writes the names of each result and its verdict.
func grouped(answer Answer) []string {
	names := map[Verdict]string{Yes: "YES", Until: "UNTIL", If: "IF", No: "NO", DontKnow: "DON'T KNOW"}
	var all []string
	for _, r := range answer.Results {
		line := names[r.Verdict]
		for _, thing := range r.Things {
			line += " " + thing
		}
		all = append(all, line)
	}
	return all
}

func TestEachThingGetsItsResultAndTheWorstIsFirst(t *testing.T) {
	for command, want := range map[string][]string{
		"demo delete never/a month/b": {"NO never/a", "UNTIL month/b"},
		"demo delete month/b never/a": {"NO never/a", "UNTIL month/b"},
		"demo delete fine/e month/d setup/c unknown/b never/a": {
			"NO never/a", "DON'T KNOW unknown/b", "IF setup/c", "UNTIL month/d", "YES fine/e",
		},
		"demo delete month/b week/a":          {"UNTIL week/a", "UNTIL month/b"},
		"demo delete week/a month/b":          {"UNTIL week/a", "UNTIL month/b"},
		"demo delete blind/a setup/b":         {"IF setup/b", "IF blind/a"},
		"demo delete setup/b blind/a":         {"IF setup/b", "IF blind/a"},
		"demo delete week/a some/b":           {"UNTIL some/b", "UNTIL week/a"},
		"demo delete gone/a never/b chance/c": {"NO gone/a", "NO never/b", "NO chance/c"},
		"demo delete chance/c never/b gone/a": {"NO chance/c", "NO never/b", "NO gone/a"},
		"demo delete month/a week/b month/c":  {"UNTIL week/b", "UNTIL month/a month/c"},
		"demo delete month/a month/a month/b": {"UNTIL month/a month/b"},
		"demo delete unknown/a other/b":       {"DON'T KNOW unknown/a other/b"},
		`demo delete fine/a "$X"`:             {`DON'T KNOW "$X"`, "YES fine/a"},
		`demo delete "$X" "$Y"`:               {`DON'T KNOW "$X" "$Y"`},
		"demo delete never/a pg*":             {"NO never/a", "DON'T KNOW pg*"},
		"docker volume rm b a":                {"NO b a"},
	} {
		ask := askSecond
		if command[:4] != "demo" {
			ask = askShipped
		}
		if got := grouped(ask(command, nil)); !slices.Equal(got, want) {
			t.Errorf("%s:\ngot  %q\nwant %q", command, got, want)
		}
	}
	// After its end, a limit counts by when it ended.
	if got, want := grouped(askSecond("demo delete month/b week/a never/c", ago(40*day))), []string{"NO week/a", "NO month/b", "NO never/c"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	// A thing that is not covered is named, and the first one stands for all.
	if got := onlyResult(t, askSecond("demo delete unknown/a other/b", nil)).Part; got != "unknown/a" {
		t.Errorf("got %q", got)
	}
}

func TestStepsOfSeveralThings(t *testing.T) {
	got := onlyResult(t, askDemo("demo delete a/b c/d", nil)).UndoSteps
	want := []Shown{{Command: "demo restore a b --as slow"}, {Text: "confirm it on the settings page"}, {Command: "demo restore c d --as slow"}}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v", got)
	}
	// What is the same for all things stands once.
	notes := onlyResult(t, askSecond("demo delete cleanup/a cleanup/b", nil)).Notes
	if len(notes) != 1 || notes[0].Command != "demo jobs" {
		t.Errorf("got %+v", notes)
	}
	quotes := onlyResult(t, askSecond("demo delete week/a week/b", nil)).CommandQuotes
	if len(quotes) != 2 || quotes[0].Command != "demo restore week/a" || quotes[1].Command != "demo restore week/b" {
		t.Errorf("got %+v", quotes)
	}
}

func TestResultsWithTheSameRowsAreOne(t *testing.T) {
	all := demo.Second().All()
	rule := all[slices.IndexFunc(all, func(r rules.Rule) bool { return r.CommandName == "demo delete" })]
	i := slices.IndexFunc(rule.Outcomes, func(o rules.Outcome) bool { return o.CaseName == "fine" })
	good := rule.Outcomes[i]
	good.CaseName, good.AppliesWhen = "good", []rules.Test{{Kind: rules.ThingStartsWith, Value: "good"}}
	ask := func(good rules.Outcome) []string {
		changed := rule
		changed.Outcomes = slices.Insert(slices.Clone(rule.Outcomes), i, good)
		return grouped(Ask(Question{CommandText: "demo delete fine/a good/b fine/c", Now: now, Zone: zone}, rules.New(changed)))
	}
	if got := ask(good); !slices.Equal(got, []string{"YES fine/a good/b fine/c"}) {
		t.Errorf("got %q", got)
	}
	for name, change := range map[string]func(*rules.Outcome){
		"a note": func(o *rules.Outcome) { o.Notes = []rules.Note{{Text: "x", ShownWhen: rules.NoteAlways}} },
		"tried":  func(o *rules.Outcome) { o.Tried.State = rules.NotOnARealAccount },
		"a source": func(o *rules.Outcome) {
			o.Claims = []rules.Claim{{Kind: rules.WayBackClaim, SourceHeading: "another one", AppliesWhen: rules.Always, Evidence: o.Claims[0].Evidence}}
		},
	} {
		other := good
		change(&other)
		if got := ask(other); !slices.Equal(got, []string{"YES fine/a fine/c", "YES good/b"}) {
			t.Errorf("%s differs: got %q", name, got)
		}
	}
}
