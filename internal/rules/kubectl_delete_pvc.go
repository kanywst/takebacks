package rules

func kubectlDeletePvc() Rule {
	const volumes = kubernetes + "concepts/storage/persistent-volumes/"
	newVolume := onDecember30(volumes, "If you want to reuse the same storage asset, create a new PersistentVolume with the same storage asset definition.")
	// The claim is not in the command, because the list has every volume.
	policy := func(when Moment) Check {
		return Check{
			Text: `is the reclaim policy of the volume with your claim "Retain"?`, Moment: when,
			Command: readingWith("kubectl get pv",
				onDecember30(reclaimPage, "List the PersistentVolumes in your cluster: kubectl get pv"),
				onDecember30(reclaimPage, "In the preceding output, you can see that the volume bound to claim default/claim3 has reclaim policy Retain.")),
		}
	}
	return Rule{
		CommandName: "kubectl delete pvc",
		VendorTool:  "kubectl",
		VendorName:  "Kubernetes",
		ActsOnline:  Yes,
		Options:     kubectlOptions(),
		Things: ThingSource{
			Kind: "claim", TakenFrom: Words, Min: 1, Max: 0, Patterns: []string{"<claim>"},
		},
		SupportsDoubleDash: No,
		JoinsShortOptions:  No,
		WorseOption:        Exists, // --all and -l name other claims
		Outcomes: []Outcome{{
			CaseName: "any claim",
			WayBack:  OnlyIf,
			Claims: []Claim{
				{
					Kind: SetupCondition, Wording: "the reclaim policy of its volume was Retain",
					SourceHeading: "it can be undone with the policy Retain", AppliesWhen: Always,
					Evidence: []Evidence{
						keptWithRetain(),
						onDecember30(reclaimPage, `For dynamically provisioned PersistentVolumes, the default reclaim policy is "Delete".`),
					},
				},
				{
					Kind: WayBackClaim, SourceHeading: "the undo", AppliesWhen: Always,
					Evidence: []Evidence{
						onDecember30(reclaimPage, "Instead, it is moved to the Released phase, where all of its data can be manually recovered."),
						onDecember30(volumes, "But it is not yet available for another claim because the previous claimant's data remains on the volume."),
						onDecember30(volumes, "However, if you want a PVC to bind to a specific PV, you need to pre-bind them."),
						onDecember30(volumes, "By specifying a PersistentVolume in a PersistentVolumeClaim, you declare a binding between that specific PV and PVC."),
						onDecember30(volumes, "Specify the relevant PersistentVolumeClaim in the claimRef field of the PV so that other PVCs can not bind to it."),
					},
				},
				{
					Kind: WayBackClaim, SourceHeading: "steps that would delete the data", AppliesWhen: Always,
					Evidence: []Evidence{onDecember30(volumes, "Manually clean up the data on the associated storage asset accordingly. Manually delete the associated storage asset.")},
				},
				{
					Kind:               Loss,
					Wording:            "the volume of the claim <name> and its data, unless its reclaim policy was Retain",
					WordingForSeveral:  "the volumes of the claims <names> and their data, unless their reclaim policy was Retain",
					WordingWithoutName: "the volumes of the deleted claims and their data, unless their reclaim policy was Retain",
					SourceHeading:      "lost without the policy Retain", AppliesWhen: IfConditionFails,
					Evidence: []Evidence{
						deletedWithItsClaim(),
						onDecember30(volumes, "For volume plugins that support the Delete reclaim policy, deletion removes both the PersistentVolume object from Kubernetes, as well as the associated storage asset in the external infrastructure."),
					},
				},
			},
			UndoSteps: []UndoStep{{
				Sentence:      "make a new PersistentVolume with the same storage asset and with your new claim in its claimRef, and then the claim that names this volume",
				SourceHeading: "the undo",
				Evidence:      &newVolume,
			}},
			Checks: []Check{policy(BeforeRun), policy(AfterRun)},
			Notes: []Note{
				{
					Text:      "do not clean up the data and do not delete the storage asset. The page has both as steps right before the undo, and they would delete what you want back",
					ShownWhen: NoteAlways,
				},
				{Text: `after the run, a kept volume is "Released". When it is not in the list, it is gone`, ShownWhen: NoteAlways},
			},
			Tried: Tried{State: NotOnARealAccount},
		}},
	}
}

func claimNamed(kind string) Rule {
	return kindWithName(kubectlDeletePvc(), "kubectl delete "+kind, "persistentvolumeclaims pvc v1 true PersistentVolumeClaim")
}
