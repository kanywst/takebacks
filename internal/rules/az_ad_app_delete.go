package rules

import "time"

const (
	entraDocs    = microsoftDocs + "entra/"
	graphDocs    = microsoftDocs + "graph/"
	appRestoring = entraDocs + "identity-platform/howto-restore-app"
	entraFAQ     = entraDocs + "identity/enterprise-apps/delete-recover-faq"
	entraDeleted = entraDocs + "architecture/recover-from-deletions"
	graphRestore = graphDocs + "api/directory-deleteditems-restore?view=graph-rest-1.0"
	graphDeleted = graphDocs + "api/directory-deleteditems-list?view=graph-rest-1.0"
)

func azAdAppDelete() Rule {
	return Rule{
		CommandName: "az ad app delete",
		VendorTool:  "az",
		VendorName:  "Azure",
		ActsOnline:  Yes,
		// The page of the command does not list --subscription.
		Options: append([]Option{{
			Name: "--id", Spellings: []string{"--id"}, Position: AfterCommand,
			TakesValue: Yes, Effect: NamesThing, SelectsPlace: No,
		}}, harmlessAzOptions()...),
		Things: ThingSource{
			Kind: "app registration", TakenFrom: TakenFromOptionValue, OptionName: "--id", Min: 1, Max: 1, Patterns: []string{"<id...>"},
		},
		SupportsDoubleDash: No,
		JoinsShortOptions:  No,
		WorseOption:        None,
		Outcomes: []Outcome{{
			CaseName:  "one app",
			WayBack:   OnlyIf,
			Claims:    append(appClaims(), appPrincipalClaims()...),
			Period:    &Period{Fixed: 30 * 24 * time.Hour},
			UndoSteps: []UndoStep{appUndo()},
			Checks:    []Check{{Moment: BeforeRun}, appInTheList()},
			Notes:     appNotes(),
			Tried:     Tried{State: NotOnARealAccount},
		}},
	}
}

func appClaims() []Claim {
	personal := onDecember28(appRestoring, "It isn't available for applications from a personal Microsoft account, which can't be restored.")
	return []Claim{
		{
			Kind: SetupCondition, Wording: "it is the app of an organization and nobody has deleted it permanently",
			SourceHeading: "it can be undone", AppliesWhen: Always,
			Evidence: []Evidence{
				onDecember28(appRestoring, "During that 30-day window, the app registration can be restored, along with all its properties."),
				personal,
				onDecember28(appRestoring, "You can manually permanently delete an application from your organization."),
			},
		},
		{
			Kind: PeriodClaim, SourceHeading: "the period", AppliesWhen: Always,
			Evidence: []Evidence{
				onDecember28(appRestoring, "After you delete an app registration, the app remains in a suspended state for 30 days."),
				onDecember28(appRestoring, "Only applications deleted less than 30 days ago can be restored."),
				onDecember28(graphRestore, "A recently deleted item remains available for up to 30 days. After 30 days, the item is permanently deleted."),
			},
		},
		{
			Kind: Loss, Wording: "the policies of its service principal, such as those for Conditional Access",
			SourceHeading: "what is always lost", AppliesWhen: Always,
			Evidence: []Evidence{
				onDecember28(entraFAQ, "When you restore a service principal, you have to configure the policies again."),
				onDecember28(entraDocs+"identity/enterprise-apps/restore-application", "its previous policies such as Conditional Access policies, which aren't restored"),
			},
		},
		{
			Kind: Loss, Wording: "the app, if it was the app of a personal account or somebody deletes it permanently",
			SourceHeading: "lost if it cannot be restored", AppliesWhen: IfConditionFails,
			Evidence: []Evidence{
				personal,
				onDecember28(appRestoring, "Neither you nor Microsoft customer support can restore a permanently deleted application or an application deleted more than 30 days ago."),
			},
		},
		{
			Kind: WayBackClaim, SourceHeading: "how the app is named", AppliesWhen: Always,
			Evidence: []Evidence{onDecember28(azReference+"ad/app?view=azure-cli-latest", "Identifier uri, application id, or object id.")},
		},
		{
			Kind: WayBackClaim, SourceHeading: "until the undo", AppliesWhen: UntilOver,
			Evidence: []Evidence{onDecember28(entraDeleted, "they enter a suspended state in which they aren't available for use by other services.")},
		},
		{
			Kind: WayBackClaim, SourceHeading: "the undo", AppliesWhen: UntilOver,
			Evidence: []Evidence{onDecember28(appRestoring, "Select Restore app registration.")},
		},
		{
			Kind: WayBackClaim, SourceHeading: "who can undo it", AppliesWhen: UntilOver,
			Evidence: []Evidence{
				onDecember28(appRestoring, "You must have one of the following roles to restore applications."),
				onDecember28(graphRestore, "Hybrid Identity Administrator, Cloud Application Administrator, Application Administrator"),
			},
		},
		{
			Kind: WayBackClaim, SourceHeading: "what the list shows", AppliesWhen: UntilOver,
			Evidence: []Evidence{
				onDecember28(graphDeleted, "This API returns 100 objects by default and supports returning up to 999 objects per page using $top."),
				onDecember28(graphDocs+"paging", "When there's at least one more page of data available, Microsoft Graph returns an @odata.nextLink property in the response that contains a URL to the next page of results."),
				// The apps for several organizations. This is why the check asks for the date.
				onDecember28(entraDeleted, "Application objects are not hard deleted automatically even after 30 days when"),
			},
		},
	}
}

// appPrincipalClaims are about the service principal, which goes with the app but
// does not surely come back with it.
func appPrincipalClaims() []Claim {
	goesToo := onDecember28(entraDocs+"identity-platform/howto-remove-app", "Deleting an application will also delete its service principal object in the application's home directory.")
	return []Claim{
		{
			Kind: WayBackClaim, SourceHeading: "the service principal", AppliesWhen: UntilOver,
			Evidence: []Evidence{
				goesToo,
				onDecember28(entraDocs+"identity-platform/app-objects-and-service-principals", "However, restoring that application object through the app registrations UI won't restore its corresponding service principal."),
				onDecember28(graphRestore, "You must call this API to explicitly restore the deleted service principal."),
				onDecember28(entraFAQ, "If the application registration and its corresponding service principal got deleted, the service principal is also restored."),
				onDecember28(entraFAQ, "Deleted service principals can't be viewed through the Microsoft Entra admin center."),
			},
		},
		{
			Kind: WayBackClaim, SourceHeading: "the application proxy", AppliesWhen: UntilOver,
			Evidence: []Evidence{
				onDecember28(entraFAQ, "App proxy configurations can't be recovered through the portal UI."),
				onDecember28(entraFAQ, "Use the API to recover app proxy settings. Expect a delay of up to 24 hours as the app proxy data gets synced back."),
			},
		},
		{
			Kind: WayBackClaim, SourceHeading: "the secrets", AppliesWhen: UntilOver,
			Evidence: []Evidence{
				onDecember28(entraDocs+"backup/recover-applications", "Anytime an application, service principal, or user is recovered from soft-delete, the secret is recovered to the state it was in when the delete action occurred."),
			},
		},
		{
			Kind: WayBackClaim, SourceHeading: "an agent identity blueprint", AppliesWhen: UntilOver,
			Evidence: []Evidence{
				onDecember28(graphDocs+"api/application-delete?view=graph-rest-1.0", "This API can also delete an agentIdentityBlueprint object by its ID."),
				onDecember28(entraDocs+"agent-id/howto-delete-agent-identity", "Restoring agent identity objects isn't supported in the Microsoft Entra admin center."),
			},
		},
		{
			Kind: Loss, Wording: "the app and its service principal", SourceHeading: "what is lost when the time is over", AppliesWhen: WhenOver,
			Evidence: []Evidence{
				onDecember28(appRestoring, "After that 30-day window passes, app registrations can't be restored, and the permanent deletion process may be automatically started."),
				goesToo,
			},
		},
	}
}

func appUndo() UndoStep {
	deletedApps := onDecember28(appRestoring, "Browse to Entra ID > App registrations, and then select the Deleted applications tab.")
	return UndoStep{
		Sentence:      `in the Microsoft Entra admin center, open "App registrations", then "Deleted applications", select the app and choose "Restore app registration"`,
		SourceHeading: "the undo",
		Evidence:      &deletedApps,
	}
}

func appInTheList() Check {
	return Check{
		Text: `is the app in the list, with the same "appId", "id" or "identifierUris" and a "deletedDateTime" less than 30 days ago?`, Moment: AfterRun,
		Command: readingWith(
			"az rest --method get --url https://graph.microsoft.com/v1.0/directory/deletedItems/microsoft.graph.application",
			onDecember28(azReference+"reference-index?view=azure-cli-latest", "az rest --uri --url [--acquire-policy-token] [--body] [--change-reference] [--headers] [--method {delete, get, head, options, patch, post, put}]"),
			onDecember28(graphDeleted, "Retrieve a list of recently deleted directory objects"),
		),
	}
}

func appNotes() []Note {
	return []Note{
		{
			Text:      "do it as soon as you can. One page says up to 30 days, and somebody can delete the app permanently at any time",
			ShownWhen: NoteUntilOver,
		},
		{Text: "until the undo, the app is suspended and nobody can use it", ShownWhen: NoteUntilOver},
		{
			Text:      "the pages do not agree on whether the service principal comes back with the app. Look for it after the undo. If it is missing, it has to be restored through Microsoft Graph, because the admin center does not show deleted ones",
			ShownWhen: NoteUntilOver,
		},
		{Text: "settings of the application proxy do not come back through the admin center. They have to be recovered through Microsoft Graph, and that can take up to 24 hours", ShownWhen: NoteUntilOver},
		{
			Text:      `the list can have several pages. If the app is not in the output but "@odata.nextLink" is, the app can be on a later one`,
			ShownWhen: NoteUntilOver,
		},
		{Text: "the undo needs the owner of the app or an administrator role, such as Application Administrator", ShownWhen: NoteUntilOver},
		{
			Text:      "the secrets come back as they were when the app was deleted. The pages do not name certificates and federated credentials, so try a sign-in after the undo",
			ShownWhen: NoteUntilOver,
		},
		{Text: "the admin center cannot restore an agent identity blueprint. That needs Microsoft Graph", ShownWhen: NoteUntilOver},
	}
}
