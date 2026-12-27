package rules

func azGroupDelete() Rule {
	const page = microsoftDocs + "azure/azure-resource-manager/management/delete-resource-group"
	// It only leaves less behind, and the answer is a NO without it too.
	forced := harmlessValue("--force-deletion-types", "-f")
	forced.Allowed = Allowed{Words: []string{
		"Microsoft.Compute/virtualMachineScaleSets", "Microsoft.Compute/virtualMachines", "Microsoft.Databricks/workspaces",
	}}

	rule := azRule(
		"az group delete", "resource group", "<group>", []string{"--resource-group", "-g"},
		harmlessSwitch("--yes", "-y"),
		harmlessSwitch("--no-wait"),
		forced,
	)
	rule.Outcomes = []Outcome{{
		CaseName: "one resource group",
		WayBack:  Documented,
		Claims: []Claim{
			{
				Kind: WayBackClaim, SourceHeading: "it cannot be undone", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember27(page, "Resource group deletion is irreversible."),
					onDecember27(page, "No, you can't recover a deleted resource group."),
				},
			},
			{
				Kind: Loss, Wording: "the resource group and every resource in it, unless one can be restored by itself",
				SourceHeading: "what is lost", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember27(page, "When you delete a resource group, Resource Manager determines the order to delete resources."),
					onDecember28(page, "All the child (nested) resources are deleted."),
					onDecember27(page, "However, you might be able to restore some recently deleted resources."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "Azure support", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember28(page, "Request that the support engineer check if the resources can be restored."),
					onDecember27(page, "Recovery of deleted resources isn't possible under all circumstances."),
				},
			},
		},
		Notes: []Note{
			{Text: "some resources can perhaps be restored one by one. Ask about the delete command of each", ShownWhen: NoteAlways},
			{Text: "Azure support can look whether something can be restored, but that is not certain", ShownWhen: NoteAlways},
		},
	}}
	return rule
}
