package engine

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kanywst/takebacks/internal/demo"
	"github.com/kanywst/takebacks/internal/rules"
	"github.com/kanywst/takebacks/internal/shell"
)

func TestASignThatIsNotCovered(t *testing.T) {
	checkRefusals(t, askSecond, []badCall{
		{"demo clear north :lamp", "case-not-covered", ":lamp", ""},
		{"demo clear north la:mp", "case-not-covered", "la:mp", ""},
		{"demo clear north lamp:", "case-not-covered", "lamp:", ""},
		{"demo clear north :", "case-not-covered", ":", ""},
		{"demo clear north 'la*mp'", "case-not-covered", "la*mp", ""},
		{"demo clear north lamp vase:x", "case-not-covered", "vase:x", ""},
		{"demo clear north vase:x lamp", "case-not-covered", "vase:x", ""},
		{"demo clear north lamp:x --purge", "case-not-covered", "lamp:x", ""},
		// No pattern fits this one, but the sign says more.
		{"demo clear north a/b:c", "case-not-covered", "a/b:c", ""},
		{"demo clear north a/b", "value-not-accepted", "a/b", ""},
		// Only what is certain is looked at.
		{`demo clear north "lamp:$X"`, "case-not-covered", `"lamp:$X"`, ""},
		// These can become several words, which is asked first.
		{"demo clear north lamp*", "wildcard", "lamp*", ""},
		{"demo clear north lamp:$X", "unquoted-variable", "lamp:$X", ""},
		// Another rule does not have these signs.
		{"demo drop lamp:x", "value-not-accepted", "lamp:x", ""},
	})
	if got := onlyResult(t, askSecond("demo drop 'lamp*'", nil)); got.Verdict != Until {
		t.Errorf("another rule: got %v %q", got.Verdict, got.Reason)
	}
}

func TestASignInTheValueOfAnOption(t *testing.T) {
	all := demo.Second().All()
	rule := all[slices.IndexFunc(all, func(r rules.Rule) bool { return r.CommandName == "demo expire" })]
	rule.Things.SignsNotCovered = "+"
	ask := func(command string, ranAt *time.Time) Answer {
		return Ask(Question{CommandText: command, RanAt: ranAt, Now: now, Zone: zone}, rules.New(rule))
	}
	checkRefusals(t, ask, []badCall{
		{"demo expire --name a+b", "case-not-covered", "a+b", ""},
		{"demo expire --name=+a", "case-not-covered", "+a", ""},
	})
	if got := onlyResult(t, ask("demo expire --name a", nil)); got.Verdict != Until {
		t.Errorf("without a sign: got %v %q", got.Verdict, got.Reason)
	}
}

// namePosition is a name in a call and a position in it where a sign may stand.
type namePosition struct {
	before, name, after string // the call around the name
	at                  int
}

// with writes the call with another text in place of the name.
func (p namePosition) with(text string) string { return p.before + text + p.after }

// signPositions gives the start, the middle and the end of each part of each name.
func signPositions(t *testing.T, c called, call string) []namePosition {
	t.Helper()
	m, problem := match(shell.Read(call).Words, c.rules)
	if problem != nil {
		t.Fatalf("%s: got %+v", call, problem)
	}
	var all []namePosition
	for _, thing := range m.things {
		at := strings.LastIndex(call, thing.typed)
		before, after := call[:at], call[at+len(thing.typed):]
		start := 0
		for _, part := range thing.parts[:len(thing.parts)-1] { // the last one is the whole thing
			start += strings.Index(thing.typed[start:], part.text)
			end := start + len(part.text)
			for _, position := range []int{start, (start + end) / 2, end} {
				all = append(all, namePosition{before, thing.typed, after, position})
			}
			start = end
		}
	}
	return all
}

// signProblem says what is wrong with the answer for a name with a sign.
func signProblem(got ThingResult, name string) string {
	switch {
	case got.Verdict != DontKnow || got.Reason != CaseNotCovered:
		return "it gets another answer"
	case got.Part != name:
		return "another part is named"
	case len(commandsOf(got)) > 0:
		return "it shows a command"
	}
	return ""
}

// hiddenSignProblem compares the answer for a name in which a sign may be hidden
// with the one for a plain name.
func hiddenSignProblem(plain, hidden ThingResult, name string) string {
	if helped(plain, hidden) {
		return "it gets a better answer"
	}
	for _, step := range hidden.UndoSteps {
		if strings.Contains(step.Command, name) {
			return "an undo step has the name"
		}
	}
	return ""
}

// takesMore says whether the rule still takes a name after those in the call.
func takesMore(rule rules.Rule, call string, c called) bool {
	named := len(c.ask(call, nil).Results[0].Things)
	return rule.Things.TakenFrom == rules.Words && named > 0 && (rule.Things.Max == 0 || named < rule.Things.Max)
}

func TestEverySignInEveryPosition(t *testing.T) {
	asked := map[string]bool{}
	for _, c := range everyCatalogue() {
		for _, rule := range c.rules.All() {
			for _, call := range c.calls[rule.CommandName] {
				if rule.Things.SignsNotCovered == "" {
					continue
				}
				plain := c.ask(call, nil).Results[0]
				for _, p := range signPositions(t, c, call) {
					start, end := p.name[:p.at], p.name[p.at:]
					for _, sign := range strings.Split(rule.Things.SignsNotCovered, "") {
						asked[rule.CommandName+" "+sign] = true
						name := start + sign + end
						calls := []string{p.with(inSingleQuotes(name))}
						if takesMore(rule, call, c) {
							calls = append(calls, p.with(p.name+" "+inSingleQuotes(name)))
						}
						for _, call := range calls {
							if problem := signProblem(c.ask(call, nil).Results[0], name); problem != "" {
								t.Errorf("%s: %s", call, problem)
							}
						}
						for _, hidden := range []string{start + `"$X"` + end, `"` + start + "${X}" + sign + end + `"`} {
							if problem := hiddenSignProblem(plain, c.ask(p.with(hidden), nil).Results[0], p.name); problem != "" {
								t.Errorf("%s: %s", p.with(hidden), problem)
							}
						}
					}
				}
			}
			for _, sign := range strings.Split(rule.Things.SignsNotCovered, "") {
				if !asked[rule.CommandName+" "+sign] {
					t.Errorf("%s: no good call has a name for the sign %s", rule.CommandName, sign)
				}
			}
		}
	}
	if len(asked) < 2 {
		t.Errorf("only %d signs were asked", len(asked))
	}
}

func TestAWrongAnswerForASignIsNoticed(t *testing.T) {
	good := ThingResult{Reason: CaseNotCovered, Part: "a:b"}
	if problem := signProblem(good, "a:b"); problem != "" {
		t.Error(problem)
	}
	undo := []Shown{{Command: "demo restore a:b"}}
	for name, wrong := range map[string]ThingResult{
		"an answer":      {Verdict: Until, Reason: TimeLimit},
		"another reason": {Reason: ValueNotAccepted, Part: "a:b"},
		"another part":   {Reason: CaseNotCovered, Part: "a"},
		"a command":      {Reason: CaseNotCovered, Part: "a:b", UndoSteps: undo},
	} {
		if signProblem(wrong, "a:b") == "" {
			t.Errorf("%s: this has to be refused", name)
		}
	}
	plain := ThingResult{Verdict: If}
	for name, wrong := range map[string]ThingResult{
		"a better answer": {Verdict: Until}, "a step with the name": {Verdict: If, UndoSteps: undo},
	} {
		if hiddenSignProblem(plain, wrong, "a:b") == "" {
			t.Errorf("%s: this has to be refused", name)
		}
	}
	if problem := hiddenSignProblem(plain, ThingResult{Verdict: If, UndoSteps: []Shown{{Command: "demo restore <thing>"}}}, "a:b"); problem != "" {
		t.Error(problem)
	}
}

// What a variable holds is not known, so the answer is that of a plain name, and
// the undo step keeps its placeholder.
func TestASignThatNobodyCanSee(t *testing.T) {
	want := onlyResult(t, askSecond("demo clear north lamp", nil))
	if want.Verdict != If {
		t.Fatalf("got %v %q", want.Verdict, want.Reason)
	}
	for _, name := range []string{`"la$X"`, `la"$X"mp`, `"la$X:mp"`, `"la$X*"`} {
		got := onlyResult(t, askSecond("demo clear north "+name, nil))
		if got.Verdict != If || got.Condition != want.Condition || !slices.Equal(undoCommands(got), []string{"demo restore <thing> --from north"}) {
			t.Errorf("%s: got %v %q with %q", name, got.Verdict, got.Reason, undoCommands(got))
		}
	}
}
