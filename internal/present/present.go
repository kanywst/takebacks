// Package present writes an answer as text. It decides nothing about the command.
package present

import (
	"slices"
	"strings"

	"github.com/kanywst/takebacks/internal/engine"
	"github.com/kanywst/takebacks/internal/rules"
	"github.com/kanywst/takebacks/internal/safe"
)

const (
	reports = "https://github.com/kanywst/takebacks/issues"
	notice  = "Information from vendor documentation, not a guarantee."
	notSafe = "This does not mean it is safe. Check the documentation before you run it."

	green  = "\x1b[1;32m"
	yellow = "\x1b[1;33m"
	red    = "\x1b[1;31m"
	normal = "\x1b[0m"
)

// Answer gives the whole output for an answer. With colour, the first answer word
// is coloured and nothing else.
func Answer(answer engine.Answer, colour bool) string {
	answer = withoutPasswords(answer)
	var p page
	p.paragraph(safe.Make(opening(answer)))
	for i, result := range answer.Results {
		if len(answer.Results) > 1 {
			p.heading(answer, i)
		}
		if saysNothing(result) {
			p.dontKnow(result.Reason)
		} else {
			p.rows(answer, result)
		}
	}
	hasLimit := func(r engine.ThingResult) bool { return r.Limit != nil }
	if !answer.RanGiven && slices.ContainsFunc(answer.Results, hasLimit) {
		p.end()
		p.write(safe.Make("Already ran it? Add --ran 2h to see the time left."))
		p.end()
	}
	if needsNotice(answer) {
		p.end()
		p.write(safe.Make(notice))
		p.end()
	}
	output := p.out.String()
	if colour {
		word, code := answerWord(answer.Results[0].Verdict)
		output = code + word + normal + strings.TrimPrefix(output, word)
	}
	return output
}

// withoutPasswords changes only the parts of the command that led to the answer.
// The names of things stay as typed, because the undo steps need them.
func withoutPasswords(answer engine.Answer) engine.Answer {
	answer.Results = slices.Clone(answer.Results)
	for i := range answer.Results {
		r := &answer.Results[i]
		r.Part, r.BeforePart = safe.WithoutPassword(r.Part), safe.WithoutPassword(r.BeforePart)
	}
	return answer
}

// opening gives the first line in one piece. It names the things of the first
// result when the other results do not say the same.
func opening(answer engine.Answer) string {
	line := lineFor(answer, answer.Results[0])
	for _, other := range answer.Results[1:] {
		if lineFor(answer, other) != line {
			return line + " (" + namesOf(answer.Results[0]) + ")"
		}
	}
	return line
}

func lineFor(answer engine.Answer, r engine.ThingResult) string {
	word, _ := answerWord(r.Verdict)
	return word + " " + statement(answer, r)
}

func namesOf(r engine.ThingResult) string { return join(cutNames(r.Things)) }

// join has to do the same as the engine does in a loss.
func join(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	last := len(names) - 1
	return strings.Join(names[:last], ", ") + " and " + names[last]
}

func cutNames(names []string) []string {
	short := make([]string, len(names))
	for i, name := range names {
		short[i] = safe.Cut(name).String()
	}
	return short
}

// heading stands above each of several results. What the first one says stands in
// the first line already.
func (p *page) heading(answer engine.Answer, i int) {
	text := namesOf(answer.Results[i]) + ":"
	if i > 0 {
		text += " " + lineFor(answer, answer.Results[i])
	}
	p.end()
	p.paragraph(safe.Make(text))
}

// saysNothing is true for a don't know that shows nothing from a rule. What may be
// over still shows the way back.
func saysNothing(r engine.ThingResult) bool {
	return r.Verdict == engine.DontKnow && r.Reason != engine.MayBeOver
}

func needsNotice(answer engine.Answer) bool {
	return slices.ContainsFunc(answer.Results, func(r engine.ThingResult) bool {
		return len(r.Sources) > 0 || len(r.UndoSteps) > 0
	})
}

func answerWord(v engine.Verdict) (word, colour string) {
	switch v {
	case engine.Yes:
		return "YES", green
	case engine.Until:
		return "UNTIL", green
	case engine.If:
		return "IF", yellow
	case engine.No:
		return "NO", red
	case engine.DontKnow:
		return "DON'T KNOW", yellow
	}
	panic("there is no such answer")
}

func (p *page) dontKnow(reason engine.Reason) {
	lines := []string{notSafe}
	switch {
	case reason == engine.NoRule:
		lines = append(lines, "Report a missing rule: "+reports)
	case ruleMayBeAtFault(reason):
		lines = append(lines, "Report a wrong rule: "+reports)
	}
	p.end()
	for _, line := range lines {
		p.out.WriteString(labelIndent)
		p.write(safe.Make(line))
		p.end()
	}
}

func ruleMayBeAtFault(reason engine.Reason) bool {
	return slices.Contains([]engine.Reason{
		engine.NoRule, engine.UnknownOption, engine.UnexpectedWord, engine.PlaceOption, engine.CaseNotCovered,
	}, reason)
}

func (p *page) rows(answer engine.Answer, r engine.ThingResult) {
	rows := []struct {
		label string
		lines []line
	}{
		{"check", checks(r.Checks, answer.RanGiven)},
		{"undo", undo(r)},
		{"lost", losses(r)},
		{"note", shown(cutWords(r.Notes))},
		{"tried", tried(r.Tried)},
		{"source", sources(r)},
	}
	isFirst := true
	for _, row := range rows {
		if len(row.lines) == 0 {
			continue
		}
		if isFirst {
			p.end()
			isFirst = false
		}
		p.row(row.label, row.lines)
	}
}

func checks(all []engine.Shown, ranGiven bool) []line {
	var lines []line
	// When nothing can be checked at all, it does not matter when.
	hasCommand := slices.ContainsFunc(all, func(check engine.Shown) bool { return check.Command != "" })
	for i, check := range all {
		start := ""
		if !ranGiven && hasCommand {
			start = "before you run it: "
			if check.Moment == rules.AfterRun {
				start = "already ran it: "
			}
		}
		if i == 0 || !sameQuestion(check, all[i-1]) {
			question, rest, more := strings.Cut(check.Text, "? ")
			if more {
				lines = append(lines, text(start+question+"?"), text(rest))
			} else {
				lines = append(lines, text(start+check.Text))
			}
		}
		if check.Command != "" {
			lines = append(lines, commandOrLink(check.Command))
		}
		if check.ShowsOnlyNow && (i+1 == len(all) || !sameQuestion(check, all[i+1])) {
			lines = append(lines, text("this shows the setting now, not when the command ran"))
		}
	}
	return lines
}

func sameQuestion(a, b engine.Shown) bool {
	return a.Text == b.Text && a.Moment == b.Moment && a.ShowsOnlyNow == b.ShowsOnlyNow
}

func undo(r engine.ThingResult) []line {
	steps := shown(r.UndoSteps)
	if r.Reason == engine.MayBeOver {
		steps = append([]line{text("try it now, it may still work:")}, steps...)
	}
	return steps
}

// cutWords cuts the open word that a note is about, as it is cut everywhere else.
func cutWords(notes []engine.Shown) []engine.Shown {
	notes = slices.Clone(notes)
	for i, note := range notes {
		if end := strings.LastIndex(note.Text, engine.NotKnownHere); end >= 0 {
			notes[i].Text = safe.Cut(note.Text[:end]).String() + note.Text[end:]
		}
	}
	return notes
}

// shown writes a text once when several commands follow for it.
func shown(all []engine.Shown) []line {
	var lines []line
	for i, s := range all {
		if s.Text != "" && (i == 0 || s.Text != all[i-1].Text) {
			lines = append(lines, text(s.Text))
		}
		if s.Command != "" {
			lines = append(lines, commandOrLink(s.Command))
		}
	}
	return lines
}

// losses cuts long names. The commands have the whole ones. All names stand
// together in a loss, so one look at each of them is enough.
func losses(r engine.ThingResult) []line {
	names, short := join(r.Things), namesOf(r)
	var lines []line
	for _, loss := range r.Losses {
		if names != short {
			loss = strings.ReplaceAll(loss, names, short)
		}
		lines = append(lines, text(loss))
	}
	return lines
}

func tried(t *rules.Tried) []line {
	if t == nil {
		return nil
	}
	switch t.State {
	case rules.TriedYes:
		return []line{text("yes, on " + t.On.String() + " with " + t.With)}
	case rules.TriedNo:
		return []line{text("no")}
	case rules.NotOnARealAccount:
		return []line{text("no, not on a real account")}
	}
	panic("nothing says whether the undo was tried")
}

func sources(r engine.ThingResult) []line {
	var lines []line
	heading := func(s string) {
		if len(lines) > 0 {
			lines = append(lines, text("")) // an empty line between two blocks
		}
		lines = append(lines, text(s+":"))
	}
	for i, source := range r.Sources {
		if i == 0 || source.Claim != r.Sources[i-1].Claim {
			heading(source.Claim)
		}
		lines = append(lines,
			text(`"`+source.Evidence.Quote+`"`),
			commandOrLink(source.Evidence.Page),
			text("checked "+source.Evidence.CheckedOn.String()))
	}
	if len(r.PagesRead) > 0 {
		heading("pages read, none mentions a way back without a backup")
	}
	for _, read := range r.PagesRead {
		lines = append(lines, commandOrLink(read.Page), text("read "+read.ReadOn.String()))
	}
	return lines
}
