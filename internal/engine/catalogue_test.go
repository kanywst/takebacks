package engine

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kanywst/takebacks/internal/rules"
)

// goodCalls has calls for every shipped rule that together reach each of its
// outcomes. A rule without them fails.
var goodCalls = map[string][]string{
	"aws kms schedule-key-deletion": {
		"aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days 7 --region eu-west-1",
		"aws kms schedule-key-deletion --key-id=1234",
		"aws kms schedule-key-deletion --key-id mrk-1234 --pending-window-in-days=30",
	},
	"aws s3 rm":           {"aws s3 rm s3://my-bucket/report.csv", "aws s3 rm --quiet s3://my-bucket/a/b --profile prod --output json"},
	"aws sqs purge-queue": {"aws sqs purge-queue --queue-url https://sqs.example/orders --region=eu-west-1"},
	"docker volume rm":    {"docker volume rm pgdata", "docker volume rm --force pgdata"},
	"gh repo archive":     {"gh repo archive octo/demo", "gh repo archive --yes", "gh repo archive https://example.com/octo/demo -y"},
}

// missingCalls names each outcome of each rule that no good call reaches. To see
// which one was taken, it gives one outcome after the other an answer of its own.
func missingCalls(all []rules.Rule, calls map[string][]string) []string {
	var missing []string
	for _, rule := range all {
		for i, outcome := range rule.Outcomes {
			marked := rule
			marked.Outcomes = slices.Clone(rule.Outcomes)
			marked.Outcomes[i] = rules.Outcome{CaseName: outcome.CaseName, AppliesWhen: outcome.AppliesWhen, WayBack: rules.OnlyAChance}
			reached := slices.ContainsFunc(calls[rule.CommandName], func(call string) bool {
				return Ask(Question{CommandText: call, Now: now, Zone: zone}, rules.New(marked)).Results[0].Reason == "only-a-chance"
			})
			if !reached {
				missing = append(missing, rule.CommandName+": "+outcome.CaseName)
			}
		}
	}
	return missing
}

func TestEveryOutcomeHasAGoodCall(t *testing.T) {
	shipped := rules.Shipped().All()
	if len(shipped) == 0 {
		t.Fatal("no rule is shipped")
	}
	if missing := missingCalls(shipped, goodCalls); len(missing) > 0 {
		t.Errorf("no good call for %q", missing)
	}
	// The check itself notices a rule that nobody thought of.
	if missing := missingCalls([]rules.Rule{demoDeleteAll()}, goodCalls); len(missing) != 1 {
		t.Errorf("got %q", missing)
	}
}

// rank goes from the best answer to the one that claims nothing.
func rank(v Verdict) int {
	return slices.Index([]Verdict{Yes, Until, If, No, DontKnow}, v)
}

// helped says whether the second answer promises more than the first one.
func helped(before, after ThingResult) bool {
	if rank(after.Verdict) < rank(before.Verdict) {
		return true
	}
	return before.Limit != nil && after.Limit != nil && after.Limit.Period > before.Limit.Period
}

func insertAt(words []string, position int, more ...string) string {
	return strings.Join(slices.Insert(slices.Clone(words), position, more...), " ")
}

// variants are the call with something in it that is not certain.
func variants(call string) (unknownOption, variable []string) {
	words := strings.Fields(call)
	for position := 1; position <= len(words); position++ {
		for _, option := range []string{"--not-in-the-rule", "--not-in-the-rule=1", "-Z"} {
			unknownOption = append(unknownOption, insertAt(words, position, option))
		}
		for _, more := range []string{"$X", `"$X"`, "--$X", `"$@"`, "*"} {
			variable = append(variable, insertAt(words, position, more))
		}
	}
	for i, word := range words {
		for _, value := range []string{"$X", `"$X"`, "${X}", `"${X:-7}"`} {
			changed := slices.Clone(words)
			changed[i] = value
			variable = append(variable, strings.Join(changed, " "))
			if name, _, ok := strings.Cut(word, "="); ok {
				changed[i] = name + "=" + value
				variable = append(variable, strings.Join(changed, " "))
			}
		}
	}
	return unknownOption, variable
}

func TestNothingMakesAnAnswerBetter(t *testing.T) {
	for _, rule := range rules.Shipped().All() {
		for _, call := range goodCalls[rule.CommandName] {
			for _, ran := range []*time.Time{nil, ago(2 * time.Hour), ago(8 * day), ago(40 * day)} {
				before := onlyResult(t, askShipped(call, ran))
				unknownOptions, variables := variants(call)
				for _, changed := range slices.Concat(unknownOptions, variables) {
					after := onlyResult(t, askShipped(changed, ran))
					if helped(before, after) {
						t.Errorf("%q: %v\n%q: %v %+v", call, before.Verdict, changed, after.Verdict, after.Limit)
					}
					// U1 cannot judge any of them.
					if after.Verdict != DontKnow {
						t.Errorf("%q: got %v, want DontKnow", changed, after.Verdict)
					}
				}
			}
		}
	}
}

func TestWhatCountsAsBetter(t *testing.T) {
	week, month := &Limit{Period: 7 * day}, &Limit{Period: 30 * day}
	for _, test := range []struct {
		before, after ThingResult
		want          bool
	}{
		{ThingResult{Verdict: No}, ThingResult{Verdict: DontKnow}, false},
		{ThingResult{Verdict: DontKnow}, ThingResult{Verdict: No}, true},
		{ThingResult{Verdict: If}, ThingResult{Verdict: Yes}, true},
		{ThingResult{Verdict: Until, Limit: week}, ThingResult{Verdict: Until, Limit: month}, true},
		{ThingResult{Verdict: Until, Limit: month}, ThingResult{Verdict: Until, Limit: week}, false},
	} {
		if got := helped(test.before, test.after); got != test.want {
			t.Errorf("%v to %v: got %v", test.before.Verdict, test.after.Verdict, got)
		}
	}
	if (ThingResult{}).Verdict != DontKnow {
		t.Error("a forgotten verdict has to be DontKnow")
	}
}
