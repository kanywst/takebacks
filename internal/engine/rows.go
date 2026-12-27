package engine

import (
	"fmt"
	"slices"
	"time"

	"github.com/kanywst/takebacks/internal/rules"
)

const oldAfter = 180 * 24 * time.Hour

// rows is everything under the first line, with the places in it still open. So
// two groups can be compared without looking at their names.
type rows struct {
	losses  []loss
	checks  []row
	steps   []row
	notes   []row
	tried   *rules.Tried
	sources []Source
	pages   []rules.PageRead
}

// row is a check, a step or a note.
type row struct {
	text         string
	command      *rules.CommandTemplate
	moment       rules.Moment // checks only
	showsOnlyNow bool         // checks only
}

type loss struct {
	forOne, forSeveral, withoutName string
}

// rows collects what applies of every possible outcome, each once.
func (m matched) rows(q Question, d decision, result ThingResult) rows {
	var r rows
	when := moment{question: q, wasIf: d.verdict == If, isOver: result.Reason == TimeOver}
	for _, o := range d.outcomes {
		for _, claim := range o.Claims {
			if !when.shows(claim.AppliesWhen) {
				continue
			}
			r.addSource(claim.SourceHeading, claim.Evidence...)
			if claim.Kind == rules.Loss && (result.Verdict == If || result.Verdict == No) {
				addOnce(&r.losses, loss{forOne: claim.Wording, forSeveral: claim.WordingForSeveral, withoutName: claim.WordingWithoutName})
			}
		}
	}
	if result.Verdict == If {
		r.checks = checks(d.outcomes, q.RanAt != nil)
	}
	if result.Verdict != No {
		// The steps of all possible outcomes are the same.
		for _, step := range d.outcomes[0].UndoSteps {
			r.steps = append(r.steps, row{text: step.Sentence, command: step.Command})
			if step.Evidence != nil {
				r.addSource(step.SourceHeading, *step.Evidence)
			}
		}
		r.tried = tried(d.outcomes)
	}
	m.addNotes(&r, d, result, when)
	for _, o := range d.outcomes {
		for _, page := range o.PagesRead {
			addOnce(&r.pages, page)
		}
	}
	if r.isOld(q.Now.In(q.Zone)) {
		r.notes = append(r.notes, row{text: "checked more than 180 days ago, so this may be out of date"})
	}
	return r
}

// addOnce leaves out what is there.
func addOnce[T comparable](all *[]T, more T) {
	if !slices.Contains(*all, more) {
		*all = append(*all, more)
	}
}

func addRow(all *[]row, more row) {
	if !slices.ContainsFunc(*all, func(x row) bool { return sameRow(x, more) }) {
		*all = append(*all, more)
	}
}

// moment is what decides about claims and notes besides the outcome.
type moment struct {
	question      Question
	wasIf, isOver bool
}

func (w moment) shows(when rules.ClaimWhen) bool {
	switch when {
	case rules.Always:
		return true
	case rules.UntilOver:
		return !w.isOver
	case rules.WhenOver:
		return w.isOver
	case rules.IfConditionFails:
		return w.wasIf && !w.isOver
	}
	panic("a claim does not say when it applies")
}

func (w moment) showsNote(when rules.NoteWhen, usual time.Duration) bool {
	ran := w.question.RanAt
	switch when {
	case rules.NoteAlways:
		return true
	case rules.WhenRanMissing:
		return ran == nil
	case rules.NoteUntilOver:
		return !w.isOver
	case rules.NoteWhenOver:
		return w.isOver
	case rules.BeforeUsualEnd:
		return ran != nil && w.question.Now.Before(ran.Add(usual))
	case rules.AfterUsualEnd:
		return ran != nil && !w.question.Now.Before(ran.Add(usual))
	}
	panic("a note does not say when it is shown")
}

// checks gives those that still help. When nothing can show the condition, one
// line says so.
func checks(outcomes []rules.Outcome, ranGiven bool) []row {
	var all []row
	canShow := false
	for _, moment := range []rules.Moment{rules.BeforeRun, rules.AfterRun} {
		for _, o := range outcomes {
			for _, check := range o.Checks {
				canShow = canShow || check.Command != nil
				if check.Moment != moment || moment == rules.BeforeRun && ranGiven {
					continue
				}
				if check.Command == nil {
					addRow(&all, nothingShows(moment))
					continue
				}
				addRow(&all, row{text: check.Text, command: check.Command, moment: moment, showsOnlyNow: check.ShowsOnlyToday})
			}
		}
	}
	hasChecks := slices.ContainsFunc(outcomes, func(o rules.Outcome) bool { return len(o.Checks) > 0 })
	switch {
	case canShow || !hasChecks:
		return all
	case ranGiven:
		return []row{nothingShows(rules.AfterRun)}
	}
	return []row{nothingShows(rules.BeforeRun)}
}

func nothingShows(moment rules.Moment) row {
	if moment == rules.BeforeRun {
		return row{text: "nothing can show this in advance", moment: moment}
	}
	return row{text: "nothing can show this any more", moment: moment}
}

// tried says yes only when the undo of every possible outcome was tried.
func tried(outcomes []rules.Outcome) *rules.Tried {
	first := outcomes[0].Tried
	for _, o := range outcomes {
		if o.Tried != first {
			return &rules.Tried{State: rules.TriedNo}
		}
	}
	return &first
}

func (m matched) addNotes(r *rows, d decision, result ThingResult, when moment) {
	if value, isOpen := m.openPeriod(d.outcomes); isOpen {
		r.notes = append(r.notes, row{text: m.aboutOpenPeriod(d.outcomes, value, result.Reason)})
	}
	if when.wasIf && result.Reason == MayBeOver {
		r.notes = append(r.notes, row{text: "even then, only if " + d.condition})
	}
	for _, o := range d.outcomes {
		for _, note := range o.Notes {
			if when.showsNote(note.ShownWhen, o.UsualPeriod) {
				addRow(&r.notes, row{text: note.Text, command: note.Command})
			}
		}
	}
}

func (m matched) aboutOpenPeriod(outcomes []rules.Outcome, value text, reason Reason) string {
	var allowed rules.Allowed
	for _, o := range outcomes {
		if o.Period != nil && o.Period.OptionName != "" {
			option, _ := m.rule.Option(o.Period.OptionName)
			allowed = option.Allowed
		}
	}
	vendor := m.rule.VendorName
	text := withoutQuotes(value.typed) + " is not known here. "
	switch reason {
	case MayBeOver:
		shortest, _ := inUnits(allowed.Min, allowed.Unit)
		return text + fmt.Sprintf("%s accepts %d to %s.", vendor, shortest, lengthOf(allowed.Max, allowed.Unit))
	case TimeOver:
		return text + fmt.Sprintf("%s is the longest period %s accepts.", lengthOf(allowed.Max, allowed.Unit), vendor)
	}
	return text + fmt.Sprintf("%s is the shortest period %s accepts.", lengthOf(allowed.Min, allowed.Unit), vendor)
}

// inUnits gives a number of an option in days, hours, minutes or seconds. Its own
// unit may be another one, such as a week.
func inUnits(number int, unit time.Duration) (int, string) {
	for _, u := range []struct {
		length time.Duration
		name   string
	}{{24 * time.Hour, "day"}, {time.Hour, "hour"}, {time.Minute, "minute"}, {time.Second, "second"}} {
		if unit%u.length == 0 {
			return number * int(unit/u.length), u.name
		}
	}
	panic("a period has no whole seconds")
}

func lengthOf(number int, unit time.Duration) string {
	count, name := inUnits(number, unit)
	if count == 1 {
		return "1 " + name
	}
	return fmt.Sprintf("%d %ss", count, name)
}

// addSource keeps the quotes of one heading together, and each quote once.
func (r *rows) addSource(heading string, evidence ...rules.Evidence) {
	end := len(r.sources)
	for i, source := range r.sources {
		if source.Claim == heading {
			end = i + 1
		}
	}
	for _, e := range evidence {
		source := Source{Claim: heading, Evidence: e}
		if !slices.Contains(r.sources, source) {
			r.sources = slices.Insert(r.sources, end, source)
			end++
		}
	}
}

// isOld says whether anything behind the output was checked too long ago. Days
// are compared as dates, so the hour does not matter.
func (r rows) isOld(today time.Time) bool {
	last := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC).Add(-oldAfter)
	old := func(d rules.Date) bool {
		return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC).Before(last)
	}
	hasOldCommand := slices.ContainsFunc(slices.Concat(r.checks, r.steps, r.notes), func(x row) bool {
		return x.command != nil && (old(x.command.CommandEvidence.CheckedOn) ||
			x.command.OutputEvidence != nil && old(x.command.OutputEvidence.CheckedOn))
	})
	return hasOldCommand ||
		slices.ContainsFunc(r.sources, func(s Source) bool { return old(s.Evidence.CheckedOn) }) ||
		slices.ContainsFunc(r.pages, func(p rules.PageRead) bool { return old(p.ReadOn) })
}
