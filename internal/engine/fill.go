package engine

import (
	"slices"
	"strings"

	"github.com/kanywst/takebacks/internal/plain"
	"github.com/kanywst/takebacks/internal/rules"
)

// fill writes the names of the things into the rows of their group.
func (m matched) fill(g *group) ThingResult {
	result := g.result
	for _, t := range g.things {
		if t.typed != "" || t.open != nil {
			result.Things = append(result.Things, t.typed)
		}
	}
	result.Tried, result.Sources = g.rows.tried, g.rows.sources
	result.PagesRead = g.rows.pages
	result.Losses = g.losses()

	f := filler{m: m, quoted: map[CommandQuote]bool{}}
	result.Checks = f.eachThing(g.rows.checks, g.things)
	seen := map[Shown]bool{}
	for _, t := range g.things {
		for _, step := range g.rows.steps {
			f.add(&result.UndoSteps, seen, step, t)
		}
	}
	result.Notes = f.eachThing(g.rows.notes, g.things)
	result.CommandQuotes = f.quotes
	return result
}

// losses names all things, or none when one of them is not a plain name.
func (g *group) losses() []string {
	var names []string
	for _, t := range g.things {
		if _, isPlain := plain.New(t.typed); isPlain && t.open == nil {
			names = append(names, t.typed)
		}
	}
	isNamed := len(names) == len(g.things)
	joined := join(names)
	var all []string
	for _, l := range g.rows.losses {
		switch {
		case !strings.Contains(l.forOne, "<name>"):
			all = append(all, l.forOne)
		case !isNamed:
			all = append(all, l.withoutName)
		case len(names) == 1:
			all = append(all, strings.ReplaceAll(l.forOne, "<name>", joined))
		default:
			all = append(all, strings.ReplaceAll(l.forSeveral, "<names>", joined))
		}
	}
	return all
}

// join gives "a", "a and b" or "a, b and c". The output joins cut names in the
// same way and looks for this text in a loss.
func join(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	last := len(names) - 1
	return strings.Join(names[:last], ", ") + " and " + names[last]
}

// filler makes finished commands and keeps the quotes for them, each once.
type filler struct {
	m      matched
	quotes []CommandQuote
	quoted map[CommandQuote]bool
}

// eachThing shows one row for all things before the next one.
func (f *filler) eachThing(all []row, things []thing) []Shown {
	var shown []Shown
	seen := map[Shown]bool{}
	for _, r := range all {
		for _, t := range things {
			f.add(&shown, seen, r, t)
		}
	}
	return shown
}

func (f *filler) add(all *[]Shown, seen map[Shown]bool, r row, t thing) {
	shown := Shown{Text: r.text, Moment: r.moment, ShowsOnlyNow: r.showsOnlyNow}
	if r.command != nil {
		shown.Command = f.m.command(r.command, t)
	}
	if seen[shown] {
		return
	}
	seen[shown] = true
	*all = append(*all, shown)
	if r.command == nil {
		return
	}
	f.quote(CommandQuote{Command: shown.Command, Evidence: r.command.CommandEvidence})
	if r.command.OutputEvidence != nil {
		f.quote(CommandQuote{Command: shown.Command, ForOutput: true, Evidence: *r.command.OutputEvidence})
	}
}

func (f *filler) quote(q CommandQuote) {
	if !f.quoted[q] {
		f.quoted[q] = true
		f.quotes = append(f.quotes, q)
	}
}

// command fills in a template. Only plain names are copied, so no shell can read
// the command in another way. Everything else stays a placeholder.
func (m matched) command(t *rules.CommandTemplate, x thing) string {
	isAWS := isOfAWS(t.Text)
	tool, rest, hasMore := strings.Cut(t.Text, " ")
	var finished strings.Builder
	finished.WriteString(tool)
	m.writePlaces(&finished, isAWS, true)
	followsPlaceholder := false
	for hasMore {
		var word string
		word, rest, hasMore = strings.Cut(rest, " ")
		word, followsPlaceholder = m.fillWord(t, word, x, isAWS, followsPlaceholder)
		finished.WriteString(" " + word)
	}
	m.writePlaces(&finished, isAWS, false)
	return finished.String()
}

// fillWord fills the places of one word. A shell takes what stands right after a
// placeholder for the name of a file to write to, so no text from the input may
// stand there: such a place shows its placeholder too.
func (m matched) fillWord(t *rules.CommandTemplate, word string, x thing, isAWS, followsPlaceholder bool) (string, bool) {
	if !strings.Contains(word, "<") {
		return word, false
	}
	var finished strings.Builder
	left := word
	for {
		before, after, found := strings.Cut(left, "<")
		finished.WriteString(before)
		if !found {
			break
		}
		var name string
		name, left, _ = strings.Cut(after, ">")
		name = "<" + name + ">"
		value, ok := m.valueOf(t, name, x)
		if !ok || followsPlaceholder {
			value, followsPlaceholder = name, true
		}
		finished.WriteString(value)
	}
	if isAWS && wordNamesContent(finished.String()) {
		return word, true
	}
	return finished.String(), followsPlaceholder
}

// wordNamesContent looks at a finished word as the AWS CLI does, also at what
// stands after an =.
func wordNamesContent(word string) bool {
	return slices.ContainsFunc(strings.Split(word, "="), namesContent)
}

// valueOf gives the text for a place, and false when it is not certain or not a
// plain name.
func (m matched) valueOf(t *rules.CommandTemplate, name string, x thing) (string, bool) {
	i := slices.IndexFunc(t.Placeholders, func(p rules.Placeholder) bool { return p.Name == name })
	if i < 0 {
		return "", false
	}
	value := ""
	switch p := t.Placeholders[i]; p.FilledFrom {
	case rules.ThingPart:
		j := slices.IndexFunc(x.parts, func(part namePart) bool { return part.name == p.Source })
		if j < 0 || !x.parts[j].isWhole {
			return "", false
		}
		value = x.parts[j].text
	case rules.FilledFromOptionValue:
		if m.values[p.Source].open != nil {
			return "", false
		}
		value = m.certainValue(p.Source)
	case rules.FirstWord:
		if m.firstWord == nil || m.firstWord.open != nil || mayHavePassword(m.firstWord.typed) {
			return "", false
		}
		value = m.firstWord.typed
	}
	copied, isPlain := plain.New(value)
	return copied.String(), isPlain
}

// mayHavePassword is true for every address with a user in it, because the part
// before the @ can be a password or a token.
func mayHavePassword(address string) bool {
	_, rest, isURL := strings.Cut(address, "://")
	return isURL && strings.Contains(rest, "@")
}

// writePlaces writes the options that select the place, in the order in which
// they were typed.
func (m matched) writePlaces(command *strings.Builder, isAWS, beforeSubcommand bool) {
	for _, p := range m.places {
		if (p.option.Position == rules.BeforeSubcommand) != beforeSubcommand {
			continue
		}
		value := p.option.Placeholder()
		if copied, isPlain := plain.New(p.value.typed); isPlain && p.value.open == nil && (!isAWS || !namesContent(p.value.typed)) {
			value = copied.String()
		}
		command.WriteString(" " + p.option.Name + " " + value)
	}
}
