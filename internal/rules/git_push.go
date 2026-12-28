package rules

import (
	"slices"
	"time"
)

func gitPush() Rule {
	const page = gitManual + "git-push"
	overwritesAll := Claim{
		Kind: WayBackClaim, SourceHeading: "it can overwrite several branches", AppliesWhen: Always,
		Evidence: []Evidence{onDecember29(page, "Note that --force applies to all the refs that are pushed")},
	}
	fetchDefeatsIt := Claim{
		Kind: WayBackClaim, SourceHeading: "what a fetch does to the protection", AppliesWhen: Always,
		Evidence: []Evidence{onDecember29(page, "interacts very badly with anything that implicitly runs git fetch on the remote to be pushed to in the background")},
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
			// The undo makes a branch, and the remote refuses an annotated tag there.
			{CaseName: "a tag", AppliesWhen: []Test{{Kind: ThingStartsWith, Value: "refs/tags/"}}, WayBack: NotCertain},
			{CaseName: "a tag in short", AppliesWhen: []Test{{Kind: ThingStartsWith, Value: "tags/"}}, WayBack: NotCertain},
			// --force switches the check of --force-with-lease off, so it stands first.
			forcedPush(
				"--force", overwritesAll,
				"shows only what this folder last saw there. That can be older than what was overwritten",
				Note{Text: "before the run, fetch each branch that will be overwritten, so that this folder has its commits", ShownWhen: WhenRanMissing},
				onDecember29(page, "blindly pushing with --force will lose their work."),
			),
			forcedPush("--force-with-lease", fetchDefeatsIt, "may show it", Note{
				Text:      "--force-with-lease protects the work of others only as long as nothing has fetched since you last looked. After a fetch, look at what came in before you push",
				ShownWhen: NoteAlways,
			}),
			{CaseName: "a push that forces nothing", WayBack: NotCertain},
		},
	}
}

// forcedPush is the outcome for one of the two options that force. They differ in
// a claim, in what the reflog of the remote's branch shows, in what a fetch before
// the push does, and in a quote about the loss.
func forcedPush(option string, itsClaim Claim, reflog string, aboutFetch Note, aboutLoss ...Evidence) Outcome {
	const (
		page   = gitManual + "git-push"
		show   = gitManual + "git-show"
		remote = gitManual + "git-ls-remote"
		gitHub = "https://docs.github.com/en/pull-requests/how-tos/commit-changes/troubleshooting-commits"
	)
	refspec := onDecember29(page, "The format for a refspec is [+]<src>[:<dst>], for example main, main:other, or HEAD^:refs/heads/main.")
	collected := []Evidence{
		onDecember29(page, "This can leave unreferenced commits dangling in the origin repository."),
		onDecember29(page, "As such, these commits would be removed by a git gc command on the origin repository."),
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
				Evidence: []Evidence{onDecember29(
					gitHub,
					"ask a collaborator who still has the commit in a local clone to push it to a new branch.",
				)},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the undo", AppliesWhen: Always,
				Evidence: []Evidence{onDecember29(page, "The simplest way to push is git push <remote> <branch>."), refspec},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the remote may not keep them", AppliesWhen: Always,
				Evidence: append(slices.Clone(collected), onDecember29(
					gitManual+"git-config",
					`By default, git-receive-pack will run "git maintenance run --auto" after receiving data from git-push and updating refs.`,
				)),
			},
			{
				Kind: WayBackClaim, SourceHeading: "the push prints the old commit", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember29(page, "the summary shows the old and new values of the ref in a form suitable for using as an argument to git log"),
					onDecember29(page, "Suppress all output, including the listing of updated refs, unless an error occurs."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the reflog of the remote's branch", AppliesWhen: Always,
				Evidence: []Evidence{onDecember29(gitManual+"git-reflog", "record when the tips of branches and other references were updated in the local repository.")},
			},
			{
				Kind: WayBackClaim, SourceHeading: "another way on GitHub", AppliesWhen: Always,
				Evidence: []Evidence{onDecember29(gitHub, "If a force push overwrote branch history, you may be able to recover it on GitHub, including in a private repository.")},
			},
			{
				Kind: WayBackClaim, SourceHeading: "a shallow clone", AppliesWhen: Always,
				Evidence: []Evidence{onDecember29(gitManual+"git-config", "If set to true, .git/shallow can be updated when new refs require new shallow roots. Otherwise those refs are rejected.")},
			},
			{
				Kind: WayBackClaim, SourceHeading: "a partial clone", AppliesWhen: Always,
				Evidence: []Evidence{onDecember29(gitManual+"partial-clone", `Missing objects can later be "demand fetched" if/when needed.`)},
			},
			{
				Kind: WayBackClaim, SourceHeading: "an annotated tag", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember29(page, "only fast-forward updates are allowed, which means the destination must be an ancestor of the source commit. The source must be a commit."),
					onDecember29(page, "all updates will be rejected. The source can be any object."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "settings for the branches", AppliesWhen: Always,
				Evidence: []Evidence{onDecember29(page, "<src> without a :<dst> means to update the same ref as the <src>, unless the remote.<repository>.push configuration specifies a different <dst>.")},
			},
			{
				Kind: WayBackClaim, SourceHeading: "a remote that is a mirror", AppliesWhen: Always,
				Evidence: []Evidence{onDecember29(page, "deleted refs will be removed from the remote end. This is the default if the configuration option remote.<remote>.mirror is set.")},
			},
			{
				Kind: WayBackClaim, SourceHeading: "other addresses for pushing", AppliesWhen: Always,
				Evidence: []Evidence{onDecember29(page, "Pushing to a remote affects all defined pushurls or all defined urls if no pushurls are defined. Fetch, however, will only fetch from the first defined url if multiple urls are defined.")},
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
				Text: "is the commit that this shows for each branch that will be overwritten also in this folder?", Moment: BeforeRun,
				Command: readingWith("git ls-remote <remote>",
					onDecember29(remote, "git ls-remote [--branches] [--tags] [--refs] [--upload-pack=<exec>]"),
					onDecember29(remote, "Displays references available in a remote repository along with the associated object IDs."), theRemote),
			},
			{
				Text: "is the old commit still in this folder?", Moment: AfterRun,
				Command: readingWith("git show --no-patch <old-commit>",
					onDecember29(show, "git show [<options>]"),
					onDecember29(show, "For commits it shows the log message and textual diff."), oldCommit),
			},
		},
		Notes: []Note{
			{
				Text:      `the push printed the old commit before the "...". With --quiet it does not, and the reflog of the remote's branch, such as "origin/main", ` + reflog,
				ShownWhen: NoteAlways,
			},
			{Text: `the undo makes the branch "rescue" and leaves the one that was overwritten as it is. Take another name for each further branch, and when "rescue" exists already`, ShownWhen: NoteAlways},
			{Text: `an annotated tag is no commit, so the remote refuses it as a branch. If you overwrote one, end the undo with "refs/tags/rescue" instead`, ShownWhen: NoteAlways},
			{Text: "when this folder does not have them, somebody else who fetched them can do the same", ShownWhen: NoteAlways},
			{Text: "on GitHub, the activity of the repository may still show the old commit, also when no clone has it", ShownWhen: NoteAlways},
			{Text: "the remote can refuse the undo when this folder is a shallow clone, which has only the newest commits, or a partial one, which can lack the content of files. Use a full clone then", ShownWhen: NoteAlways},
			{Text: "settings can decide which branches it overwrites, also when you name one, so read what it printed for each", ShownWhen: NoteAlways},
			{
				Text:      "without a branch in the command, a remote that is set up as a mirror also loses every branch and tag that this folder does not have. The push prints no commit for them, and the undo then needs the address of the remote instead of its name",
				ShownWhen: NoteAlways,
			},
			{Text: "a remote can have other addresses for pushing. The check before the run and a fetch do not look at them", ShownWhen: WhenRanMissing},
			aboutFetch,
		},
		Tried: Tried{State: TriedYes, On: Date{2026, time.December, 28}, With: "git 2.98.0"},
	}
}
