package rules

const (
	gitManual = "https://git-scm.com/docs/"
	proGit    = "https://git-scm.com/book/en/v2/"
)

// gitOptions gives the options that every git command takes before its
// subcommand, after those of the command itself. -c is not among them, because it
// can switch off what an undo needs.
func gitOptions(own ...Option) []Option {
	before := []Option{
		{
			Name: "-C", Spellings: []string{"-C"}, TakesValue: Yes, Effect: Nothing,
			SelectsPlace: Yes, CarriedOver: Yes, ValueName: "folder",
		},
		// The page shows these two only with =, so they are not carried over.
		{
			Name: "--git-dir", Spellings: []string{"--git-dir"}, TakesValue: Yes, Effect: Nothing,
			SelectsPlace: Yes, CarriedOver: No,
		},
		{
			Name: "--work-tree", Spellings: []string{"--work-tree"}, TakesValue: Yes, Effect: Nothing,
			SelectsPlace: Yes, CarriedOver: No,
		},
		harmlessSwitch("--no-pager", "-P"),
		harmlessSwitch("--paginate", "-p"),
		harmlessSwitch("--no-advice"),
		harmlessSwitch("--no-optional-locks"),
	}
	for i := range before {
		before[i].Position = BeforeSubcommand
	}
	return append(own, before...)
}

// choosingSwitch is an option without a value that decides which outcome applies.
func choosingSwitch(spellings ...string) Option {
	option := harmlessSwitch(spellings...)
	option.Effect = ChoosesOutcome
	return option
}

func optionPresent(name string) Test { return Test{Kind: OptionPresent, Option: name} }

// readingWith makes a command that only reads, with the quotes for its usage and
// its output.
func readingWith(text string, command, output Evidence, placeholders ...Placeholder) *CommandTemplate {
	return &CommandTemplate{
		Text: text, Placeholders: placeholders, IsReadOnly: Yes, CommandEvidence: command, OutputEvidence: &output,
	}
}

func gitReflog() *CommandTemplate {
	const page = gitManual + "git-reflog"
	return readingWith("git reflog",
		onDecember27(page, "git reflog [show] [<log-options>] [<ref>]"),
		onDecember27(page, `The "show" subcommand (which is also the default, in the absence of any subcommands) shows the log of the reference provided in the command-line (or HEAD, by default).`))
}

// gitSetting shows a setting. It prints nothing when the default holds.
func gitSetting(name string) *CommandTemplate {
	const page = gitManual + "git-config"
	return readingWith("git config --get "+name,
		onDecember27(page, "Replaced by git config get [--value=<pattern>] <name>."),
		onDecember27(page, "Emits the value of the specified key."))
}

func gitBranchUsage() Evidence {
	return onDecember27(gitManual+"git-branch", "[--recurse-submodules] <branch-name> [<start-point>]")
}
