package rules

// rm has the options of Linux and macOS together. -W is left out, because it
// brings files back on macOS, and so is -P, because some systems overwrite the
// files with it first.
func rm() Rule {
	const page = "https://manpages.debian.org/bookworm/coreutils/rm.1.en.html"
	return Rule{
		CommandName: "rm",
		VendorTool:  "rm",
		VendorName:  "rm",
		ActsOnline:  No,
		Options: []Option{
			harmlessSwitch("--recursive", "-r", "-R"),
			harmlessSwitch("--dir", "-d"),
			harmlessSwitch("--force", "-f"),
			harmlessSwitch("-i"),
			harmlessSwitch("-I"),
			harmlessSwitch("--interactive"),
			harmlessSwitch("--verbose", "-v"),
			harmlessSwitch("--one-file-system"),
			harmlessSwitch("--preserve-root"),
			harmlessSwitch("--no-preserve-root"),
			harmlessSwitch("-x"),
		},
		Things: ThingSource{
			Kind: "path", TakenFrom: Words, Min: 1, Max: 0, Patterns: []string{"<path...>"},
		},
		SupportsDoubleDash: Yes,
		JoinsShortOptions:  Yes,
		WorseOption:        None,
		Outcomes: []Outcome{{
			CaseName: "files",
			WayBack:  OnlyAChance,
			Claims: []Claim{
				{
					Kind: WayBackClaim, SourceHeading: "only a chance", AppliesWhen: Always,
					Evidence: []Evidence{onDecember30(page, "Note that if you use rm to remove a file, it might be possible to recover some of its contents, given sufficient expertise and/or time.")},
				},
				{
					Kind: Loss, Wording: "everything that was deleted, unless a recovery happens to work",
					SourceHeading: "what the command does", AppliesWhen: Always,
					Evidence: []Evidence{onDecember30(page, "rm removes each specified file.")},
				},
			},
		}},
	}
}
