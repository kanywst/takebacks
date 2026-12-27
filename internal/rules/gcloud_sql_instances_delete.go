package rules

import (
	"slices"
	"time"
)

const (
	cloudSQLGuide     = googleCloudDocs + "sql/docs/mysql/"
	cloudSQLDeleting  = cloudSQLGuide + "delete-instance"
	cloudSQLBackups   = cloudSQLGuide + "backup-recovery/backups"
	cloudSQLInstances = cloudSQLGuide + "admin-api/rest/v1/instances"
	cloudSQLReference = gcloudReference + "sql/"
)

func gcloudSQLInstancesDelete() Rule {
	const (
		final = "--enable-final-backup"
		days  = "--final-backup-retention-days"
	)
	rule := gcloudRule(
		"gcloud sql instances delete", "Cloud SQL instance", []string{"<instance>"},
		choosingSwitch(final),
		Option{
			Name: days, Spellings: []string{days}, Position: AfterCommand,
			TakesValue: Yes, Allowed: Allowed{Min: 1, Max: 365, Unit: 24 * time.Hour}, DefaultValue: "30",
			Effect: SetsPeriod, SelectsPlace: No,
		},
		harmlessValue("--final-backup-description"),
		harmlessSwitch("--async"),
	)
	rule.WorseOption = Exists
	rule.Outcomes = []Outcome{cloudSQLFinalBackup(final, days), cloudSQLOwnSetting()}
	return rule
}

// cloudSQLFinalBackup is the case in which the command asks for the backup.
func cloudSQLFinalBackup(final, days string) Outcome {
	return cloudSQLOutcome(Outcome{
		CaseName:    "with a final backup",
		AppliesWhen: []Test{optionPresent(final)},
		Claims: []Claim{
			{
				Kind: SetupCondition, Wording: "the final backup worked",
				SourceHeading: "it can be undone from the final backup", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember28(cloudSQLDeleting, "If you take a final backup as part of deleting an instance, then you can use this backup to recover the instance, either by creating an instance from the final backup or by restoring the final backup to an existing instance."),
					onDecember28(cloudSQLDeleting, "the status of the final backup is FAILED"),
					onDecember28(cloudSQLReference+"instances/delete", "Enables the final backup to be taken at the time of instance deletion."),
				},
			},
			{
				Kind: PeriodClaim, SourceHeading: "the period", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember28(cloudSQLReference+"instances/delete", "The valid range is between 1 and 365. For instances managed by BackupDR, the valid range is between 1 day and 10 years (3653 days). Default value is 30 days."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "a setting of the instance for final backups", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember28(cloudSQLBackups, "the selection you make when you delete your instance must match the final backup instance configuration you set when you enabled final backup for your instance."),
				},
			},
		},
		Period: &Period{OptionName: days},
		Notes: []Note{{
			Text:      "if the instance has a setting of its own for final backups, the command works only when it fits that setting",
			ShownWhen: WhenRanMissing,
		}},
	})
}

// cloudSQLOwnSetting is the case in which only a setting of the instance can make
// the backup.
func cloudSQLOwnSetting() Outcome {
	const day = 24 * time.Hour
	return cloudSQLOutcome(Outcome{
		CaseName: "without a final backup in the command",
		Claims: []Claim{
			{
				Kind: SetupCondition, Wording: "the instance was set to make a final backup",
				SourceHeading: "it can be undone if the instance was set to make a final backup", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember28(cloudSQLDeleting, "If the instance-level final backup setting is enabled, then Cloud SQL takes a final backup by using the instance setting"),
				},
			},
			{
				Kind: PeriodClaim, SourceHeading: "the period", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember28(cloudSQLBackups, "This can range from 1 day to 365 days for standard backups, or 1 day to 10 years for enhanced backups."),
					onDecember28(cloudSQLBackups, "By default, Cloud SQL retains the final backup for 30 days."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the number of days", AppliesWhen: UntilOver,
				Evidence: []Evidence{onDecember28(cloudSQLInstances, "The number of days to retain the final backup after the instance deletion.")},
			},
		},
		Period: &Period{Shortest: day, Longest: 3653 * day}, // 10 years, as the reference counts them
		Checks: []Check{{
			Text: `is a final backup on in "finalBackupConfig"?`, Moment: BeforeRun,
			Command: cloudSQLDescribing(onDecember28(cloudSQLInstances, "The final backup configuration for the instance.")),
		}},
		Notes: []Note{{
			Text:      `"retentionDays" in the check before the run is the number of days, which is 30 unless somebody changed it`,
			ShownWhen: WhenRanMissing,
		}},
	})
}

func cloudSQLDescribing(output Evidence) *CommandTemplate {
	return readingWith(
		"gcloud sql instances describe <instance>",
		onDecember28(cloudSQLReference+"instances/describe", "gcloud sql instances describe INSTANCE [GCLOUD_WIDE_FLAG …]"),
		output, wholeName("<instance>"),
	)
}

// cloudSQLOutcome adds what holds in both cases.
func cloudSQLOutcome(own Outcome) Outcome {
	const (
		left      = cloudSQLGuide + "backup-recovery/manage-backups-deleted-instance"
		restoring = cloudSQLGuide + "backup-recovery/restore"
		options   = cloudSQLGuide + "backup-recovery/backup-options"
		undoing   = cloudSQLReference + "backups/restore"
	)
	list := readingWith(
		"gcloud sql backups list",
		onDecember28(cloudSQLReference+"backups/list", "gcloud sql backups list [--instance=INSTANCE, -i INSTANCE]"),
		onDecember28(cloudSQLReference+"backups/list", "Lists all backups associated with the project or a given Cloud SQL instance"),
	)
	own.WayBack = OnlyIf
	own.Claims = slices.Concat(own.Claims, []Claim{
		{
			Kind: EarlyEndCondition, Wording: "nobody has deleted the backup yet", SourceHeading: "the backup can go early", AppliesWhen: UntilOver,
			Evidence: []Evidence{
				onDecember28(left, "You can delete a final or retained on-demand and automated backup for a deleted instance at any time."),
				onDecember28(left, "Once you manually delete a retained or final backup, it can't be recovered."),
				onDecember28(left, "To shorten the retention period of a final backup (set an expiration time that's earlier than the current one), you need the"),
			},
		},
		{
			Kind: Loss, Wording: "its IP address, its database flags, its backup settings, and its earlier backups unless it was set to keep them",
			SourceHeading: "what is always lost", AppliesWhen: Always,
			Evidence: []Evidence{
				onDecember28(cloudSQLBackups, "Restoring from a backup doesn't retain the IP address of the deleted instance."),
				onDecember28(restoring, "The flags from the source instance aren't restored."),
				onDecember28(restoring, "the target instance's backup configurations are set to default values"),
				onDecember28(cloudSQLDeleting, "When you delete an instance, Cloud SQL deletes all resources for the instance, including on-demand backups and automated backups."),
				onDecember28(cloudSQLInstances, "When this parameter is set to true, Cloud SQL retains backups of the instance even after the instance is deleted."),
			},
		},
		{
			Kind: Loss, Wording: "the instance and its data, if no backup is left",
			SourceHeading: "lost if there is no backup", AppliesWhen: IfConditionFails,
			Evidence: []Evidence{onDecember28(cloudSQLBackups, "If you delete an instance without taking a final backup of the data, then no data recovery is possible.")},
		},
		{
			Kind: WayBackClaim, SourceHeading: "what the undo does", AppliesWhen: UntilOver,
			Evidence: []Evidence{
				onDecember28(restoring, "The restore operation overwrites all data on the target instance."),
				onDecember28(cloudSQLDeleting, "The deleted instance name can be reused immediately to create a new instance."),
				onDecember28(undoing, "When backup Name is used to restore it lets you restore to an existing instance or a new instance."),
				onDecember28(undoing, "The ID of the backup run to restore from or the backup NAME for restore to existing/new instance."),
			},
		},
		{
			// Another page says that there is no way back without a backup, so this
			// stays a chance.
			Kind: WayBackClaim, SourceHeading: "without a backup", AppliesWhen: UntilOver,
			Evidence: []Evidence{
				onDecember28(cloudSQLDeleting, "you can request to recover the instance by contacting Cloud Customer Care within 4 days from the time that the instance is deleted."),
				onDecember28(cloudSQLDeleting, "If the instance can be recovered,"),
			},
		},
		{
			Kind: WayBackClaim, SourceHeading: "other backups that are kept", AppliesWhen: Always,
			Evidence: []Evidence{onDecember28(cloudSQLBackups, "Retained backups are backups that are retained by Cloud SQL after an instance is deleted.")},
		},
		{
			Kind: WayBackClaim, SourceHeading: "enhanced backups", AppliesWhen: Always,
			Evidence: []Evidence{
				onDecember28(options, "any backups created when the plan is active on your Cloud SQL instance are stored in the backup vault in the backups project."),
				onDecember28(options, "If you delete your instance, then all of your instance's backups that were created when your instance was live are retained automatically and follow the same retention settings set by the backup plan when the instance was live."),
				onDecember28(cloudSQLGuide+"backup-recovery/restoring", "If your instance is using enhanced backups, see List all backups in a backup vault."),
				onDecember28(undoing, "To restore using a backupDR backup, use the backupDR ID."),
				onDecember28(gcloudReference+"backup-dr/backups/list", "gcloud backup-dr backups list - list Backups"),
			},
		},
		{
			Kind: WayBackClaim, SourceHeading: "the key of the instance", AppliesWhen: Always,
			Evidence: []Evidence{
				onDecember28(cloudSQLGuide+"cmek", "If you destroy it, you also destroy the backups created from the instance, because the key is used to decrypt the backup."),
			},
		},
		{
			Kind: WayBackClaim, SourceHeading: "more time for the backup", AppliesWhen: Always,
			Evidence: []Evidence{onDecember28(left, "Update a backup's description or extend a final backup's retention")},
		},
		{
			Kind: WayBackClaim, SourceHeading: "a replica has no backups", AppliesWhen: Always,
			Evidence: []Evidence{
				onDecember28(cloudSQLBackups, "Since replica instances are copies of primary instances, backups are maintained with the primary instance."),
				onDecember28(cloudSQLBackups, "Final backups aren't supported for replica instances."),
			},
		},
		{
			Kind: Loss, Wording: "the instance and its data, unless another backup was kept or the final one got more time",
			SourceHeading: "what is lost when the time is over", AppliesWhen: WhenOver,
			Evidence: []Evidence{onDecember28(cloudSQLBackups, "You can then restore the instance from the backup as long as it's available.")},
		},
	})
	own.UndoSteps = []UndoStep{{Command: &CommandTemplate{
		// The undo overwrites its target, so the old name is not filled in.
		Text: "gcloud sql backups restore <backup-name> --restore-instance <new-instance>",
		Placeholders: []Placeholder{
			{Name: "<backup-name>", FilledFrom: Person}, {Name: "<new-instance>", FilledFrom: Person},
		},
		IsReadOnly:      No,
		CommandEvidence: onDecember28(undoing, "gcloud sql backups restore ID --restore-instance=RESTORE_INSTANCE"),
	}}}
	own.Checks = append(own.Checks, Check{
		Text: "is there a final backup of the instance, and did it succeed?", Moment: AfterRun, Command: list,
	})
	own.Notes = append(
		own.Notes,
		Note{Text: "the undo needs the name of the backup from the list, and not its ID. Only an enhanced backup needs its ID", ShownWhen: NoteUntilOver},
		Note{
			Text:      "the undo overwrites everything in an instance that has the name you give. Take a new name, or the old one only while this finds nothing:",
			ShownWhen: NoteUntilOver,
			Command: cloudSQLDescribing(
				onDecember28(cloudSQLReference+"instances/describe", "Displays configuration and metadata about a Cloud SQL instance."),
			),
		},
		Note{
			Text:      "somebody can delete the backup or shorten its time at any moment. This shows the backups that are left:",
			ShownWhen: NoteUntilOver, Command: list,
		},
		Note{
			Text:      "if there is no backup, ask Google Cloud Customer Care within 4 days of the run. That is a chance and no promise",
			ShownWhen: NoteUntilOver,
		},
		Note{Text: "somebody can also give the final backup more time", ShownWhen: NoteUntilOver},
		Note{Text: "an instance can also be set to keep its other backups. This shows them:", ShownWhen: NoteAlways, Command: list},
		Note{
			Text:      `an instance with enhanced backups keeps them in a backup vault, which can be in another project, and this list may not have them. "gcloud backup-dr backups list" in that project shows them`,
			ShownWhen: NoteAlways,
		},
		Note{
			Text:      "if the instance had a key of its own in Cloud KMS, keep every version of that key. Without it the backups are lost too",
			ShownWhen: NoteAlways,
		},
		Note{Text: "a replica has no backups of its own. Those of its primary instance have its data", ShownWhen: NoteAlways},
	)
	own.Tried = Tried{State: NotOnARealAccount}
	return own
}
