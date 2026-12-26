package rules

const awsCommandReference = "https://docs.aws.amazon.com/cli/latest/reference/"

// awsOptions gives the options that every aws command takes, after those of the
// command itself.
func awsOptions(own ...Option) []Option {
	return append(own,
		Option{
			Name: "--region", Spellings: []string{"--region"}, Position: AfterCommand,
			TakesValue: Yes, Effect: Nothing, SelectsPlace: Yes, CarriedOver: Yes,
		},
		Option{
			Name: "--profile", Spellings: []string{"--profile"}, Position: AfterCommand,
			TakesValue: Yes, Effect: Nothing, SelectsPlace: Yes, CarriedOver: Yes,
		},
		Option{
			Name: "--endpoint-url", Spellings: []string{"--endpoint-url"}, Position: AfterCommand,
			TakesValue: Yes, Effect: Nothing, SelectsPlace: Yes, CarriedOver: No,
		},
		Option{
			Name: "--output", Spellings: []string{"--output"}, Position: AfterCommand,
			TakesValue: Yes, Effect: Nothing, SelectsPlace: No,
		},
		Option{
			Name: "--color", Spellings: []string{"--color"}, Position: AfterCommand,
			TakesValue: Yes, Effect: Nothing, SelectsPlace: No,
		},
		harmlessSwitch("--debug"),
		harmlessSwitch("--no-cli-pager"),
	)
}

// harmlessSwitch is an option without a value that changes nothing.
func harmlessSwitch(spellings ...string) Option {
	return Option{
		Name: spellings[0], Spellings: spellings, Position: AfterCommand,
		TakesValue: No, Effect: Nothing, SelectsPlace: No,
	}
}
