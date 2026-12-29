package rules

import "slices"

func awsEC2DeleteVolume() Rule {
	const lost = "the volume and its data"
	// Without the ID, a long list may come in parts.
	list := readingAWS(
		"aws ec2 list-volumes-in-recycle-bin --volume-ids <volume-id>", "list-volumes-in-recycle-bin [--volume-ids <value>]",
		"Lists one or more volumes that are currently in the Recycle Bin.", wholeName("<volume-id>"),
	)

	rule := awsRule("aws ec2 delete-volume", "volume", "--volume-id", "<volume-id>")
	rule.Outcomes = []Outcome{{
		CaseName: "one volume",
		WayBack:  OnlyIf,
		Claims: slices.Concat(binClaims("a Recycle Bin rule covered the volume", "EBS volumes: 1 - 7 days"), []Claim{
			binUndoClaim(),
			binLostWithoutRule(
				lost+binNotCovered,
				onDecember30(binGuidePages+"ebs-deleting-volume.html", "After deletion, its data is gone and the volume can't be attached to any instance."),
			),
			binLostWhenOver(lost),
			binListClaim(
				onDecember30(awsPage(list.Text), "The date and time when the volume is to be permanently deleted from the Recycle Bin."),
				onDecember30(binConsiderPage, "You cannot restore these volumes but you can discover them if they have not yet been deleted."),
			),
			binRights(onDecember30(binGuidePages+"recycle-bin-working-with-volumes.html", "By default, users don't have permission to work with volumes that are in the Recycle Bin.")),
			{
				Kind: WayBackClaim, SourceHeading: "volumes that are never kept", AppliesWhen: UntilOver,
				Evidence: []Evidence{onDecember30(binConsiderPage, "Volumes of managed instances are not protected by Recycle Bin on deletion.")},
			},
		}),
		Period: binPeriod(7),
		UndoSteps: []UndoStep{binRestoring(
			"aws ec2 restore-volume-from-recycle-bin --volume-id <volume-id>", "restore-volume-from-recycle-bin --volume-id <value>",
			wholeName("<volume-id>"),
		)},
		Checks: []Check{
			binRuleCheck("is there a rule that covers this volume?", "EBS_VOLUME"),
			binListCheck("is the volume", list),
		},
		Notes: binNotes("", list, "a volume of a managed instance is never kept in the Recycle Bin"),
		Tried: Tried{State: NotOnARealAccount},
	}}
	return rule
}
