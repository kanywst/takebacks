package demo

import (
	"slices"
	"testing"

	"github.com/kanywst/takebacks/internal/rules"
)

func names(c rules.Catalogue) []string {
	var all []string
	for _, rule := range c.All() {
		all = append(all, rule.CommandName)
	}
	return all
}

func TestTheRulesOfEachCatalogue(t *testing.T) {
	if got, want := names(First()), []string{"demo delete", "demo delete every thing"}; !slices.Equal(got, want) {
		t.Errorf("First has %q, want %q", got, want)
	}
	want := []string{"demo clear", "demo close", "demo delete", "demo drop", "demo expire", "demo keep", "demo seal", "demo wipe"}
	if got := names(Second()); !slices.Equal(got, want) {
		t.Errorf("Second has %q, want %q", got, want)
	}
}

// The rules of First show single points and leave out the rest on purpose.
func TestTheRulesOfSecondAreComplete(t *testing.T) {
	for _, problem := range Second().Problems() {
		t.Error(problem)
	}
}

func TestTheRuleOfOneWord(t *testing.T) {
	if got, want := names(OneWord()), []string{"erase"}; !slices.Equal(got, want) {
		t.Errorf("OneWord has %q, want %q", got, want)
	}
	for _, problem := range OneWord().Problems() {
		t.Error(problem)
	}
}
