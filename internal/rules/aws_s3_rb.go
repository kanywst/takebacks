package rules

func awsS3Rb() Rule {
	const (
		guide     = awsDocs + "AmazonS3/latest/userguide/delete-bucket.html"
		reference = awsCommandReference + "s3/rb.html"
	)
	bucket := func(lost string, evidence Evidence) Outcome {
		return Outcome{
			CaseName: "an empty bucket",
			WayBack:  Documented,
			Claims: []Claim{
				{
					Kind: WayBackClaim, SourceHeading: "it cannot be undone", AppliesWhen: Always,
					Evidence: []Evidence{onDecember27(guide, "If a bucket is deleted, it can't be restored by AWS.")},
				},
				{Kind: Loss, Wording: lost, SourceHeading: "what is lost", AppliesWhen: Always, Evidence: []Evidence{evidence}},
				{
					Kind: WayBackClaim, SourceHeading: "the name of the bucket", AppliesWhen: Always,
					Evidence: []Evidence{
						onDecember27(guide, "If you delete a bucket in the shared global namespace, be aware that another AWS account can use the same general purpose bucket name for a new bucket and can therefore potentially receive requests intended for the deleted bucket."),
						onDecember28(guide, "We recommend creating buckets in your account regional namespace for assurance that only your account can ever own these bucket names."),
					},
				},
			},
			Notes: []Note{{
				Text:      "unless the name of the bucket is in the namespace of your account, somebody else can take it, and then gets the requests that are still sent to it",
				ShownWhen: NoteAlways,
			}},
		}
	}

	empty := bucket("the bucket", onDecember27(reference, "Deletes an empty S3 bucket."))
	full := bucket("the bucket and every object in it", onDecember27(reference, "Deletes all objects in the bucket including the bucket itself."))
	full.CaseName = "a bucket and its objects"
	full.AppliesWhen = []Test{optionPresent("--force")}
	full.Claims = append(full.Claims, Claim{
		Kind: WayBackClaim, SourceHeading: "a bucket with versioning", AppliesWhen: Always,
		Evidence: []Evidence{
			onDecember27(guide, "If versioning is enabled, using the rb command with the --force parameter doesn't delete versioned objects, so the bucket deletion fails because the bucket isn't empty."),
		},
	})
	full.Notes = append(full.Notes, Note{
		Text:      "a bucket with versioning is not deleted, and its old versions stay. Its objects are then a case of their own",
		ShownWhen: NoteAlways,
	})

	return Rule{
		CommandName: "aws s3 rb",
		VendorTool:  "aws",
		VendorName:  "AWS",
		ActsOnline:  Yes,
		Options:     awsOptions(choosingSwitch("--force")),
		Things: ThingSource{
			Kind: "bucket", TakenFrom: Words, Min: 1, Max: 1, Patterns: []string{"s3://<bucket>"},
		},
		SupportsDoubleDash: No,
		JoinsShortOptions:  No,
		WorseOption:        Exists,
		Outcomes:           []Outcome{full, empty},
	}
}
