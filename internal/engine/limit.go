package engine

import (
	"time"

	"github.com/kanywst/takebacks/internal/rules"
)

// span is how long the undo of one outcome is possible.
type span struct {
	shortest, longest time.Duration // longest 0: none is known
	atLeast           bool
	startsLater       bool
	oneLength         bool // it is one known length, even if it may start later
}

func (m matched) span(p rules.Period) span {
	s := span{shortest: p.Fixed, longest: p.Fixed, oneLength: true}
	switch {
	case p.OptionName != "":
		option, _ := m.rule.Option(p.OptionName)
		if m.values[p.OptionName].open != nil {
			shortest, longest, ok := option.Allowed.ShortestAndLongest()
			if !ok {
				panic("a period has no range")
			}
			s = span{shortest: shortest, longest: longest, atLeast: true}
			break
		}
		length, ok := option.Allowed.Length(m.certainValue(p.OptionName))
		if !ok {
			panic("a period cannot be read")
		}
		s.shortest, s.longest = length, length
	case p.Shortest != 0:
		s = span{shortest: p.Shortest, longest: p.Longest, atLeast: true}
	}
	if s.longest != 0 {
		s.longest += p.MayEndLater
	}
	if p.MayStartLater {
		s.startsLater, s.atLeast, s.longest = true, true, 0
	}
	return s
}

// limits is the time in which the undo is possible for every possible outcome.
type limits struct {
	Limit
	longest time.Duration // 0: none is known
}

// limit makes one limit from the periods of all possible outcomes, or none when
// no outcome has one. One without a period has no end at all.
func (m matched) limit(outcomes []rules.Outcome) (limits, bool) {
	var all []span
	for _, o := range outcomes {
		if o.Period != nil {
			all = append(all, m.span(*o.Period))
		}
	}
	if len(all) == 0 {
		return limits{}, false
	}
	first := all[0]
	l := limits{Limit: Limit{Period: first.shortest}, longest: first.longest}
	hasEndless := len(all) < len(outcomes)
	eachAtLeast, eachOneLength, anyStartsLater, differ := true, true, false, false
	for _, s := range all {
		l.Period = min(l.Period, s.shortest)
		if l.longest != 0 {
			l.longest = max(l.longest, s.longest)
		}
		if s.longest == 0 {
			l.longest = 0
		}
		differ = differ || s.shortest != first.shortest
		eachAtLeast = eachAtLeast && s.atLeast
		eachOneLength = eachOneLength && s.oneLength
		anyStartsLater = anyStartsLater || s.startsLater
	}
	if hasEndless {
		l.longest = 0
	}
	l.AtLeast = differ || hasEndless || eachAtLeast
	l.MayStartLater = eachOneLength && !differ && !hasEndless && anyStartsLater
	return l, true
}

// look compares a limit with now. This is the only place that turns an answer
// into one whose time is over, or may be over.
func (r *ThingResult) look(l limits, q Question) {
	limit := l.Limit
	r.Limit = &limit
	if q.RanAt == nil {
		r.Unknown = []Fact{FactUntil, FactSecondsLeft}
		return
	}
	setEnd := func(period time.Duration) {
		end := q.RanAt.Add(period).In(q.Zone)
		left := end.Sub(q.Now)
		limit.Period, limit.End, limit.Left = period, &end, &left
	}
	setEnd(l.Period)
	if *limit.Left > 0 {
		return
	}
	if latest := q.RanAt.Add(l.longest).In(q.Zone); l.longest != 0 {
		if !q.Now.Before(latest) {
			r.Verdict, r.Reason, r.Condition = No, TimeOver, ""
			limit.AtLeast, limit.MayStartLater = false, false
			setEnd(l.longest)
			return
		}
		limit.LatestEnd = &latest
		r.Unknown = []Fact{FactSecondsLeft}
	} else {
		r.Unknown = []Fact{FactUntilLatest, FactSecondsLeft}
	}
	r.Verdict, r.Reason, r.Condition = DontKnow, MayBeOver, ""
	limit.AtLeast = true
}
