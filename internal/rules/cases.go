package rules

import (
	"slices"
	"strings"
)

// mostCases is how many cases a rule may have when all its words are open.
const mostCases = 100

// Questions holds what the tests of a rule ask. When a word is not known
// completely, it lists the cases that these tests can tell apart.
type Questions struct {
	values map[string][]ValueCase
	starts []string // every start of a name that a test asks for, each once
	named  bool     // a test asks whether a thing is named
}

// ValueCase is a value that an option may have. IsAnother stands for all values
// that no test names.
type ValueCase struct {
	Value     string
	IsAnother bool
}

// NameCase has the starts that a thing has in one case.
type NameCase []string

// PartStarts is what is known about the starts of one part of a name. It has one
// sign for each start in Questions, so names that are alike have the same text.
type PartStarts string

const (
	hasStart    = '+'
	hasNotStart = '-'
	mayHave     = '?'
)

// Questions gives what the tests of this rule ask.
func (r Rule) Questions() Questions {
	q := Questions{values: map[string][]ValueCase{}}
	for _, o := range r.Outcomes {
		for _, t := range o.AppliesWhen {
			switch t.Kind {
			case OptionValueIs:
				q.values[t.Option] = append(q.values[t.Option], ValueCase{Value: t.Value})
			case ThingStartsWith:
				if !slices.Contains(q.starts, t.Value) {
					q.starts = append(q.starts, t.Value)
				}
			case ThingNamed:
				q.named = true
			}
		}
	}
	for name, asked := range q.values {
		option, _ := r.Option(name)
		q.values[name] = valueCases(option.Allowed.Words, asked)
	}
	return q
}

func valueCases(words []string, asked []ValueCase) []ValueCase {
	var cases []ValueCase
	for _, word := range words {
		cases = append(cases, ValueCase{Value: word})
	}
	if len(words) > 0 {
		return cases
	}
	for _, value := range asked {
		if !slices.Contains(cases, value) {
			cases = append(cases, value)
		}
	}
	return append(cases, ValueCase{IsAnother: true})
}

// ValueCases gives the values that the option may have, or none when no test
// looks at its value.
func (q Questions) ValueCases(option string) []ValueCase {
	return q.values[option]
}

// AskWhetherNamed says whether a test looks at whether a thing is named.
func (q Questions) AskWhetherNamed() bool { return q.named }

// IsOpen says whether the part may have a start that a test asks for, or not.
func (p PartStarts) IsOpen() bool { return strings.Contains(string(p), string(mayHave)) }

// StartsOf says which starts a part of a name has. Without isWhole, the text is
// only its beginning, and anything can follow.
func (q Questions) StartsOf(text string, isWhole bool) PartStarts {
	known := make([]byte, len(q.starts))
	for i, start := range q.starts {
		switch {
		case strings.HasPrefix(text, start):
			known[i] = hasStart
		case !isWhole && strings.HasPrefix(start, text):
			known[i] = mayHave
		default:
			known[i] = hasNotStart
		}
	}
	return PartStarts(known)
}

// NameCases gives every set of starts that the parts of one name may have.
func (q Questions) NameCases(parts []PartStarts) []NameCase {
	found := []string{strings.Repeat(string(hasNotStart), len(q.starts))}
	for _, part := range parts {
		var next []string
		seen := map[string]bool{}
		for _, before := range found {
			for _, choice := range q.choices(part) {
				if both := together(before, choice); !seen[both] {
					seen[both] = true
					next = append(next, both)
				}
			}
		}
		found = next
	}
	cases := make([]NameCase, len(found))
	for i, known := range found {
		for j, start := range q.starts {
			if known[j] == hasStart {
				cases[i] = append(cases[i], start)
			}
		}
	}
	return cases
}

// choices gives the ways in which one part can turn out: it has none of the
// starts that are open, or one of them and every shorter one that this includes.
func (q Questions) choices(part PartStarts) []string {
	all := []string{strings.ReplaceAll(string(part), string(mayHave), string(hasNotStart))}
	for i, start := range q.starts {
		if part[i] == mayHave {
			all = append(all, together(all[0], string(q.StartsOf(start, true))))
		}
	}
	return all
}

func together(a, b string) string {
	both := []byte(a)
	for i := range both {
		if b[i] == hasStart {
			both[i] = hasStart
		}
	}
	return string(both)
}

// MostCases gives the number of cases of a rule when each of its options and one
// part of a name are open.
func (r Rule) MostCases() int {
	q := r.Questions()
	count := len(q.starts) + 1
	if q.named {
		count *= 2
	}
	for _, cases := range q.values {
		count *= len(cases)
	}
	return count
}
