package rules

import "time"

func terraformStateRm() Rule {
	const (
		state = terraformManual + "commands/state"
		push  = state + "/push"
	)
	lock := harmlessValue("-lock")
	// Without the lock somebody else can change the state at the same time.
	lock.Allowed = Allowed{Words: []string{"true"}}
	return Rule{
		CommandName: "terraform state rm",
		VendorTool:  "terraform",
		VendorName:  "Terraform",
		ActsOnline:  Yes,
		Options:     terraformOptions(lock),
		Things: ThingSource{
			Kind: "address", TakenFrom: Words, Min: 1, Max: 0, Patterns: []string{"<address...>"},
		},
		SupportsDoubleDash: No,
		JoinsShortOptions:  No,
		WorseOption:        Exists, // a page says that -backup=- writes no backup
		Outcomes: []Outcome{{
			CaseName: "any address",
			WayBack:  OnlyIf,
			Claims: []Claim{
				{
					Kind: SetupCondition, Wording: "you have the backup file and nothing has changed the state since",
					SourceHeading: "there is a backup", AppliesWhen: Always,
					Evidence: []Evidence{
						onDecember30(state, "All terraform state subcommands that modify the state write backup files."),
					},
				},
				{
					Kind: WayBackClaim, SourceHeading: "the undo", AppliesWhen: Always,
					Evidence: []Evidence{onDecember30(terraformManual+"state/recover", "Write state data: Run the terraform state push command to write state files to the configured backend.")},
				},
				{
					Kind: Loss, Wording: "every change of the state since then, if you use the undo",
					SourceHeading: "what the undo discards", AppliesWhen: IfConditionFails,
					Evidence: []Evidence{
						onDecember30(push, "-force - Disable the safety checks for differing lineage and higher remote serial."),
						onDecember30(push, "Both of these safety checks can be disabled with the -force flag. This is not recommended."),
						onDecember30(push, "A differing lineage suggests that the states are completely different and you may lose data."),
						onDecember30(push, "If you disable the safety checks and are pushing state, the destination state will be overwritten."),
						onDecember30(push, "A higher serial suggests that data is in the destination state that isn't accounted for in the local state being pushed."),
					},
				},
				{
					Kind: WayBackClaim, SourceHeading: "the objects are made again", AppliesWhen: Always,
					Evidence: []Evidence{onDecember30(state+"/rm", `This means that although the objects will still continue to exist in the remote system, a subsequent terraform plan will include an action to create a new object for each of the "forgotten" instances.`)},
				},
				{
					Kind: WayBackClaim, SourceHeading: "when the state has changed", AppliesWhen: Always,
					Evidence: []Evidence{onDecember30(terraformManual+"commands/import", "Import will find the existing resource from ID and import it into your Terraform state at the given ADDRESS.")},
				},
			},
			// The command itself raises the serial, so a push without -force fails.
			UndoSteps: []UndoStep{{Command: &CommandTemplate{
				Text:            "terraform state push -force <backup-file>",
				Placeholders:    []Placeholder{{Name: "<backup-file>", FilledFrom: Person}},
				IsReadOnly:      No,
				CommandEvidence: onDecember30(push, "Usage: terraform state push [options] PATH"),
			}}},
			Checks: []Check{{
				Text: `is this the same as the backup file, apart from what you removed and the number "serial"?`, Moment: AfterRun,
				Command: showsTheState(),
			}},
			Notes: []Note{
				{
					Text:      `with local state the command writes a new backup file. In a trial it was next to the state, with a long number in its name: "terraform.tfstate.1798390662.backup"`,
					ShownWhen: NoteAlways,
				},
				{
					Text:      "with remote state the command wrote no backup in a trial, although the page says that it does. Before you run it, save the output of this command in a file:",
					ShownWhen: NoteAlways,
					Command:   showsTheState(),
				},
				{Text: `do not take "terraform.tfstate.backup". In the trial it was older, and the check did not show that`, ShownWhen: NoteAlways},
				{
					Text:      "do the check above first, and the undo in the same folder and workspace. -force also turns off the check that the file belongs to this state",
					ShownWhen: NoteAlways,
				},
				{Text: "the undo discards every change of the state since, so do not use it when something has changed", ShownWhen: NoteAlways},
				{Text: "run no apply until it is undone, because it would create the objects again", ShownWhen: NoteAlways},
				{Text: "when the state has changed, import the objects one at a time instead", ShownWhen: NoteAlways},
			},
			Tried: Tried{State: TriedYes, On: Date{2026, time.December, 28}, With: "terraform 1.17.3"},
		}},
	}
}

func showsTheState() *CommandTemplate {
	const page = terraformManual + "commands/state/pull"
	return readingWith("terraform state pull",
		onDecember30(page, "Usage: terraform state pull [options]"),
		onDecember30(page, "The terraform state pull downloads and outputs state information from a remote state or local state."))
}
