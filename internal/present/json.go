package present

import (
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/kanywst/takebacks/internal/engine"
	"github.com/kanywst/takebacks/internal/rules"
	"github.com/kanywst/takebacks/internal/safe"
)

// The types below have the fields of docs/answer.schema.json, in its order. What
// is nil becomes null.

type document struct {
	Format    int        `json:"format"`
	Answer    string     `json:"answer"`
	Reason    string     `json:"reason"`
	Part      *string    `json:"part"`
	FirstLine string     `json:"first_line"`
	Results   []oneThing `json:"results"`
	Report    *string    `json:"report"`
	Notice    *string    `json:"notice"`
}

type oneThing struct {
	Things        []string    `json:"things"`
	Answer        string      `json:"answer"`
	Reason        string      `json:"reason"`
	Part          *string     `json:"part"`
	Condition     *string     `json:"condition"`
	PeriodSeconds *int64      `json:"period_seconds"`
	AtLeast       *bool       `json:"at_least"`
	Until         *string     `json:"until"`
	UntilLatest   *string     `json:"until_latest"`
	SecondsLeft   *int64      `json:"seconds_left"`
	Check         *checksJSON `json:"check"`
	Undo          []stepJSON  `json:"undo"`
	Lost          []string    `json:"lost"`
	Note          []stepJSON  `json:"note"`
	Tried         *string     `json:"tried"`
	TriedOn       *string     `json:"tried_on"`
	TriedWith     *string     `json:"tried_with"`
	Sources       []quoteJSON `json:"sources"`
	PagesRead     []pageJSON  `json:"pages_read"`
	CommandQuotes []proofJSON `json:"command_quotes"`
	Unknown       []string    `json:"unknown"`
}

type checksJSON struct {
	Before []checkJSON `json:"before"`
	After  []checkJSON `json:"after"`
}

type checkJSON struct {
	Text         string  `json:"text"`
	Command      *string `json:"command"`
	ShowsOnlyNow bool    `json:"shows_only_now"`
}

// stepJSON is a step or a note.
type stepJSON struct {
	Text    *string `json:"text"`
	Command *string `json:"command"`
}

type quoteJSON struct {
	Claim   string `json:"claim"`
	Quote   string `json:"quote"`
	Page    string `json:"page"`
	Checked string `json:"checked"`
}

type pageJSON struct {
	Page string `json:"page"`
	Read string `json:"read"`
}

type proofJSON struct {
	Command  string `json:"command"`
	Supports string `json:"supports"`
	Quote    string `json:"quote"`
	Page     string `json:"page"`
	Checked  string `json:"checked"`
}

// JSON gives the whole output for an answer as one object.
func JSON(answer engine.Answer) string {
	answer = withoutPasswords(answer)
	d := document{Format: 1, FirstLine: safe.Make(opening(answer)).String()}
	for _, r := range answer.Results {
		d.Results = append(d.Results, resultJSON(r))
		if r.Verdict == engine.DontKnow && ruleMayBeAtFault(r.Reason) {
			d.Report = new(reports)
		}
	}
	first := d.Results[0]
	d.Answer, d.Reason, d.Part = first.Answer, first.Reason, first.Part
	if needsNotice(answer) {
		d.Notice = new(notice)
	}
	var written strings.Builder
	encoder := json.NewEncoder(&written)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(d); err != nil {
		panic(err) // nothing in these types can fail
	}
	return safe.JSON(written.String())
}

func resultJSON(r engine.ThingResult) oneThing {
	word, _ := answerWord(r.Verdict)
	one := oneThing{
		Things: append([]string{}, r.Things...), Answer: word, Reason: string(r.Reason), Part: partJSON(r),
		Condition: textOrNull(r.Condition), Check: checkRow(r), Undo: steps(r.UndoSteps), Lost: r.Losses, Note: notes(r),
		Unknown: []string{},
	}
	if r.Limit != nil {
		one.limit(r)
	}
	if t := r.Tried; t != nil {
		one.tried(*t)
	}
	for _, s := range r.Sources {
		one.Sources = append(one.Sources, quoteJSON{s.Claim, s.Evidence.Quote, s.Evidence.Page, s.Evidence.CheckedOn.String()})
	}
	for _, p := range r.PagesRead {
		one.PagesRead = append(one.PagesRead, pageJSON{p.Page, p.ReadOn.String()})
	}
	for _, q := range r.CommandQuotes {
		supports := "command"
		if q.ForOutput {
			supports = "output"
		}
		one.CommandQuotes = append(one.CommandQuotes,
			proofJSON{q.Command, supports, q.Evidence.Quote, q.Evidence.Page, q.Evidence.CheckedOn.String()})
	}
	for _, fact := range r.Unknown {
		one.Unknown = append(one.Unknown, string(fact))
	}
	return one
}

// partJSON keeps the difference between an empty word and no word at all.
func partJSON(r engine.ThingResult) *string {
	mayBeEmpty := slices.Contains([]engine.Reason{engine.NoRule, engine.UnexpectedWord, engine.ValueNotAccepted}, r.Reason)
	if r.Part == "" && !mayBeEmpty {
		return nil
	}
	return &r.Part
}

func textOrNull(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}

// limit cuts moments to the second, so the end is never shown too late.
func (one *oneThing) limit(r engine.ThingResult) {
	inFull := func(t time.Time) *string { return new(t.Format("2006-01-02T15:04:05-07:00")) }
	l := *r.Limit
	one.PeriodSeconds, one.AtLeast = new(int64(l.Period/time.Second)), &l.AtLeast
	if l.End != nil {
		one.Until = inFull(*l.End)
	}
	if l.LatestEnd != nil {
		one.UntilLatest = inFull(*l.LatestEnd)
	}
	if l.Left != nil && r.Reason != engine.MayBeOver {
		one.SecondsLeft = new(int64(max(0, *l.Left) / time.Second))
	}
}

func (one *oneThing) tried(t rules.Tried) {
	switch t.State {
	case rules.TriedYes:
		one.Tried, one.TriedOn, one.TriedWith = new("yes"), new(t.On.String()), new(t.With)
	case rules.TriedNo:
		one.Tried = new("no")
	case rules.NotOnARealAccount:
		one.Tried = new("not-on-a-real-account")
	default:
		panic("nothing says whether the undo was tried")
	}
}

func checkRow(r engine.ThingResult) *checksJSON {
	if len(r.Checks) == 0 {
		return nil
	}
	var all checksJSON
	for _, c := range r.Checks {
		check := checkJSON{Text: c.Text, Command: textOrNull(c.Command), ShowsOnlyNow: c.ShowsOnlyNow}
		if c.Moment == rules.BeforeRun {
			all.Before = append(all.Before, check)
		} else {
			all.After = append(all.After, check)
		}
	}
	return &all
}

func steps(all []engine.Shown) []stepJSON {
	var made []stepJSON
	for _, s := range all {
		made = append(made, stepJSON{Text: textOrNull(s.Text), Command: textOrNull(s.Command)})
	}
	return made
}

// notes also has the safety line of a don't know, which the text shows without a
// label.
func notes(r engine.ThingResult) []stepJSON {
	if saysNothing(r) {
		return []stepJSON{{Text: new(notSafe)}}
	}
	return steps(r.Notes)
}
