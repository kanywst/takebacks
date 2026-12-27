package rules

const awsCommandReference = "https://docs.aws.amazon.com/cli/latest/reference/"

// awsOptions gives the options that every aws command takes, after those of the
// command itself. They may stand before the subcommand as well.
func awsOptions(own ...Option) []Option {
	everywhere := []Option{
		{
			Name: "--region", Spellings: []string{"--region"},
			TakesValue: Yes, Effect: Nothing, SelectsPlace: Yes, CarriedOver: Yes,
		},
		{
			Name: "--profile", Spellings: []string{"--profile"},
			TakesValue: Yes, Effect: Nothing, SelectsPlace: Yes, CarriedOver: Yes,
		},
		{
			Name: "--endpoint-url", Spellings: []string{"--endpoint-url"},
			TakesValue: Yes, Effect: Nothing, SelectsPlace: Yes, CarriedOver: No,
		},
		{
			Name: "--output", Spellings: []string{"--output"},
			TakesValue: Yes, Effect: Nothing, SelectsPlace: No,
		},
		{
			Name: "--color", Spellings: []string{"--color"},
			TakesValue: Yes, Effect: Nothing, SelectsPlace: No,
		},
		harmlessSwitch("--debug"),
		harmlessSwitch("--no-cli-pager"),
	}
	for i := range everywhere {
		everywhere[i].Position = Anywhere
	}
	return append(own, everywhere...)
}

// harmlessSwitch is an option without a value that changes nothing.
func harmlessSwitch(spellings ...string) Option {
	return Option{
		Name: spellings[0], Spellings: spellings, Position: AfterCommand,
		TakesValue: No, Effect: Nothing, SelectsPlace: No,
	}
}
