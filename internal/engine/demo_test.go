package engine

import (
	"testing"
	"time"

	"github.com/kanywst/takebacks/internal/rules"
)

// The time in every example of the documents: 2026-12-26 05:10 +09:00.
var (
	zone = time.FixedZone("", 9*60*60)
	now  = time.Date(2026, time.December, 26, 5, 10, 0, 0, zone)
)

func ago(d time.Duration) *time.Time {
	moment := now.Add(-d)
	return &moment
}

func askShipped(command string, ranAt *time.Time) Answer {
	return Ask(Question{CommandText: command, RanAt: ranAt, Now: now, Zone: zone}, rules.Shipped())
}

func askDemo(command string, ranAt *time.Time) Answer {
	return Ask(Question{CommandText: command, RanAt: ranAt, Now: now, Zone: zone}, rules.New(demoDelete(), demoDeleteAll()))
}

// onlyResult gives the one result that an answer has.
func onlyResult(t *testing.T, answer Answer) ThingResult {
	t.Helper()
	if len(answer.Results) != 1 {
		t.Fatalf("got %d results, want 1", len(answer.Results))
	}
	return answer.Results[0]
}

func quoted(quote string) rules.Evidence {
	return rules.Evidence{
		Quote:     quote,
		Page:      "https://example.com/demo",
		CheckedOn: rules.Date{Year: 2026, Month: time.December, Day: 1},
	}
}

func claim(kind rules.ClaimKind, wording, heading string, when rules.ClaimWhen, quotes ...string) rules.Claim {
	c := rules.Claim{Kind: kind, Wording: wording, SourceHeading: heading, AppliesWhen: when}
	for _, quote := range quotes {
		c.Evidence = append(c.Evidence, quoted(quote))
	}
	return c
}

func reading(text string) *rules.CommandTemplate {
	output := quoted("output of " + text)
	return &rules.CommandTemplate{Text: text, IsReadOnly: rules.Yes, CommandEvidence: quoted(text), OutputEvidence: &output}
}

func startsWith(value string) []rules.Test {
	return []rules.Test{{Kind: rules.ThingStartsWith, Value: value}}
}

// demoDelete never ships. It shows what no shipped rule shows. The kind of the
// thing, as in setup/a, chooses the case.
func demoDelete() rules.Rule {
	canUndo := claim(rules.WayBackClaim, "", "it can be undone", rules.Always, "it comes back")
	undo := []rules.UndoStep{
		{Command: &rules.CommandTemplate{
			Text: "demo restore <kind> <name> --as <mode>",
			Placeholders: []rules.Placeholder{
				{Name: "<kind>", FilledFrom: rules.ThingPart, Source: "kind"},
				{Name: "<name>", FilledFrom: rules.ThingPart, Source: "name"},
				{Name: "<mode>", FilledFrom: rules.FilledFromOptionValue, Source: "--mode"},
			},
			IsReadOnly:      rules.No,
			CommandEvidence: quoted("demo restore"),
		}},
		{Sentence: "confirm it on the settings page", SourceHeading: "how to confirm it", Evidence: new(quoted("press the button"))},
	}
	tried := rules.Tried{State: rules.TriedYes, On: rules.Date{Year: 2026, Month: time.December, Day: 1}, With: "demo 1.2"}
	onlyIf := func(name string, period *rules.Period, claims ...rules.Claim) rules.Outcome {
		return rules.Outcome{
			CaseName: name, AppliesWhen: startsWith(name), WayBack: rules.OnlyIf, Claims: claims, Period: period,
			UndoSteps: undo, Tried: tried,
			Checks: []rules.Check{{Text: "nothing can show this in advance", Moment: rules.BeforeRun, ShowsOnlyToday: false}},
		}
	}
	setup := claim(rules.SetupCondition, "the bin was on", "the bin", rules.Always, "the bin keeps it")
	support := claim(rules.SomeoneElseCondition, "the vendor's support can restore it", "support", rules.Always, "ask support")
	job := claim(rules.EarlyEndCondition, "the cleanup job has not removed it yet", "the job", rules.Always, "the job removes it")
	part := claim(rules.Loss, "you can do without its history", "the history", rules.Always, "the history is gone")

	withSetup := onlyIf("setup", &rules.Period{Fixed: 35 * 24 * time.Hour}, job, part, support, setup)
	withSetup.Checks = []rules.Check{
		{Text: "is the bin on?", Command: reading("demo bin"), Moment: rules.BeforeRun},
		{Text: "is the bin still on?", Command: reading("demo bin --now"), Moment: rules.AfterRun, ShowsOnlyToday: true},
	}
	withJob := onlyIf("job", nil, part, job)
	withJob.Notes = []rules.Note{
		{Text: "the cleanup job:", Command: reading("demo jobs"), ShownWhen: rules.NoteAlways},
		{Text: "say when it ran", ShownWhen: rules.WhenRanMissing},
	}
	return rules.Rule{
		CommandName: "demo delete", VendorTool: "demo", ActsOnline: rules.No,
		Options: []rules.Option{
			demoSwitch("--force", "-f"),
			demoSwitch("--quiet", "-q"),
			demoSwitch("--final"),
			{
				Name: "--mode", Spellings: []string{"--mode", "-m"}, Position: rules.AfterCommand, TakesValue: rules.Yes,
				DefaultValue: "slow", Effect: rules.ChoosesOutcome, SelectsPlace: rules.No,
			},
			{
				Name: "--site", Spellings: []string{"--site"}, Position: rules.AfterCommand, TakesValue: rules.Yes,
				Effect: rules.Nothing, SelectsPlace: rules.Yes, CarriedOver: rules.Yes,
			},
			{
				Name: "--host", Spellings: []string{"--host"}, Position: rules.AfterCommand, TakesValue: rules.Yes,
				Effect: rules.Nothing, SelectsPlace: rules.Yes, CarriedOver: rules.No,
			},
			{
				Name: "--color", Spellings: []string{"--color"}, Position: rules.AfterCommand, TakesValue: rules.Yes,
				Allowed: rules.Allowed{Words: []string{"on", "off"}}, Effect: rules.Nothing, SelectsPlace: rules.No,
			},
		},
		Things: rules.ThingSource{
			Kind: "thing", TakenFrom: rules.Words, Min: 1, Max: 2, Patterns: []string{"<kind>/<name>"},
		},
		SupportsDoubleDash: rules.Yes, JoinsShortOptions: rules.Yes, WorseOption: rules.Exists,
		Outcomes: []rules.Outcome{
			{
				CaseName: "final", AppliesWhen: []rules.Test{{Kind: rules.OptionPresent, Option: "--final"}},
				WayBack: rules.Documented,
				Claims: []rules.Claim{{
					Kind: rules.Loss, Wording: "the thing <name>", WordingWithoutName: "the thing",
					SourceHeading: "it is final", AppliesWhen: rules.Always, Evidence: []rules.Evidence{quoted("it is gone")},
				}},
			},
			{
				CaseName: "fast", AppliesWhen: []rules.Test{{Kind: rules.OptionValueIs, Option: "--mode", Value: "fast"}},
				WayBack: rules.OnlyAChance,
				Claims:  []rules.Claim{claim(rules.Loss, "all of it", "a chance", rules.Always, "it might be possible")},
			},
			withSetup,
			onlyIf("support", &rules.Period{Fixed: 14 * 24 * time.Hour}, support),
			withJob,
			onlyIf("part", nil, part),
			{CaseName: "unsure", AppliesWhen: startsWith("unsure"), WayBack: rules.NotCertain},
			{
				CaseName: "slow", WayBack: rules.Full, Claims: []rules.Claim{canUndo, canUndo}, UndoSteps: undo, Tried: tried,
				AppliesWhen: []rules.Test{
					{Kind: rules.OptionValueIs, Option: "--mode", Value: "slow"},
					{Kind: rules.ThingStartsWith, Value: "gap", Not: true},
				},
			},
		},
	}
}

func demoSwitch(spellings ...string) rules.Option {
	return rules.Option{
		Name: spellings[0], Spellings: spellings, Position: rules.AfterCommand,
		TakesValue: rules.No, Effect: rules.Nothing, SelectsPlace: rules.No,
	}
}

func demoDeleteAll() rules.Rule {
	return rules.Rule{
		CommandName: "demo delete every thing", VendorTool: "demo", ActsOnline: rules.No,
		Things:             rules.ThingSource{Kind: "thing", TakenFrom: rules.Nowhere},
		SupportsDoubleDash: rules.No, JoinsShortOptions: rules.No, WorseOption: rules.None,
		Outcomes: []rules.Outcome{{
			CaseName: "all", WayBack: rules.Documented,
			Claims: []rules.Claim{claim(rules.Loss, "every thing", "it is final", rules.Always, "all are gone")},
		}},
	}
}
