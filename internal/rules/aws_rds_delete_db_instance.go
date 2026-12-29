package rules

import "slices"

const (
	rdsGuide     = awsDocs + "AmazonRDS/latest/UserGuide/"
	rdsDeleting  = rdsGuide + "USER_DeleteInstance.html"
	rdsRetaining = rdsGuide + "USER_WorkingWithAutomatedBackups.Retaining.html"

	rdsNewInstance = "the undo makes a new instance with the default network, security group and parameter group, unless you name others"
	rdsNeedsTheKey = "if the instance was encrypted with a KMS key of your own, the undo needs that key"
)

func awsRDSDeleteDBInstance() Rule {
	const (
		skip      = "--skip-final-snapshot"
		final     = "--final-db-snapshot-identifier"
		keep      = "--no-delete-automated-backups"
		doNotKeep = "--delete-automated-backups"
	)
	keeps := []Test{optionPresent(keep), {Kind: OptionPresent, Option: doNotKeep, Not: true}}
	when := func(o Outcome, tests ...Test) Outcome {
		o.AppliesWhen = tests
		return o
	}

	rule := awsRule(
		"aws rds delete-db-instance", "instance", "--db-instance-identifier", "<instance>",
		choosingSwitch(skip),
		harmlessSwitch("--no-skip-final-snapshot"),
		Option{
			Name: final, Spellings: []string{final}, Position: AfterCommand,
			TakesValue: Yes, Effect: ChoosesOutcome, SelectsPlace: No, ValueName: "snapshot",
		},
		choosingSwitch(keep),
		choosingSwitch(doNotKeep),
	)
	rule.WorseOption = Exists
	rule.Outcomes = []Outcome{
		// The service refuses the two together.
		when(Outcome{CaseName: "both snapshot options", WayBack: NotCertain}, optionPresent(skip), optionPresent(final)),
		when(rdsKeptBackups(), slices.Concat([]Test{optionPresent(skip)}, keeps)...),
		when(rdsNothingKept(), optionPresent(skip)),
		when(rdsSnapshotAndBackups(final), slices.Concat([]Test{optionPresent(final)}, keeps)...),
		when(rdsSnapshotOnly(final), optionPresent(final)),
		// A normal instance needs one of the two options, and one of Aurora does not.
		{CaseName: "no snapshot option", WayBack: NotCertain},
	}
	return rule
}

// rdsSnapshotAndBackups is the case in which the most is left.
func rdsSnapshotAndBackups(final string) Outcome {
	const (
		restoring = rdsGuide + "USER_RestoreFromSnapshot.html"
		reference = awsCommandReference + "rds/restore-db-instance-from-db-snapshot.html"
	)
	snapshot := Placeholder{Name: "<snapshot>", FilledFrom: FilledFromOptionValue, Source: final}
	return Outcome{
		CaseName: "a final snapshot and the automated backups",
		WayBack:  OnlyIf,
		Claims: []Claim{
			{
				Kind: WayBackClaim, SourceHeading: "it can be undone from the final snapshot", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(rdsDeleting, "If you take a final snapshot, you can use it to restore your deleted DB instance."),
					onDecember30(rdsRetaining, "The final snapshot doesn't expire."),
				},
			},
			{
				Kind: Loss, Wording: "some of its settings", SourceHeading: "its settings", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(reference, "The target database is created from the source database restore point with most of the source's original configuration, including the default security group and DB parameter group."),
					onDecember30(restoring, "When you restore a DB instance, the default virtual private cloud (VPC), DB subnet group, and VPC security group are associated with the restored instance, unless you choose different ones."),
					onDecember30(restoring, "The default DB parameter group is associated with the restored instance, unless you choose a different one."),
				},
			},
			rdsMasterPassword(),
			rdsReadReplicas(),
			{
				Kind: WayBackClaim, SourceHeading: "what the undo needs more", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(restoring, "When you restore a snapshot of a magnetic volume, you must choose a different storage type"),
					onDecember30(restoring, "if the source DB instance uses Oracle Transparent Data Encryption (TDE), the restored DB instance must use an option group that has the TDE option."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the key of the instance", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(restoring, "If you don't specify a KMS key, the restored DB instance uses the same encryption settings as the DB snapshot."),
					onDecember30(restoring, "The key must be enabled, and you must have permission to use it."),
				},
			},
		},
		UndoSteps: []UndoStep{changingAWS(
			"aws rds restore-db-instance-from-db-snapshot --db-instance-identifier <instance> --db-snapshot-identifier <snapshot>",
			"restore-db-instance-from-db-snapshot --db-instance-identifier <value> [--db-snapshot-identifier <value>]",
			wholeName("<instance>"), snapshot,
		)},
		Notes: []Note{
			{
				Text: `the snapshot is complete when this says "available":`, ShownWhen: NoteAlways,
				Command: readingAWS(
					"aws rds describe-db-snapshots --db-snapshot-identifier <snapshot>",
					"describe-db-snapshots [--db-instance-identifier <value>] [--db-snapshot-identifier <value>]",
					"available - The DB snapshot is complete.", snapshot,
				),
			},
			rdsReadReplicasNote(),
			{Text: rdsNewInstance, ShownWhen: NoteAlways},
			{Text: rdsNeedsTheKey, ShownWhen: NoteAlways},
			{Text: "some instances need more options in the undo, for example with magnetic storage or Oracle TDE", ShownWhen: NoteAlways},
		},
		Tried: Tried{State: NotOnARealAccount},
	}
}

func rdsSnapshotOnly(final string) Outcome {
	o := rdsSnapshotAndBackups(final)
	o.CaseName = "a final snapshot"
	// The first line names the loss that comes first.
	o.Claims = append([]Claim{{
		Kind: Loss, Wording: "its automated backups", SourceHeading: "its automated backups are lost", AppliesWhen: Always,
		Evidence: []Evidence{
			rdsRemovesBackups(),
			onDecember30(rdsDeleting, "You can't recover these backups."),
		},
	}}, append(o.Claims, rdsOtherRegion())...)
	o.Notes = append(o.Notes, rdsOtherRegionNote())
	return o
}

func rdsKeptBackups() Outcome {
	const (
		restoring = awsCommandReference + "rds/restore-db-instance-to-point-in-time.html"
		inTime    = rdsGuide + "USER_PIT.html"
		instances = awsCommandReference + "rds/describe-db-instances.html"
		listed    = awsCommandReference + "rds/describe-db-instance-automated-backups.html"
	)
	instance := wholeName("<instance>")
	list := readingAWS(
		"aws rds describe-db-instance-automated-backups", "describe-db-instance-automated-backups [--dbi-resource-id <value>]",
		"For example, use this operation to find details about automated backups for previously deleted instances.",
	)
	return Outcome{
		CaseName: "only the automated backups",
		WayBack:  OnlyIf,
		Claims: []Claim{
			{
				Kind: SetupCondition, Wording: "automated backups were on",
				SourceHeading: "it can be undone if automated backups were on", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(rdsDeleting, "If you retain automated backups, RDS keeps them for the retention period that is in effect for the DB instance at the time when you delete it."),
					onDecember30(rdsGuide+"USER_WorkingWithAutomatedBackups.BackupRetention.html", "Setting the backup retention period to 0 disables automated backups."),
				},
			},
			{
				// No page says when the last one ends, so there is no period.
				Kind: EarlyEndCondition, Wording: "the kept backups have not expired yet",
				SourceHeading: "the backups expire", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(rdsRetaining, "Retained automated backups are removed by the system after their last system snapshot expires."),
					onDecember30(rdsRetaining, "You can remove a retained automated backup in the same way that you can delete a DB instance."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the undo", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(restoring, "The resource ID of the source DB instance from which to restore."),
					onDecember30(restoring, "Specifies whether the DB instance is restored from the latest backup time."),
				},
			},
			{
				Kind: Loss, Wording: "some of its settings", SourceHeading: "its settings", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(restoring, "The target database is created with most of the original configuration, but in a system-selected Availability Zone, with the default security group, the default subnet group, and the default DB parameter group."),
				},
			},
			rdsMasterPassword(),
			rdsReadReplicas(),
			{
				Kind: Loss, Wording: "the changes of its last minutes, if no backup has them yet",
				SourceHeading: "its last minutes", AppliesWhen: Always,
				Evidence: []Evidence{onDecember30(inTime, "RDS uploads transaction logs for DB instances to Amazon S3 every five minutes.")},
			},
			{
				Kind: Loss, Wording: "all data of the instance, if automated backups were off",
				SourceHeading: "lost if automated backups were off", AppliesWhen: IfConditionFails,
				Evidence: []Evidence{rdsNoSnapshot()},
			},
			{
				Kind: WayBackClaim, SourceHeading: "what shows that there are backups", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(inTime, "Setting any database into one of these modes causes the latest restorable time to stop moving ahead for the whole instance."),
					onDecember30(instances, "The latest time to which a database in this DB instance can be restored with point-in-time restore."),
					onDecember30(listed, "retained - Automated backups for deleted instances and after backup replication is stopped."),
					onDecember30(listed, "The latest time you can restore an instance to."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "what the backups do not say", AppliesWhen: Always,
				Evidence: []Evidence{onDecember30(rdsRetaining, "Retained automated backups don't contain information about parameters or option groups.")},
			},
			{
				Kind: WayBackClaim, SourceHeading: "what the undo needs more", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(inTime, "With the BYOL model, your RDS for Db2 DB instances must be associated with a custom parameter group that contains your IBM Site ID and your IBM Customer ID."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the key of the instance", AppliesWhen: Always,
				Evidence: []Evidence{onDecember30(inTime, "If you don't specify a KMS key, the restored DB instance uses the same encryption settings as the source DB instance.")},
			},
			{
				Kind: WayBackClaim, SourceHeading: "Aurora is different", AppliesWhen: Always,
				Evidence: []Evidence{
					rdsAuroraCluster(),
					onDecember30(restoring, "This operation doesn't apply to Aurora MySQL and Aurora PostgreSQL."),
				},
			},
		},
		UndoSteps: []UndoStep{changingAWS(
			"aws rds restore-db-instance-to-point-in-time --source-dbi-resource-id <resource-id> --target-db-instance-identifier <instance> --use-latest-restorable-time",
			"restore-db-instance-to-point-in-time [--source-db-instance-identifier <value>] --target-db-instance-identifier <value>",
			Placeholder{Name: "<resource-id>", FilledFrom: Person}, instance,
		)},
		Checks: []Check{
			{
				Text: `is "BackupRetentionPeriod" above 0, and is "LatestRestorableTime" only a few minutes ago?`, Moment: BeforeRun,
				Command: readingAWS(
					"aws rds describe-db-instances --db-instance-identifier <instance>", "describe-db-instances [--db-instance-identifier <value>]",
					"The number of days for which automatic DB snapshots are retained.", instance,
				),
			},
			{
				// An older instance with the same name can be in the list as well.
				Text: `is your instance in the list as "retained", with a "LatestTime" shortly before the run?`, Moment: AfterRun, Command: list,
			},
		},
		Notes: []Note{
			{
				Text:      "kept backups expire after a while. This shows the resource ID for the undo, and the times that can still be restored:",
				ShownWhen: NoteAlways, Command: list,
			},
			{Text: "the kept backups do not say which parameter and option groups it used", ShownWhen: NoteAlways},
			rdsReadReplicasNote(),
			{Text: rdsNewInstance, ShownWhen: NoteAlways},
			{Text: rdsNeedsTheKey, ShownWhen: NoteAlways},
			{Text: "some instances need more options in the undo, for example Db2 with your own licence", ShownWhen: NoteAlways},
			{Text: "an Aurora instance keeps its data in the cluster, and this undo is not for it", ShownWhen: NoteAlways},
		},
		Tried: Tried{State: NotOnARealAccount},
	}
}

func rdsNothingKept() Outcome {
	const snapshots = awsCommandReference + "rds/describe-db-snapshots.html"
	return Outcome{
		CaseName: "nothing is kept",
		WayBack:  OnlyAChance,
		Claims: []Claim{
			{
				Kind: WayBackClaim, SourceHeading: "only a chance", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(rdsDeleting, "If you need to restore an unintentionally deleted instance, contact AWS Support immediately."),
					onDecember30(rdsDeleting, "Recovery might be possible for a limited time after deletion, but it isn't guaranteed."),
				},
			},
			{
				Kind: Loss, Wording: "all data of the instance and its automated backups, unless a recovery happens to work",
				SourceHeading: "what is lost", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(rdsDeleting, "Deleting a database instance removes all its data and can affect related resources."),
					rdsNoSnapshot(),
					rdsRemovesBackups(),
				},
			},
			rdsReadReplicas(),
			{
				Kind: WayBackClaim, SourceHeading: "earlier manual snapshots stay", AppliesWhen: Always,
				Evidence: []Evidence{onDecember30(rdsDeleting, "When you delete your DB instance, RDS doesn't delete manual DB snapshots.")},
			},
			rdsOtherRegion(),
			{Kind: WayBackClaim, SourceHeading: "Aurora is different", AppliesWhen: Always, Evidence: []Evidence{rdsAuroraCluster()}},
		},
		Notes: []Note{
			{Text: "contact AWS Support at once, because a recovery is possible only for a limited time, if at all", ShownWhen: NoteAlways},
			{
				Text: "a manual snapshot that was taken earlier is still there. Is there one of your instance?", ShownWhen: NoteAlways,
				Command: readingWith(
					"aws rds describe-db-snapshots --snapshot-type manual",
					onDecember30(snapshots, "describe-db-snapshots [--db-instance-identifier <value>] [--db-snapshot-identifier <value>]"),
					onDecember30(snapshots, "manual - Return all DB snapshots that have been taken by my Amazon Web Services account."),
				),
			},
			{
				Text: "a snapshot of AWS Backup is not in that list. Is there one of your instance in this one?", ShownWhen: NoteAlways,
				Command: readingWith(
					"aws rds describe-db-snapshots --snapshot-type awsbackup",
					onDecember30(snapshots, "describe-db-snapshots [--db-instance-identifier <value>] [--db-snapshot-identifier <value>]"),
					onDecember30(snapshots, "awsbackup - Return the DB snapshots managed by the Amazon Web Services Backup service."),
				),
			},
			rdsReadReplicasNote(),
			rdsOtherRegionNote(),
			{Text: "an Aurora instance keeps its data in the cluster", ShownWhen: NoteAlways},
		},
	}
}

// rdsMasterPassword goes at once, whatever else is kept.
func rdsMasterPassword() Claim {
	return Claim{
		Kind: Loss, Wording: "its master password, if RDS kept it in Secrets Manager",
		SourceHeading: "its master password", AppliesWhen: Always,
		Evidence: []Evidence{
			onDecember30(rdsGuide+"rds-secrets-manager.html", "If you delete a DB instance that manages a secret in Secrets Manager, the secret and its associated metadata are also deleted."),
		},
	}
}

// rdsReadReplicas are cut off at once, and no undo links them again.
func rdsReadReplicas() Claim {
	return Claim{
		Kind: Loss, Wording: "the link to its read replicas",
		SourceHeading: "its read replicas", AppliesWhen: Always,
		Evidence: []Evidence{
			onDecember30(rdsDeleting, "If you delete a DB instance that has read replicas in the same AWS Region, each read replica is automatically promoted to a standalone DB instance."),
			onDecember30(rdsGuide+"USER_ReadRepl.Promote.html", "You can't use the DB instance as a replication target because it is no longer a read replica."),
			onDecember30(rdsGuide+"USER_ReadRepl.XRgn.html", "when the source DB instance for a cross-Region read replica is deleted, the read replica is promoted."),
			onDecember30(rdsGuide+"USER_ReadRepl.XRgn.html", "You have to promote the read replica manually or delete it."),
		},
	}
}

func rdsReadReplicasNote() Note {
	return Note{Text: "its read replicas become instances of their own. A PostgreSQL one in another Region has to be promoted by hand", ShownWhen: NoteAlways}
}

func rdsNoSnapshot() Evidence {
	return onDecember30(rdsDeleting, "If you don't take a final snapshot, then no final snapshot exists that you can restore later.")
}

func rdsRemovesBackups() Evidence {
	return onDecember30(awsCommandReference+"rds/delete-db-instance.html", "The default is to remove automated backups immediately after the DB instance is deleted.")
}

func rdsAuroraCluster() Evidence {
	return onDecember30(
		awsDocs+"AmazonRDS/latest/AuroraUserGuide/USER_DeleteCluster.html",
		"When you delete the DB instances, the cluster and its associated cluster volume remain even after you delete all the DB instances.",
	)
}

func rdsOtherRegion() Claim {
	return Claim{
		Kind: WayBackClaim, SourceHeading: "backups in another Region", AppliesWhen: Always,
		Evidence: []Evidence{
			onDecember30(rdsDeleting, "If your automated backups have been replicated to another AWS Region, RDS keeps them even if you don't choose to retain automated backups."),
		},
	}
}

func rdsOtherRegionNote() Note {
	return Note{Text: "automated backups that were replicated to another Region are still there", ShownWhen: NoteAlways}
}
