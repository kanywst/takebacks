package engine

import (
	"slices"
	"strings"
	"time"

	"github.com/kanywst/takebacks/internal/plain"
	"github.com/kanywst/takebacks/internal/rules"
	"github.com/kanywst/takebacks/internal/shell"
)

const oldAfter = 180 * 24 * time.Hour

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
	answer.Results = []ThingResult{decide(q, m)}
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

// decide takes the first outcome that applies. This is the only place that gives
// another verdict than DON'T KNOW.
func decide(q Question, m matched) ThingResult {
	i := slices.IndexFunc(m.rule.Outcomes, m.applies)
	if i < 0 {
		return m.notCovered()
	}
	outcome := m.rule.Outcomes[i]
	if p := outcome.Period; p != nil && (p.MayStartLater || p.Shortest != 0) {
		return m.notCovered() // the limit cannot say yet that it is only the shortest one
	}
	result := ThingResult{Things: m.things}
	switch outcome.WayBack {
	case rules.Full:
		result.Verdict, result.Reason = Yes, NoFixedEnd
		if outcome.Period != nil {
			result.Verdict, result.Reason = Until, TimeLimit
		}
	case rules.OnlyIf:
		result.Reason, result.Condition = condition(outcome.Claims)
		if result.Reason == "" {
			return m.notCovered()
		}
		result.Verdict = If
	case rules.Documented:
		result.Verdict, result.Reason = No, Documented
	case rules.NotMentioned:
		result.Verdict, result.Reason = No, NotMentioned
	case rules.OnlyAChance:
		result.Verdict, result.Reason = No, OnlyAChance
	default:
		return m.notCovered()
	}
	if outcome.Period != nil {
		result.Limit = limit(q, m.period(*outcome.Period))
		switch {
		case q.RanAt == nil:
			result.Unknown = []Fact{FactUntil, FactSecondsLeft}
		case *result.Limit.Left <= 0:
			result.Verdict, result.Reason, result.Condition = No, TimeOver, ""
		}
	}
	m.fill(&result, outcome, q)
	return result
}

func (m matched) notCovered() ThingResult {
	part := m.rule.CommandName
	if len(m.things) > 0 {
		part = m.things[0]
	}
	result := dontKnow(refusal{reason: CaseNotCovered, part: part})
	result.Things = m.things
	return result
}

func (m matched) applies(o rules.Outcome) bool {
	return !slices.ContainsFunc(o.AppliesWhen, func(t rules.Test) bool { return m.holds(t) == t.Not })
}

func (m matched) holds(t rules.Test) bool {
	switch t.Kind {
	case rules.OptionPresent:
		_, given := m.values[t.Option]
		return given
	case rules.OptionValueIs:
		return m.value(t.Option) == t.Value
	case rules.ThingStartsWith:
		return slices.ContainsFunc(m.parts, func(part string) bool { return strings.HasPrefix(part, t.Value) })
	case rules.ThingNamed:
		return len(m.things) > 0
	}
	panic("a rule has a test of no kind")
}

// value gives the value of an option, or its default when it was not given.
func (m matched) value(name string) string {
	if value, given := m.values[name]; given {
		return value
	}
	option, _ := m.rule.Option(name)
	return option.DefaultValue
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
		{rules.Loss, PartIsLost},
	} {
		i := slices.IndexFunc(claims, func(claim rules.Claim) bool {
			return claim.Kind == c.kind && (c.kind != rules.Loss || claim.AppliesWhen == rules.Always)
		})
		if i >= 0 {
			return c.reason, claims[i].Wording
		}
	}
	return "", ""
}

func (m matched) period(p rules.Period) time.Duration {
	if p.OptionName == "" {
		return p.Fixed
	}
	option, _ := m.rule.Option(p.OptionName)
	length, ok := option.Allowed.Length(m.value(p.OptionName))
	if !ok {
		panic("a period cannot be read")
	}
	return length
}

func limit(q Question, period time.Duration) *Limit {
	if q.RanAt == nil {
		return &Limit{Period: period}
	}
	end := q.RanAt.Add(period).In(q.Zone)
	left := end.Sub(q.Now)
	return &Limit{Period: period, End: &end, Left: &left}
}

// fill adds everything that is shown under the first line.
func (m matched) fill(result *ThingResult, outcome rules.Outcome, q Question) {
	for _, claim := range outcome.Claims {
		if !claimApplies(claim.AppliesWhen, *result) {
			continue
		}
		result.addSource(claim.SourceHeading, claim.Evidence...)
		if claim.Kind == rules.Loss && (result.Verdict == If || result.Verdict == No) {
			result.Losses = append(result.Losses, m.loss(claim))
		}
	}
	if result.Verdict == If {
		m.addChecks(result, outcome.Checks, q.RanAt != nil)
	}
	if result.Verdict != No {
		for _, step := range outcome.UndoSteps {
			result.UndoSteps = append(result.UndoSteps, Shown{Text: step.Sentence, Command: m.command(result, step.Command)})
			if step.Evidence != nil {
				result.addSource(step.SourceHeading, *step.Evidence)
			}
		}
		tried := outcome.Tried
		result.Tried = &tried
	}
	for _, note := range outcome.Notes {
		if noteApplies(note.ShownWhen, *result, q.RanAt != nil) {
			result.Notes = append(result.Notes, Shown{Text: note.Text, Command: m.command(result, note.Command)})
		}
	}
	result.PagesRead = slices.Clone(outcome.PagesRead)
	if isOld(*result, q.Now.In(q.Zone)) {
		result.Notes = append(result.Notes, Shown{Text: "checked more than 180 days ago, so this may be out of date"})
	}
}

func claimApplies(when rules.ClaimWhen, result ThingResult) bool {
	switch when {
	case rules.Always:
		return true
	case rules.UntilOver:
		return result.Reason != TimeOver
	case rules.WhenOver:
		return result.Reason == TimeOver
	case rules.IfConditionFails:
		return result.Verdict == If
	}
	panic("a claim does not say when it applies")
}

func noteApplies(when rules.NoteWhen, result ThingResult, ranGiven bool) bool {
	switch when {
	case rules.NoteAlways:
		return true
	case rules.WhenRanMissing:
		return !ranGiven
	case rules.NoteUntilOver:
		return result.Reason != TimeOver
	case rules.NoteWhenOver:
		return result.Reason == TimeOver
	}
	panic("a note does not say when it is shown")
}

// addSource keeps the quotes of one heading together, and each quote once.
func (r *ThingResult) addSource(heading string, evidence ...rules.Evidence) {
	end := len(r.Sources)
	for i, source := range r.Sources {
		if source.Claim == heading {
			end = i + 1
		}
	}
	for _, e := range evidence {
		source := Source{Claim: heading, Evidence: e}
		if !slices.Contains(r.Sources, source) {
			r.Sources = slices.Insert(r.Sources, end, source)
			end++
		}
	}
}

func (m matched) loss(claim rules.Claim) string {
	switch {
	case !strings.Contains(claim.Wording, "<name>"):
		return claim.Wording
	case len(m.things) == 0:
		return claim.WordingWithoutName
	}
	return strings.ReplaceAll(claim.Wording, "<name>", m.things[0])
}

func (m matched) addChecks(result *ThingResult, checks []rules.Check, ranGiven bool) {
	for _, moment := range []rules.Moment{rules.BeforeRun, rules.AfterRun} {
		if moment == rules.BeforeRun && ranGiven {
			continue
		}
		for _, check := range checks {
			if check.Moment == moment {
				result.Checks = append(result.Checks, Shown{
					Text: check.Text, Command: m.command(result, check.Command),
					Moment: moment, ShowsOnlyNow: check.ShowsOnlyToday,
				})
			}
		}
	}
}

// command fills in a template and keeps the quotes for it. Only plain names are
// copied, so no shell can read the command in another way.
func (m matched) command(result *ThingResult, t *rules.CommandTemplate) string {
	if t == nil {
		return ""
	}
	var pairs []string
	for _, p := range t.Placeholders {
		if p.FilledFrom == rules.Person {
			continue
		}
		name := m.names[p.Source]
		if p.FilledFrom == rules.FilledFromOptionValue && name == (plain.Name{}) {
			name, _ = plain.New(m.value(p.Source))
		}
		if name == (plain.Name{}) {
			panic("there is no plain name for a place in a command")
		}
		pairs = append(pairs, p.Name, name.String())
	}
	command := strings.NewReplacer(pairs...).Replace(t.Text) + m.places
	result.CommandQuotes = append(result.CommandQuotes, CommandQuote{Command: command, Evidence: t.CommandEvidence})
	if t.OutputEvidence != nil {
		result.CommandQuotes = append(result.CommandQuotes, CommandQuote{Command: command, ForOutput: true, Evidence: *t.OutputEvidence})
	}
	return command
}

// isOld says whether anything behind the output was checked too long ago. Days
// are compared as dates, so the hour does not matter.
func isOld(result ThingResult, today time.Time) bool {
	last := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC).Add(-oldAfter)
	old := func(d rules.Date) bool {
		return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC).Before(last)
	}
	return slices.ContainsFunc(result.Sources, func(s Source) bool { return old(s.Evidence.CheckedOn) }) ||
		slices.ContainsFunc(result.CommandQuotes, func(q CommandQuote) bool { return old(q.Evidence.CheckedOn) }) ||
		slices.ContainsFunc(result.PagesRead, func(p rules.PageRead) bool { return old(p.ReadOn) })
}
