package rules

import "time"

// What the three commands have in common whose things a rule of the Recycle Bin can
// keep.
const (
	binGuidePages   = awsDocs + "ebs/latest/userguide/"
	binOverview     = binGuidePages + "recycle-bin.html"
	binHowItWorks   = binGuidePages + "recycle-bin-concepts.html"
	binConsiderPage = binGuidePages + "recycle-bin-factors.html"

	binUsualDays    = "EBS snapshots and EBS-backed AMIs: 1 - 365 days"
	binNotCovered   = ", if no Recycle Bin rule covered it"
	binNoLongerOurs = "it is no longer managed by the AWS service that created it"
	binSharedNote   = "if it is shared with other accounts, they cannot use it until it is restored"
	binFastNote     = "fast snapshot restore can stay off after the undo"
)

func binPeriod(longestDays time.Duration) *Period {
	const day = 24 * time.Hour
	return &Period{Shortest: day, Longest: longestDays * day}
}

// binClaims gives the claims that hold for everything in the Recycle Bin. The days
// are the quote for the periods that a rule can have.
func binClaims(condition, days string) []Claim {
	return []Claim{
		{
			Kind: SetupCondition, Wording: condition, SourceHeading: "it can be undone if a rule covered it", AppliesWhen: Always,
			Evidence: []Evidence{
				onDecember30(binConsiderPage, "Deleted resources are moved to the Recycle Bin only if they match an existing retention rule."),
				binNoRule(),
				onDecember30(binHowItWorks, "To enable and use Recycle Bin, you must create retention rules in the AWS Regions in which you want to protect your resources."),
				onDecember30(binConsiderPage, "When you create your first retention rule for a resource type in a Region, that rule might not become active and start retaining resources immediately."),
			},
		},
		{
			Kind: PeriodClaim, SourceHeading: "the period", AppliesWhen: Always,
			Evidence: []Evidence{
				onDecember30(binHowItWorks, days),
				onDecember30(binHowItWorks, "The retention period to retain resources after they are deleted."),
				onDecember30(binConsiderPage, "You can't manually delete a resource from the Recycle Bin. The resource will be automatically deleted when its retention period expires."),
				onDecember30(binGuidePages+"recycle-bin-delete-rule.html", "Resources that were sent to the Recycle Bin before the retention rule was deleted continue to be retained in the Recycle Bin according to the retention period defined in the retention rule."),
				onDecember30(binGuidePages+"recycle-bin-update-rule.html", "the changes only apply to new resources that it retains."),
			},
		},
		{
			Kind: WayBackClaim, SourceHeading: "what a rule covers", AppliesWhen: UntilOver,
			Evidence: []Evidence{
				onDecember30(binHowItWorks, "Resources (of the specified type) that have at least one of these tag key and value pairs are automatically retained in the Recycle Bin upon deletion."),
				onDecember30(binHowItWorks, "However, you can specify exclusion tags to exclude resources that have specific tags."),
			},
		},
	}
}

func binNoRule() Evidence {
	return onDecember30(binConsiderPage, "If you delete a resource that does not match a retention rule, or if you do not have any retention rules at that time, that resource is permanently deleted; it is not moved to the Recycle Bin.")
}

func binUndoClaim(more ...Evidence) Claim {
	return Claim{
		Kind: WayBackClaim, SourceHeading: "the undo", AppliesWhen: UntilOver,
		Evidence: append([]Evidence{
			onDecember30(binOverview, "You can restore a resource from the Recycle Bin at any time before its retention period expires."),
		}, more...),
	}
}

func binLostWithoutRule(lost string, more ...Evidence) Claim {
	return Claim{
		Kind: Loss, Wording: lost, SourceHeading: "what is lost without a rule", AppliesWhen: IfConditionFails,
		Evidence: append([]Evidence{binNoRule()}, more...),
	}
}

func binLostWhenOver(lost string) Claim {
	return Claim{
		Kind: Loss, Wording: lost, SourceHeading: "what is lost when the time is over", AppliesWhen: WhenOver,
		Evidence: []Evidence{
			onDecember30(binOverview, "If the retention period expires and the resource is not restored, the resource is permanently deleted from the Recycle Bin and it is no longer available for recovery."),
		},
	}
}

// binListClaim is about the time in the list. A thing can stand there for a while
// after its time is over.
func binListClaim(exitTimes ...Evidence) Claim {
	return Claim{
		Kind: WayBackClaim, SourceHeading: "what the list shows", AppliesWhen: UntilOver,
		Evidence: append(exitTimes,
			onDecember30(binOverview, "Some resources might still appear in the Recycle Bin console or in the AWS CLI and API output for a short period after their retention periods have expired and they have been permanently deleted.")),
	}
}

func binRights(evidence ...Evidence) Claim {
	return Claim{Kind: WayBackClaim, SourceHeading: "who can undo it", AppliesWhen: UntilOver, Evidence: evidence}
}

func binSnapshotRights() Evidence {
	return onDecember30(binGuidePages+"recycle-bin-working-with-snaps.html", "By default, users don't have permission to work with snapshots that are in the Recycle Bin.")
}

func binFastRestoreStaysOff() Evidence {
	return onDecember30(binConsiderPage, "If you restore the snapshot, after fast snapshot restore has been disabled, it remains disabled.")
}

// binRuleCheck looks for a rule. The resource type is written as the command wants it.
func binRuleCheck(question, resourceType string) Check {
	return Check{
		Text: question, Moment: BeforeRun,
		Command: binReading(
			"aws rbin list-rules --resource-type "+resourceType, "list-rules --resource-type <value>",
			"Lists the Recycle Bin retention rules in the Region.",
		),
	}
}

func binListCheck(what string, list *CommandTemplate) Check {
	return Check{Text: what + ` in the list, with a "RecycleBinExitTime" that is still to come?`, Moment: AfterRun, Command: list}
}

// binNotes gives the notes that hold for everything in the Recycle Bin, and then
// those of one command. The unless is an earlier end, if there is one.
func binNotes(unless string, list *CommandTemplate, own ...string) []Note {
	notes := []Note{
		{
			Text:      `a rule works only if "Status" is "available" in this. With "ResourceTags", it covers only what has one of these tags. It never covers what has one of the "ExcludeResourceTags":`,
			ShownWhen: WhenRanMissing,
			Command: binReading(
				"aws rbin get-rule --identifier <rule-id>", "get-rule --identifier <value>",
				"Only retention rules that are in the available state retain resources.",
				Placeholder{Name: "<rule-id>", FilledFrom: Person},
			),
		},
		{Text: `"RecycleBinExitTime" in this is the exact end` + unless + ":", ShownWhen: NoteUntilOver, Command: list},
		{Text: "by default, users have no right to see or restore what is in the Recycle Bin", ShownWhen: NoteUntilOver},
	}
	for _, text := range own {
		notes = append(notes, Note{Text: text, ShownWhen: NoteUntilOver})
	}
	return notes
}

func binSnapshotList() *CommandTemplate {
	return binReading(
		"aws ec2 list-snapshots-in-recycle-bin", "list-snapshots-in-recycle-bin",
		"Lists one or more snapshots that are currently in the Recycle Bin.",
	)
}

func binSnapshotExit() Evidence {
	return onDecember30(awsPage("aws ec2 list-snapshots-in-recycle-bin"), "The date and time when the snapshot is to be permanently deleted from the Recycle Bin.")
}

// binRestoring makes the undo for one thing, whose ID the person or the command gives.
func binRestoring(text, usage string, id Placeholder) UndoStep {
	return UndoStep{Command: &CommandTemplate{
		Text: text, Placeholders: []Placeholder{id}, IsReadOnly: No, CommandEvidence: onDecember30(awsPage(text), usage),
	}}
}

func binRestoringSnapshot(id Placeholder) UndoStep {
	return binRestoring("aws ec2 restore-snapshot-from-recycle-bin --snapshot-id <snapshot-id>", "restore-snapshot-from-recycle-bin --snapshot-id <value>", id)
}

func binReading(text, usage, output string, placeholders ...Placeholder) *CommandTemplate {
	page := awsPage(text)
	return readingWith(text, onDecember30(page, usage), onDecember30(page, output), placeholders...)
}
