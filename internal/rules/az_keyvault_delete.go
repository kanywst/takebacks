package rules

func azKeyVaultDelete() Rule {
	const (
		everything  = "the vault and everything in it"
		showDeleted = "az keyvault show-deleted --name <vault>"
		deleted     = keyVaultREST + "keyvault/vaults/get-deleted?view=rest-keyvault-keyvault-2024-11-01"
	)
	vault := wholeName("<vault>")
	showDeletedUsage := onDecember27(keyVaultReference, "az keyvault show-deleted [--acquire-policy-token] [--change-reference] [--hsm-name] [--location] [--name]")

	rule := azRule(
		"az keyvault delete", "vault", "<vault>", nil,
		// The undo finds the vault without its group.
		harmlessValue("--resource-group", "-g"),
		harmlessSwitch("--no-wait"),
	)
	rule.Outcomes = []Outcome{{
		CaseName: "one vault",
		WayBack:  OnlyIf,
		Claims: []Claim{
			keyVaultSoftDelete(),
			keyVaultPeriodClaim(),
			keyVaultPurge(
				"nobody has purged the vault yet",
				onDecember28(keyVaultDeletion, `In general, only the subscription owner or a user with the "Key Vault Purge Operator" Azure RBAC role can purge a key vault.`),
				onDecember27(keyVaultDeletion, "The POST operation triggers the immediate and irrecoverable deletion of that vault."),
			),
			{
				Kind: Loss, Wording: "services that were connected to the vault, such as role assignments and Event Grid subscriptions",
				SourceHeading: "what is always lost", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember27(keyVaultDeletion, "When a Key Vault is soft-deleted, services that are integrated with the Key Vault are deleted."),
					onDecember27(keyVaultDeletion, "Recovering a soft-deleted Key Vault does not restore these services."),
					onDecember27(keyVaultDeletion, "For example: Azure RBAC roles assignments and Event Grid subscriptions."),
					onDecember28(keyVaultDeletion, "They must be recreated."),
				},
			},
			keyVaultWithoutSoftDelete(everything),
			keyVaultRights(onDecember28(keyVaultDeletion, "Only users with special permissions can list deleted vaults.")),
			keyVaultSettingsClaim(),
			keyVaultWhenOver(everything),
		},
		Period: keyVaultPeriod(),
		UndoSteps: []UndoStep{{Command: &CommandTemplate{
			Text: "az keyvault recover --name <vault>", Placeholders: []Placeholder{vault}, IsReadOnly: No,
			CommandEvidence: onDecember27(keyVaultReference, "az keyvault recover [--acquire-policy-token] [--change-reference] [--hsm-name] [--location] [--name] [--no-wait] [--resource-group]"),
		}}},
		Checks: []Check{
			keyVaultCheckBefore(vault),
			{
				Text: "is the vault shown?", Moment: AfterRun,
				Command: readingWith(showDeleted, showDeletedUsage, onDecember27(keyVaultReference, "Show details of a deleted Vault or HSM."), vault),
			},
		},
		Notes: []Note{
			keyVaultHowLong(),
			{
				Text: purgeEndsIt, ShownWhen: NoteUntilOver,
				Command: readingWith(showDeleted, showDeletedUsage, onDecember27(deleted, "The scheduled purged date."), vault),
			},
			{Text: "only somebody with special rights can see a deleted vault and recover it", ShownWhen: NoteUntilOver},
			{Text: "after the undo, the role assignments and the Event Grid subscriptions have to be made again", ShownWhen: NoteUntilOver},
		},
		Tried: Tried{State: NotOnARealAccount},
	}}
	return rule
}
