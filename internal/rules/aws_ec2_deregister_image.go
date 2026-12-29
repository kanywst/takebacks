package rules

import "slices"

const (
	deregisterReference = awsCommandReference + "ec2/deregister-image.html"

	imageMadeOfEBS    = "only an image that is made of EBS snapshots can be restored"
	imageArchivedNote = "if its snapshots are archived, they have to be restored from the archive tier as well, and the image may have to be enabled again"
	imageOfService    = "an image that another AWS service made may no longer be managed by it after the undo"
)

func awsEC2DeregisterImage() Rule {
	const deletesSnapshots = "--delete-associated-snapshots"
	rule := awsRule(
		"aws ec2 deregister-image", "image", "--image-id", "<image-id>",
		choosingSwitch(deletesSnapshots),
		// The page does not say what the two do together, so the worse one counts.
		harmlessSwitch("--no-delete-associated-snapshots"),
	)
	rule.WorseOption = Exists
	withSnapshots := imageWithSnapshots()
	withSnapshots.AppliesWhen = []Test{optionPresent(deletesSnapshots)}
	rule.Outcomes = []Outcome{withSnapshots, imageAlone()}
	return rule
}

func imageAlone() Outcome {
	const lost = "the image"
	return Outcome{
		CaseName: "the image alone",
		WayBack:  OnlyIf,
		Claims: slices.Concat(binClaims("a Recycle Bin rule covered the image", binUsualDays), []Claim{
			imageUndoClaim(),
			binLostWithoutRule(lost+binNotCovered, imageWithoutRule()),
			binLostWhenOver(lost),
			binListClaim(imageExitTime()),
			binRights(imageRights()),
			imageKinds(),
			imageNeedsSnapshots(onDecember30(deregisterReference, "Default: The snapshots are not deleted.")),
			{
				Kind: WayBackClaim, SourceHeading: "what does not come back", AppliesWhen: UntilOver,
				Evidence: []Evidence{onDecember30(binConsiderPage, binNoLongerOurs)},
			},
			imageArchived(),
			imageSharing(),
		}),
		Period:    binPeriod(365),
		UndoSteps: []UndoStep{restoringImage()},
		Checks: []Check{
			binRuleCheck("is there a rule that covers this image?", "EC2_IMAGE"),
			binListCheck("is the image", imageList()),
		},
		Notes: binNotes(
			", unless a snapshot of the image goes earlier", imageList(),
			imageMadeOfEBS,
			"the command does not delete the snapshots of the image. If one of them is deleted, restore it before the image. If it is gone for good, the image cannot be restored",
			imageArchivedNote,
			imageOfService,
			binSharedNote,
		),
		Tried: Tried{State: NotOnARealAccount},
	}
}

func imageWithSnapshots() Outcome {
	const lost = "the image and its snapshots"
	return Outcome{
		CaseName: "the image and its snapshots",
		WayBack:  OnlyIf,
		Claims: slices.Concat(binClaims("Recycle Bin rules covered the image and its snapshots", binUsualDays), []Claim{
			imageUndoClaim(),
			binLostWithoutRule(lost+", if Recycle Bin rules did not cover both", imageWithoutRule()),
			binLostWhenOver(lost),
			binListClaim(imageExitTime(), binSnapshotExit()),
			binRights(imageRights(), binSnapshotRights()),
			imageKinds(),
			imageNeedsSnapshots(
				onDecember30(binConsiderPage, "make the retention period for the snapshots the same or longer than the retention period for the AMIs."),
				onDecember30(awsDocs+"AWSEC2/latest/UserGuide/deregister-ami.html", "However, if a snapshot is associated with multiple AMIs, it won't be deleted even if specified for deletion, although the AMI will still be deregistered."),
				onDecember30(deregisterReference, "The deletion result for each snapshot associated with the AMI, including the snapshot ID and its success or error code."),
			),
			{
				Kind: WayBackClaim, SourceHeading: "what does not come back", AppliesWhen: UntilOver,
				Evidence: []Evidence{onDecember30(binConsiderPage, binNoLongerOurs), binFastRestoreStaysOff()},
			},
			imageArchived(),
			imageSharing(),
		}),
		Period: binPeriod(365),
		UndoSteps: []UndoStep{
			binRestoringSnapshot(Placeholder{Name: "<snapshot-id>", FilledFrom: Person}),
			restoringImage(),
		},
		Checks: []Check{
			binRuleCheck("is there a rule that covers this image?", "EC2_IMAGE"),
			binRuleCheck("is there a rule that covers its snapshots?", "EBS_SNAPSHOT"),
			binListCheck("is the image", imageList()),
			binListCheck("are the snapshots that went with it", binSnapshotList()),
		},
		Notes: binNotes(
			", unless a snapshot of the image goes earlier", imageList(),
			imageMadeOfEBS,
			`restore every snapshot that went with the image, wait until they are available, and only then restore the image. "DeleteSnapshotResults" in the output of the run has their IDs, those with the "ReturnCode" "success"`,
			"a snapshot that another image uses too is not deleted",
			"once a snapshot is gone for good, the image cannot be restored. That can happen early, when the rule for snapshots keeps them for a shorter time",
			imageArchivedNote,
			imageOfService,
			binSharedNote,
			binFastNote,
		),
		Tried: Tried{State: NotOnARealAccount},
	}
}

func imageUndoClaim() Claim {
	return binUndoClaim(onDecember30(deregisterReference, "It can be restored before its retention period expires, after which it is permanently deleted."))
}

func imageWithoutRule() Evidence {
	return onDecember30(deregisterReference, "If the deregistered AMI doesn't match a retention rule, it is permanently deleted immediately.")
}

func imageRights() Evidence {
	return onDecember30(binGuidePages+"recycle-bin-working-with-amis.html", "By default, users don't have permission to work with AMIs that are in the Recycle Bin.")
}

func imageKinds() Claim {
	return Claim{
		Kind: WayBackClaim, SourceHeading: "images that can be kept", AppliesWhen: UntilOver,
		Evidence: []Evidence{onDecember30(binConsiderPage, "Only Amazon EBS-backed AMIs are supported.")},
	}
}

func imageNeedsSnapshots(more ...Evidence) Claim {
	return Claim{
		Kind: WayBackClaim, SourceHeading: "the snapshots of the image", AppliesWhen: UntilOver,
		Evidence: append([]Evidence{
			onDecember30(binConsiderPage, "Before you can restore an AMI from the Recycle Bin, you must first restore all of its associated snapshots from the Recycle Bin and make sure that they are in the available state."),
			onDecember30(binConsiderPage, "If the snapshots that are associated with the AMI are deleted from the Recycle Bin, the AMI is no longer recoverable."),
		}, more...),
	}
}

func imageArchived() Claim {
	return Claim{
		Kind: WayBackClaim, SourceHeading: "archived snapshots", AppliesWhen: UntilOver,
		Evidence: []Evidence{
			onDecember30(binGuidePages+"restore-archived-snapshot.html", "If you are restoring snapshots that are associated with a disabled AMI, and you intend to use that AMI, you must first permanently restore all of the associated snapshots and then re-enable a disabled AMI before you can use it."),
		},
	}
}

func imageSharing() Claim {
	return Claim{
		Kind: WayBackClaim, SourceHeading: "other accounts", AppliesWhen: UntilOver,
		Evidence: []Evidence{
			onDecember30(binConsiderPage, "If an AMI is shared when it is deleted, it is automatically unshared when it is sent to the Recycle Bin. If you restore the AMI, all of the previous sharing permissions are automatically restored."),
		},
	}
}

func imageList() *CommandTemplate {
	return binReading(
		"aws ec2 list-images-in-recycle-bin", "list-images-in-recycle-bin", "Lists one or more AMIs that are currently in the Recycle Bin.",
	)
}

func imageExitTime() Evidence {
	return onDecember30(awsPage("aws ec2 list-images-in-recycle-bin"), "The date and time when the AMI is to be permanently deleted from the Recycle Bin.")
}

func restoringImage() UndoStep {
	return binRestoring(
		"aws ec2 restore-image-from-recycle-bin --image-id <image-id>", "restore-image-from-recycle-bin --image-id <value>", wholeName("<image-id>"),
	)
}
