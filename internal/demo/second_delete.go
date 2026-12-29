package demo

import "github.com/kanywst/takebacks/internal/rules"

// deleteByKind has one case for each kind of thing, so one command can name
// things with different answers. Any other kind is not covered.
func deleteByKind() rules.Rule {
	r := rule("demo delete", rules.None,
		option("--force", rules.Nothing, rules.No),
		placeOption("--place", rules.Anywhere, ""),
		placeOption("-C", rules.BeforeSubcommand, "folder"),
	)
	r.SupportsDoubleDash = rules.Yes
	r.Things.Max, r.Things.Patterns = 0, []string{"<kind>/<name>"}

	r.Outcomes = append(withoutWayBack(), withFullWayBack()...)
	r.Outcomes = append(r.Outcomes, withCondition()...)
	r.Outcomes = append(r.Outcomes, rules.Outcome{CaseName: "unknown", WayBack: rules.NotCertain})
	return r
}

func withoutWayBack() []rules.Outcome {
	return []rules.Outcome{
		lost("never", startsWith("never"), rules.Documented, cannotBe, "Things of the kind never cannot be recovered."),
		lost("gone", startsWith("gone"), rules.NotMentioned, "what the command does", "Delete one or more things."),
		lost("chance", startsWith("chance"), rules.OnlyAChance, "only a chance", "It might be possible to recover things of the kind chance."),
	}
}

func withFullWayBack() []rules.Outcome {
	return []rules.Outcome{
		restorable("fine", startsWith("fine"), "Things of the kind fine can be restored at any time.", nil),
		restorable("week", startsWith("week"), "Things of the kind week can be restored for 7 days.", &rules.Period{Fixed: 7 * day}),
		restorable("month", startsWith("month"), "Things of the kind month can be restored for 30 days.", &rules.Period{Fixed: 30 * day}),
		restorable("some", startsWith("some"), "Things of the kind some can be restored for at least 7 days.", &rules.Period{Shortest: 7 * day}),
		restorable("range", startsWith("range"), "Things of the kind range can be restored for 7 to 30 days.",
			&rules.Period{Shortest: 7 * day, Longest: 30 * day}),
		restorable("later", startsWith("later"), "Things of the kind later can be restored for 7 days after their last copy is deleted.",
			&rules.Period{Fixed: 7 * day, MayStartLater: true}),
		restorable("slow", startsWith("slow"), "Things of the kind slow can be restored for 7 days, and sometimes for a day more.",
			&rules.Period{Fixed: 7 * day, MayEndLater: day}),
	}
}

func withCondition() []rules.Outcome {
	recovery := func(quote string) rules.Claim {
		return says(rules.SetupCondition, "it can be undone if recovery was on", "point-in-time recovery was on", rules.Always, quote)
	}
	describe := command("demo describe <thing>", true)
	beforeRun := rules.Check{Text: "is it on?", Command: describe, Moment: rules.BeforeRun}
	afterRun := rules.Check{Text: "was it on at the time?", Command: describe, Moment: rules.AfterRun}
	today := rules.Check{Text: "is it on now?", Command: describe, Moment: rules.AfterRun, ShowsOnlyToday: true}
	nobodyKnows := []rules.Check{{Moment: rules.BeforeRun}, {Moment: rules.AfterRun}}

	setup := onlyIf("setup", startsWith("setup"), recovery("With point-in-time recovery, things of the kind setup can be restored for 35 days."),
		&rules.Period{Fixed: 35 * day}, beforeRun, afterRun)
	setup.Claims = append(setup.Claims, losesIt("lost if recovery was off", rules.IfConditionFails, "Without it, a deleted thing is gone."))

	support := onlyIf("support", startsWith("support"),
		says(rules.SomeoneElseCondition, "support can restore it", "the vendor's support can restore it", rules.Always,
			"Within 14 days, our support may be able to restore it."),
		&rules.Period{Fixed: 14 * day}, nobodyKnows...)
	support.UndoSteps = []rules.UndoStep{{
		Sentence: "ask the support of Demo to restore it", SourceHeading: "how to ask",
		Evidence: new(on26(restorePage, "To restore a thing of the kind support, open a request.")),
	}}

	cleanup := onlyIf("cleanup", startsWith("cleanup"),
		says(rules.EarlyEndCondition, "a job can end it early", "the cleanup job has not removed it yet", rules.Always,
			"The cleanup job removes deleted things when it runs."),
		nil, nobodyKnows...)
	jobs := command("demo jobs", true)
	jobs.Placeholders = nil
	cleanup.Notes = []rules.Note{{Text: "this shows when the cleanup job runs:", Command: jobs, ShownWhen: rules.NoteAlways}}

	usual := onlyIf("usual", startsWith("usual"),
		says(rules.SetupCondition, "it has to be saved", "the thing was saved before", rules.Always,
			"Only a thing that was saved before can be restored."),
		nil, beforeRun, rules.Check{Moment: rules.AfterRun})
	usual.UsualPeriod, usual.Notes = 30*day, usualNotes()

	return []rules.Outcome{
		setup,
		onlyIf("blind", startsWith("blind"), recovery("With point-in-time recovery, things of the kind blind can be restored."), nil, nobodyKnows...),
		onlyIf("today", startsWith("today"), recovery("With point-in-time recovery, things of the kind today can be restored for at least 7 days."),
			&rules.Period{Shortest: 7 * day}, beforeRun, today),
		support,
		cleanup,
		onlyIf("part", startsWith("part"),
			says(rules.Loss, "a part is always lost", "its access list", rules.Always, "The access list is not restored."), nil),
		usual,
	}
}
