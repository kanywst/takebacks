package demo

import "github.com/kanywst/takebacks/internal/rules"

// OneWord gives the rule of a command that is a tool without a subcommand. It
// stands alone, because a tool with such a rule has no other one.
func OneWord() rules.Catalogue {
	return rules.New(erase())
}

func erase() rules.Rule {
	r := rule("erase", rules.None,
		harmless("--recursive", "-r"),
		harmless("--force", "-f"),
		rules.Option{
			Name: "--shelf", Spellings: []string{"--shelf", "-s"}, Position: rules.AfterCommand,
			TakesValue: rules.Yes, Effect: rules.Nothing, SelectsPlace: rules.No,
		},
	)
	r.VendorTool = "erase"
	r.SupportsDoubleDash, r.JoinsShortOptions = rules.Yes, rules.Yes
	r.Things = rules.ThingSource{Kind: "path", TakenFrom: rules.Words, Min: 1, Patterns: []string{"<path...>"}}
	r.Outcomes = []rules.Outcome{
		lost("erased", nil, rules.OnlyAChance, "only a chance", "It might be possible to recover some of it."),
	}
	return r
}
