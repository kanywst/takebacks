package rules

func terraformDestroy() Rule {
	const page = terraformManual + "commands/destroy"
	allObjects := onDecember27(page, "The terraform destroy command deprovisions all objects managed by a Terraform configuration.")
	return Rule{
		CommandName: "terraform destroy",
		VendorTool:  "terraform",
		VendorName:  "Terraform",
		ActsOnline:  Yes,
		Options: terraformOptions(
			harmlessValue("-target"),
			harmlessSwitch("-auto-approve"),
			trueOrFalse("-input"),
			harmlessSwitch("-compact-warnings"),
			harmlessSwitch("-no-color"),
			harmlessSwitch("-json"),
			harmlessValue("-parallelism"),
			trueOrFalse("-refresh"),
		),
		Things: ThingSource{
			Kind: "object", TakenFrom: Nowhere, Min: 0, Max: 0, Patterns: []string{"<object...>"},
		},
		SupportsDoubleDash: No,
		JoinsShortOptions:  No,
		WorseOption:        None,
		Outcomes: []Outcome{{
			CaseName: "any configuration",
			WayBack:  NotMentioned,
			Claims: []Claim{
				{Kind: WayBackClaim, SourceHeading: "what the command does", AppliesWhen: Always, Evidence: []Evidence{allObjects}},
				{
					Kind:          Loss,
					Wording:       "every object that this configuration manages, or with -target only the chosen ones and their dependencies",
					SourceHeading: "what is lost", AppliesWhen: Always,
					Evidence: []Evidence{
						allObjects,
						onDecember28(page, "You can use the -target option to destroy a particular resource and its dependencies."),
					},
				},
			},
			Notes: []Note{{
				Text: "some vendors keep a deleted object for a while. Ask about the vendor's own delete command", ShownWhen: NoteAlways,
			}},
			PagesRead: []PageRead{
				{Page: page, ReadOn: december27()},
				{Page: terraformManual + "commands/apply", ReadOn: december27()},
				{Page: terraformManual + "commands/plan", ReadOn: december27()},
				{Page: terraformManual + "state/recover", ReadOn: december27()},
			},
		}},
	}
}
