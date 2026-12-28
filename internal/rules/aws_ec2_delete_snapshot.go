package rules

import "slices"

func awsEC2DeleteSnapshot() Rule {
	const lost = "the snapshot"
	rule := awsRule("aws ec2 delete-snapshot", "snapshot", "--snapshot-id", "<snapshot-id>")
	rule.Outcomes = []Outcome{{
		CaseName: "one snapshot",
		WayBack:  OnlyIf,
		Claims: slices.Concat(binClaims("a Recycle Bin rule covered the snapshot", binUsualDays), []Claim{
			binUndoClaim(),
			binLostWithoutRule(lost + binNotCovered),
			binLostWhenOver(lost),
			binListClaim(binSnapshotExit()),
			binRights(binSnapshotRights()),
			{
				Kind: WayBackClaim, SourceHeading: "what does not come back", AppliesWhen: UntilOver,
				Evidence: []Evidence{binFastRestoreStaysOff(), onDecember29(binConsiderPage, binNoLongerOurs)},
			},
			{
				Kind: WayBackClaim, SourceHeading: "a policy can delete it again", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember29(binConsiderPage, "If the snapshot is restored from the Recycle Bin before the policy's retention threshold is reached, Amazon Data Lifecycle Manager will delete the snapshot when the policy's retention threshold is reached."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "an archived snapshot", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember29(binConsiderPage, "To use an archived snapshot that is in the Recycle Bin, you must first recover the snapshot from the Recycle Bin and then restore it from the archive tier to the standard tier."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "other accounts", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember29(binConsiderPage, "If a snapshot is shared when it is deleted, it is automatically unshared when it is sent to the Recycle Bin. If you restore the snapshot, all of the previous sharing permissions are automatically restored."),
				},
			},
		}),
		Period:    binPeriod(365),
		UndoSteps: []UndoStep{binRestoringSnapshot(wholeName("<snapshot-id>"))},
		Checks: []Check{
			binRuleCheck("is there a rule that covers this snapshot?", "EBS_SNAPSHOT"),
			binListCheck("is the snapshot", binSnapshotList()),
		},
		Notes: binNotes(
			"", binSnapshotList(),
			binFastNote,
			// Data Lifecycle Manager can still manage it, so this is not certain.
			"a snapshot that another AWS service made may no longer be managed by it after the undo",
			"a snapshot that Data Lifecycle Manager made can be deleted by its policy again after the undo",
			"an archived snapshot has to be restored from the archive tier as well",
			binSharedNote,
		),
		Tried: Tried{State: NotOnARealAccount},
	}}
	return rule
}
