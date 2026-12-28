package rules

import "time"

func gcloudKMSKeysVersionsDestroy() Rule {
	const (
		states     = googleCloudDocs + "kms/docs/key-states"
		destroying = googleCloudDocs + "kms/docs/destroy-restore"
		keys       = googleCloudDocs + "kms/docs/reference/rest/v1/projects.locations.keyRings.cryptoKeys"
		versions   = keys + ".cryptoKeyVersions"
		reference  = gcloudReference + "kms/keys/"
		ofVersion  = " VERSION [--key=KEY] [--keyring=KEYRING] [--location=LOCATION] [GCLOUD_WIDE_FLAG …]"
		everything = "the version and everything encrypted with it"
		day        = 24 * time.Hour
	)
	version := wholeName("<version>")
	key := Placeholder{Name: "<key>", FilledFrom: FilledFromOptionValue, Source: "--key"}
	shortestWait := onDecember28(states, "The minimum duration is 24 hours for all keys, except for import-only keys which have a minimum duration of 0. The maximum duration is 120 days.")
	describing := func(output string) *CommandTemplate {
		return readingWith(
			"gcloud kms keys versions describe <version> --key <key>",
			onDecember28(reference+"versions/describe", "gcloud kms keys versions describe VERSION [--attestation-file=ATTESTATION_FILE] [--key=KEY] [--keyring=KEYRING] [--location=LOCATION] [GCLOUD_WIDE_FLAG …]"),
			onDecember28(versions, output), version, key,
		)
	}
	undoStep := func(verb string) UndoStep {
		command := "gcloud kms keys versions " + verb
		return UndoStep{Command: &CommandTemplate{
			Text: command + " <version> --key <key>", Placeholders: []Placeholder{version, key}, IsReadOnly: No,
			CommandEvidence: onDecember28(reference+"versions/"+verb, command+ofVersion),
		}}
	}

	named := Outcome{
		CaseName:    "a version of a named key",
		AppliesWhen: []Test{optionPresent("--key"), optionPresent("--keyring"), optionPresent("--location")},
		WayBack:     OnlyIf,
		Claims: []Claim{
			{
				Kind: SetupCondition, Wording: "the key is not for imported versions only",
				SourceHeading: "it can be undone unless the key is for imported versions only", AppliesWhen: Always,
				Evidence: []Evidence{
					shortestWait,
					onDecember28(states, "The key version can be restored into the disabled state within the scheduled destruction period."),
				},
			},
			{
				Kind: PeriodClaim, SourceHeading: "the period", AppliesWhen: Always,
				Evidence: []Evidence{
					shortestWait,
					onDecember28(states, "The duration is only configurable during key creation."),
					onDecember28(destroying, "The default scheduled for destruction duration is 30 days."),
					onDecember28(reference+"versions/destroy", "Schedules the given version for destruction in 24 hours."),
				},
			},
			{
				Kind: Loss, Wording: "data of services that use the key, if they go without it for too long",
				SourceHeading: "what is always lost", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember28(googleCloudDocs+"kms/docs/cmek", "Some services can experience permanent data loss when the CMEK remains disabled or inaccessible for too long."),
				},
			},
			{
				Kind: Loss, Wording: everything + ", if the key is for imported versions only and has no waiting time",
				SourceHeading: "lost if there is no waiting time", AppliesWhen: IfConditionFails, Evidence: []Evidence{shortestWait},
			},
			{
				Kind: WayBackClaim, SourceHeading: "until the undo", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember28(states, "While a key version is in this state, it can't be used for cryptographic operations, and requests to use the key fail."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the two steps of the undo", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember28(reference+"versions/restore", "This moves the version from Scheduled for destruction to Disabled."),
					onDecember28(reference+"versions/enable", "Only a version which is Disabled can be Enabled."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "how long the version waits", AppliesWhen: UntilOver,
				Evidence: []Evidence{onDecember28(keys, "If not specified at creation time, the default duration is 30 days.")},
			},
			{
				Kind: Loss, Wording: everything, SourceHeading: "what is lost when the time is over", AppliesWhen: WhenOver,
				Evidence: []Evidence{
					onDecember28(destroying, "However, after the configured scheduled for destruction duration, destruction isn't reversible. Any data encrypted with this key version can't be decrypted."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "an imported version", AppliesWhen: WhenOver,
				Evidence: []Evidence{onDecember28(destroying, "which lets you restore a previously imported key by providing the same original key material.")},
			},
		},
		Period:    &Period{Shortest: day, Longest: 120 * day},
		UndoSteps: []UndoStep{undoStep("restore"), undoStep("enable")},
		Checks: []Check{
			{
				Text: `is "importOnly" missing or false?`, Moment: BeforeRun,
				Command: readingWith(
					"gcloud kms keys describe <key>",
					onDecember28(reference+"describe", "gcloud kms keys describe (KEY : --keyring=KEYRING --location=LOCATION) [GCLOUD_WIDE_FLAG …]"),
					onDecember28(keys, "Whether this key may contain imported versions only."), key,
				),
			},
			{
				Text: `is "state" "DESTROY_SCHEDULED"?`, Moment: AfterRun,
				Command: describing("This version is scheduled for destruction, and will be destroyed soon."),
			},
		},
		Notes: []Note{
			{
				Text:      `"destroyScheduledDuration" in the check before the run shows how long the version waits. That is 30 days unless the key was made with another time`,
				ShownWhen: WhenRanMissing,
			},
			{
				Text:      "until both steps of the undo are done, nothing can be encrypted or decrypted with the version, so do it as soon as you can",
				ShownWhen: NoteUntilOver,
			},
			{
				Text: `"destroyTime" in this is the exact end:`, ShownWhen: NoteUntilOver,
				Command: describing("The time this CryptoKeyVersion's key material is scheduled for destruction. Only present if state is DESTROY_SCHEDULED."),
			},
			{Text: "if the version was disabled before the run, leave out the second step", ShownWhen: NoteUntilOver},
			{Text: "an imported version can be imported again, if you still have its key material", ShownWhen: NoteWhenOver},
		},
		Tried: Tried{State: NotOnARealAccount},
	}

	rule := gcloudRule(
		"gcloud kms keys versions destroy", "key version", []string{"<version>"},
		// The command for the key itself takes this value as its name, so it is not
		// carried over like the two places.
		Option{
			Name: "--key", Spellings: []string{"--key"}, Position: AfterCommand,
			TakesValue: Yes, Effect: ChoosesOutcome, SelectsPlace: No,
		},
		carriedPlace("--keyring"),
		carriedPlace("--location"),
	)
	rule.Outcomes = []Outcome{
		named,
		// The settings of gcloud can name the rest, but then no command would find it.
		{CaseName: "the key, its key ring or its location is missing", WayBack: NotCertain},
	}
	return rule
}
