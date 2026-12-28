package demo

import (
	"time"

	"github.com/kanywst/takebacks/internal/rules"
)

const (
	deletePage  = "https://example.com/demo/delete"
	restorePage = "https://example.com/demo/restore"
	canBeUndone = "it can be undone"
	cannotBe    = "it cannot be undone"
	whenOver    = "what is lost when the time is over"
)

// Second gives the rules that show what a command with open words, several
// things or a harder condition gets for an answer. Each one is complete.
func Second() rules.Catalogue {
	return rules.New(deleteByKind(), drop(), wipe(), closeByMode(), seal(), keep(), expire(), clearShelf())
}

func on26(page, quote string) rules.Evidence {
	return rules.Evidence{
		Quote: quote, Page: page, CheckedOn: rules.Date{Year: 2026, Month: time.December, Day: 26},
	}
}

func says(kind rules.ClaimKind, heading, wording string, when rules.ClaimWhen, quote string) rules.Claim {
	return rules.Claim{
		Kind: kind, SourceHeading: heading, Wording: wording, AppliesWhen: when,
		Evidence: []rules.Evidence{on26(deletePage, quote)},
	}
}

// losesIt is the loss of the thing itself.
func losesIt(heading string, when rules.ClaimWhen, quote string) rules.Claim {
	loss := says(rules.Loss, heading, "the thing <name>", when, quote)
	loss.WordingForSeveral, loss.WordingWithoutName = "the things <names>", "the things"
	return loss
}

// command makes a command about the whole thing, which stands in it as <thing>.
func command(text string, reads bool) *rules.CommandTemplate {
	t := &rules.CommandTemplate{
		Text:            text,
		Placeholders:    []rules.Placeholder{{Name: "<thing>", FilledFrom: rules.ThingPart, Source: rules.WholeThing}},
		IsReadOnly:      rules.No,
		CommandEvidence: on26(restorePage, text),
	}
	if reads {
		t.IsReadOnly = rules.Yes
		t.OutputEvidence = new(on26(restorePage, "It shows whether the thing can be restored."))
	}
	return t
}

func restore() []rules.UndoStep {
	return []rules.UndoStep{{Command: command("demo restore <thing>", false)}}
}

// restorable is an outcome with a full way back. One quote says that it can be
// undone and for how long.
func restorable(name string, tests []rules.Test, quote string, period *rules.Period) rules.Outcome {
	o := rules.Outcome{
		CaseName: name, AppliesWhen: tests, WayBack: rules.Full, Period: period,
		Claims:    []rules.Claim{says(rules.WayBackClaim, canBeUndone, "", rules.Always, quote)},
		UndoSteps: restore(), Tried: rules.Tried{State: rules.TriedNo},
	}
	if period != nil {
		o.Claims = append(o.Claims,
			says(rules.PeriodClaim, canBeUndone, "", rules.Always, quote),
			losesIt(whenOver, rules.WhenOver, "After that time, it is deleted for good."),
		)
	}
	return o
}

// onlyIf is an outcome with a condition, whose quote says how long it lasts too.
func onlyIf(name string, tests []rules.Test, condition rules.Claim, period *rules.Period, checks ...rules.Check) rules.Outcome {
	o := restorable(name, tests, condition.Evidence[0].Quote, period)
	o.WayBack, o.Checks = rules.OnlyIf, checks
	o.Claims = append([]rules.Claim{condition}, o.Claims...)
	return o
}

func lost(name string, tests []rules.Test, wayBack rules.WayBack, heading, quote string) rules.Outcome {
	o := rules.Outcome{
		CaseName: name, AppliesWhen: tests, WayBack: wayBack,
		Claims: []rules.Claim{
			says(rules.WayBackClaim, heading, "", rules.Always, quote),
			losesIt(heading, rules.Always, quote),
		},
	}
	if wayBack == rules.NotMentioned {
		o.PagesRead = []rules.PageRead{{Page: deletePage, ReadOn: rules.Date{Year: 2026, Month: time.December, Day: 26}}}
	}
	return o
}

func option(name string, effect rules.Effect, takesValue rules.YesNo) rules.Option {
	return rules.Option{
		Name: name, Spellings: []string{name}, Position: rules.AfterCommand,
		TakesValue: takesValue, Effect: effect, SelectsPlace: rules.No,
	}
}

func placeOption(name string, position rules.Position, valueName string) rules.Option {
	o := option(name, rules.Nothing, rules.Yes)
	o.Position, o.SelectsPlace, o.CarriedOver, o.ValueName = position, rules.Yes, rules.Yes, valueName
	return o
}

func mode(standard string, words ...string) rules.Option {
	o := option("--mode", rules.ChoosesOutcome, rules.Yes)
	o.Allowed, o.DefaultValue = rules.Allowed{Words: words}, standard
	return o
}

func modeIs(value string) []rules.Test {
	return []rules.Test{{Kind: rules.OptionValueIs, Option: "--mode", Value: value}}
}

func oneName() rules.ThingSource {
	return rules.ThingSource{Kind: "thing", TakenFrom: rules.Words, Min: 1, Max: 1, Patterns: []string{"<name>"}}
}

// rule fills what most of the rules have in common.
func rule(name string, worse rules.WorseOption, options ...rules.Option) rules.Rule {
	return rules.Rule{
		CommandName: name, VendorTool: "demo", VendorName: "Demo", ActsOnline: rules.No,
		Options: options, Things: oneName(),
		SupportsDoubleDash: rules.No, JoinsShortOptions: rules.No, WorseOption: worse,
	}
}

func drop() rules.Rule {
	r := rule("demo drop", rules.Exists, option("--purge", rules.ChoosesOutcome, rules.No))
	r.SupportsDoubleDash = rules.Yes
	r.Outcomes = []rules.Outcome{
		lost("purged", []rules.Test{{Kind: rules.OptionPresent, Option: "--purge"}}, rules.Documented, cannotBe, "With --purge, nothing is kept."),
		restorable("dropped", nil, "A dropped thing can be restored for 7 days.", &rules.Period{Fixed: 7 * day}),
	}
	return r
}

func wipe() rules.Rule {
	r := rule("demo wipe", rules.NotKnown)
	r.SupportsDoubleDash, r.Things.Min = rules.Yes, 0
	one := restorable("one thing", []rules.Test{{Kind: rules.ThingNamed}}, "A wiped thing can be restored at any time.", nil)
	fromCopy := command("demo restore <thing> --copy <copy>", false)
	fromCopy.Placeholders = append(fromCopy.Placeholders, rules.Placeholder{Name: "<copy>", FilledFrom: rules.Person})
	one.UndoSteps = []rules.UndoStep{{Command: fromCopy}}
	r.Outcomes = []rules.Outcome{
		one,
		{
			CaseName: "all of them", WayBack: rules.Documented,
			Claims: []rules.Claim{
				says(rules.WayBackClaim, cannotBe, "", rules.Always, "Without a name, every thing is wiped and cannot be restored."),
				says(rules.Loss, cannotBe, "every thing", rules.Always, "Without a name, every thing is wiped and cannot be restored."),
			},
		},
	}
	return r
}

func softAndSlow(name string, words ...string) rules.Rule {
	r := rule(name, rules.Exists, mode("soft", words...))
	r.Outcomes = []rules.Outcome{
		restorable("slow", modeIs("slow"), "In the mode slow, it can be restored for 7 days.", &rules.Period{Fixed: 7 * day}),
		restorable("soft", nil, "In the mode soft, it can be restored for 30 days.", &rules.Period{Fixed: 30 * day}),
	}
	return r
}

func closeByMode() rules.Rule {
	r := softAndSlow("demo close", "soft", "slow", "hard")
	hard := lost("hard", modeIs("hard"), rules.Documented, cannotBe, "In the mode hard, nothing is kept.")
	r.Outcomes = append([]rules.Outcome{hard}, r.Outcomes...)
	return r
}

// seal is demo close without the mode that cannot be undone.
func seal() rules.Rule {
	return softAndSlow("demo seal", "soft", "slow")
}

func keep() rules.Rule {
	wasSaved := says(rules.SetupCondition, "it has to be saved", "the thing was saved before", rules.Always,
		"A saved thing can be restored, for 35 days in the mode timed.")
	isSaved := rules.Check{Text: "is there a saved copy?", Command: command("demo describe <thing>", true), Moment: rules.BeforeRun}
	nobodyKnows := rules.Check{Moment: rules.AfterRun}
	usual := onlyIf("usual", nil, wasSaved, nil, isSaved, nobodyKnows)
	usual.UsualPeriod = 30 * day
	usual.Notes = usualNotes()
	r := rule("demo keep", rules.Exists, mode("usual", "usual", "timed"))
	r.Outcomes = []rules.Outcome{
		onlyIf("timed", modeIs("timed"), wasSaved, &rules.Period{Fixed: 35 * day}, isSaved, nobodyKnows),
		usual,
	}
	return r
}

func usualNotes() []rules.Note {
	return []rules.Note{
		{Text: "demo keeps it for 30 days by default. A setting can make that shorter", ShownWhen: rules.WhenRanMissing},
		{Text: "demo's default of 30 days has not passed yet. A setting can make it shorter", ShownWhen: rules.BeforeUsualEnd},
		{Text: "demo's default of 30 days has passed, so it may be gone", ShownWhen: rules.AfterUsualEnd},
	}
}

func expire() rules.Rule {
	days := option("--days", rules.SetsPeriod, rules.Yes)
	days.Allowed, days.DefaultValue = rules.Allowed{Min: 7, Max: 30, Unit: day}, "30"
	r := rule("demo expire", rules.ShorterPeriod, option("--name", rules.NamesThing, rules.Yes), days)
	r.ActsOnline = rules.Yes
	r.Things.TakenFrom, r.Things.OptionName = rules.TakenFromOptionValue, "--name"
	expired := restorable("expired", nil, "It can be restored for 7 to 30 days, as --days says.", &rules.Period{OptionName: "--days"})
	expired.Tried.State = rules.NotOnARealAccount
	expired.Notes = []rules.Note{
		{Text: "until then, nobody can use it", ShownWhen: rules.NoteUntilOver},
		{Text: "its name can be used again now", ShownWhen: rules.NoteWhenOver},
	}
	expired.Claims = append(expired.Claims, says(rules.WayBackClaim, "nobody can use it", "", rules.UntilOver, "Until then, nobody can use it."))
	r.Outcomes = []rules.Outcome{expired}
	return r
}
