package engine

import (
	"strings"
	"testing"
	"time"
)

// These tests are about the messages of other tests. Whoever reads only the log
// has to see from it which rule, which commands and which answers it is about.

func checkMessage(t *testing.T, message string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(message, want) {
			t.Errorf("%q is missing in:\n%s", want, message)
		}
	}
}

func TestMessageForABetterAnswer(t *testing.T) {
	ran := now.Add(-8 * day)
	before := ThingResult{Verdict: Until, Reason: TimeLimit, Limit: &Limit{Period: 7 * day}}
	after := ThingResult{Verdict: Until, Reason: TimeLimit, Limit: &Limit{Period: 30 * day, AtLeast: true}}
	checkMessage(t, betterAnswer("demo delete", "demo delete week/a", "demo delete $X", &ran, before, after),
		"rule demo delete", ranText(&ran),
		`"demo delete week/a": UNTIL time-limit, limit 168h0m0s`,
		`"demo delete $X": UNTIL time-limit, limit at least 720h0m0s`)
	checkMessage(t, betterAnswer("demo delete", "demo delete a", "demo delete b", nil, ThingResult{Verdict: No, Reason: Documented}, after),
		"without --ran", `"demo delete a": NO documented, no limit`)
}

func TestMessageForAnOpenWordThatPromisesTooMuch(t *testing.T) {
	const week, month = 7 * day, 30 * day
	ran := now.Add(-time.Hour)
	until := func(period time.Duration) ThingResult {
		return ThingResult{Verdict: Until, Reason: TimeLimit, Limit: &Limit{Period: period}}
	}
	open := until(month)
	open.Limit.AtLeast = true
	real := []realAnswer{{"demo delete month/a", until(month)}, {"demo delete week/a", until(week)}, {"demo delete month/b", until(month)}}
	checkMessage(t, promisesTooMuch("demo delete", `demo delete "$X"`, &ran, open, real),
		"rule demo delete", ranText(&ran), "a longer limit",
		`"demo delete \"$X\"": UNTIL time-limit, limit at least 720h0m0s`,
		`"demo delete week/a": UNTIL time-limit, limit 168h0m0s`)
	if message := promisesTooMuch("demo delete", `demo delete "$X"`, nil, until(week), real[1:2]); message != "" {
		t.Errorf("nothing is wrong here, and yet: %s", message)
	}
}
