package rules

import (
	"fmt"
	"slices"
	"testing"
)

// casesRule has an option with a list of words, one that takes any value, one
// that no test looks at, and two starts of which one is a longer form of the other.
func casesRule() Rule {
	return Rule{
		Options: []Option{
			{Name: "--mode", TakesValue: Yes, Allowed: Allowed{Words: []string{"soft", "slow", "hard"}}},
			{Name: "--as", TakesValue: Yes},
			{Name: "--color", TakesValue: Yes, Allowed: Allowed{Words: []string{"on", "off"}}},
			{Name: "--final"},
		},
		Things: ThingSource{TakenFrom: Words, Patterns: []string{"<name>", "<kind>/<name>"}},
		Outcomes: []Outcome{
			{AppliesWhen: []Test{{Kind: OptionValueIs, Option: "--mode", Value: "hard"}, {Kind: OptionPresent, Option: "--final"}}},
			{AppliesWhen: []Test{{Kind: OptionValueIs, Option: "--as", Value: "x"}}},
			{AppliesWhen: []Test{{Kind: OptionValueIs, Option: "--as", Value: "y"}, {Kind: ThingStartsWith, Value: "week"}}},
			{AppliesWhen: []Test{{Kind: ThingStartsWith, Value: "week-end", Not: true}}},
			{},
		},
	}
}

func TestTheValuesOfAnOpenOption(t *testing.T) {
	asked := casesRule().Questions()
	for option, want := range map[string][]ValueCase{
		"--mode":  {{Value: "soft"}, {Value: "slow"}, {Value: "hard"}},
		"--as":    {{Value: "x"}, {Value: "y"}, {IsAnother: true}},
		"--color": nil, // no test looks at it
		"--final": nil, // only whether it is there
	} {
		if got := asked.ValueCases(option); !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", option, got, want)
		}
	}
}

func TestTheStartsOfAName(t *testing.T) {
	asked := casesRule().Questions()
	whole := func(text string) PartStarts { return asked.StartsOf(text, true) }
	open := func(text string) PartStarts { return asked.StartsOf(text, false) }
	for _, test := range []struct {
		name  string
		parts []PartStarts
		want  [][]string // the starts that hold in each case
	}{
		{"a known name", []PartStarts{whole("month")}, [][]string{{}}},
		{"a known start", []PartStarts{whole("week-1")}, [][]string{{"week"}}},
		{"both starts", []PartStarts{whole("week-end-1")}, [][]string{{"week", "week-end"}}},
		{"the second part counts too", []PartStarts{whole("a"), whole("week")}, [][]string{{"week"}}},
		{"nothing is known", []PartStarts{open("")}, [][]string{{}, {"week"}, {"week", "week-end"}}},
		{"it could still become one", []PartStarts{open("we")}, [][]string{{}, {"week"}, {"week", "week-end"}}},
		{"one is certain", []PartStarts{open("week")}, [][]string{{"week"}, {"week", "week-end"}}},
		{"both are certain", []PartStarts{open("week-end/")}, [][]string{{"week", "week-end"}}},
		{"none is possible", []PartStarts{open("m")}, [][]string{{}}},
		// The same starts from another part are the same case.
		{"two open parts", []PartStarts{open(""), open("")}, [][]string{{}, {"week"}, {"week", "week-end"}}},
		{"no name", nil, [][]string{{}}},
	} {
		got := asked.NameCases(test.parts)
		same := slices.EqualFunc(got, test.want, func(a NameCase, b []string) bool { return slices.Equal([]string(a), b) })
		if !same {
			t.Errorf("%s: got %q, want %q", test.name, got, test.want)
		}
	}
}

func TestHowManyCasesARuleHas(t *testing.T) {
	// Three words, two values and another one, and three kinds of names.
	if got := casesRule().MostCases(); got != 3*3*3 {
		t.Errorf("got %d, want 27", got)
	}
	named := casesRule()
	named.Outcomes[0].AppliesWhen = []Test{{Kind: ThingNamed}}
	if got := named.MostCases(); got != 3*3*2 {
		t.Errorf("with a test whether a thing is named: got %d, want 18", got)
	}
	for _, rule := range Shipped().All() {
		if got := rule.MostCases(); got > 100 {
			t.Errorf("%s has %d cases, and 100 is the most", rule.CommandName, got)
		}
	}
}

// withValues gives a rule with a test for each of a number of values.
func withValues(count int) func(*Rule) {
	return func(r *Rule) {
		r.Options[2].TakesValue = Yes
		last := r.Outcomes[len(r.Outcomes)-1]
		r.Outcomes = nil
		for i := range count {
			outcome := last
			outcome.CaseName = fmt.Sprintf("case %d", i)
			outcome.AppliesWhen = []Test{{Kind: OptionValueIs, Option: "--final", Value: fmt.Sprintf("v%d", i)}}
			r.Outcomes = append(r.Outcomes, outcome)
		}
		r.Outcomes = append(r.Outcomes, last)
	}
}

func TestARuleWithTooManyCasesIsRefused(t *testing.T) {
	expectProblem(t, withValues(100), "it has 101 cases")
	rule := fullRule()
	withValues(99)(&rule)
	for _, problem := range New(rule).Problems() {
		t.Errorf("with 100 cases: %v", problem)
	}
}
