// Package demo holds made-up rules for tests. They belong to the tool demo, which
// does not exist, and show what no shipped rule shows. They never ship: a test
// makes sure that the program does not use this package.
package demo

import (
	"time"

	"github.com/kanywst/takebacks/internal/rules"
)

const day = 24 * time.Hour

// First gives two rules that each show many single points. A thing is written
// with its kind, as in setup/a, and the kind chooses the case.
func First() rules.Catalogue {
	return rules.New(deleteOne(), deleteAll())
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

func deleteOne() rules.Rule {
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

	withSetup := onlyIf("setup", &rules.Period{Fixed: 35 * day}, job, part, support, setup)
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
		CommandName: "demo delete", VendorTool: "demo", VendorName: "Demo", ActsOnline: rules.No,
		Options: []rules.Option{
			harmless("--force", "-f"),
			harmless("--quiet", "-q"),
			harmless("--final"),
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
					Kind: rules.Loss, Wording: "the thing <name>",
					WordingForSeveral: "the things <names>", WordingWithoutName: "the thing",
					SourceHeading: "it is final", AppliesWhen: rules.Always, Evidence: []rules.Evidence{quoted("it is gone")},
				}},
			},
			{
				CaseName: "fast", AppliesWhen: []rules.Test{{Kind: rules.OptionValueIs, Option: "--mode", Value: "fast"}},
				WayBack: rules.OnlyAChance,
				Claims:  []rules.Claim{claim(rules.Loss, "all of it", "a chance", rules.Always, "it might be possible")},
			},
			withSetup,
			onlyIf("support", &rules.Period{Fixed: 14 * day}, support),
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

func harmless(spellings ...string) rules.Option {
	return rules.Option{
		Name: spellings[0], Spellings: spellings, Position: rules.AfterCommand,
		TakesValue: rules.No, Effect: rules.Nothing, SelectsPlace: rules.No,
	}
}

func deleteAll() rules.Rule {
	return rules.Rule{
		CommandName: "demo delete every thing", VendorTool: "demo", VendorName: "Demo", ActsOnline: rules.No,
		Things:             rules.ThingSource{Kind: "thing", TakenFrom: rules.Nowhere},
		SupportsDoubleDash: rules.No, JoinsShortOptions: rules.No, WorseOption: rules.None,
		Outcomes: []rules.Outcome{{
			CaseName: "all", WayBack: rules.Documented,
			Claims: []rules.Claim{claim(rules.Loss, "every thing", "it is final", rules.Always, "all are gone")},
		}},
	}
}
