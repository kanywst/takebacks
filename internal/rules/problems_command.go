package rules

import (
	"slices"
	"strings"
)

// readingCommand checks a command of a check or a note.
func (c *checker) readingCommand(o Outcome, t *CommandTemplate) {
	if t == nil {
		return
	}
	c.require(t.IsReadOnly == Yes, "the command %q has to only read", t.Text)
	c.require(t.OutputEvidence != nil, "the command %q has no quote about its output", t.Text)
	c.command(o, *t)
}

func (c *checker) command(o Outcome, t CommandTemplate) {
	c.require(t.Text != "", "a command has no text")
	carriesOver := slices.ContainsFunc(c.rule.Options, func(x Option) bool { return x.CarriedOver == Yes })
	c.require(!carriesOver || strings.HasPrefix(t.Text, c.rule.VendorTool+" "),
		"the command %q has to start with the same tool, because an option is carried over to it", t.Text)
	c.require(t.IsReadOnly != yesNoNotSet, "whether the command %q only reads is not set", t.Text)
	c.evidence(t.CommandEvidence)
	if t.OutputEvidence != nil {
		c.evidence(*t.OutputEvidence)
	}
	inText := c.placeholdersIn(t.Text)
	var listed []string
	for _, p := range t.Placeholders {
		c.require(!slices.Contains(listed, p.Name), "the placeholder %s is listed twice", p.Name)
		c.require(slices.Contains(inText, p.Name), "the placeholder %q is not in the command %q", p.Name, t.Text)
		listed = append(listed, p.Name)
		c.source(o, p)
	}
	for _, name := range inText {
		c.require(slices.Contains(listed, name), "the placeholder %s is in the command, but not listed", name)
	}
}

// placeholdersIn gives the placeholders of a command and reports every other
// word that a shell could read differently.
func (c *checker) placeholdersIn(text string) []string {
	var found []string
	for _, word := range strings.Split(text, " ") {
		if isOptionWithValue(word) {
			continue
		}
		rest := word
		for {
			before, after, open := strings.Cut(rest, "<")
			c.require(isPlainText(before) && (open || word != ""), "the command %q has the word %q, which is not plain", text, word)
			if !open {
				break
			}
			name, next, closed := strings.Cut(after, ">")
			if !closed || !isPlaceholderName(name) {
				c.report("the command %q has the word %q, which is not plain", text, word)
				break
			}
			found = append(found, "<"+name+">")
			rest = next
		}
	}
	return found
}

// isOptionWithValue accepts --name=value, which some options need. Both sides are
// plain, so every shell reads it as one word.
func isOptionWithValue(word string) bool {
	name, value, _ := strings.Cut(word, "=")
	name, isLong := strings.CutPrefix(name, "--")
	return isLong && name != "" && value != "" && isPlainText(name+value)
}

func isPlaceholderName(name string) bool {
	return name != "" && strings.Trim(name, "abcdefghijklmnopqrstuvwxyz-") == ""
}

func isPlainText(text string) bool {
	return !strings.ContainsFunc(text, func(r rune) bool {
		isLetter := 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z'
		return !isLetter && (r < '0' || r > '9') && !strings.ContainsRune("._-/:@", r)
	})
}

// source checks that there is always something to fill the placeholder with.
func (c *checker) source(o Outcome, p Placeholder) {
	switch p.FilledFrom {
	case ThingPart:
		c.require(p.Source == WholeThing || c.everyPatternHas(p.Source), "the placeholder %s takes the part %q, which not every pattern has", p.Name, p.Source)
		c.require(c.rule.Things.Min > 0 || o.needs(Test{Kind: ThingNamed}), "the placeholder %s takes a name, but the command may name nothing", p.Name)
	case FilledFromOptionValue:
		option, known := c.rule.Option(p.Source)
		always := option.DefaultValue != "" || o.needs(Test{Kind: OptionPresent, Option: p.Source})
		c.require(known && option.TakesValue == Yes && always, "the placeholder %s takes the value of %q, which may be missing", p.Name, p.Source)
	case Person:
		c.require(p.Source == "", "the placeholder %s is filled by the person, so it has no source", p.Name)
	case FirstWord:
		c.require(p.Name == c.rule.Things.FirstWord, "the placeholder %s is filled from the first word, which is %q in this rule", p.Name, c.rule.Things.FirstWord)
		c.require(p.Source == "", "the placeholder %s is filled from the first word, so it has no source", p.Name)
	default:
		c.report("what the placeholder %s is filled from is not set", p.Name)
	}
}

func (o Outcome) needs(test Test) bool {
	return slices.Contains(o.AppliesWhen, test)
}

func (c *checker) everyPatternHas(part string) bool {
	return !slices.ContainsFunc(c.rule.Things.Patterns, func(pattern string) bool {
		pieces, err := PatternPieces(pattern)
		return err != nil || !slices.ContainsFunc(pieces, func(piece string) bool {
			name, ok := PartName(piece)
			return ok && name == part
		})
	})
}
