package rules

import "time"

func gitBranch() Rule {
	const (
		collect  = gitManual + "git-gc"
		show     = gitManual + "git-show"
		recovery = proGit + "Git-Internals-Maintenance-and-Data-Recovery"
	)
	prunes := onDecember30(collect, "Prune loose objects older than date (default is 2 weeks ago, overridable by the config variable gc.pruneExpire).")
	lastCommit := Placeholder{Name: "<last-commit>", FilledFrom: Person}
	forced := Outcome{
		CaseName:    "-D",
		AppliesWhen: []Test{optionPresent("-D")},
		WayBack:     OnlyIf,
		Claims: []Claim{
			{
				Kind: EarlyEndCondition, Wording: "git has not cleaned up its commits yet",
				SourceHeading: "git cleans up old commits by itself", AppliesWhen: Always,
				Evidence: []Evidence{
					prunes,
					onDecember30(collect, "When common porcelain operations that create objects are run, they will check whether the repository has grown substantially since the last maintenance, and if so run git gc automatically."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the undo", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(proGit+"Git-Basics-Undoing-Things", "Even commits that were on branches that were deleted or commits that were overwritten with an --amend commit can be recovered (see Data Recovery for data recovery)."),
					onDecember30(recovery, "For example, you can start a branch named recover-branch at that commit (ab1afef):"),
				},
			},
			{
				Kind:               Loss,
				Wording:            "the reflog of the branch <name>",
				WordingForSeveral:  "the reflogs of the branches <names>",
				WordingWithoutName: "the reflogs of the deleted branches",
				SourceHeading:      "what is always lost", AppliesWhen: Always,
				Evidence: []Evidence{onDecember30(gitManual+"git-branch", "If the branch currently has a reflog then the reflog will also be deleted.")},
			},
			{
				Kind:               Loss,
				Wording:            "the commits that only the branch <name> had, if git has cleaned them up",
				WordingForSeveral:  "the commits that only the branches <names> had, if git has cleaned them up",
				WordingWithoutName: "the commits that only the deleted branches had, if git has cleaned them up",
				SourceHeading:      "lost when git has cleaned up", AppliesWhen: IfConditionFails, Evidence: []Evidence{prunes},
			},
		},
		UndoSteps: []UndoStep{{Command: &CommandTemplate{
			Text: "git branch <branch> <last-commit>",
			Placeholders: []Placeholder{
				{Name: "<branch>", FilledFrom: ThingPart, Source: WholeThing}, lastCommit,
			},
			IsReadOnly:      No,
			CommandEvidence: gitBranchUsage(),
		}}},
		Checks: []Check{{
			Text: "is the commit still there?", Moment: AfterRun,
			Command: readingWith("git show --no-patch <last-commit>",
				onDecember30(show, "git show [<options>]"),
				onDecember30(show, "For commits it shows the log message and textual diff."), lastCommit),
		}},
		Notes: []Note{
			{Text: "the deletion prints the last commit, unless it has --quiet", ShownWhen: NoteAlways},
			{Text: "in a trial, the upstream and the description of the branch did not come back", ShownWhen: NoteAlways},
			{
				Text:    "if the branch was checked out in this folder, this shows the commit as well:",
				Command: gitReflog(), ShownWhen: NoteAlways,
			},
			{
				Text:    "this shows how long git keeps such commits. No output means its default of 2 weeks, counted from the age of the commit:",
				Command: gitSetting("gc.pruneExpire"), ShownWhen: NoteAlways,
			},
		},
		Tried: Tried{State: TriedYes, On: Date{2026, time.December, 28}, With: "git 2.98.0"},
	}
	inTwoOptions := forced
	inTwoOptions.CaseName = "--delete with --force"
	inTwoOptions.AppliesWhen = []Test{optionPresent("--delete"), optionPresent("--force")}
	return Rule{
		CommandName: "git branch",
		VendorTool:  "git",
		VendorName:  "git",
		ActsOnline:  No,
		Options: gitOptions(
			choosingSwitch("-D"),
			choosingSwitch("--delete", "-d"),
			choosingSwitch("--force", "-f"),
			harmlessSwitch("--quiet", "-q"),
		),
		Things: ThingSource{
			Kind: "branch", TakenFrom: Words, Min: 1, Max: 0, Patterns: []string{"<branch...>"},
		},
		SupportsDoubleDash: Yes, // tried on 2026-12-27, as the joined letters
		JoinsShortOptions:  Yes,
		WorseOption:        NotKnown,
		Outcomes:           []Outcome{forced, inTwoOptions, {CaseName: "anything but a forced deletion", WayBack: NotCertain}},
	}
}
