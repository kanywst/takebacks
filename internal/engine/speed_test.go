package engine

import (
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/kanywst/takebacks/internal/rules"
)

func TestSpeedOfManyRules(t *testing.T) {
	if os.Getenv("TAKEBACKS_RUNNER_TESTS") == "" {
		t.Skip("it measures time, and runs only when TAKEBACKS_RUNNER_TESTS is set")
	}
	const limit = 20 * time.Millisecond
	var times []time.Duration
	for range 100 {
		start := time.Now()
		made := make([]rules.Rule, 500)
		for i := range made {
			made[i] = demoDelete()
			made[i].CommandName = fmt.Sprintf("demo delete-%03d", 499-i)
		}
		answer := Ask(Question{CommandText: "demo delete-499 a/b", Now: now, Zone: zone}, rules.New(made...))
		times = append(times, time.Since(start))
		if answer.RuleName != "demo delete-499" || answer.Results[0].Verdict != Yes {
			t.Fatalf("got %+v", answer)
		}
	}
	slices.Sort(times)
	t.Logf("the middle one took %v, the slowest five %v", times[50], times[95:])
	if times[94] > limit {
		t.Errorf("95 of 100 tries have to take %v or less, but number 95 took %v", limit, times[94])
	}
}
