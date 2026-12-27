package rules

const (
	microsoftDocs = "https://learn.microsoft.com/en-us/"
	azReference   = microsoftDocs + "cli/azure/"
)

// azRule gives a rule for an az command in which --name names one thing. Other
// spellings of --name can be given.
func azRule(command, kind, pattern string, spellings []string, own ...Option) Rule {
	naming := Option{
		Name: "--name", Spellings: append([]string{"--name", "-n"}, spellings...), Position: AfterCommand,
		TakesValue: Yes, Effect: NamesThing, SelectsPlace: No,
	}
	return Rule{
		CommandName: command,
		VendorTool:  "az",
		VendorName:  "Azure",
		ActsOnline:  Yes,
		Options: append(
			append(append([]Option{naming}, own...), carriedPlace("--subscription")),
			harmlessAzOptions()...,
		),
		Things: ThingSource{
			Kind: kind, TakenFrom: TakenFromOptionValue, OptionName: "--name", Min: 1, Max: 1, Patterns: []string{pattern},
		},
		SupportsDoubleDash: No,
		JoinsShortOptions:  No,
		WorseOption:        None,
	}
}

func harmlessAzOptions() []Option {
	return []Option{
		harmlessValue("--output", "-o"),
		harmlessValue("--query"),
		harmlessValue("--change-reference"),
		harmlessSwitch("--debug"),
		harmlessSwitch("--verbose"),
		harmlessSwitch("--only-show-errors"),
		harmlessSwitch("--acquire-policy-token"),
	}
}
