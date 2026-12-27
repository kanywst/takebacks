package engine

import (
	"slices"
	"strings"

	"github.com/kanywst/takebacks/internal/rules"
	"github.com/kanywst/takebacks/internal/shell"
)

// Ask answers a question with the rules of a catalogue. It never fails. What it
// cannot decide is DON'T KNOW.
func Ask(q Question, c rules.Catalogue) Answer {
	answer := Answer{RanGiven: q.RanAt != nil}
	command := shell.Read(q.CommandText)
	if command.UnreadableKind != "" {
		answer.Results = []ThingResult{dontKnow(refusal{
			reason: Reason(command.UnreadableKind), part: command.UnreadableText,
		})}
		return answer
	}
	m, problem := match(command.Words, c)
	answer.RuleName = m.rule.CommandName
	if problem != nil {
		answer.Results = []ThingResult{dontKnow(*problem)}
		return answer
	}
	answer.Results = m.results(q)
	return answer
}

func dontKnow(problem refusal) ThingResult {
	return ThingResult{
		Verdict: DontKnow, Reason: problem.reason, Part: problem.part, BeforePart: problem.before,
		Unknown: []Fact{
			FactCondition, FactPeriod, FactAtLeast, FactUntil, FactUntilLatest, FactSecondsLeft, FactCheck, FactUndo, FactLost,
		},
	}
}

// decision is what is true in every case that the open words allow.
type decision struct {
	outcomes  []rules.Outcome // the possible ones, in the order of the rule
	verdict   Verdict         // before anybody looks at the time
	reason    Reason
	condition string
	cases     string // the numbers of the outcomes, to tell decisions apart
}

// oneCase says how the open words turn out.
type oneCase struct {
	values  map[string]rules.ValueCase // only of the options with an open value
	starts  rules.NameCase
	isNamed bool
}

// decide goes through all cases. For each, the first outcome whose tests hold
// applies. This is the only place that gives another verdict than DON'T KNOW.
func (m matched) decide(starts []rules.PartStarts) decision {
	found := make([]bool, len(m.rule.Outcomes))
	isLeftOut := false
	for _, x := range m.cases(starts) {
		i := slices.IndexFunc(m.rule.Outcomes, func(o rules.Outcome) bool { return m.applies(o, x) })
		if i < 0 {
			isLeftOut = true
			continue
		}
		found[i] = true
	}
	var d decision
	for i, o := range m.rule.Outcomes {
		if found[i] {
			d.outcomes = append(d.outcomes, o)
			d.cases += string(rune('0' + i))
		}
	}
	switch {
	case len(d.outcomes) == 0:
		d.reason = CaseNotCovered
	case isLeftOut:
		d.reason = VariableDecides
	case len(d.outcomes) == 1:
		d.verdict, d.reason, d.condition = answerOf(d.outcomes[0])
	default:
		d.verdict, d.reason, d.condition = answerForAll(d.outcomes)
	}
	return d
}

// cases gives every combination of how the open words can turn out.
func (m matched) cases(starts []rules.PartStarts) []oneCase {
	all := []oneCase{{values: map[string]rules.ValueCase{}}}
	for _, option := range m.rule.Options {
		if m.values[option.Name].open == nil {
			continue
		}
		var next []oneCase
		for _, value := range m.asks.ValueCases(option.Name) {
			for _, x := range all {
				values := map[string]rules.ValueCase{option.Name: value}
				for name, other := range x.values {
					values[name] = other
				}
				next = append(next, oneCase{values: values})
			}
		}
		if len(next) > 0 { // otherwise no test looks at it
			all = next
		}
	}
	var complete []oneCase
	for _, x := range all {
		for _, name := range m.asks.NameCases(starts) {
			for _, isNamed := range m.namedCases() {
				complete = append(complete, oneCase{values: x.values, starts: name, isNamed: isNamed})
			}
		}
	}
	return complete
}

// namedCases says whether a thing is named. Both can be when only words that may
// turn out to be empty would name one.
func (m matched) namedCases() []bool {
	switch {
	case len(m.things) == 0:
		return []bool{false}
	case m.isCertainlyNamed():
		return []bool{true}
	}
	return []bool{true, false}
}

func (m matched) isCertainlyNamed() bool {
	return slices.ContainsFunc(m.things, func(t thing) bool { return !t.open.mayAddWords() })
}

func (m matched) applies(o rules.Outcome, x oneCase) bool {
	return !slices.ContainsFunc(o.AppliesWhen, func(t rules.Test) bool { return m.holds(t, x) == t.Not })
}

func (m matched) holds(t rules.Test, x oneCase) bool {
	switch t.Kind {
	case rules.OptionPresent:
		_, given := m.values[t.Option]
		return given
	case rules.OptionValueIs:
		if value, isOpen := x.values[t.Option]; isOpen {
			return !value.IsAnother && value.Value == t.Value
		}
		return m.certainValue(t.Option) == t.Value
	case rules.ThingStartsWith:
		return slices.Contains(x.starts, t.Value)
	case rules.ThingNamed:
		return x.isNamed
	}
	panic("a rule has a test of no kind")
}

// certainValue gives the value of an option, or its default when it was not
// given. Nobody may ask for one that is open.
func (m matched) certainValue(name string) string {
	value, given := m.values[name]
	switch {
	case !given:
		option, _ := m.rule.Option(name)
		return option.DefaultValue
	case value.open != nil:
		panic("an open value was taken for a certain one")
	}
	return value.typed
}

// answerOf gives the answer of one outcome.
func answerOf(o rules.Outcome) (Verdict, Reason, string) {
	switch o.WayBack {
	case rules.Full:
		if o.Period != nil {
			return Until, TimeLimit, ""
		}
		return Yes, NoFixedEnd, ""
	case rules.OnlyIf:
		if reason, wording := condition(o.Claims); reason != "" {
			return If, reason, wording
		}
	case rules.Documented:
		return No, Documented, ""
	case rules.NotMentioned:
		return No, NotMentioned, ""
	case rules.OnlyAChance:
		return No, OnlyAChance, ""
	}
	return DontKnow, CaseNotCovered, ""
}

// answerForAll gives the answer that is true for each of several outcomes, or
// DON'T KNOW when there is none.
func answerForAll(outcomes []rules.Outcome) (Verdict, Reason, string) {
	first := outcomes[0]
	verdict, reason, wording := answerOf(first)
	hasPeriod, hasConditionWithoutPeriod := false, false
	for _, o := range outcomes {
		v, r, w := answerOf(o)
		switch {
		case v == DontKnow, (v == No) != (verdict == No), v == No && r != reason:
			return DontKnow, VariableDecides, ""
		case v == No:
			continue
		case !slices.EqualFunc(o.UndoSteps, first.UndoSteps, sameStep), o.UsualPeriod != first.UsualPeriod:
			return DontKnow, VariableDecides, ""
		case v == If && verdict == If && (r != reason || w != wording):
			return DontKnow, VariableDecides, ""
		}
		if v == If {
			verdict, reason, wording = v, r, w
		}
		hasPeriod = hasPeriod || o.Period != nil
		hasConditionWithoutPeriod = hasConditionWithoutPeriod || v == If && o.Period == nil
	}
	switch {
	case hasPeriod && hasConditionWithoutPeriod:
		// Nothing says how long the one without a period lasts.
		return DontKnow, VariableDecides, ""
	case verdict != If && hasPeriod:
		return Until, TimeLimit, ""
	}
	return verdict, reason, wording
}

// condition gives the first condition, in the order in which they count.
func condition(claims []rules.Claim) (Reason, string) {
	for _, c := range []struct {
		kind   rules.ClaimKind
		reason Reason
	}{
		{rules.SetupCondition, DependsOnSetup},
		{rules.SomeoneElseCondition, DependsOnSomeoneElse},
		{rules.EarlyEndCondition, CanEndEarly},
	} {
		if i := slices.IndexFunc(claims, func(claim rules.Claim) bool { return claim.Kind == c.kind }); i >= 0 {
			return c.reason, claims[i].Wording
		}
	}
	for _, claim := range claims {
		if claim.Kind != rules.Loss || claim.AppliesWhen != rules.Always {
			continue
		}
		wording := claim.Wording
		if strings.Contains(wording, "<name>") {
			wording = claim.WordingWithoutName
		}
		return PartIsLost, "you can do without " + wording
	}
	return "", ""
}

// decidedBy gives the first open word, from the left, that a test looked at. The
// second value is true when it is the thing itself.
func (m matched) decidedBy(t thing) (text, bool) {
	var first text
	for name, value := range m.values {
		looksAt := value.open != nil && m.asks.ValueCases(name) != nil
		if looksAt && (first.open == nil || value.position < first.position) {
			first = value
		}
	}
	isLookedAt := slices.ContainsFunc(t.starts, rules.PartStarts.IsOpen) ||
		t.open.mayAddWords() && m.asks.AskWhetherNamed() && !m.isCertainlyNamed()
	if t.open != nil && isLookedAt && (first.open == nil || t.position < first.position) {
		return text{typed: t.typed, open: t.open, position: t.position}, true
	}
	return first, false
}
