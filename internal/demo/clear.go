package demo

import "github.com/kanywst/takebacks/internal/rules"

// clearShelf takes things from a shelf. Its first word says from which one, and
// without a second one it takes all of them. Two signs in a name are not covered.
func clearShelf() rules.Rule {
	r := rule("demo clear", rules.Exists,
		option("--purge", rules.ChoosesOutcome, rules.No),
		placeOption("--place", rules.Anywhere, ""),
		placeOption("-C", rules.BeforeSubcommand, "folder"),
	)
	r.Things.Min, r.Things.Max = 0, 2
	r.Things.SignsNotCovered, r.Things.FirstWord = ":*", "<shelf>"

	hadBin := says(rules.SetupCondition, "it needs a bin", "the shelf had a bin", rules.Always,
		"What is cleared from a shelf with a bin can be restored.")
	hasBin := rules.Check{Text: "does the shelf have a bin?", Command: aboutShelf(command("demo describe <shelf>", true)), Moment: rules.BeforeRun}
	nobodyKnows := rules.Check{Moment: rules.AfterRun}

	some := onlyIf("some things", []rules.Test{{Kind: rules.ThingNamed}}, hadBin, nil, hasBin, nobodyKnows)
	fromShelf := command("demo restore <thing> --from <shelf>", false)
	fromShelf.Placeholders = append(fromShelf.Placeholders, theShelf)
	some.UndoSteps = []rules.UndoStep{{Command: fromShelf}}
	whole := onlyIf("the whole shelf", nil, hadBin, nil, hasBin, nobodyKnows)
	whole.UndoSteps = []rules.UndoStep{{Command: aboutShelf(command("demo restore --from <shelf>", false))}}
	r.Outcomes = []rules.Outcome{
		lost("purged", []rules.Test{{Kind: rules.OptionPresent, Option: "--purge"}}, rules.Documented, cannotBe, "With --purge, nothing is kept."),
		some, whole,
	}
	return r
}

var theShelf = rules.Placeholder{Name: "<shelf>", FilledFrom: rules.FirstWord}

func aboutShelf(t *rules.CommandTemplate) *rules.CommandTemplate {
	t.Placeholders = []rules.Placeholder{theShelf}
	return t
}
