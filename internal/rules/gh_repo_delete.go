package rules

import "time"

func ghRepoDelete() Rule {
	const (
		restoring = "https://docs.github.com/en/repositories/creating-and-managing-repositories/restoring-a-deleted-repository"
		deleting  = "https://cli.github.com/manual/gh_repo_delete"
	)
	within90Days := onDecember30(restoring, "A deleted repository can be restored within 90 days, unless the repository was part of a fork network that is not currently empty.")
	inNetwork := onDecember30(restoring, "If your repository was part of a fork network, it cannot be restored unless every other repository in the network is deleted or has been detached from the network.")
	clickRestore := onDecember30(restoring, "Next to the repository you want to restore, click Restore.")

	named := Outcome{
		CaseName:    "a repository is named",
		AppliesWhen: []Test{{Kind: ThingNamed}},
		WayBack:     OnlyIf,
		Claims: []Claim{
			{
				Kind: SetupCondition, Wording: "it was not part of a fork network that still has repositories",
				SourceHeading: "it can be undone outside a fork network", AppliesWhen: Always,
				Evidence: []Evidence{
					inNetwork,
					onDecember30(restoring, "A fork network consists of a parent repository, the repository's forks, and forks of the repository's forks."),
				},
			},
			{Kind: PeriodClaim, SourceHeading: "the period", AppliesWhen: Always, Evidence: []Evidence{within90Days}},
			{
				Kind: WayBackClaim, SourceHeading: "the undo", AppliesWhen: UntilOver,
				Evidence: []Evidence{onDecember30(restoring, `Under "Repositories", click Deleted repositories.`)},
			},
			{
				Kind: WayBackClaim, SourceHeading: "who can restore it, and how soon", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember30(restoring, "Organization owners can restore deleted repositories that were owned by the organization."),
					onDecember30(restoring, "It can take up to an hour after a repository is deleted before that repository is available for restoration."),
				},
			},
			{
				Kind: Loss, Wording: "team permissions",
				SourceHeading: "what is always lost", AppliesWhen: Always,
				Evidence: []Evidence{onDecember30(restoring, "Restoring a repository will not restore team permissions.")},
			},
			{
				Kind: Loss, Wording: "the repository, if it was in a fork network that still has repositories",
				SourceHeading: "lost in a fork network", AppliesWhen: IfConditionFails, Evidence: []Evidence{inNetwork},
			},
			{
				Kind: WayBackClaim, SourceHeading: "in a fork network", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember30(restoring, "If you want to restore a repository that was part of a fork network that is not currently empty, you can contact us through the GitHub Support portal."),
					onDecember30(restoring, "You can only contact GitHub Support to restore a repository if you are on a paid GitHub plan."),
				},
			},
			{
				Kind: Loss, Wording: "the repository",
				SourceHeading: "what is lost when the time is over", AppliesWhen: WhenOver, Evidence: []Evidence{within90Days},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the forks of a private repository", AppliesWhen: Always,
				Evidence: []Evidence{onDecember30(deleting, "Deleting a private repository that is not itself a fork also deletes its forks, including forks you may not be able to see.")},
			},
		},
		Period: &Period{Fixed: 90 * 24 * time.Hour},
		UndoSteps: []UndoStep{{
			Sentence:      `on GitHub, open the settings of the account or organization that owned it, then "Deleted repositories", and click "Restore"`,
			SourceHeading: "the undo",
			Evidence:      &clickRestore,
		}},
		Checks: forkChecks(" <repository>", Placeholder{Name: "<repository>", FilledFrom: ThingPart, Source: WholeThing}),
		Notes: []Note{
			{Text: "this is about github.com. A server of your own can have other rules", ShownWhen: NoteAlways},
			{Text: "it can take up to an hour until it can be restored", ShownWhen: NoteUntilOver},
			{Text: "in an organization, only an owner can restore it", ShownWhen: NoteUntilOver},
			{Text: "in a fork network that still has repositories, only GitHub Support may still restore it, and only on a paid plan", ShownWhen: NoteUntilOver},
			{Text: "deleting a private repository that is not itself a fork also deletes its forks", ShownWhen: NoteAlways},
		},
		Tried: Tried{State: NotOnARealAccount},
	}

	current := named
	current.CaseName, current.AppliesWhen = "the current repository", nil
	current.Checks = forkChecks("")
	current.Claims = append([]Claim{{
		Kind: WayBackClaim, SourceHeading: "the repository without a name", AppliesWhen: Always,
		Evidence: []Evidence{onDecember30(deleting, "With no argument, deletes the current repository.")},
	}}, named.Claims...)

	return Rule{
		CommandName: "gh repo delete",
		VendorTool:  "gh",
		VendorName:  "GitHub",
		ActsOnline:  Yes,
		Options: []Option{
			harmlessSwitch("--yes"),
			harmlessSwitch("--accept-cascading-deletion-of-private-forks"),
		},
		Things: ThingSource{
			// The page is about github.com, so no other host fits.
			Kind: "repository", TakenFrom: Words, Min: 0, Max: 1,
			Patterns: []string{"https://github.com/<owner>/<name>", "github.com/<owner>/<name>", "<owner>/<name>", "<name>"},
		},
		SupportsDoubleDash: No,
		JoinsShortOptions:  No,
		WorseOption:        None,
		Outcomes:           []Outcome{named, current},
	}
}

// forkChecks ask before the run whether the repository is in a fork network. No
// command shows it afterwards.
func forkChecks(name string, placeholders ...Placeholder) []Check {
	const page = "https://cli.github.com/manual/gh_repo_view"
	check := func(question, field, output string) Check {
		evidence := onDecember30(page, output)
		return Check{Text: question, Moment: BeforeRun, Command: &CommandTemplate{
			Text: "gh repo view" + name + " --json " + field, Placeholders: placeholders, IsReadOnly: Yes,
			CommandEvidence: onDecember30(page, "gh repo view [<repository>] [flags]"), OutputEvidence: &evidence,
		}}
	}
	return []Check{
		check("is it false?", "isFork", "isEmpty, isFork, isInOrganization"),
		check("is it 0?", "forkCount", "forkCount, fundingLinks"),
		{Moment: AfterRun},
	}
}
