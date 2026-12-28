package rules

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// Problems lists everything that keeps the rules from being complete. It is
// empty when every rule can ship. The tests call it, the program does not.
//
// It has no clock, so that a date in the future is found by a test of its own.
func (c Catalogue) Problems() []error {
	var problems []error
	seen := map[string]bool{}
	options := map[string]Option{} // by the tool and the spelling
	for _, rule := range c.rules {
		check := checker{rule: rule}
		check.wholeRule()
		check.agreesWith(options)
		check.oneWord(c)
		if seen[rule.CommandName] {
			check.report("the command name is used twice")
		}
		seen[rule.CommandName] = true
		problems = append(problems, check.problems...)
	}
	return problems
}

type checker struct {
	rule     Rule
	place    string // the part of the rule that is being checked
	problems []error
}

func (c *checker) report(format string, values ...any) {
	where := fmt.Sprintf("rule %q", c.rule.CommandName)
	if c.place != "" {
		where += ", " + c.place
	}
	c.problems = append(c.problems, fmt.Errorf("%s: %s", where, fmt.Sprintf(format, values...)))
}

func (c *checker) require(ok bool, format string, values ...any) {
	if !ok {
		c.report(format, values...)
	}
}

func (c *checker) wholeRule() {
	r := c.rule
	words := strings.Fields(r.CommandName)
	c.require(len(words) > 0 && strings.Join(words, " ") == r.CommandName, "the command name has to be words with one space between them")
	c.require(len(words) > 0 && r.VendorTool == words[0], "the vendor tool has to be the first word of the command name")
	c.require(r.VendorName != "", "the vendor name is missing")
	c.require(r.ActsOnline != yesNoNotSet, "whether it acts online is not set")
	c.require(r.SupportsDoubleDash != yesNoNotSet, "whether it supports the double dash is not set")
	c.require(r.JoinsShortOptions != yesNoNotSet, "whether it joins short options is not set")
	c.require(r.WorseOption != worseOptionNotSet, "whether there is a worse option is not set")
	setsPeriod := slices.ContainsFunc(r.Options, func(o Option) bool { return o.Effect == SetsPeriod })
	c.require(r.WorseOption != ShorterPeriod || setsPeriod, "a shorter period is the worst option, but no option sets one")
	c.require(len(r.Outcomes) > 0, "it has no outcome")
	c.require(r.MostCases() <= mostCases, "it has %d cases, and %d is the most", r.MostCases(), mostCases)
	c.options()
	c.things()
	c.outcomes()
}

// agreesWith compares the options with those of the rules before, and adds them.
// An option before the subcommand is read before anybody knows which rule it is.
func (c *checker) agreesWith(known map[string]Option) {
	c.place = ""
	for _, o := range c.rule.Options {
		for _, spelling := range o.Spellings {
			key := c.rule.VendorTool + " " + spelling
			other, twice := known[key]
			c.require(!twice || other.Position == o.Position && other.TakesValue == o.TakesValue,
				"the rules of %s do not agree on the option %s", c.rule.VendorTool, spelling)
			known[key] = o
		}
	}
}

// oneWord checks a command without a subcommand. Every word after the tool belongs
// to it, so another rule of the tool could never be told apart from it.
func (c *checker) oneWord(all Catalogue) {
	if !c.rule.IsOneWord() {
		return
	}
	c.place = ""
	c.require(len(all.ForTool(c.rule.VendorTool)) == 1, "the command is the tool alone, so %s may have no other rule", c.rule.VendorTool)
	for _, o := range c.rule.Options {
		c.require(o.Position != BeforeSubcommand, "the option %s stands only before the subcommand, and there is none", o.Name)
	}
}

func (c *checker) things() {
	c.place = "things"
	s := c.rule.Things
	c.require(s.Kind != "", "the kind is missing")
	c.require(s.TakenFrom != takenFromNotSet, "where they are taken from is not set")
	c.require(s.Min >= 0, "the smallest number is below zero")
	c.require(s.Max == 0 || s.Max >= s.Min, "the largest number is below the smallest one")
	c.require(len(s.Patterns) > 0, "there is no pattern")
	for _, pattern := range s.Patterns {
		if _, err := PatternPieces(pattern); err != nil {
			c.report("the pattern %q is wrong: %v", pattern, err)
		}
	}
	c.signs()
	c.firstWord()
	if s.TakenFrom != TakenFromOptionValue {
		c.require(s.OptionName == "", "the option %s is named, but the things do not come from one", s.OptionName)
		return
	}
	option, known := c.rule.Option(s.OptionName)
	c.require(known, "the option %q does not exist", s.OptionName)
	c.require(!known || option.Effect == NamesThing && option.TakesValue == Yes, "the option %s does not name a thing", s.OptionName)
}

// signs refuses what a normal name can have. Such a sign would take away the
// answer for all of these names.
func (c *checker) signs() {
	signs := c.rule.Things.SignsNotCovered
	for i, sign := range signs {
		c.require(!strings.ContainsRune(signs[:i], sign), "the sign %q is there twice", string(sign))
		inNames := unicode.IsLetter(sign) || unicode.IsDigit(sign) || unicode.IsSpace(sign) || strings.ContainsRune("/<>", sign)
		c.require(!inNames, "%q cannot be a sign that is not covered", string(sign))
		for _, pattern := range c.rule.Things.Patterns {
			c.require(!hasInFixedText(pattern, sign), "the sign %q stands in the pattern %q", string(sign), pattern)
		}
	}
}

func hasInFixedText(pattern string, sign rune) bool {
	pieces, _ := PatternPieces(pattern) // a wrong pattern is reported on its own
	return slices.ContainsFunc(pieces, func(piece string) bool {
		_, isPart := PartName(piece)
		return !isPart && strings.ContainsRune(piece, sign)
	})
}

func (c *checker) firstWord() {
	place := c.rule.Things.FirstWord
	if place == "" {
		return
	}
	name := strings.TrimSuffix(strings.TrimPrefix(place, "<"), ">")
	c.require(place == "<"+name+">" && isPlaceholderName(name), "the first word %q is no placeholder", place)
	c.require(c.rule.Things.TakenFrom == Words, "it has a first word, but the names do not come from words")
	for _, pattern := range c.rule.Things.Patterns {
		pieces, _ := PatternPieces(pattern) // a wrong pattern is reported on its own
		isPart := slices.ContainsFunc(pieces, func(piece string) bool { part, ok := PartName(piece); return ok && part == name })
		c.require(!isPart, "the first word %s is a part of a pattern too", place)
	}
	// The value of an option that can add words could become the first word without
	// anybody seeing it. With a worse option, such a value is refused.
	c.require(c.rule.WorseOption == Exists || c.rule.WorseOption == NotKnown, "it has a first word, so it needs a worse option, or one that is not known")
}

func (c *checker) options() {
	names, spellings := map[string]bool{}, map[string]bool{}
	for _, o := range c.rule.Options {
		c.place = fmt.Sprintf("option %q", o.Name)
		c.require(o.Name != "", "the name is missing")
		c.require(!names[o.Name], "the name %s is used twice", o.Name)
		names[o.Name] = true
		c.require(slices.Contains(o.Spellings, o.Name), "the name has to be a spelling of the option")
		for _, spelling := range o.Spellings {
			c.require(isOptionWord(spelling), "the spelling %q cannot be an option", spelling)
			c.require(!spellings[spelling], "the spelling %s is used twice", spelling)
			spellings[spelling] = true
		}
		c.require(o.Position != positionNotSet, "the position is not set")
		c.require(o.TakesValue != yesNoNotSet, "whether it takes a value is not set")
		c.require(o.Effect != effectNotSet, "the effect is not set")
		c.require(o.SelectsPlace != yesNoNotSet, "whether it selects the place is not set")
		c.require((o.SelectsPlace == Yes) == (o.CarriedOver != yesNoNotSet), "whether it is carried over has to be set exactly when it selects the place")
		c.require(o.Effect != NamesThing || c.rule.Things.OptionName == o.Name, "it names the thing, but the things come from somewhere else")
		c.values(o)
	}
}

func isOptionWord(text string) bool {
	return len(text) > 1 && text[0] == '-' && text != "--" && !strings.ContainsAny(text, "= ")
}

func (c *checker) values(o Option) {
	a := o.Allowed
	hasRange := a.hasRange()
	c.require(o.TakesValue == Yes || len(a.Words) == 0 && !hasRange, "it has allowed values, but takes none")
	c.require(len(a.Words) == 0 || !hasRange, "the allowed values are words and a range")
	c.require(!hasRange || 0 <= a.Min && a.Min <= a.Max && a.Unit >= 0, "the range of allowed values is wrong")
	c.require(o.Effect != SetsPeriod || a.Min > 0, "the shortest period it can set has to be above zero")
	if o.DefaultValue != "" {
		c.require(o.TakesValue == Yes && a.Accepts(o.DefaultValue), "the default %q is not a value it accepts", o.DefaultValue)
	}
	needsName := o.CarriedOver == Yes && !strings.HasPrefix(o.Name, "--")
	c.require(!needsName || o.ValueName != "", "it is carried over, so it needs a value name")
	c.require(o.ValueName == "" || isPlaceholderName(o.ValueName), "the value name %q cannot be a placeholder", o.ValueName)
}
