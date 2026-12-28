package engine

import (
	"slices"
	"strings"

	"github.com/kanywst/takebacks/internal/rules"
	"github.com/kanywst/takebacks/internal/shell"
)

// matched is a command in which every word is known to its rule.
type matched struct {
	rule   rules.Rule
	asks   rules.Questions
	things []thing         // each once, in the order of the command
	values map[string]text // the options that were given, by name
	places []place         // the options that select the place and their values
	// firstWord says where, in a rule whose first word is no thing. It is nil when
	// there is none.
	firstWord *text
}

type place struct {
	option rules.Option
	value  text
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
	names      nameReader
	found      int             // the things in the command, also those that came before
	seen       map[string]bool // the things that came before
	mayName    []text          // values that can add words, which may be things
}

// match goes through the words from the left and stops at the first problem.
func match(words []shell.Word, c rules.Catalogue) (matched, *refusal) {
	m := matcher{words: words, seen: map[string]bool{}}
	m.values = map[string]text{}
	problem := m.skipSudo()
	if problem == nil {
		problem = m.findRule(c)
	}
	if problem == nil {
		problem = m.restOfWords()
	}
	if problem == nil {
		problem = m.moreThings()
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
	tool := readWord(m.words[m.next])
	switch {
	case slices.ContainsFunc(m.words[m.next].Parts, func(p shell.WordPart) bool { return p.Kind != shell.PlainText && p.Kind != shell.Home }):
		return &refusal{reason: CommandInVariable, part: tool.typed}
	case tool.open != nil || strings.Contains(tool.typed, "/"):
		return &refusal{reason: OtherProgram, part: tool.typed}
	}
	start := m.next
	candidates := c.ForTool(tool.typed)
	afterOptions := start + 1
	if !slices.ContainsFunc(candidates, rules.Rule.IsOneWord) {
		// A subcommand has to follow, and options may stand before it.
		var problem *refusal
		if afterOptions, problem = m.passOptions(candidates, tool.typed); problem != nil {
			return problem
		}
	}
	words := append([]shell.Word{m.words[start]}, m.words[afterOptions:]...)
	longest := 2 // the words that are named when there is no rule
	found := 0   // the words in the longest name that fits
	for _, rule := range candidates {
		name := strings.Fields(rule.CommandName)
		longest = max(longest, len(name))
		fits, unclear := startsWithName(words, name)
		if unclear != nil {
			return &refusal{reason: CommandInVariable, part: readWord(*unclear).typed}
		}
		if fits && len(name) > found {
			found, m.rule = len(name), rule
		}
	}
	if found == 0 {
		return &refusal{reason: NoRule, part: nameOf(words, longest)}
	}
	if start > 0 && m.rule.ActsOnline != rules.No {
		return &refusal{reason: SudoOtherAccount, part: "sudo"}
	}
	m.asks = m.rule.Questions()
	m.names = newNameReader(m.rule, m.asks)
	for m.next = start + 1; m.next < afterOptions; {
		word := readWord(m.words[m.next])
		m.next++
		if problem := m.option(word, true); problem != nil {
			return problem
		}
	}
	m.next = afterOptions + found - 1
	return nil
}

// passOptions goes over the options directly after the tool and gives the number
// of the word behind them. Which rule it is, is not known yet, so it asks whether
// any rule of the tool allows the option there.
func (m *matcher) passOptions(candidates []rules.Rule, tool string) (int, *refusal) {
	next := m.next + 1
	for len(candidates) > 0 && next < len(m.words) {
		word := readWord(m.words[next])
		if !word.isOption() {
			break
		}
		next++
		if word.open.mayAddWords() {
			return 0, &refusal{reason: word.open.cause, part: word.typed}
		}
		spelling, _, attached := word.cutValue()
		if word.open != nil && !attached {
			return 0, &refusal{reason: VariableAsOption, part: word.typed}
		}
		option, known := standsBefore(candidates, spelling)
		if !known {
			return 0, &refusal{reason: UnknownOption, part: spelling, before: tool}
		}
		if option.TakesValue != rules.Yes || attached || next == len(m.words) {
			continue
		}
		value := readWord(m.words[next])
		if value.open.mayAddWords() {
			return 0, &refusal{reason: value.open.cause, part: value.typed}
		}
		if !strings.HasPrefix(value.start(), "-") {
			next++
		}
	}
	return next, nil
}

func standsBefore(candidates []rules.Rule, spelling string) (rules.Option, bool) {
	for _, rule := range candidates {
		if option, known := knownOption(rule, spelling, true); known {
			return option, true
		}
	}
	return rules.Option{}, false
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

func (m *matcher) restOfWords() *refusal {
	for m.next < len(m.words) {
		word := readWord(m.words[m.next])
		m.next++
		if problem := m.word(word); problem != nil {
			return problem
		}
	}
	return nil
}

// word asks first whether a word can become several, then whether it can be an
// option. Only what is left is a thing.
func (m *matcher) word(word text) *refusal {
	spelling, _, attached := word.cutValue()
	option, known := knownOption(m.rule, spelling, false)
	if isPeriod := known && attached && !m.onlyThings && m.onlyShortens(option, word); !isPeriod {
		if problem := m.stopsAt(word); problem != nil {
			return problem
		}
	}
	switch {
	case m.onlyThings:
		return m.thingFromWords(word)
	case word.open != nil:
		return m.openWord(word)
	case !word.isOption():
		return m.thingFromWords(word)
	case word.typed == "--" && m.rule.SupportsDoubleDash == rules.Yes:
		m.onlyThings = true
		return nil
	case word.typed == "--":
		return m.unexpected(word)
	}
	return m.option(word, false)
}

// stopsAt refuses a word that can add words when one of them could be an option
// that makes the answer worse.
func (m *matcher) stopsAt(word text) *refusal {
	if !word.open.mayAddWords() || m.rule.WorseOption == rules.None {
		return nil
	}
	return &refusal{reason: word.open.cause, part: word.typed}
}

// onlyShortens is true for a variable without quotes that is the period. When a
// shorter period is the worst that it can add, the shortest one is taken anyway.
func (m *matcher) onlyShortens(option rules.Option, value text) bool {
	return m.rule.WorseOption == rules.ShorterPeriod && option.Effect == rules.SetsPeriod &&
		value.open != nil && value.open.onlyVariables
}

// openWord is for an open word before -- that is not the value of an option.
func (m *matcher) openWord(word text) *refusal {
	if word.isOption() {
		if _, _, attached := word.cutValue(); attached {
			return m.option(word, false)
		}
		return &refusal{reason: VariableAsOption, part: word.typed}
	}
	canBeOption := word.start() == "" && !word.open.atHome
	if canBeOption && m.rule.WorseOption != rules.None {
		return &refusal{reason: VariableAsOption, part: word.typed}
	}
	return m.thingFromWords(word)
}

func (m *matcher) unexpected(word text) *refusal {
	var before []string
	for _, word := range m.words[:m.next-1] {
		before = append(before, word.Typed)
	}
	return &refusal{reason: UnexpectedWord, part: word.typed, before: strings.Join(before, " ")}
}

// option reads an option, and its value from the next word when it needs one.
// isBefore says that it stands before the subcommand.
func (m *matcher) option(word text, isBefore bool) *refusal {
	spelling, value, attached := word.cutValue()
	option, known := knownOption(m.rule, spelling, isBefore)
	switch {
	case known && attached && option.TakesValue != rules.Yes:
		return &refusal{reason: UnknownOption, part: word.typed}
	case known:
		return m.use(option, spelling, value, attached)
	case m.rule.JoinsShortOptions == rules.Yes && !attached && !isBefore && spelling[1] != '-':
		return m.joinedOptions(word.typed)
	}
	return &refusal{reason: UnknownOption, part: spelling}
}

func knownOption(rule rules.Rule, spelling string, isBefore bool) (rules.Option, bool) {
	for _, option := range rule.Options {
		allowed := option.StandsAfter()
		if isBefore {
			allowed = option.StandsBefore()
		}
		if allowed && slices.Contains(option.Spellings, spelling) {
			return option, true
		}
	}
	return rules.Option{}, false
}

// joinedOptions reads -ab as -a -b. Only the last one can take a value.
func (m *matcher) joinedOptions(word string) *refusal {
	letters := word[1:]
	for i, letter := range letters {
		spelling := "-" + string(letter)
		option, known := knownOption(m.rule, spelling, false)
		isLast := i+len(string(letter)) == len(letters)
		switch {
		case !known:
			return &refusal{reason: UnknownOption, part: spelling}
		case option.TakesValue == rules.Yes && !isLast:
			return &refusal{reason: UnknownOption, part: word}
		}
		if problem := m.use(option, spelling, text{}, false); problem != nil {
			return problem
		}
	}
	return nil
}

// use notes an option that the rule knows, together with its value.
func (m *matcher) use(option rules.Option, spelling string, value text, attached bool) *refusal {
	if _, twice := m.values[option.Name]; twice {
		return &refusal{reason: RepeatedOption, part: spelling}
	}
	if option.SelectsPlace == rules.Yes && option.CarriedOver != rules.Yes {
		return &refusal{reason: PlaceOption, part: spelling}
	}
	if option.TakesValue != rules.Yes {
		m.values[option.Name] = text{}
		return nil
	}
	if !attached && m.next < len(m.words) {
		word := readWord(m.words[m.next])
		if !m.onlyShortens(option, word) {
			if problem := m.stopsAt(word); problem != nil {
				return problem
			}
		}
		if !strings.HasPrefix(word.start(), "-") { // otherwise it is the next option
			value = word
			m.next++
		}
	}
	m.values[option.Name] = value
	if value.open.mayAddWords() && option.Effect != rules.NamesThing {
		m.mayName = append(m.mayName, value)
	}
	if value.open == nil && value.typed == "" {
		return &refusal{reason: Incomplete, part: spelling}
	}
	if !accepts(option.Allowed, value) {
		return &refusal{reason: ValueNotAccepted, part: value.typed, before: spelling}
	}
	if option.Effect == rules.NamesThing {
		return m.thing(value)
	}
	if option.SelectsPlace == rules.Yes {
		m.places = append(m.places, place{option: option, value: value})
	}
	return nil
}

// accepts says for an open value whether anything that starts like it can be right.
func accepts(allowed rules.Allowed, value text) bool {
	if value.open == nil {
		return allowed.Accepts(value.typed)
	}
	return allowed.AcceptsStart(value.open.knownStart)
}

func (m *matcher) thingFromWords(word text) *refusal {
	source := m.rule.Things
	if source.FirstWord != "" && m.firstWord == nil {
		m.firstWord = &word
		return nil
	}
	if source.TakenFrom != rules.Words || source.Max > 0 && m.found >= source.Max {
		return m.unexpected(word)
	}
	return m.thing(word)
}

func (m *matcher) thing(name text) *refusal {
	if strings.ContainsAny(name.start(), m.rule.Things.SignsNotCovered) {
		return &refusal{reason: CaseNotCovered, part: name.typed}
	}
	named, fits := m.names.read(name)
	if !fits {
		return &refusal{reason: ValueNotAccepted, part: name.typed}
	}
	m.found++
	key := name.typed
	if name.open != nil {
		key = "open " + key // '$X' is not the same as $X
	}
	if !m.seen[key] {
		m.seen[key] = true
		m.things = append(m.things, named)
	}
	return nil
}

// moreThings counts the value of an option as a thing too when it can add words
// and the command takes more names. After --place $X, another thing may follow.
func (m *matcher) moreThings() *refusal {
	source := m.rule.Things
	for _, value := range m.mayName {
		if source.TakenFrom != rules.Words || source.Max > 0 && m.found >= source.Max {
			return nil
		}
		// What is known about its start belongs to the option.
		word := text{typed: value.typed, open: &openWord{cause: value.open.cause}, position: value.position}
		if problem := m.thing(word); problem != nil {
			return problem
		}
	}
	return nil
}

func (m *matcher) missing() *refusal {
	source := m.rule.Things
	// A word that can add words may name enough. If it does not, the command fails.
	mayBeMore := slices.ContainsFunc(m.things, func(t thing) bool { return t.open.mayAddWords() })
	switch {
	case m.found >= source.Min || mayBeMore:
		return nil
	case source.TakenFrom == rules.TakenFromOptionValue:
		return &refusal{reason: Incomplete, before: source.OptionName}
	}
	return &refusal{reason: Incomplete, before: source.Kind}
}
