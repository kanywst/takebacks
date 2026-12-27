package rules

func ghRepoArchive() Rule {
	const (
		archiving = "https://docs.github.com/en/repositories/archiving-a-github-repository/archiving-repositories"
		unarchive = "https://cli.github.com/manual/gh_repo_unarchive"
	)
	canBeUndone := Claim{
		Kind: WayBackClaim, SourceHeading: "it can be undone", AppliesWhen: Always,
		Evidence: []Evidence{
			onDecember27(archiving, "You can also unarchive repositories that have been archived."),
			onDecember27(archiving, "To make changes in an archived repository, you must unarchive the repository first."),
		},
	}
	withoutName := Claim{
		Kind: WayBackClaim, SourceHeading: "the repository without a name", AppliesWhen: Always,
		Evidence: []Evidence{onDecember27(unarchive, "With no argument, unarchives the current repository.")},
	}
	usage := onDecember27(unarchive, "gh repo unarchive [<repository>] [flags]")
	readOnly := Note{Text: "until then, the repository is read-only for everyone", ShownWhen: NoteAlways}
	return Rule{
		CommandName: "gh repo archive",
		VendorTool:  "gh",
		VendorName:  "GitHub",
		ActsOnline:  Yes,
		Options:     []Option{harmlessSwitch("--yes", "-y")},
		Things: ThingSource{
			Kind: "repository", TakenFrom: Words, Min: 0, Max: 1,
			Patterns: []string{"https://<host>/<owner>/<name>", "<host>/<owner>/<name>", "<owner>/<name>", "<name>"},
		},
		SupportsDoubleDash: No,
		JoinsShortOptions:  No,
		WorseOption:        None,
		Outcomes: []Outcome{
			{
				CaseName:    "a repository is named",
				AppliesWhen: []Test{{Kind: ThingNamed}},
				WayBack:     Full,
				Claims:      []Claim{canBeUndone},
				UndoSteps: []UndoStep{{Command: &CommandTemplate{
					Text:            "gh repo unarchive <repository>",
					Placeholders:    []Placeholder{{Name: "<repository>", FilledFrom: ThingPart, Source: WholeThing}},
					IsReadOnly:      No,
					CommandEvidence: usage,
				}}},
				Notes: []Note{readOnly},
				Tried: Tried{State: NotOnARealAccount},
			},
			{
				CaseName: "the current repository",
				WayBack:  Full,
				Claims:   []Claim{canBeUndone, withoutName},
				UndoSteps: []UndoStep{{Command: &CommandTemplate{
					Text: "gh repo unarchive", IsReadOnly: No, CommandEvidence: usage,
				}}},
				Notes: []Note{
					{Text: "run it in the folder of the same repository", ShownWhen: NoteAlways},
					readOnly,
				},
				Tried: Tried{State: NotOnARealAccount},
			},
		},
	}
}
