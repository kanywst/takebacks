package rules

func gitClean() Rule {
	const (
		page    = gitManual + "git-clean"
		chapter = proGit + "Git-Tools-Stashing-and-Cleaning"
	)
	return Rule{
		CommandName: "git clean",
		VendorTool:  "git",
		VendorName:  "git",
		ActsOnline:  No,
		Options: gitOptions(
			choosingSwitch("--dry-run", "-n"),
			harmlessSwitch("--force", "-f"),
			harmlessSwitch("-d"),
			harmlessSwitch("-x"),
			harmlessSwitch("-X"),
			Option{
				Name: "--exclude", Spellings: []string{"--exclude", "-e"}, Position: AfterCommand,
				TakesValue: Yes, Effect: Nothing, SelectsPlace: No,
			},
			harmlessSwitch("--quiet", "-q"),
			harmlessSwitch("--interactive", "-i"),
		),
		Things: ThingSource{
			Kind: "path", TakenFrom: Words, Min: 0, Max: 0, Patterns: []string{"<path...>"},
		},
		SupportsDoubleDash: Yes, // tried on 2026-12-27
		JoinsShortOptions:  Yes,
		WorseOption:        Exists, // --dry-run deletes nothing, so even a NO would say too much
		Outcomes: []Outcome{
			{CaseName: "nothing is deleted", AppliesWhen: []Test{optionPresent("--dry-run")}, WayBack: NotCertain},
			{
				CaseName: "files are deleted",
				WayBack:  NotMentioned,
				Claims: []Claim{
					{
						Kind: WayBackClaim, SourceHeading: "what the command does", AppliesWhen: Always,
						Evidence: []Evidence{
							onDecember27(page, "Cleans the working tree by recursively removing files that are not under version control, starting from the current directory."),
						},
					},
					{
						Kind: Loss, Wording: "every file it deleted that git did not track",
						SourceHeading: "what is lost", AppliesWhen: Always,
						Evidence: []Evidence{
							onDecember27(page, "Normally, only files unknown to Git are removed, but if the -x option is specified, ignored files are also removed."),
							onDecember27(chapter, "If you change your mind, there is often no retrieving the content of those files."),
						},
					},
				},
				PagesRead: []PageRead{
					{Page: page, ReadOn: december27()},
					{Page: chapter, ReadOn: december27()},
				},
			},
		},
	}
}
