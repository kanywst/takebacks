package rules

func kubectlDeleteNamespace() Rule {
	const page = kubernetes + "tasks/administer-cluster/namespaces/"
	everything := onDecember29(page, "This deletes everything under the namespace!")
	return Rule{
		CommandName: "kubectl delete namespace",
		VendorTool:  "kubectl",
		VendorName:  "Kubernetes",
		ActsOnline:  Yes,
		Options:     kubectlOptions(),
		Things: ThingSource{
			Kind: "namespace", TakenFrom: Words, Min: 1, Max: 0, Patterns: []string{"<namespace>"},
		},
		SupportsDoubleDash: No,
		JoinsShortOptions:  No,
		// Every other option only names more or acts sooner.
		WorseOption: None,
		Outcomes: []Outcome{{
			CaseName: "any namespace",
			WayBack:  NotMentioned,
			Claims: []Claim{
				{Kind: WayBackClaim, SourceHeading: "what the command does", AppliesWhen: Always, Evidence: []Evidence{everything}},
				{
					Kind:               Loss,
					Wording:            "everything in the namespace <name>",
					WordingForSeveral:  "everything in the namespaces <names>",
					WordingWithoutName: "everything in the deleted namespaces",
					SourceHeading:      "what is lost", AppliesWhen: Always, Evidence: []Evidence{everything},
				},
				{
					Kind: WayBackClaim, SourceHeading: "the volumes of its claims", AppliesWhen: Always,
					Evidence: []Evidence{deletedWithItsClaim(), keptWithRetain()},
				},
			},
			Notes: []Note{{
				Text: "the volumes of the deleted claims go too, unless their reclaim policy is Retain", ShownWhen: NoteAlways,
			}},
			PagesRead: []PageRead{
				{Page: page, ReadOn: december27()},
				{Page: kubernetes + "concepts/overview/working-with-objects/namespaces/", ReadOn: december27()},
				{Page: kubernetes + "reference/kubectl/generated/kubectl_delete/", ReadOn: december27()},
			},
		}},
	}
}

func namespaceNamed(kind string) Rule {
	return kindWithName(kubectlDeleteNamespace(), "kubectl delete "+kind, "namespaces ns v1 false Namespace")
}
