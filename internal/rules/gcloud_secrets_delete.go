package rules

func gcloudSecretsDelete() Rule {
	const (
		reference = gcloudReference + "secrets/delete"
		backups   = googleCloudDocs + "secret-manager/docs/secret-backup-and-restore-overview"
	)
	permanent := onDecember27(backups, "Deleting a secret is permanent: Secret Manager removes the secret, all of its versions, and its metadata, and you can't undo the deletion.")

	rule := gcloudRule(
		"gcloud secrets delete", "secret", []string{"projects/<project>/secrets/<secret>", "<secret>"},
		harmlessValue("--etag"),
		carriedPlace("--location"),
	)
	rule.Outcomes = []Outcome{{
		CaseName: "one secret",
		WayBack:  Documented,
		Claims: []Claim{
			{
				Kind: WayBackClaim, SourceHeading: "it cannot be undone", AppliesWhen: Always,
				Evidence: []Evidence{onDecember27(reference, "This action is irreversible."), permanent},
			},
			{
				Kind: Loss, Wording: "the secret, all its versions and its metadata",
				SourceHeading: "what is lost", AppliesWhen: Always, Evidence: []Evidence{permanent},
			},
			{
				Kind: WayBackClaim, SourceHeading: "a backup that was made before", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember27(backups, "With a backup, you can restore the secret, including the payloads of all versions that were enabled or disabled when you created the backup."),
					onDecember28(backups, "Restoring a backup creates a new secret and doesn't change the source secret."),
					onDecember28(backups, "By default, secret backups expire after 180 days."),
					onDecember27(backups, "A restored secret doesn't keep the Identity and Access Management (IAM) policy, rotation schedule, expiration settings, or Pub/Sub notification topics of the source secret."),
					onDecember28(backups, "Source replication policy and CMEK settings."),
				},
			},
		},
		Notes: []Note{
			{
				Text:      "a backup of the secret that was made before can be restored, but only as a new secret. By default, a backup expires after 180 days",
				ShownWhen: NoteAlways,
			},
			{
				Text:      "such a new secret does not have the IAM policy, the rotation schedule, the expiration settings, the Pub/Sub topics, the replication policy and the CMEK settings of the old one",
				ShownWhen: NoteAlways,
			},
		},
	}}
	return rule
}
