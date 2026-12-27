package rules

func awsSQSPurgeQueue() Rule {
	const page = awsDocs + "AWSSimpleQueueService/latest/APIReference/API_PurgeQueue.html"
	gone := []Evidence{onDecember27(
		page, "When you use the PurgeQueue action, you can't retrieve any messages deleted from a queue.",
	)}
	rule := awsRule("aws sqs purge-queue", "queue", "--queue-url", "https://<queue...>")
	rule.Outcomes = []Outcome{{
		CaseName: "one queue",
		WayBack:  Documented,
		Claims: []Claim{
			{Kind: WayBackClaim, SourceHeading: "it cannot be undone", AppliesWhen: Always, Evidence: gone},
			{
				Kind: Loss, Wording: "every message in the queue",
				SourceHeading: "it cannot be undone", AppliesWhen: Always, Evidence: gone,
			},
			{
				Kind: WayBackClaim, SourceHeading: "messages sent after it", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember28(page, "The message deletion process takes up to 60 seconds."),
					onDecember28(page, "Messages sent to the queue after you call PurgeQueue might be deleted while the queue is being purged."),
				},
			},
		},
		Notes: []Note{{Text: "messages that are sent in the 60 seconds after the run can be deleted too", ShownWhen: NoteAlways}},
	}}
	return rule
}
