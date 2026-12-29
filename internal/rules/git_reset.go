package rules

import "time"

func gitReset() Rule {
	const (
		page   = gitManual + "git-reset"
		status = gitManual + "git-status"
	)
	allEntries := onDecember30(gitManual+"git-gc", "git reflog expire removes reflog entries older than this time; defaults to 90 days.")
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
						Evidence: []Evidence{onDecember30(
							proGit+"Git-Tools-Reset-Demystified",
							"In this particular case, we still have the v3 version of our file in a commit in our Git DB, and we could get it back by looking at our reflog, but if we had not committed it, Git still would have overwritten the file and it would be unrecoverable.",
						)},
					},
					{
						Kind: WayBackClaim, SourceHeading: "the undo", AppliesWhen: Always,
						Evidence: []Evidence{onDecember30(
							proGit+"Git-Internals-Maintenance-and-Data-Recovery",
							"It looks like the bottom commit is the one you lost, so you can recover it by creating a new branch at that commit.",
						)},
					},
					{
						Kind: WayBackClaim, SourceHeading: "the old commits stay for a while", AppliesWhen: Always,
						Evidence: []Evidence{onDecember30(
							gitManual+"git-gc",
							"git reflog expire removes reflog entries older than this time and are not reachable from the current tip; defaults to 30 days.",
						)},
					},
					{Kind: WayBackClaim, SourceHeading: "another setting for the days", AppliesWhen: Always, Evidence: []Evidence{allEntries}},
					{
						Kind: WayBackClaim, SourceHeading: "a setting for some refs only", AppliesWhen: Always,
						Evidence: []Evidence{onDecember30(gitManual+"git-gc", "the setting applies only to the refs that match the <pattern>.")},
					},
					{Kind: WayBackClaim, SourceHeading: "the days count from the age of the entry", AppliesWhen: Always, Evidence: []Evidence{allEntries}},
					{
						Kind: WayBackClaim, SourceHeading: "another name for the old commit", AppliesWhen: Always,
						Evidence: []Evidence{onDecember30(page, "Before the operation, ORIG_HEAD is set to the tip of the current branch.")},
					},
					{
						Kind: WayBackClaim, SourceHeading: "settings can hide changes from the check", AppliesWhen: Always,
						Evidence: []Evidence{
							onDecember30(status, "Also show individual files in untracked directories."),
							onDecember30(status, "The default can be changed using the status.showUntrackedFiles configuration variable documented in git-config[1]."),
							onDecember30(status, "none will consider the submodule modified when it either contains untracked or modified files or its HEAD differs from the commit recorded in the superproject and can be used to override any settings of the ignore option in git-config[1] or gitmodules[5]."),
						},
					},
					{
						Kind: WayBackClaim, SourceHeading: "a mark can hide changes from the check", AppliesWhen: Always,
						Evidence: []Evidence{onDecember30(gitManual+"git-update-index", "it makes Git to omit any checking and assume it has not changed.")},
					},
					{
						Kind: Loss, Wording: "uncommitted changes, and any untracked or ignored files it overwrote",
						SourceHeading: "what is lost", AppliesWhen: IfConditionFails,
						Evidence: []Evidence{
							onDecember30(page, "Running git reset --hard ORIG_HEAD will let you go back to where you were, but it will discard your local changes, which you do not want."),
							onDecember30(page, "Overwrite all files and directories with the version from <commit>, and may overwrite untracked files."),
						},
					},
					{
						Kind: WayBackClaim, SourceHeading: "a setting can reset submodules as well", AppliesWhen: Always,
						Evidence: []Evidence{
							onDecember30(gitManual+"git-config", "A boolean indicating if commands should enable the --recurse-submodules option by default."),
							onDecember30(page, "using --recurse-submodules will also recursively reset the working tree of all active submodules according to the commit recorded in the superproject"),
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
						Text: "does this print nothing? it does not show ignored files, or files marked with assume-unchanged", Moment: BeforeRun,
						// Settings can hide untracked files and submodules from the short form.
						Command: readingWith("git status --short --untracked-files=all --ignore-submodules=none",
							onDecember30(status, "git status [<options>]"),
							onDecember30(status, "Displays paths that have differences between the index file and the current HEAD commit, paths that have differences between the working tree and the index file, and paths in the working tree that are not tracked by Git (and are not ignored by gitignore[5]).")),
					},
					{Moment: AfterRun},
				},
				Notes: []Note{
					usualDays("git keeps the old commits for 30 days by default.", WhenRanMissing),
					usualDays("git's default of 30 days has not passed yet.", BeforeUsualEnd),
					usualDays("git's default of 30 days has passed, so the commits may be gone.", AfterUsualEnd),
					{
						Text:    "this setting can make it shorter too. No output means its default of 90 days:",
						Command: gitSetting("gc.reflogExpire"), ShownWhen: NoteAlways,
					},
					{Text: "a setting for some refs only is not shown by these two commands", ShownWhen: NoteAlways},
					{
						Text:      "the days count from the age of each entry in the reflog, not from the reset. When the last commit is old, it can be gone right after the reset",
						ShownWhen: NoteAlways,
					},
					{Text: "right after the reset, ORIG_HEAD names the old commit too", ShownWhen: NoteAlways},
					{Text: "an ignored file that is in the way is overwritten too", ShownWhen: NoteAlways},
					{Text: `if the setting "submodule.recurse" is on, submodules are reset as well`, ShownWhen: NoteAlways},
					{Text: `the branch "rescue" has the old commits, and your own branch stays where it is. Take another name when "rescue" exists already`, ShownWhen: NoteAlways},
				},
				Tried: Tried{State: TriedYes, On: Date{2026, time.December, 28}, With: "git 2.98.0"},
			},
			{CaseName: "any other reset", WayBack: NotCertain},
		},
	}
}

func usualDays(start string, when NoteWhen) Note {
	return Note{
		Text:      start + " Settings can make that shorter. No output from this one means the default:",
		Command:   gitSetting("gc.reflogExpireUnreachable"),
		ShownWhen: when,
	}
}
