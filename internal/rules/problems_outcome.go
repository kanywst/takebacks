package rules

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

func (c *checker) outcomes() {
	names := map[string]bool{}
	for i, o := range c.rule.Outcomes {
		c.place = fmt.Sprintf("outcome %q", o.CaseName)
		c.require(o.CaseName != "", "the case name is missing")
		c.require(!names[o.CaseName], "the case name is used twice")
		names[o.CaseName] = true
		if i == len(c.rule.Outcomes)-1 {
			// A rule accepts that other cases are not covered by ending with
			// an outcome that has no tests and is NotCertain.
			c.require(len(o.AppliesWhen) == 0, "the last outcome has tests, so some cases are left open")
		} else {
			c.require(len(o.AppliesWhen) > 0, "it always holds, so the outcomes after it are never reached")
		}
		c.require(o.WayBack != wayBackNotSet, "the way back is not set")
		c.tests(o)
		c.claims(o)
		c.period(o)
		c.undo(o)
		c.checksAndNotes(o)
		c.pagesRead(o)
	}
}

func (o Outcome) canBeUndone() bool {
	return o.WayBack == Full || o.WayBack == OnlyIf
}

func (c *checker) tests(o Outcome) {
	for _, t := range o.AppliesWhen {
		aboutOption := t.Kind == OptionPresent || t.Kind == OptionValueIs
		needsValue := t.Kind == OptionValueIs || t.Kind == ThingStartsWith
		c.require(t.Kind != testKindNotSet, "a test has no kind")
		c.require(needsValue == (t.Value != ""), "a test has a value exactly when it compares one")
		if aboutOption {
			option, known := c.rule.Option(t.Option)
			c.require(known, "a test names the option %q, which does not exist", t.Option)
			if known && t.Kind == OptionValueIs {
				c.require(option.Effect == ChoosesOutcome, "a test looks at the value of %s, which does not choose the outcome", t.Option)
				c.require(option.Allowed.Accepts(t.Value), "a test names the value %q, which %s does not accept", t.Value, t.Option)
			}
		} else {
			c.require(t.Option == "", "a test names the option %s, but does not look at it", t.Option)
		}
	}
}

func (o Outcome) hasClaim(fits func(Claim) bool) bool {
	return slices.ContainsFunc(o.Claims, fits)
}

func (claim Claim) isCondition() bool {
	return claim.Kind == SetupCondition || claim.Kind == SomeoneElseCondition || claim.Kind == EarlyEndCondition
}

func (claim Claim) alwaysLosesSomething() bool {
	return claim.Kind == Loss && claim.AppliesWhen == Always
}

func (c *checker) claims(o Outcome) {
	switch o.WayBack {
	case NotCertain, wayBackNotSet:
	case OnlyIf:
		c.require(o.hasClaim(func(x Claim) bool { return x.isCondition() || x.alwaysLosesSomething() }), "no claim names the condition")
	default:
		c.require(len(o.Claims) > 0, "it has no claim")
		c.require(o.hasClaim(func(x Claim) bool { return x.Kind == WayBackClaim }), "no claim is about the way back")
	}
	c.require(o.WayBack != Full || !o.hasClaim(Claim.alwaysLosesSomething), "a loss that always applies does not fit a full way back")
	if o.hasClaim(func(x Claim) bool { return x.Kind == EarlyEndCondition }) {
		showsIt := slices.ContainsFunc(o.Notes, func(n Note) bool { return n.Command != nil })
		c.require(o.WayBack == OnlyIf && showsIt, "something can end early what it promises, so it has to be only-if and have a note with a command")
	}
	for _, claim := range o.Claims {
		c.claim(o, claim)
	}
}

func (c *checker) claim(o Outcome, claim Claim) {
	c.require(claim.Kind != claimKindNotSet, "a claim has no kind")
	c.require(claim.SourceHeading != "", "a claim has no heading")
	c.require(claim.AppliesWhen != claimWhenNotSet, "when a claim applies is not set")
	if claim.isCondition() || claim.Kind == Loss {
		c.require(claim.Wording != "", "the claim %q has no wording", claim.SourceHeading)
	}
	if claim.Kind == Loss && strings.Contains(claim.Wording, "<name>") {
		c.require(claim.WordingWithoutName != "", "the loss %q has no wording without a name", claim.Wording)
		c.require(c.rule.Things.Max == 1 || strings.Contains(claim.WordingForSeveral, "<names>"), "the loss %q has no wording for several names", claim.Wording)
	}
	if claim.AppliesWhen == UntilOver || claim.AppliesWhen == WhenOver {
		c.require(o.Period != nil, "the claim %q depends on the end of a period, but there is none", claim.SourceHeading)
	}
	c.require(claim.AppliesWhen != IfConditionFails || o.WayBack == OnlyIf, "the claim %q depends on a condition, but there is none", claim.SourceHeading)
	c.require(len(claim.Evidence) > 0, "the claim %q has no quote", claim.SourceHeading)
	for _, e := range claim.Evidence {
		c.evidence(e)
	}
}

func (c *checker) evidence(e Evidence) {
	c.require(e.Quote != "", "a quote is empty")
	c.page(e.Page, e.CheckedOn)
}

func (c *checker) page(page string, date Date) {
	c.require(strings.HasPrefix(page, "https://") && !strings.ContainsAny(page, " \n"), "the page %q is not an https link", page)
	day := time.Date(date.Year, date.Month, date.Day, 0, 0, 0, 0, time.UTC)
	same := day.Year() == date.Year && day.Month() == date.Month && day.Day() == date.Day
	c.require(date.Year > 0 && same, "the date %v does not exist", date)
}

func (c *checker) period(o Outcome) {
	claimed := o.hasClaim(func(x Claim) bool { return x.Kind == PeriodClaim })
	c.require(claimed == (o.Period != nil), "a period needs a claim about it, and the other way round")
	c.require(o.UsualPeriod == 0 || o.UsualPeriod > 0 && o.Period == nil && o.WayBack == OnlyIf,
		"a usual period has to be above zero, and fits only a condition without a period")
	if o.Period == nil {
		return
	}
	c.require(o.canBeUndone(), "it has a period, but nothing can be undone")
	p := *o.Period
	set := 0
	for _, isSet := range []bool{p.Fixed != 0, p.OptionName != "", p.Shortest != 0} {
		if isSet {
			set++
		}
	}
	c.require(set == 1, "the period has to have exactly one of a fixed length, an option and a shortest length")
	for _, length := range []time.Duration{p.Fixed, p.Shortest, p.Longest, p.MayEndLater} {
		c.require(length >= 0 && length%time.Minute == 0, "the period has to be whole minutes above zero")
	}
	c.require(p.Longest == 0 || p.Shortest != 0 && p.Longest > p.Shortest, "the longest period needs a shortest one that is shorter")
	c.require(p.MayEndLater == 0 || p.Shortest == 0, "a period from a shortest to a longest length already says that it can end later")
	if p.OptionName == "" {
		return
	}
	option, known := c.rule.Option(p.OptionName)
	c.require(known, "the period names the option %q, which does not exist", p.OptionName)
	if known {
		_, hasLength := option.Allowed.Length(option.DefaultValue)
		c.require(option.Effect == SetsPeriod && hasLength, "the option %s needs a range with a unit and a default to set a period", p.OptionName)
	}
}

func (c *checker) undo(o Outcome) {
	c.require(o.canBeUndone() == (len(o.UndoSteps) > 0), "there has to be an undo step exactly when it can be undone")
	for _, step := range o.UndoSteps {
		byHand := step.Sentence != "" && step.SourceHeading != "" && step.Evidence != nil
		nothingByHand := step.Sentence == "" && step.SourceHeading == "" && step.Evidence == nil
		if step.Command != nil {
			c.require(nothingByHand, "an undo step is a command and also a step by hand")
			c.command(o, *step.Command)
			continue
		}
		c.require(byHand, "an undo step by hand needs a sentence, a heading and a quote")
		if step.Evidence != nil {
			c.evidence(*step.Evidence)
		}
	}
	c.tried(o)
}

func (c *checker) tried(o Outcome) {
	t := o.Tried
	c.require((t.State != triedNotSet) == (len(o.UndoSteps) > 0), "whether it was tried has to be set exactly when there are undo steps")
	hasDetails := t.With != "" && t.On != Date{}
	hasNone := t.With == "" && t.On == Date{}
	c.require(t.State == TriedYes && hasDetails || t.State != TriedYes && hasNone, "when and with what it was tried has to be set exactly when it was tried")
}

func (c *checker) checksAndNotes(o Outcome) {
	// Nobody can check whether a person can do without something.
	needsCheck := o.WayBack == OnlyIf && o.hasClaim(Claim.isCondition)
	c.require(len(o.Checks) > 0 || !needsCheck, "there has to be a check, because there is a condition")
	c.require(len(o.Checks) == 0 || o.WayBack == OnlyIf, "it has a check, but no condition")
	for _, check := range o.Checks {
		c.require((check.Text != "") == (check.Command != nil), "a check has a text exactly when it has a command")
		c.require(check.Moment != momentNotSet, "the moment of a check is not set")
		c.readingCommand(o, check.Command)
	}
	for _, note := range o.Notes {
		c.require(note.Text != "", "a note has no text")
		c.require(note.ShownWhen != noteWhenNotSet, "when a note is shown is not set")
		aboutTheEnd := note.ShownWhen == NoteUntilOver || note.ShownWhen == NoteWhenOver
		c.require(!aboutTheEnd || o.Period != nil, "the note %q depends on the end of a period, but there is none", note.Text)
		aboutTheUsualEnd := note.ShownWhen == BeforeUsualEnd || note.ShownWhen == AfterUsualEnd
		c.require(!aboutTheUsualEnd || o.UsualPeriod != 0, "the note %q depends on the usual end, but there is none", note.Text)
		c.readingCommand(o, note.Command)
	}
}

func (c *checker) pagesRead(o Outcome) {
	c.require((o.WayBack == NotMentioned) == (len(o.PagesRead) > 0), "there has to be a page read exactly when no way back is mentioned")
	for _, read := range o.PagesRead {
		c.page(read.Page, read.ReadOn)
	}
}
