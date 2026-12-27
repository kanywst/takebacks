package rules

func azGroupDelete() Rule {
	const (
		page           = microsoftDocs + "azure/azure-resource-manager/management/delete-resource-group"
		storageAccount = microsoftDocs + "azure/storage/common/storage-account-recover"
	)
	// These two only make it faster. The third value that Azure takes, for Databricks,
	// is left out, because it also deletes data that is kept otherwise.
	forced := harmlessValue("--force-deletion-types", "-f")
	forced.Allowed = Allowed{Words: []string{"Microsoft.Compute/virtualMachineScaleSets", "Microsoft.Compute/virtualMachines"}}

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
				Kind: WayBackClaim, SourceHeading: "a group that Azure manages", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember28(microsoftDocs+"azure/aks/faq", "When you delete your cluster, the node resource group and all its resources are also deleted."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "a storage account", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember28(storageAccount, "The storage account was deleted within the past 14 days."),
					onDecember28(storageAccount, "If the resource group was deleted, you must recreate it."),
					onDecember28(storageAccount, "Recovery of a deleted storage account is not guaranteed."),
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
			{Text: "a group that Azure manages for one of the resources can go too, such as the node resource group of an AKS cluster", ShownWhen: NoteAlways},
			{Text: "a storage account can perhaps be recovered within 14 days, but the resource group has to be made again first", ShownWhen: NoteAlways},
			{Text: "some resources can perhaps be restored one by one. Ask about the delete command of each", ShownWhen: NoteAlways},
			{Text: "Azure support can look whether something can be restored, but that is not certain", ShownWhen: NoteAlways},
		},
	}}
	return rule
}
