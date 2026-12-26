package rules

import (
	"cmp"
	"slices"
)

// Catalogue is a list of rules that is handed over and never changed.
type Catalogue struct {
	rules []Rule
}

// New makes a catalogue. Tests use it for rules that never ship.
func New(rs ...Rule) Catalogue {
	sorted := slices.Clone(rs)
	slices.SortStableFunc(sorted, func(a, b Rule) int {
		return cmp.Compare(a.CommandName, b.CommandName)
	})
	return Catalogue{rules: sorted}
}

// All gives every rule by command name, A to Z.
func (c Catalogue) All() []Rule {
	return slices.Clone(c.rules)
}

// ForTool gives the rules of one tool, such as "aws", in the same order.
func (c Catalogue) ForTool(tool string) []Rule {
	var found []Rule
	for _, rule := range c.rules {
		if rule.VendorTool == tool {
			found = append(found, rule)
		}
	}
	return found
}

// QuoteUse is a quote together with what it is used for.
type QuoteUse struct {
	Evidence
	CommandName string // the rule it belongs to
	Supports    string // the claim, or the command it shows
}

// PageUse is a page that was read, together with the rule it belongs to.
type PageUse struct {
	PageRead
	CommandName string
}

// Quotes gives every quote of every rule. The same quote comes once for each use.
func (c Catalogue) Quotes() []QuoteUse {
	var uses []QuoteUse
	for _, rule := range c.rules {
		add := func(e Evidence, supports string) {
			uses = append(uses, QuoteUse{Evidence: e, CommandName: rule.CommandName, Supports: supports})
		}
		for _, outcome := range rule.Outcomes {
			outcome.eachQuote(add)
		}
	}
	return uses
}

func (o Outcome) eachQuote(add func(e Evidence, supports string)) {
	addCommand := func(command *CommandTemplate) {
		if command == nil {
			return
		}
		add(command.CommandEvidence, command.Text)
		if command.OutputEvidence != nil {
			add(*command.OutputEvidence, "the output of "+command.Text)
		}
	}
	for _, claim := range o.Claims {
		for _, e := range claim.Evidence {
			add(e, claim.SourceHeading)
		}
	}
	for _, step := range o.UndoSteps {
		addCommand(step.Command)
		if step.Evidence != nil {
			add(*step.Evidence, step.SourceHeading)
		}
	}
	for _, check := range o.Checks {
		addCommand(check.Command)
	}
	for _, note := range o.Notes {
		addCommand(note.Command)
	}
}

// PagesRead gives every page behind "no way back is mentioned".
func (c Catalogue) PagesRead() []PageUse {
	var uses []PageUse
	for _, rule := range c.rules {
		for _, outcome := range rule.Outcomes {
			for _, page := range outcome.PagesRead {
				uses = append(uses, PageUse{PageRead: page, CommandName: rule.CommandName})
			}
		}
	}
	return uses
}
