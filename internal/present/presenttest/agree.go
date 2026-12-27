package presenttest

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/kanywst/takebacks/internal/safe"
)

// The texts around the facts. The JSON says the same with its fields.
const (
	beforeRun   = "before you run it: "
	afterRun    = "already ran it: "
	onlyNow     = "this shows the setting now, not when the command ran"
	tryItNow    = "try it now, it may still work:"
	pagesRead   = "pages read, none mentions a way back without a backup:"
	alreadyRan  = "Already ran it? Add --ran 2h to see the time left."
	notKnown    = " is not known here. " // the word in front of it is cut in the text
	missingRule = "Report a missing rule: "
	wrongRule   = "Report a wrong rule: "
)

var labels = []string{"check", "undo", "lost", "note", "tried", "source"}

// Agree says where the text and the JSON of one answer differ. It looks for every
// line of the text in the JSON, and for every fact of the JSON in the text.
func Agree(text, content string) error {
	object, err := Read(content)
	if err != nil {
		return err
	}
	if len(object.Results) == 0 {
		return fmt.Errorf("the JSON has no result")
	}
	if got, want := FirstLine(text), clean(object.FirstLine); got != want {
		return fmt.Errorf("the first line of the text is %q, and the JSON has %q", got, want)
	}
	if err := sameAtTheTop(object); err != nil {
		return err
	}
	r := reader{object: object, facts: factsOf(object.Results[0])}
	_, rest, hasMore := strings.Cut(text, "\n\n")
	if !hasMore {
		return r.end()
	}
	for paragraph := range strings.SplitSeq(strings.TrimSuffix(rest, "\n"), "\n\n") {
		if err := r.paragraph(paragraph); err != nil {
			return err
		}
	}
	return r.end()
}

func sameAtTheTop(object Object) error {
	first := object.Results[0]
	if object.Answer != first.Answer || object.Reason != first.Reason || !samePart(object.Part, first.Part) {
		return fmt.Errorf("the top of the JSON is not its first result")
	}
	return tells(object.FirstLine, first)
}

func samePart(a, b *string) bool {
	return a == b || a != nil && b != nil && *a == *b
}

// reader goes through the text below the first line.
type reader struct {
	object Object
	facts  map[string]*row // of the result that the text is at
	lines  []string        // the first line of each result
	label  string

	asksForRan, hasNotice, hasReport bool
}

// row has the texts that may stand under one label.
type row struct {
	fits map[string][]*fact
	all  []*fact
}

type fact struct {
	text  string
	found bool
}

func (r *row) add(forms ...string) {
	if forms[0] == "" {
		return
	}
	one := &fact{text: forms[0]}
	r.all = append(r.all, one)
	for _, form := range forms {
		r.fits[clean(form)] = append(r.fits[clean(form)], one)
	}
}

// addPointer leaves out what is null.
func (r *row) addPointer(text *string) {
	if text != nil {
		r.add(*text)
	}
}

// clean makes a text of the JSON look as it does in the text output.
func clean(text string) string { return oneLine(safe.Make(text).String()) }

func (r *reader) paragraph(text string) error {
	if !strings.HasPrefix(text, " ") {
		r.label = ""
		return r.single(oneLine(text))
	}
	var lines []string
	for line := range strings.SplitSeq(text, "\n") {
		if label := labelOf(line); label != "" {
			if err := r.row(lines); err != nil {
				return err
			}
			r.label, lines = label, nil
			line = strings.Repeat(" ", 10) + line[10:]
		} else if !strings.HasPrefix(line, strings.Repeat(" ", 10)) {
			r.label = ""
		}
		lines = append(lines, line)
	}
	return r.row(lines)
}

func labelOf(line string) string {
	for _, label := range labels {
		if len(line) > 10 && line[:10] == fmt.Sprintf("  %-8s", label) {
			return label
		}
	}
	return ""
}

// single is a paragraph without an indent: a heading, or a line at the end.
func (r *reader) single(line string) error {
	switch notice := r.object.Notice; {
	case line == alreadyRan:
		r.asksForRan = true
		return nil
	case notice != nil && line == clean(*notice):
		r.hasNotice = true
		return nil
	case len(r.object.Results) == 1 || len(r.lines) == len(r.object.Results):
		return fmt.Errorf("the JSON does not have the line %q", line)
	}
	i := len(r.lines)
	if i > 0 {
		if err := r.allFound(); err != nil {
			return err
		}
		r.facts = factsOf(r.object.Results[i])
	}
	result := r.object.Results[i]
	own, ok := strings.CutPrefix(line, clean(names(result.Things)+":"))
	own = strings.TrimSpace(own)
	if !ok || (i == 0) != (own == "") {
		return fmt.Errorf("the line %q is not the heading of results[%d]", line, i)
	}
	r.lines = append(r.lines, own)
	if i == 0 {
		return nil
	}
	return tells(own, result)
}

// row looks for the lines under a label. A line that is too long goes on in the
// next ones, so they are joined until they are a fact.
func (r *reader) row(lines []string) error {
	name := r.label
	if name == "" {
		name = "note" // the lines of a don't know have no label
	}
	facts := r.facts[name]
	for len(lines) > 0 {
		joined, count := "", 0
		var found []*fact
		for found == nil && count < len(lines) {
			joined = strings.TrimSpace(joined + " " + oneLine(lines[count]))
			count++
			found = facts.fits[joined]
			if r.label == "" && r.isReport(joined) {
				r.hasReport = true
				found = []*fact{{}}
			}
		}
		if found == nil {
			return fmt.Errorf("the JSON does not have the line %q of the row %q", oneLine(lines[0]), name)
		}
		for _, one := range found {
			one.found = true
		}
		lines = lines[count:]
	}
	return nil
}

func (r *reader) isReport(line string) bool {
	if r.object.Report == nil {
		return false
	}
	return line == missingRule+*r.object.Report || line == wrongRule+*r.object.Report
}

func (r *reader) allFound() error {
	for _, label := range labels {
		for _, one := range r.facts[label].all {
			if !one.found {
				return fmt.Errorf("the text does not have %q of the row %q", one.text, label)
			}
		}
	}
	return nil
}

func (r *reader) end() error {
	if err := r.allFound(); err != nil {
		return err
	}
	hasOpenEnd := slices.ContainsFunc(r.object.Results, func(x Result) bool { return x.PeriodSeconds != nil && x.Until == nil })
	switch {
	case r.asksForRan != hasOpenEnd:
		return fmt.Errorf("the line about --ran is there: %v", r.asksForRan)
	case r.hasNotice != (r.object.Notice != nil):
		return fmt.Errorf("the notice is there: %v", r.hasNotice)
	case r.hasReport != (r.object.Report != nil):
		return fmt.Errorf("the link for a report is there: %v", r.hasReport)
	case len(r.object.Results) == 1:
		return nil
	case len(r.lines) != len(r.object.Results):
		return fmt.Errorf("the text has %d results, and the JSON %d", len(r.lines), len(r.object.Results))
	}
	first := clean(r.object.FirstLine)
	differs := func(line string) bool {
		return slices.ContainsFunc(r.lines[1:], func(other string) bool { return other != line })
	}
	without, hasNames := strings.CutSuffix(first, " "+clean("("+names(r.object.Results[0].Things)+")"))
	if differs(first) && (!hasNames || !differs(without)) {
		return fmt.Errorf("the first line %q names the wrong things, or names them without need", first)
	}
	return nil
}

// factsOf gives what the rows of one result have to show.
func factsOf(r Result) map[string]*row {
	rows := map[string]*row{}
	for _, label := range labels {
		rows[label] = &row{fits: map[string][]*fact{}}
	}
	addChecks(rows["check"], r)
	if r.Undo != nil && r.Reason == "may-be-over" {
		rows["undo"].add(tryItNow)
	}
	for _, step := range r.Undo {
		rows["undo"].addPointer(step.Text)
		rows["undo"].addPointer(step.Command)
	}
	long, short := joined(r.Things), names(r.Things)
	for _, loss := range r.Lost {
		rows["lost"].add(strings.ReplaceAll(loss, long, short), loss)
	}
	for _, note := range r.Note {
		if note.Text != nil {
			if end := strings.LastIndex(*note.Text, notKnown); end >= 0 {
				rows["note"].add(safe.Cut((*note.Text)[:end]).String() + (*note.Text)[end:])
			} else {
				rows["note"].add(*note.Text)
			}
		}
		rows["note"].addPointer(note.Command)
	}
	if r.Tried != nil {
		rows["tried"].add(tried(r))
	}
	for _, s := range r.Sources {
		for _, text := range []string{s.Claim + ":", `"` + s.Quote + `"`, s.Page, "checked " + s.Checked} {
			rows["source"].add(text)
		}
	}
	if r.PagesRead != nil {
		rows["source"].add(pagesRead)
	}
	for _, p := range r.PagesRead {
		rows["source"].add(p.Page)
		rows["source"].add("read " + p.Read)
	}
	return rows
}

func addChecks(row *row, r Result) {
	if r.Check == nil {
		return
	}
	all := slices.Concat(r.Check.Before, r.Check.After)
	hasCommand := slices.ContainsFunc(all, func(c CheckLine) bool { return c.Command != nil })
	add := func(checks []CheckLine, start string, mayStandAlone bool) {
		for _, check := range checks {
			question, rest, more := strings.Cut(check.Text, "? ")
			if more {
				question += "?"
				row.add(rest)
			}
			switch {
			case !hasCommand:
				row.add(question)
			case mayStandAlone:
				row.add(question, start+question)
			default:
				row.add(start + question)
			}
			row.addPointer(check.Command)
		}
	}
	add(r.Check.Before, beforeRun, false)
	// Without a check for before, the JSON does not say whether --ran was given.
	add(r.Check.After, afterRun, r.Check.Before == nil)
	if slices.ContainsFunc(all, func(c CheckLine) bool { return c.ShowsOnlyNow }) {
		row.add(onlyNow)
	}
}

func tried(r Result) string {
	switch *r.Tried {
	case "yes":
		on, with := "?", "?"
		if r.TriedOn != nil {
			on = *r.TriedOn
		}
		if r.TriedWith != nil {
			with = *r.TriedWith
		}
		return "yes, on " + on + " with " + with
	case "not-on-a-real-account":
		return "no, not on a real account"
	}
	return *r.Tried
}

// names joins the names as a heading does, each cut.
func names(things []string) string {
	short := make([]string, len(things))
	for i, thing := range things {
		short[i] = safe.Cut(thing).String()
	}
	return joined(short)
}

func joined(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	last := len(names) - 1
	return strings.Join(names[:last], ", ") + " and " + names[last]
}

// tells looks for the facts of a result in its first line.
func tells(line string, r Result) error {
	needs := []string{}
	if r.Condition != nil {
		needs = append(needs, *r.Condition)
	}
	if r.Part != nil && r.Reason != "unclosed-quote" && !hasPart(line, *r.Part) {
		return fmt.Errorf("the line %q does not name %q", line, *r.Part)
	}
	isOpen := r.Reason == "may-be-over"
	switch {
	case isOpen && r.UntilLatest != nil:
		needs = append(needs, minuteOf(*r.UntilLatest))
	case isOpen && r.PeriodSeconds != nil:
		needs = append(needs, length(*r.PeriodSeconds))
	case r.Until != nil:
		needs = append(needs, minuteOf(*r.Until))
	case r.PeriodSeconds != nil:
		needs = append(needs, length(*r.PeriodSeconds)+" after you run it")
	}
	if r.Until != nil && r.SecondsLeft != nil && r.Answer != "NO" {
		needs = append(needs, "("+left(*r.SecondsLeft))
	}
	if !strings.HasPrefix(line, r.Answer+" ") {
		return fmt.Errorf("the line %q does not start with %s", line, r.Answer)
	}
	for _, need := range needs {
		if !strings.Contains(clean(line), clean(need)) {
			return fmt.Errorf("the line %q does not say %q", line, need)
		}
	}
	mayBeLonger := r.AtLeast != nil && *r.AtLeast && !isOpen
	if strings.Contains(line, "at least ") != mayBeLonger {
		return fmt.Errorf("at_least is %v, and the line is %q", mayBeLonger, line)
	}
	return nil
}

func hasPart(line, part string) bool {
	forms := []string{part}
	if name, ok := map[string]string{"\n": "a line break", "$(": "$( )", "`": "` `"}[part]; ok {
		forms = append(forms, name)
	}
	if inner, ok := strings.CutPrefix(part, `"`); ok {
		forms = append(forms, strings.TrimSuffix(inner, `"`)) // some lines show it without its quotes
	}
	return slices.ContainsFunc(forms, func(form string) bool {
		return strings.Contains(clean(line), oneLine(safe.Cut(form).String()))
	})
}

func minuteOf(moment string) string {
	t, err := time.Parse(time.RFC3339, moment)
	if err != nil {
		return err.Error()
	}
	return t.Format("2006-01-02 15:04 ") + moment[len(moment)-len("+09:00"):]
}

var lengths = []struct {
	seconds int64
	name    string
}{{24 * 60 * 60, "day"}, {60 * 60, "hour"}, {60, "minute"}}

// length is given in the largest unit that is exact.
func length(seconds int64) string {
	for _, unit := range lengths {
		if seconds%unit.seconds == 0 {
			return counted(seconds/unit.seconds, unit.name)
		}
	}
	return counted(seconds/60, "minute")
}

// left gives only the largest unit.
func left(seconds int64) string {
	for _, unit := range lengths {
		if seconds >= unit.seconds {
			return counted(seconds/unit.seconds, unit.name) + " "
		}
	}
	return "less than 1 minute"
}

func counted(number int64, unit string) string {
	if number == 1 {
		return "1 " + unit
	}
	return fmt.Sprintf("%d %ss", number, unit)
}
