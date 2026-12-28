package rules

import "time"

func gcloudProjectsDelete() Rule {
	const softDeletedBuckets = googleCloudDocs + "storage/docs/soft-delete"
	project := wholeName("<project>")

	rule := gcloudRule("gcloud projects delete", "project", []string{"<project>"})
	rule.Outcomes = []Outcome{{
		CaseName: "one project",
		WayBack:  OnlyIf,
		Claims: []Claim{
			{
				Kind: WayBackClaim, SourceHeading: "it can be undone", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember29(restoringProject, "Project owners can restore a deleted project within the 30-day recovery period that begins when the project is shut down."),
					onDecember29(restoringProject, "You can recover most resources if you restore a project within the 30-day period."),
				},
			},
			{
				Kind: PeriodClaim, SourceHeading: "the period", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember29(restoringProject, "This action immediately moves the project into a 30-day recovery period, after which the project and all associated data are permanently deleted."),
				},
			},
			{
				Kind: Loss, Wording: "some of its data", SourceHeading: "what goes sooner", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember29(restoringProject, "While most resources are recoverable within the 30-day window, some services—such as Cloud Storage and Pub/Sub—might delete resources much sooner."),
					onDecember29(restoringProject, "These might not be fully recoverable even if the project is restored."),
				},
			},
			{
				Kind: Loss, Wording: "what services such as Cloud Storage and Pub/Sub delete sooner. A bucket without soft delete may be gone at once, and one with it after 7 days",
				SourceHeading: "what goes sooner", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember29(restoringProject, "For example, Cloud Storage resources that are protected by soft delete might be deleted after 7 days, depending on the soft delete retention duration"),
					onDecember29(softDeletedBuckets, "Buckets that don't have soft delete enabled might be deleted immediately when a project is deleted, and might not be restorable."),
					onDecember29(softDeletedBuckets, "If your project is deleted, any bucket that has soft delete enabled is retained for the soft delete retention duration or the Google Cloud project recovery window, whichever time period is shorter."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "until the undo", AppliesWhen: UntilOver,
				Evidence: []Evidence{onDecember29(restoringProject, "The project is immediately marked for deletion and becomes unusable.")},
			},
			{
				Kind: WayBackClaim, SourceHeading: "after the undo", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember29(restoringProject, "You must manually link the project to a Cloud Billing account."),
					onDecember29(restoringProject, "You might need to wait a few hours before you can successfully link a recently restored project to a billing account."),
					onDecember29(restoringProject, "It can take up to 36 hours for all services within a restored project to become fully functional."),
					onDecember29(restoringProject, "In particular, OAuth clients may take 1 to 3 days to be fully operational after a project is restored."),
					onDecember29(restoringProject, "Some services might need to be restarted manually."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "who can undo it", AppliesWhen: UntilOver,
				Evidence: []Evidence{onDecember29(restoringProject, "To restore a project, you must have the resourcemanager.projects.undelete permission on the project.")},
			},
			{
				Kind: WayBackClaim, SourceHeading: "committed use discounts", AppliesWhen: Always,
				Evidence: []Evidence{onDecember29(restoringProject, "If you have active CUDs in a project, deleting the project can lead to unexpected billing issues or cancellation of the discounts.")},
			},
			{
				Kind: Loss, Wording: "the project, its ID and all its data",
				SourceHeading: "what is lost when the time is over", AppliesWhen: WhenOver,
				Evidence: []Evidence{
					onDecember29(restoringProject, "After 30 days, the project and all its resources are permanently deleted and can't be recovered."),
					onDecember29(restoringProject, "Once a project is fully deleted, its ID can't be reused."),
				},
			},
		},
		Period: &Period{Fixed: 30 * 24 * time.Hour},
		UndoSteps: []UndoStep{{Command: &CommandTemplate{
			Text: "gcloud projects undelete <project>", Placeholders: []Placeholder{project}, IsReadOnly: No,
			CommandEvidence: onDecember29(gcloudReference+"projects/undelete", "gcloud projects undelete PROJECT_ID_OR_NUMBER [GCLOUD_WIDE_FLAG …]"),
		}}},
		Notes: []Note{
			{
				Text: `"lifecycleState" in this shows the state of the project:`, ShownWhen: NoteUntilOver,
				Command: readingWith(
					"gcloud projects describe <project>",
					onDecember29(gcloudReference+"projects/describe", "gcloud projects describe PROJECT_ID_OR_NUMBER [GCLOUD_WIDE_FLAG …]"),
					onDecember29(restoringProject, "The output displays the lifecycleState and other project details, as shown in the following example:"),
					project,
				),
			},
			{Text: "until the undo, nothing in the project can be used", ShownWhen: NoteUntilOver},
			{Text: "the undo needs the right to restore the project, which its owners have", ShownWhen: NoteUntilOver},
			{Text: "after the undo, link the project to its billing account again. That may work only after a few hours", ShownWhen: NoteUntilOver},
			{
				Text:      "after the undo, it can take up to 36 hours until everything works, and up to 3 days for OAuth clients. Some services may have to be started again by hand",
				ShownWhen: NoteUntilOver,
			},
			{Text: "if the project has committed use discounts, they may be cancelled or lead to unexpected costs", ShownWhen: NoteAlways},
		},
		Tried: Tried{State: NotOnARealAccount},
	}}
	return rule
}
