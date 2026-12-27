package rules

import "time"

func gitReset() Rule {
	const (
		page   = gitManual + "git-reset"
		status = gitManual + "git-status"
	)
	return Rule{
		CommandName: "git reset",
		VendorTool:  "git",
		VendorName:  "git",
		ActsOnline:  No,
		Options: gitOptions(
			choosingSwitch("--hard"),
			harmlessSwitch("--quiet", "-q"),
			harmlessSwitch("--no-quiet"),
			harmlessSwitch("--refresh"),
			harmlessSwitch("--no-refresh"),
			harmlessSwitch("--no-recurse-submodules"),
		),
		Things: ThingSource{
			Kind: "commit", TakenFrom: Words, Min: 0, Max: 1, Patterns: []string{"<commit...>"},
		},
		SupportsDoubleDash: No, // paths follow it, and then the command fails
		JoinsShortOptions:  No,
		WorseOption:        Exists, // --recurse-submodules resets every submodule too
		Outcomes: []Outcome{
			{
				CaseName:    "--hard",
				AppliesWhen: []Test{optionPresent("--hard")},
				WayBack:     OnlyIf,
				Claims: []Claim{
					{
						Kind: SetupCondition, Wording: "you had no uncommitted changes",
						SourceHeading: "only committed work comes back", AppliesWhen: Always,
						Evidence: []Evidence{onDecember27(
							proGit+"Git-Tools-Reset-Demystified",
							"In this particular case, we still have the v3 version of our file in a commit in our Git DB, and we could get it back by looking at our reflog, but if we had not committed it, Git still would have overwritten the file and it would be unrecoverable.",
						)},
					},
					{
						Kind: WayBackClaim, SourceHeading: "the undo", AppliesWhen: Always,
						Evidence: []Evidence{onDecember27(
							proGit+"Git-Internals-Maintenance-and-Data-Recovery",
							"It looks like the bottom commit is the one you lost, so you can recover it by creating a new branch at that commit.",
						)},
					},
					{
						Kind: WayBackClaim, SourceHeading: "the old commits stay for a while", AppliesWhen: Always,
						Evidence: []Evidence{onDecember27(
							gitManual+"git-gc",
							"git reflog expire removes reflog entries older than this time and are not reachable from the current tip; defaults to 30 days.",
						)},
					},
					{
						Kind: Loss, Wording: "uncommitted changes, and any untracked or ignored files it overwrote",
						SourceHeading: "what is lost", AppliesWhen: IfConditionFails,
						Evidence: []Evidence{
							onDecember27(page, "Running git reset --hard ORIG_HEAD will let you go back to where you were, but it will discard your local changes, which you do not want."),
							onDecember27(page, "Overwrite all files and directories with the version from <commit>, and may overwrite untracked files."),
						},
					},
					{
						Kind: WayBackClaim, SourceHeading: "a setting can reset submodules as well", AppliesWhen: Always,
						Evidence: []Evidence{
							onDecember28(gitManual+"git-config", "A boolean indicating if commands should enable the --recurse-submodules option by default."),
							onDecember28(page, "using --recurse-submodules will also recursively reset the working tree of all active submodules according to the commit recorded in the superproject"),
						},
					},
				},
				UsualPeriod: 30 * 24 * time.Hour,
				UndoSteps: []UndoStep{
					{Command: gitReflog()},
					{Command: &CommandTemplate{
						Text:            "git branch rescue <commit-from-the-reflog>",
						Placeholders:    []Placeholder{{Name: "<commit-from-the-reflog>", FilledFrom: Person}},
						IsReadOnly:      No,
						CommandEvidence: gitBranchUsage(),
					}},
				},
				Checks: []Check{
					{
						Text: "does this print nothing? it does not show ignored files", Moment: BeforeRun,
						Command: readingGit("git status --short",
							onDecember27(status, "git status [<options>]"),
							onDecember27(status, "Displays paths that have differences between the index file and the current HEAD commit, paths that have differences between the working tree and the index file, and paths in the working tree that are not tracked by Git (and are not ignored by gitignore[5]).")),
					},
					{Moment: AfterRun},
				},
				Notes: []Note{
					usualDays("git keeps the old commits for 30 days by default.", WhenRanMissing),
					usualDays("git's default of 30 days has not passed yet.", BeforeUsualEnd),
					usualDays("git's default of 30 days has passed, so the commits may be gone.", AfterUsualEnd),
					{Text: "an ignored file that is in the way is overwritten too", ShownWhen: NoteAlways},
					{Text: `if the setting "submodule.recurse" is on, submodules are reset as well`, ShownWhen: NoteAlways},
					{Text: `the branch "rescue" has the old commits, and your own branch stays where it is`, ShownWhen: NoteAlways},
				},
				Tried: Tried{State: TriedYes, On: Date{2026, time.December, 28}, With: "git 2.98.0"},
			},
			{CaseName: "any other reset", WayBack: NotCertain},
		},
	}
}

func usualDays(start string, when NoteWhen) Note {
	return Note{
		Text:      start + " A setting can make that shorter, and no output means the default:",
		Command:   gitSetting("gc.reflogExpireUnreachable"),
		ShownWhen: when,
	}
}
