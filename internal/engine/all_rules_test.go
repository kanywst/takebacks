package engine

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/kanywst/takebacks/internal/demo"
	"github.com/kanywst/takebacks/internal/rules"
)

// afterName gives the position behind the command name in the words of a call.
// Options with values may stand between the tool and the rest of the name.
func afterName(words []string, name string) int {
	rest := strings.Fields(name)[1:]
	for i := 1; i+len(rest) <= len(words); i++ {
		if slices.Equal(words[i:i+len(rest)], rest) {
			return i + len(rest)
		}
	}
	panic(fmt.Sprintf("%q is no call of %q", words, name))
}

func TestWhereTheCommandNameEnds(t *testing.T) {
	for call, want := range map[string]int{
		"aws s3 rm s3://b/a": 3, "aws --profile prod s3 rm s3://b/a": 5, "aws s3 rm": 3,
	} {
		if got := afterName(strings.Fields(call), "aws s3 rm"); got != want {
			t.Errorf("%s: got %d, want %d", call, got, want)
		}
	}
	if got := afterName([]string{"erase", "a"}, "erase"); got != 1 {
		t.Errorf("one word: got %d", got)
	}
}

// oneWordRule gives a test rule that a test may make wrong.
func oneWordRule(options ...rules.Option) rules.Rule {
	r := demo.OneWord().All()[0]
	r.Options = append(slices.Clone(r.Options), options...)
	return r
}

func onlySwitch(name string, effect rules.Effect) rules.Option {
	return rules.Option{
		Name: name, Spellings: []string{name}, Position: rules.AfterCommand,
		TakesValue: rules.No, Effect: effect, SelectsPlace: rules.No,
	}
}

func alone(r rules.Rule, calls ...string) called {
	return called{"made up", rules.New(r), map[string][]string{r.CommandName: calls}}
}

// lostPlaces names each good call whose answer has a command without the place.
func (c called) lostPlaces() []string {
	var lost []string
	for _, rule := range c.rules.All() {
		for _, option := range rule.Options {
			if option.SelectsPlace != rules.Yes {
				continue
			}
			for _, call := range c.calls[rule.CommandName] {
				for _, changed := range withPlace(rule, option, call) {
					before, after := c.ask(call, nil).Results[0], c.ask(changed, nil).Results[0]
					if problem := placeProblem(option.Name, before, after); problem != "" {
						lost = append(lost, changed+": "+problem)
					}
				}
			}
		}
	}
	return lost
}

const somePlace = "zz-place"

// withPlace puts the option with a value wherever the rule allows it. A call that
// has the option already is left out.
func withPlace(rule rules.Rule, option rules.Option, call string) []string {
	words := strings.Fields(call)
	var changed []string
	for _, spelling := range option.Spellings {
		if slices.ContainsFunc(words, func(word string) bool { return word == spelling || strings.HasPrefix(word, spelling+"=") }) {
			return nil
		}
		if option.StandsBefore() {
			changed = append(changed, insertAt(words, 1, spelling+" "+somePlace))
		}
		if option.StandsAfter() {
			changed = append(changed, insertAt(words, afterName(words, rule.CommandName), spelling+" "+somePlace))
		}
	}
	return changed
}

func placeProblem(option string, before, after ThingResult) string {
	if after.Reason == PlaceOption {
		return ""
	}
	commands := commandsOf(after)
	if after.Verdict != before.Verdict || after.Reason != before.Reason || len(commands) != len(commandsOf(before)) {
		return fmt.Sprintf("another answer, %q", after.Reason)
	}
	for _, command := range commands {
		if !strings.Contains(command+" ", " "+option+" "+somePlace+" ") {
			return fmt.Sprintf("the place is missing in %q", command)
		}
	}
	return ""
}

func TestThePlaceIsNeverLost(t *testing.T) {
	for _, c := range everyCatalogue() {
		for _, problem := range c.lostPlaces() {
			t.Errorf("%s: %s", c.name, problem)
		}
	}
}

func TestALostPlaceIsNoticed(t *testing.T) {
	result := func(command string) ThingResult {
		return ThingResult{Verdict: Yes, Reason: NoFixedEnd, UndoSteps: []Shown{{Command: command}}}
	}
	before := result("demo restore a")
	for name, after := range map[string]ThingResult{
		"no place":       before,
		"another place":  result("demo restore a --site other"),
		"another option": result("demo restore a --shelf " + somePlace),
		"a longer place": result("demo restore a --site " + somePlace + "-2"),
		"no command":     {Verdict: Yes, Reason: NoFixedEnd},
		"unknown":        {Reason: UnknownOption},
	} {
		if placeProblem("--site", before, after) == "" {
			t.Errorf("%s: this has to be refused", name)
		}
	}
	for _, after := range []ThingResult{result("demo restore a --site " + somePlace), {Reason: PlaceOption}} {
		if problem := placeProblem("--site", before, after); problem != "" {
			t.Errorf("%+v: %s", after, problem)
		}
	}
}

// helpfulSwitches names each good call for which --x and --no-x together give a
// better answer than one of them.
func (c called) helpfulSwitches() []string {
	var helpful []string
	for _, rule := range c.rules.All() {
		for _, pair := range opposites(rule) {
			for _, call := range c.calls[rule.CommandName] {
				words := slices.DeleteFunc(strings.Fields(call), func(word string) bool { return slices.Contains(pair[:], word) })
				position := afterName(words, rule.CommandName)
				with := func(more string) ThingResult { return c.ask(insertAt(words, position, more), nil).Results[0] }
				one, other := with(pair[0]), with(pair[1])
				for _, both := range []string{pair[0] + " " + pair[1], pair[1] + " " + pair[0]} {
					if bothHelp(one, other, with(both)) {
						helpful = append(helpful, insertAt(words, position, both))
					}
				}
			}
		}
	}
	return helpful
}

func opposites(rule rules.Rule) [][2]string {
	var pairs [][2]string
	for _, option := range rule.Options {
		name, isLong := strings.CutPrefix(option.Name, "--")
		if _, known := rule.Option("--no-" + name); isLong && known {
			pairs = append(pairs, [2]string{option.Name, "--no-" + name})
		}
	}
	return pairs
}

// bothHelp compares with every answer that says something. Without one, nothing
// may be said about both together either.
func bothHelp(one, other, both ThingResult) bool {
	compared := false
	for _, alone := range []ThingResult{one, other} {
		if alone.Reason == CaseNotCovered {
			continue
		}
		compared = true
		if helped(alone, both) {
			return true
		}
	}
	return !compared && both.Verdict != DontKnow
}

func TestTwoOppositeSwitchesNeverHelp(t *testing.T) {
	for _, c := range everyCatalogue() {
		for _, call := range c.helpfulSwitches() {
			t.Errorf("%s: %s gives a better answer than one of the two alone", c.name, call)
		}
	}
}

func TestHelpfulSwitchesAreNoticed(t *testing.T) {
	with := func(name string) []rules.Test { return []rules.Test{{Kind: rules.OptionPresent, Option: name}} }
	kept := func(tests []rules.Test) rules.Outcome { return rules.Outcome{AppliesWhen: tests, WayBack: rules.Full} }
	gone := func(tests []rules.Test) rules.Outcome {
		return rules.Outcome{AppliesWhen: tests, WayBack: rules.OnlyAChance}
	}
	unknown := rules.Outcome{WayBack: rules.NotCertain}
	for name, test := range map[string]struct {
		outcomes []rules.Outcome
		want     int
	}{
		"the better one is tested first": {[]rules.Outcome{kept(with("--no-forever")), gone(nil)}, 2},
		"the worse one is tested first":  {[]rules.Outcome{gone(with("--forever")), kept(nil)}, 0},
		"one says nothing":               {[]rules.Outcome{gone(with("--forever")), unknown}, 0},
		"only both say something": {[]rules.Outcome{
			kept(slices.Concat(with("--forever"), with("--no-forever"))), unknown,
		}, 2},
	} {
		r := oneWordRule(onlySwitch("--forever", rules.ChoosesOutcome), onlySwitch("--no-forever", rules.ChoosesOutcome))
		r.Outcomes = test.outcomes
		if got := alone(r, "erase --forever a").helpfulSwitches(); len(got) != test.want {
			t.Errorf("%s: got %q", name, got)
		}
	}
}

// dryRuns are the ways to ask a tool or one of its commands to do nothing.
var dryRuns = map[string][]string{
	"kubectl":   {"--dry-run=client"},
	"terraform": {"-dry-run"},
	"git clean": {"-n"},
	"git push":  {"-n"},
}

// claimsForNothing names each command that does nothing and gets an answer.
func (c called) claimsForNothing() []string {
	var claimed []string
	for _, rule := range c.rules.All() {
		nothing := slices.Concat([]string{"--help", "--dry-run"}, dryRuns[rule.VendorTool], dryRuns[rule.CommandName])
		for _, call := range c.calls[rule.CommandName] {
			words := strings.Fields(call)
			for _, option := range nothing {
				changed := insertAt(words, afterName(words, rule.CommandName), option)
				if c.ask(changed, nil).Results[0].Verdict != DontKnow {
					claimed = append(claimed, changed)
				}
			}
		}
	}
	return claimed
}

func TestACommandThatDoesNothingGetsNoClaim(t *testing.T) {
	for _, c := range everyCatalogue() {
		for _, call := range c.claimsForNothing() {
			t.Errorf("%s: %s does nothing, but it gets an answer", c.name, call)
		}
	}
	for _, option := range []string{"--help", "--dry-run"} {
		wrong := alone(oneWordRule(onlySwitch(option, rules.Nothing)), "erase build")
		if got := wrong.claimsForNothing(); !slices.Equal(got, []string{"erase " + option + " build"}) {
			t.Errorf("a rule that knows %s: got %q", option, got)
		}
	}
}

// secondNames has the other documented names of a command, by hand, and the name
// that has the same rule.
var secondNames = map[string]string{
	"kubectl delete namespaces":             "kubectl delete namespace",
	"kubectl delete ns":                     "kubectl delete namespace",
	"kubectl delete persistentvolumeclaim":  "kubectl delete pvc",
	"kubectl delete persistentvolumeclaims": "kubectl delete pvc",
	"railway volume remove":                 "railway volume delete",
	"railway volume rm":                     "railway volume delete",
	"railway volumes delete":                "railway volume delete",
	"railway volumes remove":                "railway volume delete",
	"railway volumes rm":                    "railway volume delete",
}

const aboutTheName = "the name of the command"

// differs says how the answer for a second name is not the one for the first,
// apart from the name itself and the claim about it.
func (c called) differs(second, first, call string) string {
	words := strings.Fields(call)
	name := afterName(words, first)
	renamed := strings.Join(slices.Concat(words[:name-len(strings.Fields(first))+1], strings.Fields(second)[1:], words[name:]), " ")
	want, got := c.ask(call, nil), c.ask(renamed, nil)
	if got.RuleName != second {
		return fmt.Sprintf("%s: no rule %q", renamed, second)
	}
	for i := range got.Results {
		sources := got.Results[i].Sources
		without := slices.DeleteFunc(slices.Clone(sources), func(s Source) bool { return s.Claim == aboutTheName })
		if got.Results[i].Verdict != DontKnow && len(without) == len(sources) {
			return renamed + ": no quote for the name"
		}
		got.Results[i].Sources = without
	}
	// The output is made from the answer alone, so the same answer looks the same.
	if a, b := inFull(want), strings.ReplaceAll(inFull(got), second, first); a != b {
		return fmt.Sprintf("%s: got\n%s\nwant\n%s", renamed, b, a)
	}
	return ""
}

func inFull(a Answer) string {
	written, err := json.Marshal(a)
	if err != nil {
		panic(err)
	}
	return string(written)
}

func TestASecondNameGivesTheSameAnswer(t *testing.T) {
	c := everyCatalogue()[0]
	for second, first := range secondNames {
		if len(c.calls[first]) == 0 {
			t.Errorf("%s: no good call of %s", second, first)
		}
		for _, call := range c.calls[first] {
			if problem := c.differs(second, first, call); problem != "" {
				t.Error(problem)
			}
		}
	}
}

func TestASecondNameThatIsAnotherRuleIsNoticed(t *testing.T) {
	aboutName := rules.Claim{Kind: rules.WayBackClaim, SourceHeading: aboutTheName, AppliesWhen: rules.Always, Evidence: []rules.Evidence{quoted("discard is remove")}}
	first := demoDelete()
	first.CommandName = "demo thing remove"
	second := func(change func(*rules.Outcome)) rules.Rule {
		r := first
		r.CommandName, r.Outcomes = "demo thing discard", slices.Clone(first.Outcomes)
		for i := range r.Outcomes {
			r.Outcomes[i].Claims = slices.Concat(r.Outcomes[i].Claims, []rules.Claim{aboutName})
			if r.Outcomes[i].CaseName == "job" {
				change(&r.Outcomes[i])
			}
		}
		return r
	}
	for name, test := range map[string]struct {
		change func(*rules.Outcome)
		isSame bool
	}{
		"the same rule":      {func(*rules.Outcome) {}, true},
		"another note":       {func(o *rules.Outcome) { o.Notes = nil }, false},
		"another undo":       {func(o *rules.Outcome) { o.UndoSteps = o.UndoSteps[:len(o.UndoSteps)-1] }, false},
		"no quote for it":    {func(o *rules.Outcome) { o.Claims = o.Claims[:len(o.Claims)-1] }, false},
		"another tried mark": {func(o *rules.Outcome) { o.Tried = rules.Tried{State: rules.TriedNo} }, false},
	} {
		c := called{name: name, rules: rules.New(first, second(test.change))}
		problem := c.differs("demo thing discard", first.CommandName, "demo thing remove job/b")
		if (problem == "") != test.isSame {
			t.Errorf("%s: got %q", name, problem)
		}
	}
	c := called{rules: rules.New(first)}
	if c.differs("demo thing discard", first.CommandName, "demo thing remove job/b") == "" {
		t.Error("a second name without a rule has to be refused")
	}
}

// showsInput says whether the answer of a rule can have a command with a name or
// a value from the input.
func showsInput(r rules.Rule) bool {
	carriesOver := slices.ContainsFunc(r.Options, func(o rules.Option) bool { return o.CarriedOver == rules.Yes })
	templates := allTemplates(r)
	return len(templates) > 0 && carriesOver || slices.ContainsFunc(templates, func(template *rules.CommandTemplate) bool {
		return slices.ContainsFunc(template.Placeholders, func(p rules.Placeholder) bool { return p.FilledFrom != rules.Person })
	})
}

// withoutCall names the rules, or their tools, that show a name from the input
// and have no command in a list.
func withoutCall(all []rules.Rule, calls []string, key func(rules.Rule) string) []string {
	var missing []string
	for _, rule := range all {
		// Options may stand between the tool and the rest of the name.
		tool, rest, _ := strings.Cut(key(rule), " ")
		isThere := slices.ContainsFunc(calls, func(call string) bool {
			return strings.HasPrefix(call, tool+" ") && strings.Contains(call, " "+rest)
		})
		if showsInput(rule) && !isThere && !slices.Contains(missing, key(rule)) {
			missing = append(missing, key(rule))
		}
	}
	return missing
}

func TestTheListsForTheShellHaveEveryTool(t *testing.T) {
	var all []rules.Rule
	for _, c := range everyCatalogue() {
		all = append(all, c.rules.All()...)
	}
	for _, rule := range all {
		if !slices.Contains(standIns, rule.VendorTool) {
			t.Errorf("there is no stand-in for %s", rule.VendorTool)
		}
	}
	tool := func(r rules.Rule) string { return r.VendorTool }
	name := func(r rules.Rule) string { return r.CommandName }
	var hostile []string
	for _, place := range hostilePlaces {
		hostile = append(hostile, place.command)
	}
	shipped := rules.Shipped().All()
	if missing := withoutCall(shipped, hostile, tool); len(missing) > 0 {
		t.Errorf("no command with a hostile name for %q", missing)
	}
	if missing := withoutCall(shipped, placeholderCalls, name); len(missing) > 0 {
		t.Errorf("no command with a placeholder for %q", missing)
	}
	// Both notice a rule that nobody thought of.
	made := []rules.Rule{demoDelete()}
	if !reflect.DeepEqual(withoutCall(made, hostile, tool), []string{"demo"}) || !reflect.DeepEqual(withoutCall(made, hostile, name), []string{"demo delete"}) {
		t.Error("a rule without a command in the lists has to be noticed")
	}
}
