package rules

import "slices"

func dockerComposeDown() Rule {
	const (
		docs = "https://docs.docker.com/"
		page = docs + "reference/cli/docker/compose/down/"
	)
	removes := onDecember27(page, `Remove named volumes declared in the "volumes" section of the Compose file and anonymous volumes attached to containers`)
	volumes := Outcome{
		CaseName:    "volumes are deleted",
		AppliesWhen: []Test{optionPresent("--volumes")},
		WayBack:     NotMentioned,
		Claims: []Claim{
			{
				Kind: WayBackClaim, SourceHeading: "what the command does", AppliesWhen: Always,
				Evidence: []Evidence{onDecember27(page, "Stops containers and removes containers, networks, volumes, and images created by up.")},
			},
			{
				Kind: Loss, Wording: "everything in the volumes of this project",
				SourceHeading: "what is lost", AppliesWhen: Always, Evidence: []Evidence{removes},
			},
			{
				Kind: Loss, Wording: "the containers it removed",
				SourceHeading: "the containers are lost", AppliesWhen: Always,
				Evidence: []Evidence{onDecember28(page, "Containers for services defined in the Compose file.")},
			},
			{
				Kind: WayBackClaim, SourceHeading: "external volumes stay", AppliesWhen: Always,
				Evidence: []Evidence{onDecember27(page, "Networks and volumes defined as external are never removed.")},
			},
		},
		Notes: []Note{{Text: `volumes that are "external" are never removed`, ShownWhen: NoteAlways}},
		PagesRead: []PageRead{
			{Page: page, ReadOn: december27()},
			{Page: docs + "engine/storage/volumes/", ReadOn: december27()},
			{Page: docs + "reference/compose-file/volumes/", ReadOn: december27()},
			{Page: docs + "reference/cli/docker/volume/rm/", ReadOn: december27()},
		},
	}
	withImages := func(which, lost string) Outcome {
		both := volumes
		both.CaseName = "volumes and images are deleted, --rmi " + which
		both.AppliesWhen = append(slices.Clone(volumes.AppliesWhen), Test{Kind: OptionValueIs, Option: "--rmi", Value: which})
		both.Claims = append(slices.Clone(volumes.Claims), Claim{
			Kind: Loss, Wording: lost, SourceHeading: "the images are lost", AppliesWhen: Always,
			Evidence: []Evidence{onDecember28(page, `Remove images used by services. "local" remove only images that don't have a custom tag`)},
		})
		return both
	}
	return Rule{
		CommandName: "docker compose down",
		VendorTool:  "docker",
		VendorName:  "Docker",
		ActsOnline:  No,
		Options: []Option{
			choosingSwitch("--volumes", "-v"),
			harmlessSwitch("--remove-orphans"),
			{
				Name: "--rmi", Spellings: []string{"--rmi"}, Position: AfterCommand, TakesValue: Yes,
				Allowed: Allowed{Words: []string{"all", "local"}}, Effect: ChoosesOutcome, SelectsPlace: No,
			},
			{
				Name: "--timeout", Spellings: []string{"--timeout", "-t"}, Position: AfterCommand,
				TakesValue: Yes, Effect: Nothing, SelectsPlace: No,
			},
		},
		Things: ThingSource{
			Kind: "service", TakenFrom: Words, Min: 0, Max: 0, Patterns: []string{"<service>"},
		},
		SupportsDoubleDash: No,
		JoinsShortOptions:  No,
		WorseOption:        None,
		Outcomes: []Outcome{
			withImages("all", "the images that its services used"),
			withImages("local", "the images that its services used, apart from those with a custom tag"),
			volumes,
			{CaseName: "the volumes stay", WayBack: NotCertain},
		},
	}
}
