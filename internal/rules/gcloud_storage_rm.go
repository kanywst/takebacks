package rules

import "time"

func gcloudStorageRm() Rule {
	const (
		storageDocs   = googleCloudDocs + "storage/docs/"
		softDelete    = storageDocs + "soft-delete"
		reference     = gcloudReference + "storage/"
		describe      = "gcloud storage buckets describe gs://<bucket>"
		listUsage     = "gcloud storage ls [PATH …] [--additional-headers=HEADER=VALUE] [--all-versions, -a]"
		describeUsage = "gcloud storage buckets describe URL"
		day           = 24 * time.Hour
	)
	object := wholeName("<object>")
	bucket := Placeholder{Name: "<bucket>", FilledFrom: ThingPart, Source: "bucket"}

	// The options for whole folders, older versions and names from a file are left
	// out, because they remove more than the objects that are named.
	rule := gcloudRule(
		"gcloud storage rm", "Cloud Storage object", []string{"gs://<bucket>/<object...>"},
		harmlessSwitch("--continue-on-error", "-c"),
	)
	rule.Things.Max = 0
	rule.Things.SignsNotCovered = "*?[]#"
	rule.WorseOption = Exists
	rule.Outcomes = []Outcome{{
		CaseName: "named objects",
		WayBack:  OnlyIf,
		Claims: []Claim{
			{
				Kind: SetupCondition, Wording: "soft delete was on for the bucket",
				SourceHeading: "it can be undone if soft delete was on", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember28(softDelete, "Soft delete is enabled by default for all buckets that support it, with a default retention duration of 7 days."),
					onDecember28(softDelete, "To disable soft delete, you set the retention duration to 0."),
					onDecember28(softDelete, "During this time, the object or bucket can't be permanently deleted and can be restored."),
					onDecember28(softDelete, "Zonal buckets that use Rapid Bucket don't support soft delete."),
				},
			},
			{
				Kind: PeriodClaim, SourceHeading: "the period", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember28(softDelete, "The default retention duration is 7 days and you can customize the retention duration between 3 days and 90 days."),
					onDecember28(softDelete, "Resources that were deleted before the new policy took effect are retained for the retention period that was active at their time of deletion."),
				},
			},
			{
				Kind: Loss, Wording: "the object, if soft delete and Object Versioning were both off",
				SourceHeading: "lost if soft delete was off", AppliesWhen: IfConditionFails,
				Evidence: []Evidence{onDecember28(storageDocs+"deleting-objects", "If you disable soft delete on a bucket, you can't recover deleted objects from that bucket.")},
			},
			{
				Kind: WayBackClaim, SourceHeading: "with Object Versioning on", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember28(softDelete, "If you also have Object Versioning enabled on your bucket, deleted live objects become noncurrent"),
					onDecember28(softDelete, "When you delete a noncurrent object, it becomes soft-deleted."),
					onDecember28(storageDocs+"object-versioning", "Cloud Storage retains a noncurrent object version each time you replace or delete a live object version, as long as you don't specify the generation number of the live version."),
					onDecember28(storageDocs+"using-versioned-objects", "gcloud storage cp gs://BUCKET_NAME/OBJECT_NAME#GENERATION_NUMBER gs://BUCKET_NAME"),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "what the undo does", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember28(reference+"restore", "Restore latest soft-deleted version of object in a bucket."),
					onDecember28(softDelete, "When you restore an object, Cloud Storage generates a new version of the object."),
					onDecember28(softDelete, "all restored objects are written to the Standard storage class"),
					onDecember28(softDelete, "the restored object will overwrite the existing live version."),
					onDecember28(softDelete, "The overwritten object that was formerly live is then automatically soft-deleted."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the list can be empty", AppliesWhen: UntilOver,
				Evidence: []Evidence{onDecember28(reference+"ls", "For features like soft delete, the API may return an empty list.")},
			},
			{
				Kind: WayBackClaim, SourceHeading: "a lifecycle rule", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember28(storageDocs+"lifecycle", "When an object meets the criteria of one of the rules, Cloud Storage automatically performs a specified action on the object."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "when the bucket or the project is deleted too", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember28(storageDocs+"use-soft-deleted-buckets", "After a bucket is soft deleted, you must restore the bucket before you can list or restore the soft-deleted objects in it."),
					onDecember27(softDelete, "If your project is deleted, any bucket that has soft delete enabled is retained for the soft delete retention duration or the Google Cloud project recovery window, whichever time period is shorter."),
				},
			},
			{
				Kind: Loss, Wording: "the object, unless Object Versioning was on", SourceHeading: "what is lost when the time is over", AppliesWhen: WhenOver,
				Evidence: []Evidence{
					onDecember28(softDelete, "The soft delete policy includes a retention duration that defines how long soft-deleted resources are retained before they're permanently deleted."),
				},
			},
		},
		Period: &Period{Shortest: 3 * day, Longest: 90 * day},
		UndoSteps: []UndoStep{{Command: &CommandTemplate{
			Text: "gcloud storage restore <object>", Placeholders: []Placeholder{object}, IsReadOnly: No,
			CommandEvidence: onDecember28(reference+"restore", "gcloud storage restore [URLS …]"),
		}}},
		Checks: []Check{
			{
				Text: `is the time in "soft_delete_policy" above 0?`, Moment: BeforeRun,
				Command: readingWith(
					describe, onDecember28(reference+"buckets/describe", describeUsage),
					onDecember28(storageDocs+"use-soft-delete", `gcloud storage buckets describe gs://BUCKET_NAME --format="default(soft_delete_policy)"`),
					bucket,
				),
			},
			{
				Text: "is the object in the list?", Moment: AfterRun,
				Command: readingWith(
					"gcloud storage ls --soft-deleted <object>", onDecember28(reference+"ls", listUsage),
					onDecember28(reference+"ls", "Displays soft-deleted resources only."), object,
				),
			},
		},
		Notes: []Note{
			{
				Text:      `"soft_delete_policy" in the check before the run also shows how long, which is 7 days unless somebody changed it`,
				ShownWhen: WhenRanMissing,
			},
			{
				Text:      `with Object Versioning on, the object became an older version instead. The undo then finds nothing, or brings back an even earlier one, also when the check after the run lists it. "versioning_enabled" in this shows whether it is on:`,
				ShownWhen: NoteAlways,
				Command: readingWith(
					describe, onDecember28(reference+"buckets/describe", describeUsage),
					onDecember28(storageDocs+"using-object-versioning", `gcloud storage buckets describe gs://BUCKET_NAME --format="default(versioning_enabled)"`),
					bucket,
				),
			},
			{
				// The copy needs a # in its source, which no command here can have.
				Text:      "with Object Versioning on, copy the older version over the object, with its number after a # sign. This shows the versions and their numbers:",
				ShownWhen: NoteAlways,
				Command: readingWith(
					"gcloud storage ls --all-versions <object>", onDecember28(reference+"ls", listUsage),
					onDecember28(reference+"ls", "Include noncurrent object versions in the listing."), object,
				),
			},
			{Text: "the undo brings back the version that was deleted last, and overwrites an object that has the name by then", ShownWhen: NoteUntilOver},
			{Text: "the list can be empty although the object is still there, so try the undo even then", ShownWhen: NoteUntilOver},
			{Text: "the object comes back with a new generation number and in the Standard storage class", ShownWhen: NoteUntilOver},
			{Text: "a lifecycle rule of the bucket can delete the object again after the undo", ShownWhen: NoteUntilOver},
			{Text: "if the bucket was deleted too, it has to be restored before the object", ShownWhen: NoteUntilOver},
			{Text: "if the project is deleted too, the time can be shorter", ShownWhen: NoteUntilOver},
		},
		Tried: Tried{State: NotOnARealAccount},
	}}
	return rule
}
