package rules

func awsS3Rm() Rule {
	const guide = "https://docs.aws.amazon.com/AmazonS3/latest/userguide/"
	bucket := Placeholder{Name: "<bucket>", FilledFrom: ThingPart, Source: "bucket"}
	key := Placeholder{Name: "<key>", FilledFrom: ThingPart, Source: "key"}
	return Rule{
		CommandName: "aws s3 rm",
		VendorTool:  "aws",
		VendorName:  "AWS",
		ActsOnline:  Yes,
		Options:     awsOptions(harmlessSwitch("--quiet"), harmlessSwitch("--only-show-errors")),
		Things: ThingSource{
			Kind: "S3 object", TakenFrom: Words, Min: 1, Max: 1, Patterns: []string{"s3://<bucket>/<key...>"},
		},
		SupportsDoubleDash: No,
		JoinsShortOptions:  No,
		WorseOption:        Exists, // --recursive deletes more than the one object
		Outcomes: []Outcome{{
			CaseName: "one object",
			WayBack:  OnlyIf,
			Claims: []Claim{
				{
					Kind: SetupCondition, Wording: "versioning was on for the bucket",
					SourceHeading: "it can be undone if versioning was on", AppliesWhen: Always,
					Evidence: []Evidence{
						onDecember30(guide+"DeletingObjectVersions.html", "When versioning is enabled, a simple DELETE cannot permanently delete an object."),
					},
				},
				{
					Kind: WayBackClaim, SourceHeading: "the undo", AppliesWhen: Always,
					Evidence: []Evidence{
						onDecember30(guide+"ManagingDelMarkers.html", "To undelete the object, you must delete this delete marker."),
					},
				},
				{
					Kind: WayBackClaim, SourceHeading: "a bucket with MFA delete", AppliesWhen: Always,
					Evidence: []Evidence{
						onDecember30(awsCommandReference+"s3api/delete-object.html", "Required to permanently delete a versioned object if versioning is configured with MFA delete enabled."),
						onDecember30(awsCommandReference+"s3api/get-bucket-versioning.html", "Specifies whether MFA delete is enabled in the bucket versioning configuration."),
					},
				},
				{
					Kind: Loss, Wording: "the file, if versioning was off",
					SourceHeading: "lost if versioning was off", AppliesWhen: IfConditionFails,
					Evidence: []Evidence{
						onDecember30(guide+"DeletingObjects.html", "If your bucket is unversioned, you can specify the object's key in the Delete API operations and Amazon S3 will permanently delete the object."),
					},
				},
				{
					Kind: Loss, Wording: `the latest content, if versioning was suspended and that content had the version ID "null"`,
					SourceHeading: "lost if versioning was suspended", AppliesWhen: IfConditionFails,
					Evidence: []Evidence{
						onDecember30(guide+"DeletingObjectsfromVersioningSuspendedBuckets.html", "you'll lose the content for the null version when a delete marker replaces it."),
					},
				},
				{
					Kind: EarlyEndCondition, Wording: "no lifecycle rule has deleted the old version yet",
					SourceHeading: "a lifecycle rule can end it early", AppliesWhen: Always,
					Evidence: []Evidence{
						onDecember30(guide+"intro-lifecycle-rules.html", "Use this action to direct Amazon S3 to permanently delete noncurrent versions of objects."),
						onDecember30("https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetBucketLifecycleConfiguration.html", "The lifecycle configuration does not exist."),
					},
				},
			},
			UndoSteps: []UndoStep{{Command: &CommandTemplate{
				Text: "aws s3api delete-object --bucket <bucket> --key <key> --version-id <delete-marker-version>",
				Placeholders: []Placeholder{
					bucket, key, {Name: "<delete-marker-version>", FilledFrom: Person},
				},
				IsReadOnly:      No,
				CommandEvidence: onDecember30(awsCommandReference+"s3api/delete-object.html", "delete-object --bucket <value> --key <value>"),
			}}},
			Checks: []Check{
				{
					Text: `is the status "Enabled"?`, Moment: BeforeRun,
					Command: readingS3("get-bucket-versioning", "Returns the versioning state of a bucket.", "", bucket),
				},
				{
					Text: `is the version you want under "Versions"? a delete marker alone is not enough`, Moment: AfterRun,
					Command: readingS3("list-object-versions", "Returns metadata about all versions of the objects in a bucket.", " --prefix <key>", bucket, key),
				},
			},
			Notes: []Note{{
				Text:      `a lifecycle rule can delete old versions for good. This shows the rules. The error "NoSuchLifecycleConfiguration" means there are none:`,
				Command:   readingS3("get-bucket-lifecycle-configuration", "Returns the lifecycle configuration information set on the bucket.", "", bucket),
				ShownWhen: NoteAlways,
			}, {
				Text:      `if MFA delete is on for the bucket, the undo also needs "--mfa". "MFADelete" in the check before the run shows it`,
				ShownWhen: NoteAlways,
			}},
			Tried: Tried{State: NotOnARealAccount},
		}},
	}
}

// readingS3 makes a command of aws s3api that only reads.
func readingS3(name, outputQuote, more string, placeholders ...Placeholder) *CommandTemplate {
	page := awsCommandReference + "s3api/" + name + ".html"
	output := onDecember30(page, outputQuote)
	return &CommandTemplate{
		Text:            "aws s3api " + name + " --bucket <bucket>" + more,
		Placeholders:    placeholders,
		IsReadOnly:      Yes,
		CommandEvidence: onDecember30(page, name+" --bucket <value>"),
		OutputEvidence:  &output,
	}
}
