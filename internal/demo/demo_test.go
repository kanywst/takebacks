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
}
