package rules

import "time"

func awsOrganizationsCloseAccount() Rule {
	const (
		reference = awsCommandReference + "organizations/close-account.html"
		reopening = awsDocs + "organizations/latest/userguide/orgs_manage_accounts_reopen.html"
		closing   = awsDocs + "accounts/latest/reference/manage-acct-closing.html"
	)
	account := wholeName("<account-id>")
	askSupport := onDecember29(reopening, "In the case, ask AWS Support to reopen the member account.")

	rule := awsRule("aws organizations close-account", "account", "--account-id", "<account-id>")
	rule.Outcomes = []Outcome{{
		CaseName: "one member account",
		WayBack:  OnlyIf,
		Claims: []Claim{
			{
				Kind: SomeoneElseCondition, Wording: "AWS Support reopens it",
				SourceHeading: "AWS Support can bring it back", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember29(reference, "To reinstate a closed account, contact Amazon Web Services Support within the 90-day grace period while the account is in SUSPENDED status."),
					onDecember29(reopening, "If the management account closed the member account, you can't reopen it yourself."),
				},
			},
			{
				Kind: PeriodClaim, SourceHeading: "the period", AppliesWhen: Always,
				Evidence: []Evidence{onDecember29(reopening, "You can reopen a closed member account during the 90-day post-closure period.")},
			},
			{
				Kind: WayBackClaim, SourceHeading: "what stops the undo", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember29(reopening, "If the management account isn't active or has a billing issue, you can't reopen the member account."),
					onDecember29(reopening, "Your organization can block reopening with a service control policy (SCP) that denies the account:ReopenAccount action."),
				},
			},
			{
				Kind: Loss, Wording: "domains that are registered in the account, because they may be deleted earlier",
				SourceHeading: "domains can go earlier", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember29(closing, "After 30 days, Route 53 permanently deletes the domain."),
					onDecember29(closing, "After the domain has been suspended, and depending on the domain's registrar, we will either delete the domain within 30 days or release the domain to its registrar."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the email address of the account", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember29(closing, "Without email, you cannot recover the account, and without the account, you cannot reinstate the domain."),
					onDecember29(closing, "This also applies to member accounts whose root user email addresses use domains registered in this account."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "what does not start by itself", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember29(awsDocs+"accounts/latest/reference/manage-acct-reopening.html", "Some resources and subscriptions are not restored to a running state automatically."),
				},
			},
			{
				Kind: Loss, Wording: "everything in the account",
				SourceHeading: "what is lost when the time is over", AppliesWhen: WhenOver,
				Evidence: []Evidence{
					onDecember29(reopening, "After 90 days, AWS permanently closes the account, and you can't reopen it."),
					onDecember29(reference, "Resources remaining within the account after closing will be automatically deleted after 90 days."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "a linked account", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember29(reference, "If the Amazon Web Services account you attempt to close is linked to an Amazon Web Services GovCloud (US) account, the CloseAccount request will close both accounts."),
				},
			},
		},
		Period: &Period{Fixed: 90 * 24 * time.Hour},
		UndoSteps: []UndoStep{{
			Sentence:      `sign in to the management account, open a case of the type "Account and billing" in the AWS Support Center, and ask to reopen the member account with this ID`,
			SourceHeading: "the undo", Evidence: &askSupport,
		}},
		Checks: []Check{{Moment: BeforeRun}},
		Notes: []Note{
			{
				Text:      "it cannot be reopened while the management account is not active or has a billing issue, and a service control policy can block it",
				ShownWhen: NoteUntilOver,
			},
			{
				Text:      "if the email address of its root user has a domain that is registered in the same account, the account may be lost with the domain",
				ShownWhen: NoteUntilOver,
			},
			{
				Text:      "after it is reopened, EC2 instances have to be started, RDS databases restored from snapshots, and AWS Marketplace subscriptions made again",
				ShownWhen: NoteUntilOver,
			},
			{
				Text: `"State" in this shows how far the account is closed:`, ShownWhen: NoteUntilOver,
				Command: readingAWS(
					"aws organizations describe-account --account-id <account-id>", "describe-account --account-id <value>",
					"Each state represents a specific phase in the account lifecycle.", account,
				),
			},
			{Text: "a linked AWS GovCloud (US) account is closed as well", ShownWhen: NoteAlways},
		},
		Tried: Tried{State: NotOnARealAccount},
	}}
	return rule
}
