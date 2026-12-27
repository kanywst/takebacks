package rules

import (
	"slices"
	"time"
)

func gitPush() Rule {
	const page = gitManual + "git-push"
	overwritesAll := Claim{
		Kind: WayBackClaim, SourceHeading: "it can overwrite several branches", AppliesWhen: Always,
		Evidence: []Evidence{onDecember28(page, "Note that --force applies to all the refs that are pushed")},
	}
	fetchDefeatsIt := Claim{
		Kind: WayBackClaim, SourceHeading: "what a fetch does to the protection", AppliesWhen: Always,
		Evidence: []Evidence{onDecember28(page, "interacts very badly with anything that implicitly runs git fetch on the remote to be pushed to in the background")},
	}
	return Rule{
		CommandName: "git push",
		VendorTool:  "git",
		VendorName:  "git",
		ActsOnline:  Yes,
		Options: gitOptions(
			choosingSwitch("--force", "-f"),
			choosingSwitch("--force-with-lease"), // with =<ref>, it is about that branch alone
			harmlessSwitch("--force-if-includes"),
			harmlessSwitch("--verbose", "-v"),
			harmlessSwitch("--quiet", "-q"),
			harmlessSwitch("--progress"),
			harmlessSwitch("--porcelain"),
			harmlessSwitch("--set-upstream", "-u"),
			harmlessSwitch("--thin"),
			harmlessSwitch("--no-thin"),
			harmlessSwitch("--atomic"),
			harmlessSwitch("--ipv4", "-4"),
			harmlessSwitch("--ipv6", "-6"),
			harmlessSwitch("--no-verify"),
		),
		Things: ThingSource{
			Kind: "branch", TakenFrom: Words, Min: 0, Max: 1, Patterns: []string{"<branch...>"},
			SignsNotCovered: ":+*^~", FirstWord: "<remote>",
		},
		SupportsDoubleDash: No,
		JoinsShortOptions:  Yes,    // tried on 2026-12-28
		WorseOption:        Exists, // --mirror and --delete
		Outcomes: []Outcome{
			// --force switches the check of --force-with-lease off, so it stands first.
			forcedPush(
				"--force", overwritesAll,
				Note{Text: "before the run, fetch first, so that this folder has what is about to be overwritten", ShownWhen: WhenRanMissing},
				onDecember28(page, "blindly pushing with --force will lose their work."),
			),
			forcedPush("--force-with-lease", fetchDefeatsIt, Note{
				Text:      "--force-with-lease protects the work of others only as long as nothing has fetched since you last looked. After a fetch, look at what came in before you push",
				ShownWhen: NoteAlways,
			}),
			{CaseName: "a push that forces nothing", WayBack: NotCertain},
		},
	}
}

// forcedPush is the outcome for one of the two options that force. They differ in
// a claim, in what a fetch before the push does, and in a quote about the loss.
func forcedPush(option string, itsClaim Claim, aboutFetch Note, aboutLoss ...Evidence) Outcome {
	const (
		page   = gitManual + "git-push"
		show   = gitManual + "git-show"
		remote = gitManual + "git-ls-remote"
	)
	refspec := onDecember28(page, "The format for a refspec is [+]<src>[:<dst>], for example main, main:other, or HEAD^:refs/heads/main.")
	collected := []Evidence{
		onDecember28(page, "This can leave unreferenced commits dangling in the origin repository."),
		onDecember28(page, "As such, these commits would be removed by a git gc command on the origin repository."),
	}
	theRemote := Placeholder{Name: "<remote>", FilledFrom: FirstWord}
	oldCommit := Placeholder{Name: "<old-commit>", FilledFrom: Person}
	return Outcome{
		CaseName:    option,
		AppliesWhen: []Test{optionPresent(option)},
		WayBack:     OnlyIf,
		Claims: []Claim{
			{
				Kind: SetupCondition, Wording: "some clone still has the commits it replaced",
				SourceHeading: "a clone can still have the commits", AppliesWhen: Always,
				Evidence: []Evidence{onDecember28(
					"https://docs.github.com/en/pull-requests/how-tos/commit-changes/troubleshooting-commits",
					"ask a collaborator who still has the commit in a local clone to push it to a new branch.",
				)},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the undo", AppliesWhen: Always,
				Evidence: []Evidence{onDecember28(page, "The simplest way to push is git push <remote> <branch>."), refspec},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the remote may not keep them", AppliesWhen: Always,
				Evidence: append(slices.Clone(collected), onDecember28(
					gitManual+"git-config",
					`By default, git-receive-pack will run "git maintenance run --auto" after receiving data from git-push and updating refs.`,
				)),
			},
			{
				Kind: WayBackClaim, SourceHeading: "the push prints the old commit", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember28(page, "the summary shows the old and new values of the ref in a form suitable for using as an argument to git log"),
					onDecember28(page, "Suppress all output, including the listing of updated refs, unless an error occurs."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the reflog of the remote's branch", AppliesWhen: Always,
				Evidence: []Evidence{onDecember28(gitManual+"git-reflog", "record when the tips of branches and other references were updated in the local repository.")},
			},
			itsClaim,
			{
				Kind: Loss, Wording: "the commits that it replaced, if no clone has them",
				SourceHeading: "what is lost", AppliesWhen: IfConditionFails, Evidence: append(aboutLoss, collected...),
			},
		},
		UndoSteps: []UndoStep{{Command: &CommandTemplate{
			// A new branch forces nothing, so it cannot take away what others pushed since.
			Text:            "git push <remote> <old-commit>:refs/heads/rescue",
			Placeholders:    []Placeholder{theRemote, oldCommit},
			IsReadOnly:      No,
			CommandEvidence: refspec,
		}}},
		Checks: []Check{
			{
				Text: "is the commit that this shows for your branch also in this folder?", Moment: BeforeRun,
				Command: readingWith("git ls-remote <remote>",
					onDecember28(remote, "git ls-remote [--branches] [--tags] [--refs] [--upload-pack=<exec>]"),
					onDecember28(remote, "Displays references available in a remote repository along with the associated object IDs."), theRemote),
			},
			{
				Text: "is the old commit still in this folder?", Moment: AfterRun,
				Command: readingWith("git show --no-patch <old-commit>",
					onDecember27(show, "git show [<options>]"),
					onDecember27(show, "For commits it shows the log message and textual diff."), oldCommit),
			},
		},
		Notes: []Note{
			{
				Text:      `the push printed the old commit before the "...". With --quiet it does not, and the reflog of the remote's branch, such as "origin/main", may show it`,
				ShownWhen: NoteAlways,
			},
			{Text: `the branch "rescue" has the old commits, and the branch that was overwritten stays as it is`, ShownWhen: NoteAlways},
			{Text: "when this folder does not have them, somebody else who fetched them can do the same", ShownWhen: NoteAlways},
			{Text: "without a branch in the command, settings decide which branches it overwrites, so read what it printed for each", ShownWhen: NoteAlways},
			aboutFetch,
		},
		Tried: Tried{State: TriedYes, On: Date{2026, time.December, 28}, With: "git 2.98.0"},
	}
}
