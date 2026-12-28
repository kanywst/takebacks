package rules

import "time"

// What holds for a vault and for a secret in it.

const (
	keyVaultGuide     = microsoftDocs + "azure/key-vault/general/"
	keyVaultDeletion  = keyVaultGuide + "soft-delete-overview"
	keyVaultREST      = microsoftDocs + "rest/api/keyvault/"
	keyVaultSettings  = keyVaultREST + "keyvault/vaults/get?view=rest-keyvault-keyvault-2024-11-01"
	keyVaultReference = azReference + "keyvault?view=azure-cli-latest"

	purgeEndsIt = `unless purge protection is on, somebody with the right to purge can end it at any time. "scheduledPurgeDate" in this is the latest end:`
)

// keyVaultPeriod goes from the shortest to the longest one that a vault can have.
// The command does not say which one it is.
func keyVaultPeriod() *Period {
	const day = 24 * time.Hour
	return &Period{Shortest: 7 * day, Longest: 90 * day}
}

func keyVaultPeriodClaim() Claim {
	return Claim{
		Kind: PeriodClaim, SourceHeading: "the period", AppliesWhen: Always,
		Evidence: []Evidence{
			keyVaultKeeps(),
			onDecember29(keyVaultDeletion, "If no configuration is specified, the default recovery period is set to 90 days to provide users with sufficient time to notice an accidental secret deletion and respond."),
		},
	}
}

func keyVaultKeeps() Evidence {
	return onDecember29(keyVaultDeletion, "Once a secret, key, certificate, or key vault is deleted, it remains recoverable for a configurable period of 7 to 90 calendar days.")
}

func keyVaultSoftDelete(more ...Evidence) Claim {
	return Claim{
		Kind: SetupCondition, Wording: "soft-delete was on for the vault and nobody purges it",
		SourceHeading: "it can be undone if soft-delete was on", AppliesWhen: Always,
		Evidence: append([]Evidence{
			keyVaultKeeps(),
			onDecember29(keyVaultDeletion, "When creating a new key vault, soft-delete is on by default. Once soft-delete is enabled on a key vault, it can't be disabled."),
		}, more...),
	}
}

func keyVaultPurge(wording string, more ...Evidence) Claim {
	return Claim{
		Kind: EarlyEndCondition, Wording: wording, SourceHeading: "a purge can end it early", AppliesWhen: UntilOver,
		Evidence: append([]Evidence{
			onDecember29(keyVaultDeletion, "Purge protection is an optional Key Vault behavior and is not enabled by default."),
			onDecember29(keyVaultDeletion, "When purge protection is on, a vault or an object in the deleted state can't be purged until the retention period passes."),
		}, more...),
	}
}

func keyVaultWithoutSoftDelete(lost string, more ...Evidence) Claim {
	return Claim{
		Kind: Loss, Wording: lost + ", if soft-delete was off", SourceHeading: "lost if soft-delete was off", AppliesWhen: IfConditionFails,
		Evidence: append([]Evidence{
			onDecember29(keyVaultDeletion, "If a key vault does not have soft-delete protection enabled, deleting a key deletes it permanently."),
		}, more...),
	}
}

func keyVaultWhenOver(lost string, more ...Evidence) Claim {
	return Claim{
		Kind: Loss, Wording: lost, SourceHeading: "what is lost when the time is over", AppliesWhen: WhenOver,
		Evidence: append([]Evidence{
			onDecember29(keyVaultDeletion, "Unless a key vault or key vault object is recovered, at the end of the retention interval the service performs a purge of the soft-deleted key vault or key vault object and its content."),
		}, more...),
	}
}

func keyVaultRights(more ...Evidence) Claim {
	return Claim{
		Kind: WayBackClaim, SourceHeading: "who can undo it", AppliesWhen: UntilOver,
		Evidence: append([]Evidence{
			onDecember29(keyVaultDeletion, "Only a specifically privileged user can restore a key vault or key vault object by issuing a recover command on the corresponding proxy resource."),
		}, more...),
	}
}

func keyVaultSettingsClaim() Claim {
	return Claim{
		Kind: WayBackClaim, SourceHeading: "what the settings of the vault show", AppliesWhen: UntilOver,
		Evidence: []Evidence{
			onDecember29(keyVaultSettings, "softDelete data retention days. It accepts >=7 and <=90."),
			onDecember29(keyVaultSettings, "Setting this property to true activates protection against purge for this vault and its content - only the Key Vault service may initiate a hard, irrecoverable deletion."),
		},
	}
}

// keyVaultCheckBefore looks at the settings of the vault, which are gone once the
// vault is deleted.
func keyVaultCheckBefore(vault Placeholder) Check {
	return Check{
		Text: `is "enableSoftDelete" true?`, Moment: BeforeRun,
		Command: readingWith(
			"az keyvault show --name <vault>",
			onDecember29(keyVaultReference, "az keyvault show [--hsm-name] [--name] [--resource-group]"),
			onDecember29(keyVaultSettings, "Property to specify whether the 'soft delete' functionality is enabled for this key vault."),
			vault,
		),
	}
}

func keyVaultHowLong() Note {
	return Note{
		Text:      `the check before the run also shows "softDeleteRetentionInDays", which is the number of days. If "enablePurgeProtection" is true there, nobody can purge it earlier`,
		ShownWhen: WhenRanMissing,
	}
}
