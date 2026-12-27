package rules

const terraformManual = "https://developer.hashicorp.com/terraform/cli/"

// terraformOptions gives the options that both rules for terraform know, after
// those of the command itself.
func terraformOptions(own ...Option) []Option {
	return append(
		own,
		Option{ // written with = only, so it is not carried over
			Name: "-chdir", Spellings: []string{"-chdir"}, Position: BeforeSubcommand, TakesValue: Yes, Effect: Nothing,
			SelectsPlace: Yes, CarriedOver: No,
		},
		harmlessValue("-var"),
		harmlessValue("-var-file"),
		trueOrFalse("-lock"),
		harmlessValue("-lock-timeout"),
	)
}

func trueOrFalse(name string) Option {
	option := harmlessValue(name)
	option.Allowed = Allowed{Words: []string{"true", "false"}}
	return option
}
