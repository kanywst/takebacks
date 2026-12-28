package rules

const gitStashPage = gitManual + "git-stash"

func gitStashDrop() Rule {
	r := gitStash("git stash drop", "the stash entry",
		onDecember29(gitStashPage, "Remove a single stash entry from the list of stash entries."))
	r.Options = gitOptions(harmlessSwitch("--quiet", "-q"))
	r.Things = ThingSource{Kind: "stash entry", TakenFrom: Words, Min: 0, Max: 1, Patterns: []string{"<entry...>"}}
	r.Outcomes[0].Notes = append(r.Outcomes[0].Notes, Note{
		Text: "the command prints the commit of the entry, unless it has --quiet", ShownWhen: NoteAlways,
	})
	return r
}

func gitStashClear() Rule {
	return gitStash("git stash clear", "every stash entry of the repository",
		onDecember29(gitStashPage, "Remove all the stash entries."),
		onDecember29(gitStashPage, "Note that those entries will then be subject to pruning, and may be impossible to recover (see EXAMPLES below for a possible strategy)."))
}

// gitStash has what both commands share. The loss and its quotes differ.
func gitStash(name, lost string, evidence ...Evidence) Rule {
	const fsck = gitManual + "git-fsck"
	return Rule{
		CommandName:        name,
		VendorTool:         "git",
		VendorName:         "git",
		ActsOnline:         No,
		Options:            gitOptions(),
		Things:             ThingSource{Kind: "stash entry", TakenFrom: Nowhere, Patterns: []string{"<entry...>"}},
		SupportsDoubleDash: Yes, // tried on 2026-12-27
		JoinsShortOptions:  No,
		WorseOption:        None,
		Outcomes: []Outcome{{
			CaseName: "stash entries",
			WayBack:  OnlyAChance,
			Claims: []Claim{
				{
					Kind: WayBackClaim, SourceHeading: "only a chance", AppliesWhen: Always,
					Evidence: []Evidence{
						onDecember29(gitStashPage, "If you mistakenly drop or clear stash entries, they cannot be recovered through the normal safety mechanisms."),
						onDecember29(gitStashPage, "However, you can try the following incantation to get a list of stash entries that are still in your repository, but not reachable any more:"),
						onDecember29(gitStashPage, "Unlike pop, <stash> may be any commit that looks like a commit created by stash push or stash create."),
					},
				},
				{Kind: Loss, Wording: lost, SourceHeading: "what the command does", AppliesWhen: Always, Evidence: evidence},
			},
			Notes: []Note{{
				Text: "this lists what git has not cleaned up yet. An entry is a commit there, and git can apply such a commit like an entry:",
				Command: readingWith("git fsck --unreachable",
					onDecember29(fsck, "git fsck [--tags] [--root] [--unreachable]"),
					onDecember29(fsck, "Print out objects that exist but that aren’t reachable from any of the reference nodes.")),
				ShownWhen: NoteAlways,
			}},
		}},
	}
}
