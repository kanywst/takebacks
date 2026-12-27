package cli

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kanywst/takebacks/internal/demo"
	"github.com/kanywst/takebacks/internal/rules"
)

// kinds are all kinds of the test rule demo delete, apart from unknown.
var kinds = []string{
	"never", "gone", "chance", "fine", "week", "month", "some", "range", "later",
	"setup", "blind", "today", "support", "cleanup", "part", "usual",
}

// manyCases is a rule with as many cases as a rule may have: ten allowed words,
// and nine starts of names or none of them.
func manyCases() rules.Rule {
	day := rules.Date{Year: 2026, Month: time.December, Day: 26}
	proof := func(quote string) rules.Evidence {
		return rules.Evidence{Quote: quote, Page: "https://example.com/demo/move", CheckedOn: day}
	}
	words := make([]string, 10)
	for i := range words {
		words[i] = fmt.Sprintf("mode%d", i)
	}
	restore := &rules.CommandTemplate{
		Text: "demo restore <thing>", IsReadOnly: rules.No, CommandEvidence: proof("demo restore <thing>"),
		Placeholders: []rules.Placeholder{{Name: "<thing>", FilledFrom: rules.ThingPart, Source: rules.WholeThing}},
	}
	outcome := func(name string, days int, tests ...rules.Test) rules.Outcome {
		quote := proof(fmt.Sprintf("In this case, it can be restored for %d days.", days))
		say := func(kind rules.ClaimKind, wording string, when rules.ClaimWhen) rules.Claim {
			c := rules.Claim{Kind: kind, SourceHeading: "it can be undone", AppliesWhen: when, Evidence: []rules.Evidence{quote}}
			if wording != "" {
				c.Wording, c.WordingForSeveral, c.WordingWithoutName = wording+" <name>", wording+"s <names>", wording+"s"
			}
			return c
		}
		return rules.Outcome{
			CaseName: name, AppliesWhen: tests, WayBack: rules.Full,
			Claims: []rules.Claim{
				say(rules.WayBackClaim, "", rules.Always), say(rules.PeriodClaim, "", rules.Always), say(rules.Loss, "the thing", rules.WhenOver),
			},
			Period:    &rules.Period{Fixed: time.Duration(days) * 24 * time.Hour},
			UndoSteps: []rules.UndoStep{{Command: restore}}, Tried: rules.Tried{State: rules.TriedNo},
		}
	}
	r := rules.Rule{
		CommandName: "demo move", VendorTool: "demo", VendorName: "Demo", ActsOnline: rules.No,
		Options: []rules.Option{{
			Name: "--mode", Spellings: []string{"--mode"}, Position: rules.AfterCommand, TakesValue: rules.Yes,
			Allowed: rules.Allowed{Words: words}, DefaultValue: words[0], Effect: rules.ChoosesOutcome, SelectsPlace: rules.No,
		}},
		Things:             rules.ThingSource{Kind: "thing", TakenFrom: rules.Words, Min: 1, Patterns: []string{"<kind>/<name>"}},
		SupportsDoubleDash: rules.No, JoinsShortOptions: rules.No, WorseOption: rules.None,
	}
	for _, start := range kinds[:9] {
		ofKind := rules.Test{Kind: rules.ThingStartsWith, Value: start}
		r.Outcomes = append(r.Outcomes,
			outcome(start+" in mode1", len(r.Outcomes)+7, ofKind, rules.Test{Kind: rules.OptionValueIs, Option: "--mode", Value: "mode1"}),
			outcome(start, len(r.Outcomes)+8, ofKind))
	}
	r.Outcomes = append(r.Outcomes, outcome("any other", 60))
	return r
}

func TestTheRuleWithManyCases(t *testing.T) {
	r := manyCases()
	if got := r.MostCases(); got != 100 {
		t.Errorf("it has %d cases, want 100", got)
	}
	for _, problem := range rules.New(r).Problems() {
		t.Error(problem)
	}
}

// name gives a short name for each number, and never the same twice.
func name(number int) string {
	const signs = "abcdefghijklmnopqrstuvwxyz0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	made := string(signs[number%len(signs)])
	for number /= len(signs); number > 0; number /= len(signs) {
		number--
		made += string(signs[number%len(signs)])
	}
	return made
}

func TestNoNameComesTwice(t *testing.T) {
	seen := map[string]bool{}
	for i := range 20000 {
		if seen[name(i)] {
			t.Fatalf("%s comes twice", name(i))
		}
		seen[name(i)] = true
	}
}

// filled makes a command of an exact length out of a start and many words.
func filled(length int, start string, word func(i int) string) string {
	var made strings.Builder
	made.WriteString(start)
	for i := 0; ; i++ {
		next := " " + word(i)
		if made.Len()+len(next) > length {
			break
		}
		made.WriteString(next)
	}
	// White space at the end changes nothing and fills the rest.
	made.WriteString(strings.Repeat(" ", length-made.Len()))
	return made.String()
}

func openWord(i int) string {
	if i%2 == 0 {
		return `"` + kinds[i/2%len(kinds)] + "/$V" + name(i) + `"`
	}
	return `"$V` + name(i) + `"`
}

// shape is one way to make a command slow.
type shape struct {
	catalogue func() rules.Catalogue
	text      func(length int) string
	code      int
}

var shapes = map[string]shape{
	"A, many names": {rules.Shipped, func(length int) string {
		return filled(length, "docker volume rm", name)
	}, 4},
	"B, many names with many rows": {demo.Second, func(length int) string {
		return filled(length, "demo delete", func(i int) string { return kinds[i%len(kinds)] + "/" + name(i) })
	}, 4},
	"C, many open words": {demo.Second, func(length int) string {
		return filled(length, "demo delete", openWord)
	}, 4},
	"D, many open words with many cases": {func() rules.Catalogue { return rules.New(manyCases()) }, func(length int) string {
		return filled(length, `demo move --mode "$MODE"`, openWord)
	}, 0},
}

func TestTheShapesFillTheLength(t *testing.T) {
	for what, s := range shapes {
		for _, length := range []int{4096, 65536} {
			text := s.text(length)
			words := strings.Fields(text)[3:] // rm is a name as well
			if len(text) != length || len(slices.Compact(slices.Sorted(slices.Values(words)))) != len(words) {
				t.Errorf("%s: %d bytes with %d words", what, len(text), len(words))
			}
		}
		parts := shippedSteps()
		parts.rules = s.catalogue
		if r := piped(s.text(4096)).runBothWith(t, parts); r.code != s.code {
			t.Errorf("%s: got exit code %d and %q, want %d", what, r.code, firstLine(r.stdout), s.code)
		}
	}
}

var outputForms = map[string][]string{"as text": nil, "as JSON": {"--json"}}

// took is the time from the text of a command to the finished output.
func (s shape) took(t *testing.T, text string, arguments []string) time.Duration {
	t.Helper()
	parts := shippedSteps()
	parts.rules = s.catalogue
	c := piped(text, arguments...)
	start := time.Now()
	code := parts.run(c, io.Discard, io.Discard)
	passed := time.Since(start)
	if code != s.code {
		t.Fatalf("got exit code %d, want %d", code, s.code)
	}
	return passed
}

func TestSpeedOfLongRows(t *testing.T) {
	if os.Getenv("TAKEBACKS_RUNNER_TESTS") == "" {
		t.Skip("it measures time, and runs only when TAKEBACKS_RUNNER_TESTS is set")
	}
	const limit = 150 * time.Millisecond
	for _, what := range []string{"B, many names with many rows", "D, many open words with many cases"} {
		text := shapes[what].text(maxCommandBytes)
		for form, arguments := range outputForms {
			var times []time.Duration
			for range 100 {
				times = append(times, shapes[what].took(t, text, arguments))
			}
			slices.Sort(times)
			t.Logf("%s, %s: the middle one took %v, the slowest five %v", what, form, times[50], times[95:])
			if times[94] > limit {
				t.Errorf("%s, %s: 95 of 100 tries have to take %v or less, but number 95 took %v", what, form, limit, times[94])
			}
		}
	}
}

func TestTimeGrowsWithThings(t *testing.T) {
	if os.Getenv("TAKEBACKS_RUNNER_TESTS") == "" {
		t.Skip("it measures time, and runs only when TAKEBACKS_RUNNER_TESTS is set")
	}
	for what, s := range shapes {
		for form, arguments := range outputForms {
			// The first 10 of 60 tries do not count.
			middle := func(length int) time.Duration {
				text := s.text(length)
				var times []time.Duration
				for i := range 60 {
					if passed := s.took(t, text, arguments); i >= 10 {
						times = append(times, passed)
					}
				}
				slices.Sort(times)
				t.Logf("%s, %s, %d bytes: the middle one took %v, the slowest five %v", what, form, length, times[len(times)/2], times[len(times)-5:])
				return times[len(times)/2]
			}
			if short, long := middle(4096), middle(65536); long > 32*short {
				t.Errorf("%s, %s: 16 times the length takes %.1f times as long, and 32 is the limit", what, form, float64(long)/float64(short))
			}
		}
	}
}
