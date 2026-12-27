package rules

const (
	googleCloudDocs  = "https://docs.cloud.google.com/"
	gcloudReference  = googleCloudDocs + "sdk/gcloud/reference/"
	restoringProject = googleCloudDocs + "resource-manager/docs/delete-restore-projects"
)

// gcloudRule gives a rule for a gcloud command in which the first word names one
// thing.
//
// --flags-file is left out, because it can add any other option. So are the
// options that take a token.
func gcloudRule(command, kind string, patterns []string, own ...Option) Rule {
	return Rule{
		CommandName: command,
		VendorTool:  "gcloud",
		VendorName:  "Google Cloud",
		ActsOnline:  Yes,
		Options: append(
			own,
			carriedPlace("--account"),
			carriedPlace("--impersonate-service-account"),
			carriedPlace("--configuration"),
			carriedPlace("--project"),
			harmlessValue("--billing-project"),
			harmlessValue("--verbosity"),
			harmlessValue("--format"),
			harmlessValue("--flatten"),
			harmlessSwitch("--quiet", "-q"),
			harmlessSwitch("--log-http"),
			harmlessSwitch("--user-output-enabled"),
			harmlessSwitch("--no-user-output-enabled"),
		),
		Things:             ThingSource{Kind: kind, TakenFrom: Words, Min: 1, Max: 1, Patterns: patterns},
		SupportsDoubleDash: No,
		JoinsShortOptions:  No,
		WorseOption:        None,
	}
}
