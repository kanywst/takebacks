package rules

func helmUninstall() Rule {
	const (
		docs         = "https://helm.sh/docs/"
		uninstalling = docs + "helm/helm_uninstall/"
		rollback     = docs + "helm/helm_rollback/"
		quickStart   = docs + "intro/quickstart/"
	)
	release := Placeholder{Name: "<release>", FilledFrom: ThingPart, Source: WholeThing}
	cascade := harmlessValue("--cascade")
	// orphan leaves things running, and a rollback may collide with them.
	cascade.Allowed = Allowed{Words: []string{"background", "foreground"}}

	withHistory := Outcome{
		CaseName:    "the history is kept",
		AppliesWhen: []Test{optionPresent("--keep-history")},
		WayBack:     OnlyIf,
		Claims: []Claim{
			{
				Kind: WayBackClaim, SourceHeading: "it can be undone with the history", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(quickStart, "Because Helm tracks your releases even after you've uninstalled them, you can audit a cluster's history, and even undelete a release (with helm rollback)."),
					onDecember30(quickStart, "If the flag --keep-history is provided, release history will be kept."),
				},
			},
			{
				Kind:          Loss,
				Wording:       "everything in the removed resources that did not come from the chart, such as data in volumes and custom objects",
				SourceHeading: "what is always lost", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(uninstalling, "remove all associated resources and mark the release as deleted, but retain the release history"),
					deletedWithItsClaim(),
					onDecember30(
						kubernetes+"tasks/extend-kubernetes/custom-resources/custom-resource-definitions/",
						"When you delete a CustomResourceDefinition, the server will uninstall the RESTful API endpoint and delete all custom objects stored in it.",
					),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "what the undo replaces", AppliesWhen: Always,
				Evidence: []Evidence{onDecember30(rollback, "This command rolls back a release to a previous revision.")},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the revision to name", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(rollback, "If this argument is omitted or set to 0, it will roll back to the previous release."),
					onDecember30(docs+"helm/helm_install/", "reuse the given name, only if that name is a deleted release which remains in the history. This is unsafe in production"),
				},
			},
		},
		UndoSteps: []UndoStep{{Command: &CommandTemplate{
			Text:            "helm rollback <release> <revision>",
			Placeholders:    []Placeholder{release, {Name: "<revision>", FilledFrom: Person}},
			IsReadOnly:      No,
			CommandEvidence: onDecember30(rollback, "helm rollback <RELEASE> [REVISION] [flags]"),
		}}},
		Notes: []Note{
			{Text: "if the release was installed again since, this replaces the new one", ShownWhen: NoteAlways},
			{
				Text:      "name the last revision from before the uninstall, because without a number Helm goes to the one before it. It is the last in this list, unless the release was installed again:",
				ShownWhen: NoteAlways,
				Command: readingWith("helm history <release>",
					onDecember30(docs+"helm/helm_history/", "helm history RELEASE_NAME [flags]"),
					onDecember30(rollback, "To see revision numbers, run 'helm history RELEASE'."), release),
			},
		},
		Tried: Tried{State: NotOnARealAccount},
	}
	withoutHistory := Outcome{
		CaseName: "nothing is kept",
		WayBack:  Documented,
		Claims: []Claim{
			{
				Kind: WayBackClaim, SourceHeading: "it cannot be undone", AppliesWhen: Always,
				Evidence: []Evidence{onDecember30(docs+"intro/using_helm/", "Note that because releases are now deleted by default, it is no longer possible to rollback an uninstalled resource.")},
			},
			{
				Kind:               Loss,
				Wording:            "the release <name>, its resources and its history",
				WordingForSeveral:  "the releases <names>, their resources and their history",
				WordingWithoutName: "the deleted releases, their resources and their history",
				SourceHeading:      "what is lost", AppliesWhen: Always,
				Evidence: []Evidence{onDecember30(uninstalling, "It removes all of the resources associated with the last release of the chart as well as the release history, freeing it up for future use.")},
			},
		},
	}
	return Rule{
		CommandName: "helm uninstall",
		VendorTool:  "helm",
		VendorName:  "Helm",
		ActsOnline:  Yes,
		Options: []Option{
			choosingSwitch("--keep-history"),
			carriedPlace("--namespace", "-n"),
			carriedPlace("--kube-context"),
			carriedPlace("--kubeconfig"),
			carriedPlace("--kube-apiserver"),
			carriedPlace("--kube-as-user"),
			carriedPlace("--kube-as-group"),
			carriedPlace("--kube-ca-file"),
			carriedPlace("--kube-tls-server-name"),
			cascade,
			harmlessValue("--description"),
			harmlessValue("--timeout"),
			harmlessSwitch("--ignore-not-found"),
			harmlessSwitch("--wait"),
			harmlessSwitch("--no-hooks"),
			harmlessSwitch("--debug"),
		},
		Things: ThingSource{
			Kind: "release", TakenFrom: Words, Min: 1, Max: 0, Patterns: []string{"<release>"},
		},
		SupportsDoubleDash: No,
		JoinsShortOptions:  No,
		WorseOption:        Exists, // --keep-history=false could follow
		Outcomes:           []Outcome{withHistory, withoutHistory},
	}
}
