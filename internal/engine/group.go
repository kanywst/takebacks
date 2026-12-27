package engine

import (
	"cmp"
	"slices"
	"strings"

	"github.com/kanywst/takebacks/internal/rules"
)

// group is the things that get one result, because only their names differ.
type group struct {
	things []thing
	result ThingResult // without its rows
	rows   rows
}

// results decides about each thing by itself, joins what differs only in the
// names, and puts the worst first. The work grows with the number of things and
// not with their pairs, because a command can name thousands of them.
func (m matched) results(q Question) []ThingResult {
	groups := m.group(q)
	slices.SortStableFunc(groups, worstFirst)
	all := make([]ThingResult, 0, len(groups))
	for _, g := range groups {
		all = append(all, m.fill(g))
	}
	return all
}

func (m matched) group(q Question) []*group {
	things := m.things
	if len(things) == 0 {
		things = []thing{{}} // it still needs one answer
	}
	decisions := map[string]decision{}
	byAnswer := map[string]*group{}
	var groups []*group
	for _, t := range things {
		starts := startsOf(t)
		d, known := decisions[starts]
		if !known {
			d = m.decide(t.starts)
			decisions[starts] = d
		}
		part, isThing := m.cause(d, t)
		// The name of the thing itself does not make its answer another one.
		key := d.cases + string(d.reason)
		if !isThing {
			key += " " + part.typed
		}
		g, known := byAnswer[key]
		if !known {
			g = m.newGroup(q, d, part)
			byAnswer[key] = g
			groups = append(groups, g)
		}
		g.things = append(g.things, t)
	}
	return joinAlike(groups)
}

func startsOf(t thing) string {
	var all strings.Builder
	for _, s := range t.starts {
		all.WriteString(string(s) + "/")
	}
	return all.String()
}

func (m matched) newGroup(q Question, d decision, part text) *group {
	g := &group{}
	if d.verdict == DontKnow {
		g.result = dontKnow(refusal{reason: d.reason, part: part.typed})
		return g
	}
	g.result = ThingResult{Verdict: d.verdict, Reason: d.reason, Condition: d.condition}
	if l, ok := m.limit(d.outcomes); ok {
		g.result.look(l, q)
	}
	if g.result.Reason == MayBeOver {
		g.result.Part = part.typed
	}
	g.rows = m.rows(q, d, g.result)
	return g
}

// cause gives the open word that a DON'T KNOW is about, if there is one, and
// whether it is the thing itself. Whether the time may be over is not known here,
// so an answer with a limit gets its cause as well.
func (m matched) cause(d decision, t thing) (text, bool) {
	switch {
	case d.reason == CaseNotCovered && t.typed == "" && t.open == nil:
		return text{typed: m.rule.CommandName}, false
	case d.reason == CaseNotCovered:
		return text{typed: t.typed}, true
	case d.reason == VariableDecides:
		return m.decidedBy(t)
	case d.verdict != Until && d.verdict != If:
		return text{}, false
	}
	var first text
	isThing := false
	if m.spansDiffer(d.outcomes) {
		first, isThing = m.decidedBy(t)
	}
	if period, isOpen := m.openPeriod(d.outcomes); isOpen && (first.open == nil || period.position < first.position) {
		return period, false
	}
	return first, isThing
}

// spansDiffer says whether the end depends on which outcome it is.
func (m matched) spansDiffer(outcomes []rules.Outcome) bool {
	var spans []span
	for _, o := range outcomes {
		var s span // no end at all
		if o.Period != nil {
			s = m.span(*o.Period)
		}
		spans = append(spans, s)
	}
	return slices.ContainsFunc(spans, func(s span) bool { return s != spans[0] })
}

// openPeriod gives the open value that sets the period of one of the outcomes.
func (m matched) openPeriod(outcomes []rules.Outcome) (text, bool) {
	for _, o := range outcomes {
		if o.Period == nil || o.Period.OptionName == "" {
			continue
		}
		if value := m.values[o.Period.OptionName]; value.open != nil {
			return value, true
		}
	}
	return text{}, false
}

// joinAlike joins groups that come from different outcomes and say the same.
func joinAlike(groups []*group) []*group {
	var joined []*group
	for _, g := range groups {
		i := slices.IndexFunc(joined, func(other *group) bool {
			return sameSoFar(other.result, g.result) && sameRows(other.rows, g.rows)
		})
		if i < 0 {
			joined = append(joined, g)
			continue
		}
		things := append(joined[i].things, g.things...)
		slices.SortStableFunc(things, func(a, b thing) int { return cmp.Compare(a.position, b.position) })
		joined[i].things = things
	}
	return joined
}

// worstFirst has no place for the order in the command: the sort keeps it.
func worstFirst(a, b *group) int {
	order := []Verdict{No, DontKnow, If, Until, Yes}
	if c := cmp.Compare(slices.Index(order, a.result.Verdict), slices.Index(order, b.result.Verdict)); c != 0 {
		return c
	}
	first, second := a.result.Limit, b.result.Limit
	switch {
	case first == nil && second == nil:
		return 0
	case second == nil:
		return -1
	case first == nil:
		return 1
	case first.Period != second.Period:
		return cmp.Compare(first.Period, second.Period)
	case first.AtLeast != second.AtLeast && first.AtLeast:
		return -1
	case first.AtLeast != second.AtLeast:
		return 1
	}
	return 0
}
