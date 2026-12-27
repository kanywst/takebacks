package rules

import (
	"strings"
	"testing"
	"time"
)

func TestCompleteRuleHasNoProblems(t *testing.T) {
	for _, problem := range New(fullRule()).Problems() {
		t.Errorf("unexpected problem: %v", problem)
	}
}

func TestEmptyRuleListsAllProblems(t *testing.T) {
	problems := New(Rule{}).Problems()
	if len(problems) < 8 {
		t.Errorf("an empty rule gives %d problems, want all of them and not only the first: %v", len(problems), problems)
	}
}

func TestProblemsOfARule(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Rule)
		want   string
	}{
		{"no command name", func(r *Rule) { r.CommandName = "" }, "command name"},
		{"command name with two spaces", func(r *Rule) { r.CommandName = "demo  delete" }, "command name"},
		{"no tool", func(r *Rule) { r.VendorTool = "" }, "vendor tool"},
		{"tool is not the first word", func(r *Rule) { r.VendorTool = "delete" }, "vendor tool"},
		{"acts online not set", func(r *Rule) { r.ActsOnline = 0 }, "acts online"},
		{"double dash not set", func(r *Rule) { r.SupportsDoubleDash = 0 }, "double dash"},
		{"joined options not set", func(r *Rule) { r.JoinsShortOptions = 0 }, "short options"},
		{"worse option not set", func(r *Rule) { r.WorseOption = 0 }, "worse option"},
		{"no outcomes", func(r *Rule) { r.Outcomes = nil }, "no outcome"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) { expectProblem(t, test.change, test.want) })
	}
}

func TestProblemsOfThings(t *testing.T) {
	tests := []struct {
		name   string
		change func(*ThingSource)
		want   string
	}{
		{"no kind", func(s *ThingSource) { s.Kind = "" }, "kind"},
		{"taken from not set", func(s *ThingSource) { s.TakenFrom = 0 }, "taken from"},
		{"option without a name", func(s *ThingSource) { s.TakenFrom = TakenFromOptionValue }, "option"},
		{"unknown option", func(s *ThingSource) {
			s.TakenFrom, s.OptionName = TakenFromOptionValue, "--name"
		}, "--name"},
		{"option that does not name a thing", func(s *ThingSource) {
			s.TakenFrom, s.OptionName = TakenFromOptionValue, "--region"
		}, "--region"},
		{"option for things from words", func(s *ThingSource) { s.OptionName = "--region" }, "option"},
		{"negative smallest number", func(s *ThingSource) { s.Min = -1 }, "smallest number"},
		{"largest number below the smallest", func(s *ThingSource) { s.Min, s.Max = 2, 1 }, "largest number"},
		{"no pattern", func(s *ThingSource) { s.Patterns = nil }, "pattern"},
		{"empty pattern", func(s *ThingSource) { s.Patterns = []string{""} }, "pattern"},
		{"pattern with an open part", func(s *ThingSource) { s.Patterns = []string{"<kind>/<name"} }, "pattern"},
		{"pattern with a part without a name", func(s *ThingSource) { s.Patterns = []string{"<kind>/<>"} }, "pattern"},
		{"pattern with the same part twice", func(s *ThingSource) { s.Patterns = []string{"<kind>/<kind>"} }, "pattern"},
		{"pattern with two parts that touch", func(s *ThingSource) { s.Patterns = []string{"<kind><name>"} }, "pattern"},
		{"pattern with the rest in the middle", func(s *ThingSource) { s.Patterns = []string{"<kind...>/<name>"} }, "pattern"},
		{"pattern whose part has no clear end", func(s *ThingSource) { s.Patterns = []string{"<kind>-<name>"} }, "pattern"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			expectProblem(t, func(r *Rule) { test.change(&r.Things) }, test.want)
		})
	}
}

func TestProblemsOfOptions(t *testing.T) {
	const days, region, final = 0, 1, 2
	tests := []struct {
		name   string
		option int
		change func(*Option)
		want   string
	}{
		{"no name", region, func(o *Option) { o.Name = "" }, "name"},
		{"name used twice", region, func(o *Option) { o.Name = "--final" }, "--final"},
		{"name is not a spelling", region, func(o *Option) { o.Name = "region" }, "spelling"},
		{"no spelling", region, func(o *Option) { o.Spellings = nil }, "spelling"},
		{"spelling without a dash", region, func(o *Option) { o.Spellings = []string{"--region", "region"} }, "spelling"},
		{"spelling of another option", region, func(o *Option) { o.Spellings = []string{"--region", "-d"} }, "-d"},
		{"position not set", region, func(o *Option) { o.Position = 0 }, "position"},
		{"takes value not set", region, func(o *Option) { o.TakesValue = 0 }, "takes a value"},
		{"effect not set", region, func(o *Option) { o.Effect = 0 }, "effect"},
		{"selects place not set", region, func(o *Option) { o.SelectsPlace = 0 }, "selects the place"},
		{"carried over not set", region, func(o *Option) { o.CarriedOver = 0 }, "carried over"},
		{"carried over without selecting the place", final, func(o *Option) { o.CarriedOver = Yes }, "carried over"},
		{"allowed values without a value", final, func(o *Option) { o.Allowed.Words = []string{"a"} }, "allowed"},
		{"allowed words and a range", days, func(o *Option) { o.Allowed.Words = []string{"30"} }, "allowed"},
		{"range upside down", days, func(o *Option) { o.Allowed.Min = 31 }, "allowed"},
		{"default without a value", final, func(o *Option) { o.DefaultValue = "a" }, "default"},
		{"default outside the range", days, func(o *Option) { o.DefaultValue = "31" }, "default"},
		{"names a thing, but things come from words", region, func(o *Option) { o.Effect = NamesThing }, "names the thing"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			expectProblem(t, func(r *Rule) { test.change(&r.Options[test.option]) }, test.want)
		})
	}
}

func TestProblemsOfOutcomes(t *testing.T) {
	const final, otherwise = 0, 1
	tests := []struct {
		name    string
		outcome int
		change  func(*Outcome)
		want    string
	}{
		{"no case name", otherwise, func(o *Outcome) { o.CaseName = "" }, "case name"},
		{"case name used twice", otherwise, func(o *Outcome) { o.CaseName = "deleted for good" }, "case name"},
		{"way back not set", otherwise, func(o *Outcome) { o.WayBack = 0 }, "way back"},
		{"last outcome has a test", otherwise, func(o *Outcome) { o.AppliesWhen = []Test{{Kind: ThingNamed}} }, "last outcome"},
		{"earlier outcome always holds", final, func(o *Outcome) { o.AppliesWhen = nil }, "never reached"},
		{"test kind not set", final, func(o *Outcome) { o.AppliesWhen[0].Kind = 0 }, "test"},
		{"test of an unknown option", final, func(o *Outcome) { o.AppliesWhen[0].Option = "--gone" }, "--gone"},
		{"test of a value without one", final, func(o *Outcome) {
			o.AppliesWhen[0] = Test{Kind: OptionValueIs, Option: "--days"}
		}, "test"},
		{"test of the start without one", final, func(o *Outcome) { o.AppliesWhen[0] = Test{Kind: ThingStartsWith} }, "test"},
		{"no claims", final, func(o *Outcome) { o.Claims = nil }, "claim"},
		{"no claim about the way back", final, func(o *Outcome) { o.Claims = o.Claims[1:] }, "way back"},
		{"no condition under IF", otherwise, func(o *Outcome) { o.Claims = o.Claims[1:] }, "condition"},
		{"period without a claim", otherwise, func(o *Outcome) { o.Claims[1].Kind = WayBackClaim }, "period"},
		{"claim about a period that is missing", final, func(o *Outcome) { o.Claims[0].Kind = PeriodClaim }, "period"},
		{"period under NO", final, func(o *Outcome) { o.Period = &Period{Fixed: time.Hour} }, "period"},
		{"no undo step", otherwise, func(o *Outcome) { o.UndoSteps = nil }, "undo step"},
		{"undo step under NO", final, func(o *Outcome) { o.UndoSteps = fullRule().Outcomes[otherwise].UndoSteps }, "undo step"},
		{"no check under IF", otherwise, func(o *Outcome) { o.Checks = nil }, "check"},
		{"check under NO", final, func(o *Outcome) { o.Checks = fullRule().Outcomes[otherwise].Checks }, "check"},
		{"no page read", final, func(o *Outcome) { o.PagesRead = nil }, "page"},
		{"page read under IF", otherwise, func(o *Outcome) { o.PagesRead = fullRule().Outcomes[final].PagesRead }, "page"},
		{"page read without https", final, func(o *Outcome) { o.PagesRead[0].Page = "http://example.com" }, "https"},
		{"page read without a date", final, func(o *Outcome) { o.PagesRead[0].ReadOn = Date{} }, "date"},
		{"tried not set", otherwise, func(o *Outcome) { o.Tried = Tried{} }, "tried"},
		{"tried without a date", otherwise, func(o *Outcome) { o.Tried.On = Date{} }, "tried"},
		{"tried without a version", otherwise, func(o *Outcome) { o.Tried.With = "" }, "tried"},
		{"not tried, but with a date", otherwise, func(o *Outcome) { o.Tried.State = TriedNo }, "tried"},
		{"tried without undo steps", final, func(o *Outcome) { o.Tried.State = TriedNo }, "tried"},
		{"loss that always applies under YES", otherwise, func(o *Outcome) {
			o.WayBack, o.Checks = Full, nil
			o.Claims[0].Kind = WayBackClaim
			o.Claims[2].AppliesWhen = Always
		}, "loss"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			expectProblem(t, func(r *Rule) { test.change(&r.Outcomes[test.outcome]) }, test.want)
		})
	}
}

func TestProblemsOfTheDetails(t *testing.T) {
	const final, otherwise = 0, 1
	tests := []struct {
		name    string
		outcome int
		change  func(*Outcome)
		want    string
	}{
		{"claim kind not set", otherwise, func(o *Outcome) { o.Claims[2].Kind = 0 }, "kind"},
		{"claim without a heading", otherwise, func(o *Outcome) { o.Claims[0].SourceHeading = "" }, "heading"},
		{"claim applies when not set", otherwise, func(o *Outcome) { o.Claims[0].AppliesWhen = 0 }, "applies"},
		{"claim without a quote", otherwise, func(o *Outcome) { o.Claims[0].Evidence = nil }, "quote"},
		{"empty quote", otherwise, func(o *Outcome) { o.Claims[0].Evidence[0].Quote = "" }, "quote"},
		{"quote without a page", otherwise, func(o *Outcome) { o.Claims[0].Evidence[0].Page = "" }, "https"},
		{"quote without a date", otherwise, func(o *Outcome) { o.Claims[0].Evidence[0].CheckedOn = Date{} }, "date"},
		{"quote with a date that does not exist", otherwise, func(o *Outcome) {
			o.Claims[0].Evidence[0].CheckedOn = Date{Year: 2026, Month: time.February, Day: 30}
		}, "date"},
		{"condition without a wording", otherwise, func(o *Outcome) { o.Claims[0].Wording = "" }, "wording"},
		{"loss without a wording", otherwise, func(o *Outcome) { o.Claims[2].Wording = "" }, "wording"},
		{"loss with a name, but no wording without it", final, func(o *Outcome) { o.Claims[1].WordingWithoutName = "" }, "without a name"},
		{"claim for the end without a period", final, func(o *Outcome) { o.Claims[0].AppliesWhen = WhenOver }, "period"},
		{"claim for IF under NO", final, func(o *Outcome) { o.Claims[1].AppliesWhen = IfConditionFails }, "condition"},
		{"empty period", otherwise, func(o *Outcome) { o.Period = &Period{} }, "period"},
		{"period set twice", otherwise, func(o *Outcome) { o.Period.Fixed = time.Hour }, "period"},
		{"negative period", otherwise, func(o *Outcome) { o.Period = &Period{Fixed: -time.Hour} }, "period"},
		{"period of an unknown option", otherwise, func(o *Outcome) { o.Period.OptionName = "--gone" }, "--gone"},
		{"period of an option that does not set one", otherwise, func(o *Outcome) { o.Period.OptionName = "--region" }, "--region"},
		{"undo step with nothing", otherwise, func(o *Outcome) { o.UndoSteps[0] = UndoStep{} }, "undo step"},
		{"undo step with a command and a sentence", otherwise, func(o *Outcome) { o.UndoSteps[0].Sentence = "do it" }, "undo step"},
		{"step by hand without a heading", otherwise, func(o *Outcome) { o.UndoSteps[1].SourceHeading = "" }, "undo step"},
		{"step by hand without a quote", otherwise, func(o *Outcome) { o.UndoSteps[1].Evidence = nil }, "undo step"},
		{"check without a text", otherwise, func(o *Outcome) { o.Checks[0].Text = "" }, "text"},
		{"check moment not set", otherwise, func(o *Outcome) { o.Checks[0].Moment = 0 }, "moment"},
		{"check that changes something", otherwise, func(o *Outcome) { o.Checks[0].Command.IsReadOnly = No }, "only read"},
		{"check without a quote about its output", otherwise, func(o *Outcome) { o.Checks[0].Command.OutputEvidence = nil }, "output"},
		{"note without a text", otherwise, func(o *Outcome) { o.Notes[0].Text = "" }, "text"},
		{"note shown when not set", otherwise, func(o *Outcome) { o.Notes[0].ShownWhen = 0 }, "shown"},
		{"note that changes something", otherwise, func(o *Outcome) { o.Notes[0].Command.IsReadOnly = No }, "only read"},
		{"note without a quote about its output", otherwise, func(o *Outcome) { o.Notes[0].Command.OutputEvidence = nil }, "output"},
		{"note for the end without a period", final, func(o *Outcome) {
			o.Notes = []Note{{Text: "too late", ShownWhen: NoteWhenOver}}
		}, "period"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			expectProblem(t, func(r *Rule) { test.change(&r.Outcomes[test.outcome]) }, test.want)
		})
	}
}

func TestProblemsOfCommands(t *testing.T) {
	tests := []struct {
		name   string
		change func(*CommandTemplate)
		want   string
	}{
		{"no text", func(c *CommandTemplate) { c.Text = "" }, "text"},
		{"read only not set", func(c *CommandTemplate) { c.IsReadOnly = 0 }, "read"},
		{"no command quote", func(c *CommandTemplate) { c.CommandEvidence = Evidence{} }, "quote"},
		{"a word that is not plain", func(c *CommandTemplate) { c.Text += " a;b" }, "a;b"},
		{"placeholder that is not listed", func(c *CommandTemplate) { c.Text += " <name>" }, "<name>"},
		{"placeholder that is not in the text", func(c *CommandTemplate) {
			c.Placeholders = append(c.Placeholders, Placeholder{Name: "<name>", FilledFrom: ThingPart, Source: "name"})
		}, "<name>"},
		{"placeholder listed twice", func(c *CommandTemplate) { c.Placeholders = append(c.Placeholders, c.Placeholders[0]) }, "twice"},
		{"filled from not set", func(c *CommandTemplate) { c.Placeholders[0].FilledFrom = 0 }, "filled from"},
		{"part that the pattern does not have", func(c *CommandTemplate) { c.Placeholders[0].Source = "bucket" }, "bucket"},
		{"part without a name", func(c *CommandTemplate) { c.Placeholders[0].Source = "" }, "<kind>"},
		{"person with a source", func(c *CommandTemplate) { c.Placeholders[1].Source = "kind" }, "source"},
		{"unknown option", func(c *CommandTemplate) {
			c.Placeholders[0].FilledFrom, c.Placeholders[0].Source = FilledFromOptionValue, "--gone"
		}, "--gone"},
		{"option that may be missing", func(c *CommandTemplate) {
			c.Placeholders[0].FilledFrom, c.Placeholders[0].Source = FilledFromOptionValue, "--region"
		}, "--region"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			expectProblem(t, func(r *Rule) { test.change(r.Outcomes[1].UndoSteps[0].Command) }, test.want)
		})
	}
}

// An equals sign may stand only between a long option and a plain value.
func TestAnOptionWithItsValueInACommand(t *testing.T) {
	good := fullRule()
	good.Outcomes[1].UndoSteps[0].Command.Text += " --show-files=all"
	if problems := New(good).Problems(); len(problems) > 0 {
		t.Errorf("got %v", problems)
	}
	for _, word := range []string{"a=b", "-a=b", "=b", "--=b", "--a=", "--a=b=c", "--a=$b", "--a;b=c", "--a=~", "--a=<kind>"} {
		expectProblem(t, func(r *Rule) { r.Outcomes[1].UndoSteps[0].Command.Text += " " + word }, "not plain")
	}
}

func TestProblemWhenTheThingMayBeMissing(t *testing.T) {
	expectProblem(t, func(r *Rule) { r.Things.Min = 0 }, "may name nothing")
}

func TestProblemWhenLossesForSeveralAreMissing(t *testing.T) {
	expectProblem(t, func(r *Rule) { r.Things.Max = 0 }, "several")
}

func TestProblemWhenTwoRulesHaveOneName(t *testing.T) {
	problems := New(fullRule(), fullRule()).Problems()
	if !mentions(problems, "twice") {
		t.Errorf("two rules with one name give %v, want a problem about it", problems)
	}
}

func expectProblem(t *testing.T, change func(*Rule), want string) {
	t.Helper()
	rule := fullRule()
	change(&rule)
	problems := New(rule).Problems()
	if !mentions(problems, want) {
		t.Errorf("got problems %v, want one about %q", problems, want)
	}
}

func mentions(problems []error, text string) bool {
	for _, problem := range problems {
		if strings.Contains(problem.Error(), text) {
			return true
		}
	}
	return false
}
