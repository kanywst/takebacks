package rules

func awsEC2TerminateInstances() Rule {
	const (
		guide       = awsDocs + "AWSEC2/latest/UserGuide/"
		terminating = guide + "terminating-instances.html"
		howItWorks  = guide + "how-ec2-instance-termination-works.html"
		recycleBin  = awsDocs + "ebs/latest/userguide/recycle-bin-factors.html"
		reference   = awsCommandReference + "ec2/terminate-instances.html"
	)
	rule := awsRule(
		"aws ec2 terminate-instances", "instance", "--instance-ids", "<instance-id>",
		// These lose more, but the answer is a NO without them too.
		harmlessSwitch("--force"),
		harmlessSwitch("--no-force"),
		harmlessSwitch("--skip-os-shutdown"),
		harmlessSwitch("--no-skip-os-shutdown"),
	)
	rule.Outcomes = []Outcome{{
		CaseName: "one instance",
		WayBack:  Documented,
		Claims: []Claim{
			{
				Kind: WayBackClaim, SourceHeading: "it cannot be undone", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(terminating, "Terminating an instance is permanent and irreversible."),
					onDecember30(terminating, "After you terminate an instance, you can no longer connect to it, and it can't be recovered."),
				},
			},
			{
				Kind: Loss, Wording: "the instance, its memory and its instance store data",
				SourceHeading: "what is lost", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(howItWorks, "When an instance terminates, the data on any instance store volumes and the data stored in the instance RAM is erased."),
				},
			},
			{
				// The first page says that they cannot be recovered, and the second one
				// is more exact.
				Kind: Loss, Wording: "the EBS volumes that are set to go with it, unless a Recycle Bin rule covered them",
				SourceHeading: "the volumes that go with it", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(terminating, "All attached Amazon EBS volumes that are configured to be deleted on termination are also permanently deleted and can't be recovered."),
					onDecember30(recycleBin, "Volumes deleted due to instance termination or root volume replacement are protected by Recycle Bin."),
					onDecember30(recycleBin, "Deleted resources are moved to the Recycle Bin only if they match an existing retention rule."),
				},
			},
			{
				Kind: Loss, Wording: "its public IP address, unless it is an Elastic IP address",
				SourceHeading: "its IP address", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(guide+"using-instance-addressing.html", "We release the public IP address when the instance is stopped, hibernated, or terminated."),
					onDecember30(howItWorks, "Any Elastic IP addresses associated with the instance are detached."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "what the Recycle Bin still has", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(awsCommandReference+"ec2/list-volumes-in-recycle-bin.html", "The date and time when the volume is to be permanently deleted from the Recycle Bin."),
					onDecember30(recycleBin, "You cannot restore these volumes but you can discover them if they have not yet been deleted."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the volumes that stay", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(howItWorks, "For Amazon EBS root volumes and data volumes, the outcome depends on the Delete on termination setting of each volume."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "data that was not written yet", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(reference, "To bypass the graceful shutdown, use the skipOsShutdown parameter; however, this might risk data integrity."),
					onDecember30(reference, "If the graceful shutdown fails to complete within the timeout period, the instance shuts down forcibly without flushing the file system caches and metadata."),
				},
			},
		},
		Notes: []Note{
			{Text: "a volume that is not set to go with the instance is still there", ShownWhen: NoteAlways},
			{
				Text: `this shows the volumes that a Recycle Bin rule has kept. One can be restored only until its "RecycleBinExitTime":`, ShownWhen: NoteAlways,
				Command: readingAWS(
					"aws ec2 list-volumes-in-recycle-bin", "list-volumes-in-recycle-bin [--volume-ids <value>]",
					"Lists one or more volumes that are currently in the Recycle Bin.",
				),
			},
			{
				Text:      "when the instance is not shut down properly, as with --skip-os-shutdown, data that was not written yet can be missing on every volume",
				ShownWhen: NoteAlways,
			},
		},
	}}
	return rule
}
