package rules

import (
	"slices"
	"testing"
	"time"
)

func named(command string) Rule {
	rule := fullRule()
	rule.CommandName = command
	rule.VendorTool = command[:4]
	return rule
}

func names(rules []Rule) []string {
	var list []string
	for _, rule := range rules {
		list = append(list, rule.CommandName)
	}
	return list
}

func TestRulesComeInOneOrder(t *testing.T) {
	catalogue := New(named("demo wipe"), named("demo delete"), named("abcd delete"))
	want := []string{"abcd delete", "demo delete", "demo wipe"}
	if got := names(catalogue.All()); !slices.Equal(got, want) {
		t.Errorf("All gives %q, want %q", got, want)
	}
	want = []string{"demo delete", "demo wipe"}
	if got := names(catalogue.ForTool("demo")); !slices.Equal(got, want) {
		t.Errorf("ForTool gives %q, want %q", got, want)
	}
	if got := catalogue.ForTool("dem"); len(got) != 0 {
		t.Errorf("ForTool for a tool without rules gives %q", names(got))
	}
}

func TestCatalogueKeepsItsOrderWhenAListIsChanged(t *testing.T) {
	given := []Rule{named("demo wipe"), named("demo delete")}
	catalogue := New(given...)
	if given[0].CommandName != "demo wipe" {
		t.Error("New sorted the list of the caller")
	}
	catalogue.All()[0] = Rule{}
	if got := catalogue.All()[0].CommandName; got != "demo delete" {
		t.Errorf("a change to the list from All reached the catalogue: %q", got)
	}
}

// Every place of the form that can hold a quote has one in fullRule. This test
// expects all of them in the list, so that the quote check misses none.
func TestQuotesListsEveryPlaceOfTheForm(t *testing.T) {
	want := []QuoteUse{
		{evidence("quote of the deletion"), "demo delete", "what the command does"},
		{evidence("quote of the loss"), "demo delete", "what is lost"},
		{evidence("quote of the condition"), "demo delete", "the bin"},
		{evidence("second quote of the condition"), "demo delete", "the bin"},
		{evidence("quote of the period"), "demo delete", "the period"},
		{evidence("quote of the history"), "demo delete", "the history"},
		{evidence("quote of the undo command"), "demo delete", "demo restore <kind> --version <version-from-the-list>"},
		{evidence("quote of the step by hand"), "demo delete", "how to confirm it"},
		{evidence("quote of the check command"), "demo delete", "demo status"},
		{evidence("quote of the check output"), "demo delete", "the output of demo status"},
		{evidence("quote of the note command"), "demo delete", "demo jobs"},
		{evidence("quote of the note output"), "demo delete", "the output of demo jobs"},
	}
	got := New(fullRule()).Quotes()
	if !slices.Equal(got, want) {
		t.Errorf("Quotes gives\n%v\nwant\n%v", got, want)
	}
}

func TestPagesReadListsEveryPage(t *testing.T) {
	want := []PageUse{{
		PageRead:    PageRead{Page: "https://example.com/demo/read", ReadOn: Date{2026, time.December, 27}},
		CommandName: "demo delete",
	}}
	if got := New(fullRule()).PagesRead(); !slices.Equal(got, want) {
		t.Errorf("PagesRead gives %v, want %v", got, want)
	}
}

func TestDateIsWrittenLikeInTheOutput(t *testing.T) {
	if got := (Date{2026, time.March, 5}).String(); got != "2026-03-05" {
		t.Errorf("got %q, want 2026-03-05", got)
	}
}
