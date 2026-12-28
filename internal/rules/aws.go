package rules

import (
	"strings"
	"time"
)

const (
	awsDocs             = "https://docs.aws.amazon.com/"
	awsCommandReference = awsDocs + "cli/latest/reference/"
)

// awsRule gives a rule for an aws command in which the option names one thing.
func awsRule(command, kind, option, pattern string, own ...Option) Rule {
	naming := Option{
		Name: option, Spellings: []string{option}, Position: AfterCommand,
		TakesValue: Yes, Effect: NamesThing, SelectsPlace: No,
	}
	return Rule{
		CommandName: command,
		VendorTool:  "aws",
		VendorName:  "AWS",
		ActsOnline:  Yes,
		Options:     awsOptions(append([]Option{naming}, own...)...),
		Things: ThingSource{
			Kind: kind, TakenFrom: TakenFromOptionValue, OptionName: option, Min: 1, Max: 1, Patterns: []string{pattern},
		},
		SupportsDoubleDash: No,
		JoinsShortOptions:  No,
		WorseOption:        None,
	}
}

// awsWindow is an option for a waiting period of 7 to 30 days, which is 30 without
// it.
func awsWindow(name string) Option {
	return Option{
		Name: name, Spellings: []string{name}, Position: AfterCommand,
		TakesValue: Yes, Allowed: Allowed{Min: 7, Max: 30, Unit: 24 * time.Hour}, DefaultValue: "30",
		Effect: SetsPeriod, SelectsPlace: No,
	}
}

// awsPage gives the page of the reference for a command such as "aws rds
// describe-db-instances", whatever comes after it.
func awsPage(command string) string {
	words := strings.Fields(command)
	return awsCommandReference + words[1] + "/" + words[2] + ".html"
}

// readingAWS makes an aws command that only reads, with the quotes for its usage
// and its output from its own page.
func readingAWS(text, usage, output string, placeholders ...Placeholder) *CommandTemplate {
	page := awsPage(text)
	return readingWith(text, onDecember29(page, usage), onDecember29(page, output), placeholders...)
}

// changingAWS makes an undo step from an aws command, with the quote for its
// usage from its own page.
func changingAWS(text, usage string, placeholders ...Placeholder) UndoStep {
	return UndoStep{Command: &CommandTemplate{
		Text: text, Placeholders: placeholders, IsReadOnly: No, CommandEvidence: onDecember29(awsPage(text), usage),
	}}
}

// wholeName is a place for the thing as it was typed.
func wholeName(placeholder string) Placeholder {
	return Placeholder{Name: placeholder, FilledFrom: ThingPart, Source: WholeThing}
}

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

// harmlessValue is an option with a value that changes nothing.
func harmlessValue(spellings ...string) Option {
	option := harmlessSwitch(spellings...)
	option.TakesValue = Yes
	return option
}

// carriedPlace is an option that selects the place, for every command that is
// shown as well.
func carriedPlace(spellings ...string) Option {
	option := harmlessValue(spellings...)
	option.SelectsPlace, option.CarriedOver = Yes, Yes
	return option
}

// harmlessSwitch is an option without a value that changes nothing.
func harmlessSwitch(spellings ...string) Option {
	return Option{
		Name: spellings[0], Spellings: spellings, Position: AfterCommand,
		TakesValue: No, Effect: Nothing, SelectsPlace: No,
	}
}
