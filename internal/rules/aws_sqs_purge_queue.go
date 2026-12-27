package rules

func awsSQSPurgeQueue() Rule {
	gone := []Evidence{onDecember27(
		"https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_PurgeQueue.html",
		"When you use the PurgeQueue action, you can't retrieve any messages deleted from a queue.",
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
		},
	}}
	return rule
}
