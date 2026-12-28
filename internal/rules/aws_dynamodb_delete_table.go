package rules

import "time"

func awsDynamoDBDeleteTable() Rule {
	const (
		guide     = awsDocs + "amazondynamodb/latest/developerguide/"
		recovery  = guide + "PointInTimeRecovery_Howitworks.html"
		backups   = awsCommandReference + "dynamodb/list-backups.html"
		deleteRef = awsCommandReference + "dynamodb/delete-table.html"
	)
	table := wholeName("<table>")
	wholeTable := []Evidence{onDecember29(deleteRef, "The DeleteTable operation deletes a table and all of its items.")}

	// An ARN names the region as well, which would be missing in the commands.
	rule := awsRule("aws dynamodb delete-table", "table", "--table-name", "<table>")
	rule.Outcomes = []Outcome{{
		CaseName: "one table",
		WayBack:  OnlyIf,
		Claims: []Claim{
			{
				Kind: SetupCondition, Wording: "point-in-time recovery was on",
				SourceHeading: "it can be undone if point-in-time recovery was on", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember29(recovery, "When you delete a table that has point-in-time recovery enabled, DynamoDB automatically creates a backup snapshot called a system backup and retains it for 35 days (at no additional cost)."),
				},
			},
			{
				Kind: PeriodClaim, SourceHeading: "the period", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember29(backups, "This SYSTEM on-demand backup expires automatically 35 days after its creation."),
					onDecember29(recovery, "The system backup will be created upon table deletion, and is a snapshot of the table right before the table is deleted."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the undo", AppliesWhen: UntilOver,
				Evidence: []Evidence{onDecember29(recovery, "You can use the system backup to restore the deleted table to the state it was in before deletion.")},
			},
			{
				Kind:          Loss,
				Wording:       "settings that a restore does not bring back: auto scaling, IAM policies, alarms, tags, streams, time to live, table class, deletion protection and point-in-time recovery",
				SourceHeading: "what is always lost", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember29(guide+"CreateBackup.html", "You must manually set up the following on the restored table: Auto scaling policies AWS Identity and Access Management (IAM) policies Amazon CloudWatch metrics and alarms Tags Stream settings Time to Live (TTL) settings Deletion protection settings Point in time recovery (PITR) settings"),
					onDecember29(guide+"Restore.Tutorial.html", "Tables restored from backups are always created using the DynamoDB Standard table class."),
				},
			},
			{
				Kind: Loss, Wording: "the table and all its items, if point-in-time recovery was off",
				SourceHeading: "what is lost without the backup", AppliesWhen: IfConditionFails, Evidence: wholeTable,
			},
			{
				Kind: Loss, Wording: "the table and all its items",
				SourceHeading: "what is lost without the backup", AppliesWhen: WhenOver, Evidence: wholeTable,
			},
			{
				Kind: WayBackClaim, SourceHeading: "what the check does not count", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember29(recovery, "ContinuousBackupsStatus is always ENABLED for a DynamoDB table and can't be disabled."),
					onDecember29(backups, "Time at which the backup was created."),
					onDecember29(backups, "Possible values: CREATING DELETED AVAILABLE"),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the key of the table", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember29(guide+"encryption.usagenotes.html", "Any existing on-demand backups remain encrypted with the customer managed key that was used when those backups were created. You will need that same key to restore those backups."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "a replica of a global table", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember29(guide+"Point-in-time-recovery.html", "When you restore the table, the backup restores to an independent table that is not part of the global table."),
				},
			},
		},
		Period: &Period{Fixed: 35 * 24 * time.Hour},
		UndoSteps: []UndoStep{changingAWS(
			"aws dynamodb restore-table-from-backup --target-table-name <table> --backup-arn <backup-arn>",
			"restore-table-from-backup --target-table-name <value> --backup-arn <value>",
			table, Placeholder{Name: "<backup-arn>", FilledFrom: Person},
		)},
		Checks: []Check{
			{
				Text: `is "PointInTimeRecoveryStatus" "ENABLED"?`, Moment: BeforeRun,
				Command: readingAWS(
					"aws dynamodb describe-continuous-backups --table-name <table>", "describe-continuous-backups --table-name <value>",
					"If point in time recovery is enabled, PointInTimeRecoveryStatus will be set to ENABLED.", table,
				),
			},
			{
				// The list can have the backup of an older table with the same name.
				Text: `is there a backup of your table from the time of the run, with "BackupStatus" "AVAILABLE"?`, Moment: AfterRun,
				Command: readingAWS(
					"aws dynamodb list-backups --backup-type SYSTEM", "list-backups [--table-name <value>]",
					"SYSTEM - If you delete a table with point-in-time recovery enabled, a SYSTEM backup is automatically created and is retained for 35 days (at no additional cost).",
				),
			},
		},
		Notes: []Note{
			{Text: `"ContinuousBackupsStatus" is always "ENABLED" and does not count`, ShownWhen: WhenRanMissing},
			{Text: `"BackupArn" in the list of backups is the ARN for the undo`, ShownWhen: NoteUntilOver},
			{Text: "if the table was encrypted with a KMS key of your own, the undo needs that key", ShownWhen: NoteUntilOver},
			{Text: "a replica of a global table comes back as a table of its own", ShownWhen: NoteUntilOver},
		},
		Tried: Tried{State: NotOnARealAccount},
	}}
	return rule
}
