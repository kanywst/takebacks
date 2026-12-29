package rules

func awsSecretsManagerDeleteSecret() Rule {
	const (
		page   = awsDocs + "secretsmanager/latest/apireference/API_DeleteSecret.html"
		window = "--recovery-window-in-days"
		force  = "--force-delete-without-recovery"
		lost   = "the secret and all its versions"
	)
	secret := wholeName("<secret>")
	everything := onDecember30(page, "Deletes a secret and all of its versions.")
	forced := Outcome{
		CaseName:    "deleted without a recovery window",
		AppliesWhen: []Test{optionPresent(force)},
		WayBack:     Documented,
		Claims: []Claim{
			{
				Kind: WayBackClaim, SourceHeading: "it cannot be undone", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(page, "If you delete a secret with the ForceDeleteWithoutRecovery parameter, then you have no opportunity to recover the secret."),
				},
			},
			{
				Kind: Loss, Wording: lost, SourceHeading: "what is lost", AppliesWhen: Always,
				Evidence: []Evidence{onDecember30(page, "You lose the secret permanently."), everything},
			},
		},
	}
	scheduled := Outcome{
		CaseName: "scheduled for deletion",
		WayBack:  Full,
		Claims: []Claim{
			{
				Kind: WayBackClaim, SourceHeading: "it can be undone", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(page, "At any time before recovery window ends, you can use RestoreSecret to remove the DeletionDate and cancel the deletion of the secret."),
				},
			},
			{
				Kind: PeriodClaim, SourceHeading: "the period", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(page, "The number of days from 7 to 30 that Secrets Manager waits before permanently deleting the secret."),
					onDecember30(page, "If you don't use either, then by default Secrets Manager uses a 30 day recovery window."),
					onDecember30(page, "This value is the date and time of the delete request plus the number of days in RecoveryWindowInDays."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "until it is restored", AppliesWhen: UntilOver,
				Evidence: []Evidence{onDecember30(page, "When a secret is scheduled for deletion, you cannot retrieve the secret value.")},
			},
			{
				Kind: Loss, Wording: lost, SourceHeading: "what is lost when the time is over", AppliesWhen: WhenOver,
				Evidence: []Evidence{
					onDecember30(page, "At the end of the recovery window, Secrets Manager deletes the secret permanently."), everything,
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "a replica", AppliesWhen: Always,
				Evidence: []Evidence{onDecember30(page, "When you delete a replica, it is deleted immediately.")},
			},
		},
		Period: &Period{OptionName: window},
		UndoSteps: []UndoStep{
			changingAWS("aws secretsmanager restore-secret --secret-id <secret>", "restore-secret --secret-id <value>", secret),
		},
		Notes: []Note{
			{Text: "until it is restored, nobody can read the secret", ShownWhen: NoteUntilOver},
			{
				Text: `"DeletedDate" stands in this as long as the secret is scheduled for deletion:`, ShownWhen: NoteUntilOver,
				Command: readingAWS(
					"aws secretsmanager describe-secret --secret-id <secret>", "describe-secret --secret-id <value>",
					"If it is not scheduled for deletion, this field is omitted.", secret,
				),
			},
			{Text: "a replica in another Region is deleted at once, so do not count on the time for one", ShownWhen: NoteAlways},
		},
		Tried: Tried{State: NotOnARealAccount},
	}

	rule := awsRule(
		"aws secretsmanager delete-secret", "secret", "--secret-id", "<secret...>",
		awsWindow(window),
		choosingSwitch(force),
		harmlessSwitch("--no-force-delete-without-recovery"),
	)
	rule.WorseOption = Exists
	rule.Outcomes = []Outcome{forced, scheduled}
	return rule
}
