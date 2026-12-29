package rules

import "time"

func awsCognitoDeleteUserPool() Rule {
	const page = awsDocs + "cognito-user-identity-pools/latest/APIReference/API_DeleteUserPool.html"
	contact := onDecember30(page, "In case of accidental deletion, contact Support within 14 days for restoration assistance.")

	rule := awsRule("aws cognito-idp delete-user-pool", "user pool", "--user-pool-id", "<user-pool-id>")
	rule.Outcomes = []Outcome{{
		CaseName: "one user pool",
		WayBack:  OnlyIf,
		Claims: []Claim{
			{
				Kind: SomeoneElseCondition, Wording: "AWS Support can restore it",
				SourceHeading: "AWS Support can bring it back", AppliesWhen: Always, Evidence: []Evidence{contact},
			},
			{
				Kind: PeriodClaim, SourceHeading: "the period", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(page, "Amazon Cognito retains deleted user pools in an inactive state for 14 days, then begins a cleanup process that fully removes them from AWS systems."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "until it is restored", AppliesWhen: UntilOver,
				Evidence: []Evidence{onDecember30(page, "After you delete a user pool, users can no longer sign in to any associated applications.")},
			},
			{
				Kind: Loss, Wording: "the user pool and its users",
				SourceHeading: "what is lost when the time is over", AppliesWhen: WhenOver,
				Evidence: []Evidence{onDecember30(page, "Amazon Cognito begins full deletion of all resources from deleted user pools after 14 days.")},
			},
		},
		Period: &Period{Fixed: 14 * 24 * time.Hour},
		UndoSteps: []UndoStep{{
			Sentence: "contact AWS Support with the ID of the user pool", SourceHeading: "the undo", Evidence: &contact,
		}},
		Checks: []Check{{Moment: BeforeRun}},
		Notes: []Note{
			{Text: "until it is restored, nobody can sign in with it", ShownWhen: NoteUntilOver},
			{Text: "the page does not say what a restored user pool still has", ShownWhen: NoteUntilOver},
		},
		Tried: Tried{State: NotOnARealAccount},
	}}
	return rule
}
