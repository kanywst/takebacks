package rules

import (
	"fmt"
	"slices"
	"strings"
)

// Problems lists everything that keeps the rules from being complete. It is
// empty when every rule can ship. The tests call it, the program does not.
//
// It has no clock, so that a date in the future is found by a test of its own.
func (c Catalogue) Problems() []error {
	var problems []error
	seen := map[string]bool{}
	for _, rule := range c.rules {
		check := checker{rule: rule}
		check.wholeRule()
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
	c.require(r.ActsOnline != yesNoNotSet, "whether it acts online is not set")
	c.require(r.SupportsDoubleDash != yesNoNotSet, "whether it supports the double dash is not set")
	c.require(r.JoinsShortOptions != yesNoNotSet, "whether it joins short options is not set")
	c.require(r.WorseOption != worseOptionNotSet, "whether there is a worse option is not set")
	c.require(len(r.Outcomes) > 0, "it has no outcome")
	c.options()
	c.things()
	c.outcomes()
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
	if s.TakenFrom != TakenFromOptionValue {
		c.require(s.OptionName == "", "the option %s is named, but the things do not come from one", s.OptionName)
		return
	}
	option, known := c.rule.Option(s.OptionName)
	c.require(known, "the option %q does not exist", s.OptionName)
	c.require(!known || option.Effect == NamesThing && option.TakesValue == Yes, "the option %s does not name a thing", s.OptionName)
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
	if o.DefaultValue != "" {
		c.require(o.TakesValue == Yes && a.Accepts(o.DefaultValue), "the default %q is not a value it accepts", o.DefaultValue)
	}
}
