package rules

func azKeyVaultSecretDelete() Rule {
	const (
		vaultName   = "--vault-name"
		everything  = "the secret and all its versions"
		reference   = azReference + "keyvault/secret?view=azure-cli-latest"
		deleted     = keyVaultREST + "secrets/get-deleted-secret/get-deleted-secret?view=rest-keyvault-secrets-2025-07-01"
		showDeleted = "az keyvault secret show-deleted --vault-name <vault> --name <secret>"
	)
	vault := Placeholder{Name: "<vault>", FilledFrom: FilledFromOptionValue, Source: vaultName}
	secret := wholeName("<secret>")
	showDeletedUsage := onDecember27(reference, "az keyvault secret show-deleted [--acquire-policy-token] [--change-reference] [--id] [--name] [--vault-name]")
	allVersions := onDecember27(reference, "Delete all versions of a secret.")

	inVault := Outcome{
		CaseName:    "a secret of a named vault",
		AppliesWhen: []Test{optionPresent(vaultName)},
		WayBack:     OnlyIf,
		Claims: []Claim{
			keyVaultSoftDelete(
				onDecember27(keyVaultGuide+"key-vault-recovery", "When soft-delete is enabled on your key vault (which is now the default), this command moves the secret to a soft-deleted state rather than permanently deleting it."),
			),
			keyVaultPeriodClaim(),
			keyVaultPurge(
				"nobody has purged the secret yet",
				onDecember27(keyVaultDeletion, "Second, a user must purge the object in the soft-deleted state."),
				onDecember27(deleted, "This level guarantees the recoverability of the deleted entity during the retention interval, unless a Purge operation is requested, or the subscription is cancelled."),
			),
			keyVaultWithoutSoftDelete(everything, allVersions),
			{
				Kind: WayBackClaim, SourceHeading: "until it is recovered", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember28(keyVaultDeletion, "When a key vault object, such as a key, is deleted, the service places the object in a deleted state, making it inaccessible to any retrieval operations."),
				},
			},
			keyVaultRights(),
			{
				Kind: WayBackClaim, SourceHeading: "which versions come back", AppliesWhen: UntilOver,
				Evidence: []Evidence{onDecember28(reference, "Recovers the deleted secret to the latest version.")},
			},
			keyVaultSettingsClaim(),
			keyVaultWhenOver(everything, allVersions),
		},
		Period: keyVaultPeriod(),
		UndoSteps: []UndoStep{{Command: &CommandTemplate{
			Text: "az keyvault secret recover --vault-name <vault> --name <secret>", Placeholders: []Placeholder{vault, secret}, IsReadOnly: No,
			CommandEvidence: onDecember27(reference, "az keyvault secret recover [--acquire-policy-token] [--change-reference] [--id] [--name] [--vault-name]"),
		}}},
		Checks: []Check{
			keyVaultCheckBefore(vault),
			{
				Text: "is the secret shown?", Moment: AfterRun,
				Command: readingWith(
					showDeleted, showDeletedUsage,
					onDecember27(reference, "The Get Deleted Secret operation returns the specified deleted secret along with its attributes."),
					vault, secret,
				),
			},
		},
		Notes: []Note{
			keyVaultHowLong(),
			{
				Text: purgeEndsIt, ShownWhen: NoteUntilOver,
				Command: readingWith(
					showDeleted, showDeletedUsage,
					onDecember27(deleted, "The time when the secret is scheduled to be purged, in UTC"),
					vault, secret,
				),
			},
			{Text: "it also ends when the subscription is cancelled", ShownWhen: NoteUntilOver},
			{Text: "until it is recovered, nobody can read the secret, and only somebody with special rights can recover it", ShownWhen: NoteUntilOver},
			{
				Text:      "the documentation speaks of the latest version, and does not say whether the undo brings back older ones too",
				ShownWhen: NoteUntilOver,
			},
		},
		Tried: Tried{State: NotOnARealAccount},
	}

	rule := azRule("az keyvault secret delete", "secret", "<secret>", nil, Option{
		// It names the place of the secret, but az keyvault show has no such option.
		// So the commands take the value where it belongs.
		Name: vaultName, Spellings: []string{vaultName}, Position: AfterCommand,
		TakesValue: Yes, Effect: ChoosesOutcome, SelectsPlace: No, ValueName: "vault",
	})
	rule.Outcomes = []Outcome{
		inVault,
		// Without a vault, no command would find the secret.
		{CaseName: "no vault is named", WayBack: NotCertain},
	}
	return rule
}
