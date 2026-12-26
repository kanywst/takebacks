package engine

import (
	"slices"
	"strings"

	"github.com/kanywst/takebacks/internal/plain"
	"github.com/kanywst/takebacks/internal/rules"
	"github.com/kanywst/takebacks/internal/shell"
)

// matched is a command in which every word is known to its rule.
type matched struct {
	rule   rules.Rule
	things []string
	parts  []string          // the named parts of the thing
	values map[string]string // the options that were given, by name
	// names has what may be copied into a command: the parts of the thing by
	// their name, the whole thing as rules.WholeThing, and values by their option.
	names  map[string]plain.Name
	places string // the options that select the place, as " --name value"
}

// refusal says why the words fit no rule.
type refusal struct {
	reason       Reason
	part, before string
}

type matcher struct {
	matched
	words      []shell.Word
	next       int  // the word to look at
	onlyThings bool // after --
}

// match goes through the words from the left and stops at the first problem.
func match(words []shell.Word, c rules.Catalogue) (matched, *refusal) {
	m := matcher{words: words}
	m.values, m.names = map[string]string{}, map[string]plain.Name{}
	problem := m.skipSudo()
	if problem == nil {
		problem = m.findRule(c)
	}
	if problem == nil {
		problem = m.restOfWords()
	}
	if problem == nil {
		problem = m.missing()
	}
	return m.matched, problem
}

func (m *matcher) skipSudo() *refusal {
	if first, _ := m.words[0].Literal(); first != "sudo" || len(m.words) == 1 {
		return nil
	}
	m.next = 1
	word := m.words[1]
	if len(word.Parts) > 0 && word.Parts[0].Kind == shell.PlainText {
		if name := shell.AssignedName(word.Parts[0].Text); name != "" {
			return &refusal{reason: AssignmentBefore, part: name}
		}
	}
	switch value, _ := word.Literal(); {
	case value == "sudo":
		return &refusal{reason: SudoTwice, part: value}
	case strings.HasPrefix(value, "-"):
		return &refusal{reason: SudoOption, part: value}
	}
	return nil
}

func (m *matcher) findRule(c rules.Catalogue) *refusal {
	word := m.words[m.next]
	tool, literal := word.Literal()
	switch {
	case slices.ContainsFunc(word.Parts, func(p shell.WordPart) bool { return p.Kind == shell.Variable || p.Kind == shell.List }):
		return &refusal{reason: CommandInVariable, part: word.Typed}
	case !literal:
		return notYet(word)
	case strings.Contains(tool, "/"):
		return &refusal{reason: OtherProgram, part: tool}
	}
	candidates := c.ForTool(tool)
	words := m.words[m.next:]
	if len(candidates) > 0 && len(words) > 1 {
		if value, ok := words[1].Literal(); !ok || strings.HasPrefix(value, "-") {
			return notYet(words[1])
		}
	}
	longest := 2 // the words that are named when there is no rule
	found := 0   // the words in the longest name that fits
	for _, rule := range candidates {
		name := strings.Fields(rule.CommandName)
		longest = max(longest, len(name))
		fits, unclear := startsWithName(words, name)
		if unclear != nil {
			return notYet(*unclear)
		}
		if fits && len(name) > found {
			found, m.rule = len(name), rule
		}
	}
	if found == 0 {
		return &refusal{reason: NoRule, part: nameOf(words, longest)}
	}
	if m.next > 0 && m.rule.ActsOnline != rules.No {
		return &refusal{reason: SudoOtherAccount, part: "sudo"}
	}
	m.next += found
	return nil
}

// startsWithName compares word by word. It gives the word that it cannot compare
// when all words before it fit.
func startsWithName(words []shell.Word, name []string) (fits bool, unclear *shell.Word) {
	for i, want := range name {
		if i == len(words) {
			return false, nil
		}
		value, literal := words[i].Literal()
		if !literal {
			return false, &words[i]
		}
		if value != want {
			return false, nil
		}
	}
	return true, nil
}

// nameOf gives the command without its arguments, as far as that can be told.
func nameOf(words []shell.Word, longest int) string {
	var name []string
	for i, word := range words[:min(longest, len(words))] {
		value, literal := word.Literal()
		if i > 0 && (!literal || value == "" || value[0] == '-') {
			break
		}
		name = append(name, value)
	}
	return strings.Join(name, " ")
}

func notYet(word shell.Word) *refusal {
	return &refusal{reason: NotYet, part: asTyped(word)}
}

// asTyped gives the text of a word without quotes that make no difference.
func asTyped(word shell.Word) string {
	if value, ok := word.Literal(); ok {
		return value
	}
	return word.Typed
}

func (m *matcher) restOfWords() *refusal {
	for m.next < len(m.words) {
		word := m.words[m.next]
		m.next++
		value, literal := word.Literal()
		var problem *refusal
		switch {
		case !literal:
			problem = notYet(word)
		case m.onlyThings || len(value) < 2 || value[0] != '-':
			problem = m.thingFromWords(value)
		case value == "--" && m.rule.SupportsDoubleDash == rules.Yes:
			m.onlyThings = true
		case value == "--":
			problem = m.unexpected(value)
		default:
			problem = m.option(value)
		}
		if problem != nil {
			return problem
		}
	}
	return nil
}

func (m *matcher) unexpected(value string) *refusal {
	var before []string
	for _, word := range m.words[:m.next-1] {
		before = append(before, word.Typed)
	}
	return &refusal{reason: UnexpectedWord, part: value, before: strings.Join(before, " ")}
}

func (m *matcher) option(word string) *refusal {
	spelling, value, attached := strings.Cut(word, "=")
	option, known := m.known(spelling)
	switch {
	case known && attached && option.TakesValue != rules.Yes:
		return &refusal{reason: UnknownOption, part: word}
	case known:
		return m.knownOption(option, spelling, value, attached)
	case m.rule.JoinsShortOptions == rules.Yes && !attached && word[1] != '-':
		return m.joinedOptions(word)
	}
	return &refusal{reason: UnknownOption, part: spelling}
}

func (m *matcher) known(spelling string) (rules.Option, bool) {
	i := slices.IndexFunc(m.rule.Options, func(o rules.Option) bool { return slices.Contains(o.Spellings, spelling) })
	if i < 0 {
		return rules.Option{}, false
	}
	return m.rule.Options[i], true
}

// joinedOptions reads -ab as -a -b. Only the last one can take a value.
func (m *matcher) joinedOptions(word string) *refusal {
	letters := word[1:]
	for i, letter := range letters {
		spelling := "-" + string(letter)
		option, known := m.known(spelling)
		isLast := i+len(string(letter)) == len(letters)
		switch {
		case !known:
			return &refusal{reason: UnknownOption, part: spelling}
		case option.TakesValue == rules.Yes && !isLast:
			return &refusal{reason: UnknownOption, part: word}
		}
		if problem := m.knownOption(option, spelling, "", false); problem != nil {
			return problem
		}
	}
	return nil
}

func (m *matcher) knownOption(option rules.Option, spelling, value string, attached bool) *refusal {
	if _, twice := m.values[option.Name]; twice {
		return &refusal{reason: RepeatedOption, part: spelling}
	}
	if option.SelectsPlace == rules.Yes && option.CarriedOver != rules.Yes {
		return &refusal{reason: PlaceOption, part: spelling}
	}
	if option.TakesValue == rules.Yes && !attached && m.next < len(m.words) {
		word := m.words[m.next]
		literal := false
		if value, literal = word.Literal(); !literal {
			return notYet(word)
		}
		if strings.HasPrefix(value, "-") {
			value = "" // it is the next option
		}
		m.next++
	}
	m.values[option.Name] = value
	if option.TakesValue != rules.Yes {
		return nil
	}
	if value == "" {
		return &refusal{reason: Incomplete, part: spelling}
	}
	if !option.Allowed.Accepts(value) {
		return &refusal{reason: ValueNotAccepted, part: value, before: spelling}
	}
	return m.useValue(option, value)
}

func (m *matcher) useValue(option rules.Option, value string) *refusal {
	if option.Effect == rules.NamesThing {
		return m.thing(value)
	}
	isCopiedInto := func(t *rules.CommandTemplate) bool {
		return option.SelectsPlace == rules.Yes || hasPlaceFor(t, rules.FilledFromOptionValue, option.Name)
	}
	name, isPlain := plain.New(value)
	if !isPlain && (option.SelectsPlace == rules.Yes || slices.ContainsFunc(allTemplates(m.rule), isCopiedInto)) ||
		awsWouldReplace(value, m.rule, isCopiedInto) {
		return &refusal{reason: NotYet, part: value}
	}
	m.names[option.Name] = name
	if option.SelectsPlace == rules.Yes {
		m.places += " " + option.Name + " " + name.String()
	}
	return nil
}

// awsWouldReplace is true when a value would be copied into an aws command and
// the AWS CLI would not take it as it is. It puts in the content of the file or
// the page that such a value names, so a command that is pasted would send a
// local file.
func awsWouldReplace(value string, rule rules.Rule, isCopiedInto func(*rules.CommandTemplate) bool) bool {
	namesContent := slices.ContainsFunc([]string{"file://", "fileb://", "http://", "https://"}, func(prefix string) bool {
		return strings.HasPrefix(value, prefix)
	})
	return namesContent && slices.ContainsFunc(allTemplates(rule), func(t *rules.CommandTemplate) bool {
		return strings.HasPrefix(t.Text, "aws ") && isCopiedInto(t)
	})
}

func hasPlaceFor(t *rules.CommandTemplate, from rules.FilledFrom, source string) bool {
	return slices.ContainsFunc(t.Placeholders, func(p rules.Placeholder) bool {
		return p.FilledFrom == from && p.Source == source
	})
}

func allTemplates(rule rules.Rule) []*rules.CommandTemplate {
	var all []*rules.CommandTemplate
	for _, o := range rule.Outcomes {
		for _, step := range o.UndoSteps {
			all = append(all, step.Command)
		}
		for _, check := range o.Checks {
			all = append(all, check.Command)
		}
		for _, note := range o.Notes {
			all = append(all, note.Command)
		}
	}
	return slices.DeleteFunc(all, func(t *rules.CommandTemplate) bool { return t == nil })
}

func (m *matcher) thingFromWords(value string) *refusal {
	source := m.rule.Things
	if source.TakenFrom != rules.Words || source.Max > 0 && len(m.things) >= source.Max {
		return m.unexpected(value)
	}
	return m.thing(value)
}

func (m *matcher) thing(value string) *refusal {
	replaced := func(p part) bool {
		return awsWouldReplace(p.text, m.rule, func(t *rules.CommandTemplate) bool { return hasPlaceFor(t, rules.ThingPart, p.name) })
	}
	whole := part{name: rules.WholeThing, text: value}
	if replaced(whole) {
		// This comes before the patterns, because the AWS CLI does accept it.
		return &refusal{reason: NotYet, part: value}
	}
	parts, fits := fitsOneOf(m.rule.Things.Patterns, value)
	if !fits {
		return &refusal{reason: ValueNotAccepted, part: value}
	}
	if len(m.things) > 0 {
		return &refusal{reason: NotYet, part: value}
	}
	parts = append(parts, whole)
	for _, p := range parts {
		name, isPlain := plain.New(p.text)
		if !isPlain || replaced(p) {
			return &refusal{reason: NotYet, part: value}
		}
		m.names[p.name] = name
		if p.name != rules.WholeThing {
			m.parts = append(m.parts, p.text)
		}
	}
	m.things = append(m.things, value)
	return nil
}

func (m *matcher) missing() *refusal {
	source := m.rule.Things
	switch {
	case len(m.things) >= source.Min:
		return nil
	case source.TakenFrom == rules.TakenFromOptionValue:
		return &refusal{reason: Incomplete, before: source.OptionName}
	}
	return &refusal{reason: Incomplete, before: source.Kind}
}

// part is a named part of a pattern with the text that stands there.
type part struct {
	name, text string
}

// fitsOneOf gives the parts by the first pattern that fits.
func fitsOneOf(patterns []string, text string) ([]part, bool) {
	for _, pattern := range patterns {
		pieces, err := rules.PatternPieces(pattern)
		if err != nil {
			panic("a pattern cannot be read") // the check of the rules finds it before it ships
		}
		if parts, ok := fits(pieces, text); ok {
			return parts, true
		}
	}
	return nil, false
}

func fits(pieces []string, rest string) ([]part, bool) {
	var parts []part
	for _, piece := range pieces {
		name, isPart := rules.PartName(piece)
		if !isPart {
			var ok bool
			if rest, ok = strings.CutPrefix(rest, piece); !ok {
				return nil, false
			}
			continue
		}
		end := strings.IndexAny(rest, "/:")
		if end < 0 || rules.TakesRest(piece) {
			end = len(rest)
		}
		if end == 0 {
			return nil, false
		}
		parts = append(parts, part{name: name, text: rest[:end]})
		rest = rest[end:]
	}
	return parts, rest == ""
}
