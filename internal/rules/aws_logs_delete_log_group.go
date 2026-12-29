package rules

func awsLogsDeleteLogGroup() Rule {
	const (
		interfaces = awsDocs + "AmazonCloudWatchLogs/latest/APIReference/"
		guide      = awsDocs + "AmazonCloudWatch/latest/logs/"
		deleting   = interfaces + "API_DeleteLogGroup.html"
	)
	deletes := []Evidence{
		onDecember30(deleting, "Deletes the specified log group and permanently deletes all the archived log events associated with the log group."),
	}

	rule := awsRule("aws logs delete-log-group", "log group", "--log-group-name", "<log-group...>")
	rule.Outcomes = []Outcome{{
		CaseName: "one log group",
		WayBack:  NotMentioned,
		Claims: []Claim{
			{Kind: WayBackClaim, SourceHeading: "what the command does", AppliesWhen: Always, Evidence: deletes},
			{
				Kind: Loss, Wording: "the log group and all its log events",
				SourceHeading: "what is lost", AppliesWhen: Always, Evidence: deletes,
			},
			{
				Kind: WayBackClaim, SourceHeading: "old log events", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember30(interfaces+"API_PutLogEvents.html", "Events older than 14 days or preceding the log group's retention period are rejected while processing remaining valid events."),
				},
			},
		},
		Notes: []Note{{
			Text:      "a new log group does not take events that are older than 14 days, so even a copy cannot be put back in full",
			ShownWhen: NoteAlways,
		}},
		PagesRead: []PageRead{
			{Page: awsCommandReference + "logs/delete-log-group.html", ReadOn: december27()},
			{Page: deleting, ReadOn: december27()},
			{Page: guide + "Working-with-log-groups-and-streams.html", ReadOn: december27()},
			{Page: guide + "protecting-log-groups-from-deletion.html", ReadOn: december27()},
		},
	}}
	return rule
}
