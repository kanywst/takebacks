package rules

import (
	"slices"
	"time"
)

func awsKMSScheduleKeyDeletion() Rule {
	const (
		schedule = "https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html"
		cancel   = "https://docs.aws.amazon.com/kms/latest/APIReference/API_CancelKeyDeletion.html"
		deleting = "https://docs.aws.amazon.com/kms/latest/developerguide/deleting-keys.html"
		window   = "--pending-window-in-days"
	)
	key := wholeName("<key>")
	anyOther := Outcome{
		CaseName: "any other key",
		WayBack:  Full,
		Claims: []Claim{
			{
				Kind: WayBackClaim, SourceHeading: "it can be undone", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember29(schedule, "Before the waiting period ends, you can use CancelKeyDeletion to cancel the deletion of the KMS key."),
				},
			},
			{
				Kind: PeriodClaim, SourceHeading: "the period", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember29(schedule, "you can specify a waiting period of 7-30 days."),
					onDecember29(schedule, "If you do not include a value, it defaults to 30."),
				},
			},
			{
				Kind: PeriodClaim, SourceHeading: "the deletion can come later", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember29(deleting, "the actual waiting period might be up to 24 hours longer than the one you scheduled."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the key has to be enabled again", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember29(cancel, "When this operation succeeds, the key state of the KMS key is Disabled."),
					onDecember29(cancel, "To enable the KMS key, use EnableKey."),
				},
			},
			{
				Kind: Loss, Wording: "the key, and any data that only this key can decrypt",
				SourceHeading: "what is lost when the time is over", AppliesWhen: WhenOver,
				Evidence: []Evidence{
					onDecember29(schedule, "After the waiting period ends, AWS KMS deletes the KMS key."),
					onDecember29(schedule, "When a KMS key is deleted, all data that was encrypted under the KMS key is unrecoverable."),
					onDecember29(schedule, "The only exception is a multi-Region replica key, or an asymmetric or HMAC KMS key with imported key material."),
				},
			},
		},
		Period: &Period{OptionName: window, MayEndLater: 24 * time.Hour},
		UndoSteps: []UndoStep{
			changingAWS("aws kms cancel-key-deletion --key-id <key>", "cancel-key-deletion --key-id <value>", key),
			changingAWS("aws kms enable-key --key-id <key>", "enable-key --key-id <value>", key),
		},
		Notes: []Note{
			{Text: "until both steps are done, anything that uses the key fails", ShownWhen: NoteUntilOver},
			{
				Text: `AWS can take up to 24 hours longer to delete the key. "DeletionDate" in this is the real time:`, ShownWhen: NoteUntilOver,
				Command: readingAWS(
					"aws kms describe-key --key-id <key>", "describe-key --key-id <value>",
					"The date and time after which KMS deletes this KMS key.", key,
				),
			},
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
	multiRegion.Period = &Period{OptionName: window, MayStartLater: true, MayEndLater: 24 * time.Hour}
	multiRegion.Claims = slices.Insert(slices.Clone(anyOther.Claims), 2, Claim{
		Kind: PeriodClaim, SourceHeading: "the period may start later", AppliesWhen: Always,
		Evidence: []Evidence{
			onDecember29(schedule, "If the KMS key is a multi-Region primary key with replica keys, the waiting period begins when the last of its replica keys is deleted."),
			onDecember29(awsCommandReference+"kms/describe-key.html", "its key state is PendingReplicaDeletion and the length of its waiting period is displayed in the PendingDeletionWindowInDays field."),
		},
	})
	multiRegion.Notes = append(slices.Clone(anyOther.Notes), Note{
		Text:      `a multi-Region primary key may have more time: its waiting period starts when its last replica key is deleted. "DeletionDate" is missing until then`,
		ShownWhen: NoteAlways,
	})

	rule := awsRule("aws kms schedule-key-deletion", "key", "--key-id", "<key-id>", awsWindow(window))
	rule.Things.Patterns = []string{"arn:<partition>:kms:<region>:<account>:key/<key-id>", "<key-id>"}
	rule.WorseOption = ShorterPeriod
	rule.Outcomes = []Outcome{multiRegion, anyOther}
	return rule
}
