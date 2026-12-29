package rules

func terraformDestroy() Rule {
	const page = terraformManual + "commands/destroy"
	allObjects := onDecember30(page, "The terraform destroy command deprovisions all objects managed by a Terraform configuration.")
	return Rule{
		CommandName: "terraform destroy",
		VendorTool:  "terraform",
		VendorName:  "Terraform",
		ActsOnline:  Yes,
		Options: terraformOptions(
			harmlessValue("-target"),
			harmlessSwitch("-auto-approve"),
			trueOrFalse("-lock"),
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
			WayBack:  Documented,
			Claims: []Claim{
				{ // the prompt of the command itself, as the tutorial shows it
					Kind: WayBackClaim, SourceHeading: "it cannot be undone", AppliesWhen: Always,
					Evidence: []Evidence{onDecember30(
						"https://developer.hashicorp.com/terraform/tutorials/state/resource-targeting",
						"Terraform will destroy all your managed infrastructure, as shown above. There is no undo.",
					)},
				},
				{
					Kind:          Loss,
					Wording:       "every object that this configuration manages, or with -target the chosen ones and also objects that are connected to them",
					SourceHeading: "what is lost", AppliesWhen: Always,
					Evidence: []Evidence{
						allObjects,
						onDecember30(page, "You can use the -target option to destroy a particular resource and its dependencies."),
					},
				},
			},
			Notes: []Note{
				{Text: "in a trial, -target also destroyed the objects that depend on the chosen one", ShownWhen: NoteAlways},
				{Text: "some vendors keep a deleted object for a while. Ask about the vendor's own delete command", ShownWhen: NoteAlways},
			},
		}},
	}
}
