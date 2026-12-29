package engine

import (
	"slices"
	"testing"
	"time"

	"github.com/kanywst/takebacks/internal/demo"
	"github.com/kanywst/takebacks/internal/rules"
)

func TestTheAnswerThatIsTrueInEveryCase(t *testing.T) {
	for _, test := range []struct {
		ask     func(string, *time.Time) Answer
		command string
		verdict Verdict
		reason  Reason
		part    string
	}{
		{askShipped, kms + `--key-id "$KEY"`, Until, TimeLimit, ""},
		{askShipped, "docker volume rm $NAME", No, NotMentioned, ""},
		{askShipped, "docker volume rm pg*", No, NotMentioned, ""},
		{askShipped, `docker volume rm "$NAME"`, No, NotMentioned, ""},
		{askShipped, `docker volume rm "$@"`, No, NotMentioned, ""},
		{askShipped, `docker volume rm -- "$NAME"`, No, NotMentioned, ""},
		{askShipped, `aws s3 rm "s3://b/$KEY"`, If, DependsOnSetup, ""},
		{askShipped, `gh repo archive "$REPO"`, Yes, NoFixedEnd, ""},
		// It may be empty, and then the undo is another one.
		{askShipped, "gh repo archive $REPO", DontKnow, VariableDecides, "$REPO"},
		{askShipped, "aws sqs purge-queue --queue-url $X", No, Documented, ""},

		{askSecond, `demo close a --mode "$MODE"`, DontKnow, VariableDecides, `"$MODE"`},
		{askSecond, `demo close a --mode="$MODE"`, DontKnow, VariableDecides, `"$MODE"`},
		{askSecond, `demo seal a --mode "$MODE"`, Until, TimeLimit, ""},
		// The one without a limit promises no time.
		{askSecond, `demo keep a --mode "$MODE"`, DontKnow, VariableDecides, `"$MODE"`},
		{askSecond, `demo delete "$X"`, DontKnow, VariableDecides, `"$X"`},
		// The name can start like another kind.
		{askSecond, `demo delete "month/$N"`, DontKnow, VariableDecides, `"month/$N"`},
		{askSecond, `demo close "$NAME"x --mode hard`, DontKnow, VariableAsOption, `"$NAME"x`},
		{askSecond, `demo close "a$NAME" --mode hard`, No, Documented, ""},
	} {
		got := onlyResult(t, test.ask(test.command, nil))
		if got.Verdict != test.verdict || got.Reason != test.reason || got.Part != test.part {
			t.Errorf("%s: got %v %q, part %q\nwant %v %q, part %q",
				test.command, got.Verdict, got.Reason, got.Part, test.verdict, test.reason, test.part)
		}
	}
}

func TestTheValueOfAnOptionThatMayNameMoreThings(t *testing.T) {
	for command, want := range map[string][]string{
		"demo delete week/a --place $X":   {"DON'T KNOW $X", "UNTIL week/a"}, // it can be "north never/a"
		"demo delete week/a --place=eu-*": {"DON'T KNOW eu-*", "UNTIL week/a"},
		`demo delete week/a --place "$X"`: {"UNTIL week/a"},
	} {
		if got := grouped(askSecond(command, nil)); !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", command, got, want)
		}
	}
	// This command takes no more things.
	if got := onlyResult(t, askShipped("aws sqs purge-queue --queue-url https://q --region $R", nil)); got.Verdict != No || len(got.Things) != 1 {
		t.Errorf("got %+v", got)
	}
}

// askTwoModes asks for demo seal --mode "$MODE" after the two outcomes, slow with
// 7 days and soft with 30 days, were changed.
func askTwoModes(change func(slow, soft *rules.Outcome), ranAt *time.Time) ThingResult {
	all := demo.Second().All()
	rule := all[slices.IndexFunc(all, func(r rules.Rule) bool { return r.CommandName == "demo seal" })]
	change(&rule.Outcomes[0], &rule.Outcomes[1])
	question := Question{CommandText: `demo seal a --mode "$MODE"`, RanAt: ranAt, Now: now, Zone: zone}
	return Ask(question, rules.New(rule)).Results[0]
}

func TestTwoPossibleOutcomes(t *testing.T) {
	const week, month = 7 * day, 30 * day
	saved := rules.Claim{Kind: rules.SetupCondition, Wording: "it was saved", SourceHeading: "saved", AppliesWhen: rules.Always}
	copied := rules.Claim{Kind: rules.SetupCondition, Wording: "it was copied", SourceHeading: "copied", AppliesWhen: rules.Always}
	onlyIf := func(o *rules.Outcome, condition rules.Claim) {
		o.WayBack, o.Claims = rules.OnlyIf, append([]rules.Claim{condition}, o.Claims...)
	}
	no := func(o *rules.Outcome, form rules.WayBack) {
		o.WayBack, o.Period, o.UndoSteps = form, nil, nil
	}
	for _, test := range []struct {
		name    string
		change  func(slow, soft *rules.Outcome)
		verdict Verdict
		reason  Reason
		limit   *Limit
	}{
		{"two lengths", func(_, _ *rules.Outcome) {}, Until, TimeLimit, &Limit{Period: week, AtLeast: true}},
		{"one length", func(slow, _ *rules.Outcome) { slow.Period.Fixed = month }, Until, TimeLimit, &Limit{Period: month}},
		{"one length, one may start later", func(slow, _ *rules.Outcome) {
			slow.Period = &rules.Period{Fixed: month, MayStartLater: true}
		}, Until, TimeLimit, &Limit{Period: month, MayStartLater: true}},
		{"two lengths, one may start later", func(slow, _ *rules.Outcome) { slow.Period.MayStartLater = true },
			Until, TimeLimit, &Limit{Period: week, AtLeast: true}},
		{"both may start later", func(slow, soft *rules.Outcome) {
			slow.Period = &rules.Period{Fixed: month, MayStartLater: true}
			soft.Period = slow.Period
		}, Until, TimeLimit, &Limit{Period: month, AtLeast: true, MayStartLater: true}},
		{"one exact, one at least", func(slow, _ *rules.Outcome) { slow.Period = &rules.Period{Shortest: month} },
			Until, TimeLimit, &Limit{Period: month}},
		{"one has no end", func(_, soft *rules.Outcome) { soft.Period = nil }, Until, TimeLimit, &Limit{Period: week, AtLeast: true}},
		{"none has an end", func(slow, soft *rules.Outcome) { slow.Period, soft.Period = nil, nil }, Yes, NoFixedEnd, nil},

		{"one has a condition", func(slow, _ *rules.Outcome) { onlyIf(slow, saved) }, If, DependsOnSetup, &Limit{Period: week, AtLeast: true}},
		{"the same condition", func(slow, soft *rules.Outcome) { onlyIf(slow, saved); onlyIf(soft, saved) },
			If, DependsOnSetup, &Limit{Period: week, AtLeast: true}},
		{"two conditions", func(slow, soft *rules.Outcome) { onlyIf(slow, saved); onlyIf(soft, copied) }, DontKnow, VariableDecides, nil},
		{"a condition without a time, and a time", func(slow, _ *rules.Outcome) {
			onlyIf(slow, saved)
			slow.Period = nil
		}, DontKnow, VariableDecides, nil},
		{"a condition without a time, and no end", func(slow, soft *rules.Outcome) {
			onlyIf(slow, saved)
			slow.Period, soft.Period = nil, nil
		}, If, DependsOnSetup, nil},
		{"one usual period", func(slow, soft *rules.Outcome) {
			onlyIf(slow, saved)
			onlyIf(soft, saved)
			slow.Period, soft.Period, slow.UsualPeriod = nil, nil, month
		}, DontKnow, VariableDecides, nil},
		{"the same usual period", func(slow, soft *rules.Outcome) {
			onlyIf(slow, saved)
			onlyIf(soft, saved)
			slow.Period, soft.Period, slow.UsualPeriod, soft.UsualPeriod = nil, nil, month, month
		}, If, DependsOnSetup, nil},

		{"another undo", func(slow, _ *rules.Outcome) {
			slow.UndoSteps = append(slices.Clone(slow.UndoSteps), rules.UndoStep{Sentence: "and press the button"})
		}, DontKnow, VariableDecides, nil},
		{"the same form of no", func(slow, soft *rules.Outcome) { no(slow, rules.Documented); no(soft, rules.Documented) }, No, Documented, nil},
		{"two forms of no", func(slow, soft *rules.Outcome) { no(slow, rules.Documented); no(soft, rules.OnlyAChance) }, DontKnow, VariableDecides, nil},
		{"one is a no", func(slow, _ *rules.Outcome) { no(slow, rules.Documented) }, DontKnow, VariableDecides, nil},
		{"one is not certain", func(slow, _ *rules.Outcome) { slow.WayBack = rules.NotCertain }, DontKnow, VariableDecides, nil},
		{"no case is certain", func(slow, soft *rules.Outcome) { slow.WayBack, soft.WayBack = rules.NotCertain, rules.NotCertain },
			DontKnow, VariableDecides, nil},
		{"one case is left out", func(_, soft *rules.Outcome) {
			soft.AppliesWhen = []rules.Test{{Kind: rules.OptionPresent, Option: "--mode", Not: true}}
		}, DontKnow, VariableDecides, nil},
	} {
		got := askTwoModes(test.change, nil)
		sameLimit := (got.Limit == nil) == (test.limit == nil) && (got.Limit == nil || *got.Limit == *test.limit)
		if got.Verdict != test.verdict || got.Reason != test.reason || !sameLimit {
			t.Errorf("%s: got %v %q %+v\nwant %v %q %+v", test.name, got.Verdict, got.Reason, got.Limit, test.verdict, test.reason, test.limit)
		}
	}
}

func TestRowsOfTwoPossibleOutcomes(t *testing.T) {
	note := func(text string) rules.Note { return rules.Note{Text: text, ShownWhen: rules.NoteAlways} }
	got := askTwoModes(func(slow, soft *rules.Outcome) {
		slow.Notes = []rules.Note{note("both"), note("only slow")}
		soft.Notes = []rules.Note{note("only soft"), note("both")}
		soft.Tried = rules.Tried{State: rules.TriedYes, On: rules.Date{Year: 2026, Month: time.December, Day: 26}, With: "demo 1.2"}
	}, nil)
	if want := []string{"both", "only slow", "only soft"}; !slices.Equal(noteTexts(got), want) {
		t.Errorf("notes: got %q, want %q", noteTexts(got), want)
	}
	if got.Tried == nil || *got.Tried != (rules.Tried{State: rules.TriedNo}) {
		t.Errorf("only one was tried, so it has to say no: got %+v", got.Tried)
	}
	if len(got.UndoSteps) != 1 || len(got.Sources) != 2 {
		t.Errorf("got %d steps and %d sources, want the one step and the quote of each outcome", len(got.UndoSteps), len(got.Sources))
	}
	over := askTwoModes(func(_, _ *rules.Outcome) {}, ago(30*day))
	if want := []string{"the thing a"}; !slices.Equal(over.Losses, want) {
		t.Errorf("a loss of both stands once: got %q", over.Losses)
	}
}

// moments are what a command with a limit has to say at one time.
type limitAt struct {
	ran     time.Duration
	verdict Verdict
	reason  Reason
	period  time.Duration
	atLeast bool
	latest  time.Duration // 0: not known
	unknown []Fact
}

func TestLimitsThatAreOnlyTheShortest(t *testing.T) {
	const second, week, month = time.Second, 7 * day, 30 * day
	const window = kms + "--key-id 1234 --pending-window-in-days $DAYS"
	noLatest := []Fact{"until_latest", "seconds_left"}
	withLatest := []Fact{"seconds_left"}
	for _, test := range []struct {
		ask           func(string, *time.Time) Answer
		command, part string
		mayStartLater bool
		at            []limitAt
	}{
		// The longest end is a day after the longest period, because the deletion can come late.
		{askShipped, window, "$DAYS", false, []limitAt{
			{0, Until, TimeLimit, week, true, 0, nil},
			{week - second, Until, TimeLimit, week, true, 0, nil},
			{week, DontKnow, MayBeOver, week, true, month + day, withLatest},
			{week + second, DontKnow, MayBeOver, week, true, month + day, withLatest},
			{month + day - second, DontKnow, MayBeOver, week, true, month + day, withLatest},
			{month + day, No, TimeOver, month + day, false, 0, nil},
			{month + day + second, No, TimeOver, month + day, false, 0, nil},
		}},
		{askShipped, kmsWeek, "", false, []limitAt{
			{week - second, Until, TimeLimit, week, false, 0, nil},
			{week, DontKnow, MayBeOver, week, true, week + day, withLatest},
			{week + day - second, DontKnow, MayBeOver, week, true, week + day, withLatest},
			{week + day, No, TimeOver, week + day, false, 0, nil},
		}},
		{askSecond, "demo delete slow/a", "", false, []limitAt{
			{week - second, Until, TimeLimit, week, false, 0, nil},
			{week, DontKnow, MayBeOver, week, true, week + day, withLatest},
			{week + day, No, TimeOver, week + day, false, 0, nil},
		}},
		{askShipped, kms + `--key-id "$KEY" --pending-window-in-days 30`, `"$KEY"`, true, []limitAt{
			{month - second, Until, TimeLimit, month, false, 0, nil},
			{month, DontKnow, MayBeOver, month, true, 0, noLatest},
			{400 * day, DontKnow, MayBeOver, month, true, 0, noLatest},
		}},
		{askShipped, kms + "--key-id mrk-1234", "", true, []limitAt{
			{month - second, Until, TimeLimit, month, true, 0, nil},
			{month, DontKnow, MayBeOver, month, true, 0, noLatest},
			{400 * day, DontKnow, MayBeOver, month, true, 0, noLatest},
		}},
		// Both words are open, and the first one from the left is named.
		{askShipped, kms + `--pending-window-in-days "$DAYS" --key-id "$KEY"`, `"$DAYS"`, false, []limitAt{
			{week - second, Until, TimeLimit, week, true, 0, nil},
			{month, DontKnow, MayBeOver, week, true, 0, noLatest},
		}},
		{askSecond, "demo delete some/a", "", false, []limitAt{
			{week - second, Until, TimeLimit, week, true, 0, nil},
			{week, DontKnow, MayBeOver, week, true, 0, noLatest},
			{400 * day, DontKnow, MayBeOver, week, true, 0, noLatest},
		}},
		{askSecond, "demo delete range/a", "", false, []limitAt{
			{week - second, Until, TimeLimit, week, true, 0, nil},
			{week, DontKnow, MayBeOver, week, true, month, withLatest},
			{month - second, DontKnow, MayBeOver, week, true, month, withLatest},
			{month, No, TimeOver, month, false, 0, nil},
		}},
		{askSecond, "demo delete later/a", "", true, []limitAt{
			{week - second, Until, TimeLimit, week, true, 0, nil},
			{week, DontKnow, MayBeOver, week, true, 0, noLatest},
			{400 * day, DontKnow, MayBeOver, week, true, 0, noLatest},
		}},
		{askSecond, "demo delete today/a", "", false, []limitAt{
			{week - second, If, DependsOnSetup, week, true, 0, nil},
			{week, DontKnow, MayBeOver, week, true, 0, noLatest},
		}},
		{askSecond, "demo delete setup/a", "", false, []limitAt{
			{35*day - second, If, DependsOnSetup, 35 * day, false, 0, nil},
			{35 * day, No, TimeOver, 35 * day, false, 0, nil},
			{35*day + second, No, TimeOver, 35 * day, false, 0, nil},
		}},
		{askSecond, `demo seal a --mode "$MODE"`, `"$MODE"`, false, []limitAt{
			{week - second, Until, TimeLimit, week, true, 0, nil},
			{week, DontKnow, MayBeOver, week, true, month, withLatest},
			{month, No, TimeOver, month, false, 0, nil},
		}},
	} {
		for _, at := range test.at {
			got := onlyResult(t, test.ask(test.command, ago(at.ran)))
			if got.Verdict != at.verdict || got.Reason != at.reason || got.Limit == nil {
				t.Errorf("%s after %v: got %v %q %+v", test.command, at.ran, got.Verdict, got.Reason, got.Limit)
				continue
			}
			ran := now.Add(-at.ran)
			l := got.Limit
			if l.Period != at.period || l.AtLeast != at.atLeast || !l.End.Equal(ran.Add(at.period)) || *l.Left != at.period-at.ran {
				t.Errorf("%s after %v: got the limit %+v, left %v", test.command, at.ran, l, *l.Left)
			}
			if at.verdict != No && l.MayStartLater != test.mayStartLater {
				t.Errorf("%s after %v: may start later: got %v", test.command, at.ran, l.MayStartLater)
			}
			if (l.LatestEnd != nil) != (at.latest != 0) || l.LatestEnd != nil && !l.LatestEnd.Equal(ran.Add(at.latest)) {
				t.Errorf("%s after %v: the latest end is %v", test.command, at.ran, l.LatestEnd)
			}
			part := ""
			if at.verdict == DontKnow {
				part = test.part
			}
			if got.Part != part || !slices.Equal(got.Unknown, at.unknown) {
				t.Errorf("%s after %v: part %q, unknown %q", test.command, at.ran, got.Part, got.Unknown)
			}
		}
		before := onlyResult(t, test.ask(test.command, nil))
		if before.Limit == nil || before.Limit.End != nil || !slices.Equal(before.Unknown, []Fact{"until", "seconds_left"}) {
			t.Errorf("%s without --ran: got %+v, unknown %q", test.command, before.Limit, before.Unknown)
		}
	}
}
