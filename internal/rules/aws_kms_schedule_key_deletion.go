package rules

import (
	"slices"
	"time"
)

func awsKMSScheduleKeyDeletion() Rule {
	const (
		schedule = "https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html"
		cancel   = "https://docs.aws.amazon.com/kms/latest/APIReference/API_CancelKeyDeletion.html"
		window   = "--pending-window-in-days"
	)
	key := []Placeholder{{Name: "<key>", FilledFrom: ThingPart, Source: WholeThing}}
	anyOther := Outcome{
		CaseName: "any other key",
		WayBack:  Full,
		Claims: []Claim{
			{
				Kind: WayBackClaim, SourceHeading: "it can be undone", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember27(schedule, "Before the waiting period ends, you can use CancelKeyDeletion to cancel the deletion of the KMS key."),
				},
			},
			{
				Kind: PeriodClaim, SourceHeading: "the period", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember27(schedule, "you can specify a waiting period of 7-30 days."),
					onDecember27(schedule, "If you do not include a value, it defaults to 30."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the key has to be enabled again", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember27(cancel, "When this operation succeeds, the key state of the KMS key is Disabled."),
					onDecember27(cancel, "To enable the KMS key, use EnableKey."),
				},
			},
			{
				Kind: Loss, Wording: "the key, and any data that only this key can decrypt",
				SourceHeading: "what is lost when the time is over", AppliesWhen: WhenOver,
				Evidence: []Evidence{
					onDecember27(schedule, "After the waiting period ends, AWS KMS deletes the KMS key."),
					onDecember27(schedule, "When a KMS key is deleted, all data that was encrypted under the KMS key is unrecoverable."),
					onDecember27(schedule, "The only exception is a multi-Region replica key, or an asymmetric or HMAC KMS key with imported key material."),
				},
			},
		},
		Period: &Period{OptionName: window},
		UndoSteps: []UndoStep{
			{Command: &CommandTemplate{
				Text: "aws kms cancel-key-deletion --key-id <key>", Placeholders: key, IsReadOnly: No,
				CommandEvidence: onDecember27(awsCommandReference+"kms/cancel-key-deletion.html", "cancel-key-deletion --key-id <value>"),
			}},
			{Command: &CommandTemplate{
				Text: "aws kms enable-key --key-id <key>", Placeholders: key, IsReadOnly: No,
				CommandEvidence: onDecember27(awsCommandReference+"kms/enable-key.html", "enable-key --key-id <value>"),
			}},
		},
		Notes: []Note{
			{Text: "until both steps are done, anything that uses the key fails", ShownWhen: NoteUntilOver},
			{
				Text:      "an asymmetric or HMAC key is an exception if you imported its key material and still have it: its data may still be usable",
				ShownWhen: NoteWhenOver,
			},
		},
		Tried: Tried{State: NotOnARealAccount},
	}

	// The undo is the same for such a key, but its time can start later than the
	// command. So nobody can say from the command alone that it is over.
	multiRegion := anyOther
	multiRegion.CaseName = "a multi-Region key"
	multiRegion.AppliesWhen = []Test{{Kind: ThingStartsWith, Value: "mrk-"}}
	multiRegion.Period = &Period{OptionName: window, MayStartLater: true}
	multiRegion.Claims = slices.Insert(slices.Clone(anyOther.Claims), 2, Claim{
		Kind: PeriodClaim, SourceHeading: "the period may start later", AppliesWhen: Always,
		Evidence: []Evidence{
			onDecember27(schedule, "If the KMS key is a multi-Region primary key with replica keys, the waiting period begins when the last of its replica keys is deleted."),
		},
	})
	multiRegion.Notes = append(slices.Clone(anyOther.Notes), Note{
		Text:      "a multi-Region primary key may have more time: its waiting period starts when its last replica key is deleted",
		ShownWhen: NoteAlways,
	})

	return Rule{
		CommandName: "aws kms schedule-key-deletion",
		VendorTool:  "aws",
		VendorName:  "AWS",
		ActsOnline:  Yes,
		Options: awsOptions(
			Option{
				Name: "--key-id", Spellings: []string{"--key-id"}, Position: AfterCommand,
				TakesValue: Yes, Effect: NamesThing, SelectsPlace: No,
			},
			Option{
				Name: window, Spellings: []string{window}, Position: AfterCommand,
				TakesValue: Yes, Allowed: Allowed{Min: 7, Max: 30, Unit: 24 * time.Hour}, DefaultValue: "30",
				Effect: SetsPeriod, SelectsPlace: No,
			},
		),
		Things: ThingSource{
			Kind: "key", TakenFrom: TakenFromOptionValue, OptionName: "--key-id", Min: 1, Max: 1,
			Patterns: []string{"arn:<partition>:kms:<region>:<account>:key/<key-id>", "<key-id>"},
		},
		SupportsDoubleDash: No,
		JoinsShortOptions:  No,
		WorseOption:        ShorterPeriod,
		Outcomes:           []Outcome{multiRegion, anyOther},
	}
}
