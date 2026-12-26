// Package present writes an answer as text. It decides nothing about the command.
package present

import (
	"strings"

	"github.com/kanywst/takebacks/internal/engine"
	"github.com/kanywst/takebacks/internal/rules"
	"github.com/kanywst/takebacks/internal/safe"
)

const (
	reports = "https://github.com/kanywst/takebacks/issues"
	notice  = "Information from vendor documentation, not a guarantee."

	green  = "\x1b[1;32m"
	yellow = "\x1b[1;33m"
	red    = "\x1b[1;31m"
	normal = "\x1b[0m"
)

// Answer gives the whole output for an answer. With colour, the answer word is
// coloured and nothing else.
func Answer(answer engine.Answer, colour bool) string {
	result := answer.Results[0]
	word, code := answerWord(result.Verdict)
	var p page
	p.paragraph(safe.Make(word + " " + statement(answer, result)))
	if result.Verdict == engine.DontKnow {
		p.dontKnow(result.Reason)
	} else {
		p.rows(answer, result)
	}
	if result.Limit != nil && !answer.RanGiven {
		p.end()
		p.write(safe.Make("Already ran it? Add --ran 2h to see the time left."))
		p.end()
	}
	if len(result.Sources) > 0 || len(result.UndoSteps) > 0 {
		p.end()
		p.write(safe.Make(notice))
		p.end()
	}
	output := p.out.String()
	if colour {
		output = code + word + normal + strings.TrimPrefix(output, word)
	}
	return output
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
	lines := []string{"This does not mean it is safe. Check the documentation before you run it."}
	switch reason {
	case engine.NoRule:
		lines = append(lines, "Report a missing rule: "+reports)
	case engine.UnknownOption, engine.UnexpectedWord, engine.PlaceOption, engine.CaseNotCovered:
		lines = append(lines, "Report a wrong rule: "+reports)
	}
	p.end()
	for _, line := range lines {
		p.out.WriteString(labelIndent)
		p.write(safe.Make(line))
		p.end()
	}
}

func (p *page) rows(answer engine.Answer, r engine.ThingResult) {
	rows := []struct {
		label string
		lines []line
	}{
		{"check", checks(r.Checks, answer.RanGiven)},
		{"undo", shown(r.UndoSteps)},
		{"lost", losses(r)},
		{"note", shown(r.Notes)},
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
	for _, check := range all {
		start := ""
		if !ranGiven {
			start = "before you run it: "
			if check.Moment == rules.AfterRun {
				start = "already ran it: "
			}
		}
		question, rest, more := strings.Cut(check.Text, "? ")
		if more {
			lines = append(lines, text(start+question+"?"), text(rest))
		} else {
			lines = append(lines, text(start+check.Text))
		}
		if check.Command != "" {
			lines = append(lines, commandOrLink(check.Command))
		}
		if check.ShowsOnlyNow {
			lines = append(lines, text("this shows the setting now, not when the command ran"))
		}
	}
	return lines
}

func shown(all []engine.Shown) []line {
	var lines []line
	for _, s := range all {
		if s.Text != "" {
			lines = append(lines, text(s.Text))
		}
		if s.Command != "" {
			lines = append(lines, commandOrLink(s.Command))
		}
	}
	return lines
}

// losses cuts a long name. The commands have the whole one.
func losses(r engine.ThingResult) []line {
	var lines []line
	for _, loss := range r.Losses {
		for _, name := range r.Things {
			if short := safe.Cut(name).String(); short != name {
				loss = strings.ReplaceAll(loss, name, short)
			}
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
