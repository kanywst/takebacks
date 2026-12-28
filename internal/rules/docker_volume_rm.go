package rules

func dockerVolumeRm() Rule {
	const reference = "https://docs.docker.com/reference/cli/docker/volume/rm/"
	removes := []Evidence{onDecember29(reference, "Remove one or more volumes")}
	return Rule{
		CommandName: "docker volume rm",
		VendorTool:  "docker",
		VendorName:  "Docker",
		ActsOnline:  No,
		Options:     []Option{harmlessSwitch("--force", "-f")},
		Things: ThingSource{
			Kind: "volume", TakenFrom: Words, Min: 1, Max: 0, Patterns: []string{"<volume>"},
		},
		SupportsDoubleDash: Yes, // tried on 2026-12-27 with a throwaway volume
		JoinsShortOptions:  No,
		WorseOption:        None,
		Outcomes: []Outcome{{
			CaseName: "volumes",
			WayBack:  NotMentioned,
			Claims: []Claim{
				{Kind: WayBackClaim, SourceHeading: "what the command does", AppliesWhen: Always, Evidence: removes},
				{
					Kind:               Loss,
					Wording:            "everything in the volume <name>",
					WordingForSeveral:  "everything in the volumes <names>",
					WordingWithoutName: "everything in the volumes",
					SourceHeading:      "what the command does", AppliesWhen: Always, Evidence: removes,
				},
			},
			PagesRead: []PageRead{
				{Page: reference, ReadOn: december27()},
				{Page: "https://docs.docker.com/engine/storage/volumes/", ReadOn: december27()},
			},
		}},
	}
}
