package rules

func awsSQSPurgeQueue() Rule {
	gone := []Evidence{onDecember27(
		"https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_PurgeQueue.html",
		"When you use the PurgeQueue action, you can't retrieve any messages deleted from a queue.",
	)}
	return Rule{
		CommandName: "aws sqs purge-queue",
		VendorTool:  "aws",
		VendorName:  "AWS",
		ActsOnline:  Yes,
		Options: awsOptions(Option{
			Name: "--queue-url", Spellings: []string{"--queue-url"}, Position: AfterCommand,
			TakesValue: Yes, Effect: NamesThing, SelectsPlace: No,
		}),
		Things: ThingSource{
			Kind: "queue", TakenFrom: TakenFromOptionValue, OptionName: "--queue-url", Min: 1, Max: 1,
			Patterns: []string{"https://<queue...>"},
		},
		SupportsDoubleDash: No,
		JoinsShortOptions:  No,
		WorseOption:        None,
		Outcomes: []Outcome{{
			CaseName: "one queue",
			WayBack:  Documented,
			Claims: []Claim{
				{Kind: WayBackClaim, SourceHeading: "it cannot be undone", AppliesWhen: Always, Evidence: gone},
				{
					Kind: Loss, Wording: "every message in the queue",
					SourceHeading: "it cannot be undone", AppliesWhen: Always, Evidence: gone,
				},
			},
		}},
	}
}
