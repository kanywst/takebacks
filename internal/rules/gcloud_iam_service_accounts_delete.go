package rules

import "time"

func gcloudIAMServiceAccountsDelete() Rule {
	const (
		undeleting = googleCloudDocs + "iam/docs/service-accounts-delete-undelete"
		resource   = googleCloudDocs + "iam/docs/reference/rest/v1/projects.serviceAccounts"
		reference  = gcloudReference + "iam/service-accounts/"
		describe   = "gcloud iam service-accounts describe <account>"
	)
	account := wholeName("<account>")
	describeUsage := onDecember30(reference+"describe", "gcloud iam service-accounts describe SERVICE_ACCOUNT [GCLOUD_WIDE_FLAG …]")
	mightNot := onDecember30(resource+"/delete", "After you delete a service account, you might not be able to undelete it.")

	rule := gcloudRule("gcloud iam service-accounts delete", "service account", []string{"<account>"})
	rule.Outcomes = []Outcome{{
		CaseName: "one service account",
		WayBack:  OnlyIf,
		Claims: []Claim{
			{
				Kind: SomeoneElseCondition, Wording: "Google Cloud still lets you undelete it",
				SourceHeading: "it can be undone if Google Cloud allows it", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember30(undeleting, "You can usually undelete a deleted service account if it meets these criteria:"),
					onDecember30(resource+"/undelete", "It is not always possible to restore a deleted service account. Use this method only as a last resort."),
					mightNot,
				},
			},
			{
				Kind: PeriodClaim, SourceHeading: "the period", AppliesWhen: Always,
				Evidence: []Evidence{onDecember30(undeleting, "The service account was deleted less than 30 days ago.")},
			},
			{
				Kind: EarlyEndCondition, Wording: "no new account has its name yet", SourceHeading: "a new account ends it early", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember30(undeleting, "There is no existing service account with the same name as the deleted service account."),
					onDecember30(undeleting, "However, you cannot undelete the original service account, because the new service account has the same name."),
					onDecember30(undeleting, "To address this issue, delete the new service account, then try to undelete the original service account."),
				},
			},
			{
				Kind: Loss, Wording: "the service account and its roles, if Google Cloud does not let you undelete it",
				SourceHeading: "lost if Google Cloud does not allow it", AppliesWhen: IfConditionFails, Evidence: []Evidence{mightNot},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the number that the undo needs", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember30(undeleting, "When you undelete a service account, you must provide its numeric ID."),
					onDecember30(undeleting, "The numeric ID is appended to the name of the deleted service account."),
					onDecember30(undeleting, "Alternatively, you can search your audit logs for the DeleteServiceAccount operation that deleted the service account:"),
					onDecember30(reference+"undelete", "The deleted service account's unique ID must be provided when using the undelete command."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "what comes back", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember30(undeleting, "the service account's identity does not change, and the service account retains its roles."),
					onDecember30(googleCloudDocs+"iam/docs/allow-policies", "If you remove a deleted principal from a role binding, then undelete the principal, the principal is not added back to the role binding."),
				},
			},
			{
				Kind: Loss, Wording: "the service account and its roles", SourceHeading: "what is lost when the time is over", AppliesWhen: WhenOver,
				Evidence: []Evidence{
					onDecember30(undeleting, "After 30 days, IAM permanently removes the service account. Google Cloud cannot recover the service account after it is permanently removed, even if you file a support request."),
				},
			},
		},
		Period: &Period{Fixed: 30 * 24 * time.Hour},
		UndoSteps: []UndoStep{{Command: &CommandTemplate{
			Text: "gcloud iam service-accounts undelete <unique-id>", Placeholders: []Placeholder{{Name: "<unique-id>", FilledFrom: Person}}, IsReadOnly: No,
			CommandEvidence: onDecember30(reference+"undelete", "gcloud iam service-accounts undelete ACCOUNT_ID [GCLOUD_WIDE_FLAG …]"),
		}}},
		Checks: []Check{{Moment: BeforeRun}},
		Notes: []Note{
			{
				Text: `before the run, write down the "uniqueId" that this shows. It is the number that the undo needs:`, ShownWhen: WhenRanMissing,
				Command: readingWith(describe, describeUsage, onDecember30(resource, "The unique, stable numeric ID for the service account."), account),
			},
			{Text: "Google Cloud says that the undo does not always work, so do it as soon as you can", ShownWhen: NoteUntilOver},
			{
				Text:      "after the run, the number still stands behind the name of the deleted account in every allow policy that has it, and in the audit logs, in the entry for DeleteServiceAccount",
				ShownWhen: NoteUntilOver,
			},
			{
				// The old account still has its number, but not its name.
				Text:      "if this finds an account after the run, a new one has taken the name, and has to be deleted before the undo. Ask with the email address, because the number belongs to the old account:",
				ShownWhen: NoteUntilOver,
				Command: readingWith(
					describe, describeUsage, onDecember30(reference+"describe", "This command shows metadata for a service account."), account,
				),
			},
			{Text: "a role that somebody took away from the deleted account in the meantime does not come back", ShownWhen: NoteUntilOver},
		},
		Tried: Tried{State: NotOnARealAccount},
	}}
	return rule
}
