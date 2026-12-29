package rules

func npmUnpublish() Rule {
	const (
		policy = "https://docs.npmjs.com/policies/unpublish"
		manual = "https://docs.npmjs.com/cli/v12/commands/npm-unpublish"
	)
	return Rule{
		CommandName: "npm unpublish",
		VendorTool:  "npm",
		VendorName:  "npm",
		ActsOnline:  Yes,
		// --registry is left out, because another registry has its own rules.
		Options: []Option{choosingSwitch("--dry-run"), harmlessSwitch("--force", "-f")},
		Things: ThingSource{
			Kind: "package", TakenFrom: Words, Min: 0, Max: 1, Patterns: []string{"@<scope>/<package>", "<package>"},
		},
		SupportsDoubleDash: No,
		JoinsShortOptions:  No,
		WorseOption:        Exists, // --dry-run unpublishes nothing, so even a NO would say too much
		Outcomes: []Outcome{
			{CaseName: "nothing is unpublished", AppliesWhen: []Test{optionPresent("--dry-run")}, WayBack: NotCertain},
			{
				CaseName: "a package is unpublished",
				WayBack:  Documented,
				Claims: []Claim{
					{
						Kind: WayBackClaim, SourceHeading: "it cannot be undone", AppliesWhen: Always,
						Evidence: []Evidence{onDecember30(policy, "Once you have unpublished a package, you will not be able to undo the unpublish.")},
					},
					{
						Kind: Loss, Wording: "the published package, and the same version can never be published again",
						SourceHeading: "what is lost", AppliesWhen: Always,
						Evidence: []Evidence{
							onDecember30(policy, "Once package@version has been used, you can never use it again."),
							onDecember30(manual, "Even if you unpublish a package version, that specific name and version combination can never be reused."),
						},
					},
					{
						Kind: WayBackClaim, SourceHeading: "a new version has to wait", AppliesWhen: Always,
						Evidence: []Evidence{onDecember30(policy, "If you entirely unpublish all versions of a package, you may not publish any new versions of that package until 24 hours have passed.")},
					},
				},
				Notes: []Note{{Text: "after all versions are gone, 24 hours have to pass before a new one", ShownWhen: NoteAlways}},
			},
		},
	}
}
