package rules

import "time"

// The rules in this file exist only in the tests.

func evidence(quote string) Evidence {
	return Evidence{
		Quote:     quote,
		Page:      "https://example.com/demo",
		CheckedOn: Date{Year: 2026, Month: time.December, Day: 27},
	}
}

func evidencePointer(quote string) *Evidence {
	e := evidence(quote)
	return &e
}

// fullRule fills every place of the form that can hold a quote or a page, each
// with another text.
func fullRule() Rule {
	december := Date{Year: 2026, Month: time.December, Day: 27}
	return Rule{
		CommandName: "demo delete",
		VendorTool:  "demo",
		VendorName:  "Demo",
		ActsOnline:  Yes,
		Options: []Option{
			{
				Name: "--days", Spellings: []string{"--days", "-d"}, Position: AfterCommand,
				TakesValue: Yes, Allowed: Allowed{Min: 7, Max: 30, Unit: 24 * time.Hour}, DefaultValue: "30",
				Effect: SetsPeriod, SelectsPlace: No,
			},
			{
				Name: "--region", Spellings: []string{"--region"}, Position: AfterCommand,
				TakesValue: Yes, Effect: Nothing, SelectsPlace: Yes, CarriedOver: Yes,
			},
			{
				Name: "--final", Spellings: []string{"--final"}, Position: AfterCommand,
				TakesValue: No, Effect: ChoosesOutcome, SelectsPlace: No,
			},
		},
		Things: ThingSource{
			Kind: "thing", TakenFrom: Words, Min: 1, Max: 1, Patterns: []string{"<kind>/<name>"},
		},
		SupportsDoubleDash: No,
		JoinsShortOptions:  No,
		WorseOption:        Exists,
		Outcomes: []Outcome{
			{
				CaseName:    "deleted for good",
				AppliesWhen: []Test{{Kind: OptionPresent, Option: "--final"}},
				WayBack:     NotMentioned,
				Claims: []Claim{
					{
						Kind: WayBackClaim, SourceHeading: "what the command does", AppliesWhen: Always,
						Evidence: []Evidence{evidence("quote of the deletion")},
					},
					{
						Kind: Loss, Wording: "the thing <name>", WordingWithoutName: "the thing",
						SourceHeading: "what is lost", AppliesWhen: Always,
						Evidence: []Evidence{evidence("quote of the loss")},
					},
				},
				PagesRead: []PageRead{{Page: "https://example.com/demo/read", ReadOn: december}},
			},
			{
				CaseName: "otherwise",
				WayBack:  OnlyIf,
				Claims: []Claim{
					{
						Kind: SetupCondition, Wording: "the bin was on", SourceHeading: "the bin", AppliesWhen: Always,
						Evidence: []Evidence{evidence("quote of the condition"), evidence("second quote of the condition")},
					},
					{
						Kind: PeriodClaim, SourceHeading: "the period", AppliesWhen: UntilOver,
						Evidence: []Evidence{evidence("quote of the period")},
					},
					{
						Kind: Loss, Wording: "its history", SourceHeading: "the history", AppliesWhen: IfConditionFails,
						Evidence: []Evidence{evidence("quote of the history")},
					},
				},
				Period: &Period{OptionName: "--days"},
				UndoSteps: []UndoStep{
					{Command: &CommandTemplate{
						Text: "demo restore <kind> --version <version-from-the-list>",
						Placeholders: []Placeholder{
							{Name: "<kind>", FilledFrom: ThingPart, Source: "kind"},
							{Name: "<version-from-the-list>", FilledFrom: Person},
						},
						IsReadOnly:      No,
						CommandEvidence: evidence("quote of the undo command"),
					}},
					{
						Sentence: "confirm it on the settings page", SourceHeading: "how to confirm it",
						Evidence: evidencePointer("quote of the step by hand"),
					},
				},
				Checks: []Check{{
					Text: "is the bin on?", Moment: BeforeRun,
					Command: &CommandTemplate{
						Text: "demo status", IsReadOnly: Yes,
						CommandEvidence: evidence("quote of the check command"),
						OutputEvidence:  evidencePointer("quote of the check output"),
					},
				}},
				Notes: []Note{{
					Text: "a job can empty the bin:", ShownWhen: NoteAlways,
					Command: &CommandTemplate{
						Text: "demo jobs", IsReadOnly: Yes,
						CommandEvidence: evidence("quote of the note command"),
						OutputEvidence:  evidencePointer("quote of the note output"),
					},
				}},
				Tried: Tried{State: TriedYes, On: december, With: "demo 1.2"},
			},
		},
	}
}
