package rules

import "time"

const (
	railwayDocs   = "https://docs.railway.com/"
	railwayVolume = railwayDocs + "volumes/reference"
	railwayAPI    = railwayDocs + "integrations/api/manage-volumes"
)

func railwayVolumeDelete() Rule {
	const everything = "the volume and its data"
	link := onDecember28(railwayVolume, "You can restore the volume during this period using the restoration link sent via email.")
	within := onDecember28(railwayVolume, "When a volume is deleted, it is queued for deletion and will be permanently deleted within 48 hours.")
	after := onDecember28(railwayVolume, "After 48 hours, deletion becomes permanent and the volume cannot be restored.")
	permanent := onDecember28(railwayAPI, "This will permanently delete the volume and all its data.")
	return Rule{
		CommandName: "railway volume delete",
		VendorTool:  "railway",
		VendorName:  "Railway",
		ActsOnline:  Yes,
		// --2fa-code is left out, because its value is a secret.
		Options: []Option{
			{
				Name: "--volume", Spellings: []string{"--volume", "-v"}, Position: AfterCommand,
				TakesValue: Yes, Effect: NamesThing, SelectsPlace: No,
			},
			carriedPlace("--project", "-p"),
			carriedPlace("--environment", "-e"),
			carriedPlace("--service", "-s"),
			harmlessSwitch("--yes", "-y"),
			harmlessSwitch("--json"),
		},
		Things: ThingSource{
			Kind: "volume", TakenFrom: TakenFromOptionValue, OptionName: "--volume", Min: 1, Max: 1, Patterns: []string{"<volume...>"},
		},
		SupportsDoubleDash: No,
		JoinsShortOptions:  No,
		WorseOption:        None,
		Outcomes: []Outcome{{
			CaseName: "one volume",
			WayBack:  OnlyIf,
			Claims: []Claim{
				{
					Kind: SetupCondition, Wording: "you have the email with the restoration link",
					SourceHeading: "it can be undone with the email", AppliesWhen: Always, Evidence: []Evidence{link},
				},
				{Kind: PeriodClaim, SourceHeading: "the period", AppliesWhen: Always, Evidence: []Evidence{within, link, after}},
				{
					Kind: Loss, Wording: everything + ", if you do not have the email or its link no longer works",
					SourceHeading: "lost without the email", AppliesWhen: IfConditionFails, Evidence: []Evidence{permanent},
				},
				{Kind: WayBackClaim, SourceHeading: "it may go sooner", AppliesWhen: UntilOver, Evidence: []Evidence{within}},
				{Kind: WayBackClaim, SourceHeading: "another page calls it permanent", AppliesWhen: UntilOver, Evidence: []Evidence{permanent}},
				{
					Kind: WayBackClaim, SourceHeading: "other environments", AppliesWhen: UntilOver,
					Evidence: []Evidence{onDecember28(railwayAPI, "Get details about a volume instance (volume in a specific environment)")},
				},
				{
					Kind: WayBackClaim, SourceHeading: "a backup", AppliesWhen: UntilOver,
					Evidence: []Evidence{onDecember28(railwayDocs+"volumes/backups", "Wiping a volume deletes all backups.")},
				},
				{Kind: Loss, Wording: everything, SourceHeading: "what is lost when the time is over", AppliesWhen: WhenOver, Evidence: []Evidence{after}},
			},
			Period:    &Period{Fixed: 48 * time.Hour},
			UndoSteps: []UndoStep{{Sentence: "open the restoration link in the email from Railway", SourceHeading: "the undo", Evidence: &link}},
			Checks:    []Check{{Moment: BeforeRun}},
			Notes: []Note{
				{Text: "do it at once, because the volume can be deleted for good before the 48 hours are over", ShownWhen: NoteUntilOver},
				{Text: "another page of Railway calls the deletion permanent, so do not count on the undo", ShownWhen: NoteUntilOver},
				{Text: "no page says who gets the email, so ask everybody who works on the project", ShownWhen: NoteUntilOver},
				{Text: "no page says whether the volume is attached to its service again after the undo, so look at that", ShownWhen: NoteUntilOver},
				{Text: "no page says whether the data of the other environments goes too, so look at the volume there as well", ShownWhen: NoteUntilOver},
				{Text: "a backup is no certain way back, because wiping a volume deletes all its backups", ShownWhen: NoteUntilOver},
			},
			Tried: Tried{State: NotOnARealAccount},
		}},
	}
}

// railwayVolumeNamed gives the rule for "railway volume" or "railway volumes" with
// another word for delete.
func railwayVolumeNamed(kind, word string) Rule {
	const page = railwayDocs + "cli/volume"
	var evidence []Evidence
	if kind == "volumes" {
		evidence = append(evidence, onDecember28(page, "Aliases railway volumes"))
	}
	if word != "delete" {
		evidence = append(evidence, onDecember28(page, "delete remove, rm Delete a volume"))
	}
	return withName(railwayVolumeDelete(), "railway "+kind+" "+word, evidence...)
}
