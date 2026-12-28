package rules

import (
	"strings"
	"testing"
	"time"
)

// One broken rule for each constraint that came with open words, harder
// conditions and limits that are only the shortest possible ones.

func TestProblemsOfTheRuleItself(t *testing.T) {
	const days, region = 0, 1
	for _, test := range []struct {
		name   string
		change func(*Rule)
		want   string
	}{
		{"no vendor name", func(r *Rule) { r.VendorName = "" }, "vendor name"},
		{"shorter period without an option for it", func(r *Rule) {
			r.WorseOption = ShorterPeriod
			r.Options[days].Effect = Nothing
		}, "shorter period"},
		{"a place option without a name for its value", func(r *Rule) {
			r.Options[region].Name, r.Options[region].Spellings = "-R", []string{"-R", "--region"}
		}, "value name"},
		{"a name for the value that is no placeholder", func(r *Rule) { r.Options[region].ValueName = "the region" }, "value name"},
		{"a command of another tool", func(r *Rule) { r.Outcomes[1].Notes[0].Command.Text = "other jobs" }, "same tool"},
	} {
		t.Run(test.name, func(t *testing.T) { expectProblem(t, test.change, test.want) })
	}
}

func TestProblemsOfTests(t *testing.T) {
	const final = 2
	for _, test := range []struct {
		name   string
		change func(*Rule)
		want   string
	}{
		{"the value of an option that chooses nothing", func(r *Rule) {
			r.Outcomes[0].AppliesWhen = []Test{{Kind: OptionValueIs, Option: "--days", Value: "7"}}
		}, "does not choose"},
		{"a value that is not allowed", func(r *Rule) {
			r.Options[final].TakesValue, r.Options[final].Allowed.Words = Yes, []string{"yes", "no"}
			r.Outcomes[0].AppliesWhen = []Test{{Kind: OptionValueIs, Option: "--final", Value: "maybe"}}
		}, "maybe"},
	} {
		t.Run(test.name, func(t *testing.T) { expectProblem(t, test.change, test.want) })
	}
}

func TestProblemsOfPeriods(t *testing.T) {
	const day = 24 * time.Hour
	for _, test := range []struct {
		name   string
		change func(*Outcome)
		want   string
	}{
		{"fixed and shortest", func(o *Outcome) { o.Period = &Period{Fixed: day, Shortest: day} }, "exactly one"},
		{"an option and shortest", func(o *Outcome) { o.Period.Shortest = day }, "exactly one"},
		{"only longest", func(o *Outcome) { o.Period = &Period{Longest: day} }, "exactly one"},
		{"longest with a fixed one", func(o *Outcome) { o.Period = &Period{Fixed: day, Longest: 2 * day} }, "longest"},
		{"longest is not longer", func(o *Outcome) { o.Period = &Period{Shortest: day, Longest: day} }, "longest"},
		{"shortest below zero", func(o *Outcome) { o.Period = &Period{Shortest: -day} }, "whole minutes"},
		{"shortest with seconds", func(o *Outcome) { o.Period = &Period{Shortest: day + time.Second} }, "whole minutes"},
		{"later end with a shortest one", func(o *Outcome) { o.Period = &Period{Shortest: day, MayEndLater: day} }, "already says"},
		{"later end with seconds", func(o *Outcome) { o.Period = &Period{Fixed: day, MayEndLater: time.Second} }, "whole minutes"},
		{"longest with seconds", func(o *Outcome) { o.Period = &Period{Shortest: day, Longest: 2*day + time.Second} }, "whole minutes"},
		{"a period and a usual one", func(o *Outcome) { o.UsualPeriod = day }, "usual period"},
		{"a usual one below zero", func(o *Outcome) { withoutPeriod(o); o.UsualPeriod = -day }, "usual period"},
		{"a usual one under YES", func(o *Outcome) {
			withoutPeriod(o)
			o.WayBack, o.Checks, o.UsualPeriod = Full, nil, day
			o.Claims = o.Claims[:1]
			o.Claims[0].Kind = WayBackClaim
		}, "usual period"},
		{"a usual one under NO", func(o *Outcome) { *o = fullRule().Outcomes[0]; o.AppliesWhen = nil; o.UsualPeriod = day }, "usual period"},
		{"a note before the usual end without one", func(o *Outcome) { o.Notes[0].ShownWhen = BeforeUsualEnd }, "usual"},
		{"a note after the usual end without one", func(o *Outcome) { o.Notes[0].ShownWhen = AfterUsualEnd }, "usual"},
	} {
		t.Run(test.name, func(t *testing.T) {
			expectProblem(t, func(r *Rule) { test.change(&r.Outcomes[1]) }, test.want)
		})
	}
	expectProblem(t, func(r *Rule) { r.Options[0].Allowed.Min = 0 }, "above zero")
}

func withoutPeriod(o *Outcome) {
	o.Period = nil
	o.Claims = append(o.Claims[:1:1], o.Claims[2:]...)
}

func TestProblemsOfConditions(t *testing.T) {
	early := func(o *Outcome) { o.Claims[0].Kind = EarlyEndCondition }
	for _, test := range []struct {
		name   string
		change func(*Outcome)
		want   string
	}{
		{"an early end under UNTIL", func(o *Outcome) { early(o); o.WayBack, o.Checks = Full, nil }, "end early"},
		{"an early end without a note", func(o *Outcome) { early(o); o.Notes = nil }, "end early"},
		{"an early end with a note that shows nothing", func(o *Outcome) { early(o); o.Notes[0].Command = nil }, "end early"},
		{"a check with a command and no text", func(o *Outcome) { o.Checks[0].Text = "" }, "text"},
		{"a check without a command and with a text", func(o *Outcome) { o.Checks[0].Command = nil }, "text"},
		{"a setup without a check", func(o *Outcome) { o.Checks = nil }, "check"},
	} {
		t.Run(test.name, func(t *testing.T) {
			expectProblem(t, func(r *Rule) { test.change(&r.Outcomes[1]) }, test.want)
		})
	}
}

func TestWhatIsCompleteNow(t *testing.T) {
	const day = 24 * time.Hour
	for name, change := range map[string]func(*Rule){
		"a shortest period": func(r *Rule) { r.Outcomes[1].Period = &Period{Shortest: day} },
		"two ends":          func(r *Rule) { r.Outcomes[1].Period = &Period{Shortest: day, Longest: 2 * day} },
		"it starts later":   func(r *Rule) { r.Outcomes[1].Period.MayStartLater = true },
		"a usual period": func(r *Rule) {
			withoutPeriod(&r.Outcomes[1])
			r.Outcomes[1].UsualPeriod = day
			r.Outcomes[1].Notes = append(r.Outcomes[1].Notes,
				Note{Text: "not yet", ShownWhen: BeforeUsualEnd}, Note{Text: "it is over", ShownWhen: AfterUsualEnd})
		},
		"a check that nothing can answer": func(r *Rule) { r.Outcomes[1].Checks[0].Text, r.Outcomes[1].Checks[0].Command = "", nil },
		"a part that is lost, without a check": func(r *Rule) {
			r.Outcomes[1].Claims[0].Kind, r.Outcomes[1].Checks = Loss, nil
		},
		"an early end": func(r *Rule) { r.Outcomes[1].Claims[0].Kind = EarlyEndCondition },
		"options before the subcommand": func(r *Rule) {
			r.Options[1].Position, r.Options[1].Name = Anywhere, "-R"
			r.Options[1].Spellings, r.Options[1].ValueName = []string{"-R", "--region"}, "region"
			r.Options[2].Position = BeforeSubcommand
		},
		"a shorter period is the worst": func(r *Rule) { r.WorseOption = ShorterPeriod },
	} {
		rule := fullRule()
		change(&rule)
		for _, problem := range New(rule).Problems() {
			t.Errorf("%s: %v", name, problem)
		}
	}
}

// The word after such a command belongs to it. So nobody could say which rule is
// meant when the tool has another one, and no word is before a subcommand.
func TestProblemsOfACommandOfOneWord(t *testing.T) {
	oneWord := func() Rule {
		rule := fullRule()
		rule.CommandName = "demo"
		return rule
	}
	otherTool := fullRule()
	otherTool.CommandName, otherTool.VendorTool = "other wipe", "other"
	for _, problem := range New(oneWord(), otherTool).Problems() {
		if !strings.Contains(problem.Error(), "same tool") { // about the commands in otherTool
			t.Errorf("one rule for each tool: %v", problem)
		}
	}
	if problems := New(oneWord(), fullRule()).Problems(); !mentions(problems, "no other rule") {
		t.Errorf("another rule of the tool: got %v", problems)
	}

	anywhere := oneWord()
	anywhere.Options[2].Position = Anywhere
	for _, problem := range New(anywhere).Problems() {
		t.Errorf("an option that stands anywhere: %v", problem)
	}
	before := oneWord()
	before.Options[2].Position = BeforeSubcommand
	if problems := New(before).Problems(); !mentions(problems, "--final stands only before the subcommand") {
		t.Errorf("an option that no word can reach: got %v", problems)
	}
}

func TestTwoRulesOfOneToolAgreeOnAnOption(t *testing.T) {
	for name, change := range map[string]func(*Option){
		"the position":           func(o *Option) { o.Position = Anywhere },
		"whether it has a value": func(o *Option) { o.TakesValue, o.SelectsPlace, o.CarriedOver = No, No, 0 },
	} {
		first, second := fullRule(), fullRule()
		second.CommandName = "demo wipe"
		if problems := New(first, second).Problems(); len(problems) > 0 {
			t.Fatalf("two rules that agree: %v", problems)
		}
		change(&second.Options[1])
		if problems := New(first, second).Problems(); !mentions(problems, "--region") {
			t.Errorf("%s: got %v", name, problems)
		}
		// Another tool may use the same spelling in its own way.
		second.CommandName, second.VendorTool = "other wipe", "other"
		if problems := New(first, second).Problems(); mentions(problems, "agree") {
			t.Errorf("%s, in another tool: got %v", name, problems)
		}
	}
}
