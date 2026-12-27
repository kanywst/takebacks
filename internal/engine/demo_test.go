package engine

import (
	"testing"
	"time"

	"github.com/kanywst/takebacks/internal/demo"
	"github.com/kanywst/takebacks/internal/rules"
)

// The time in every example of the documents: 2026-12-26 05:10 +09:00.
var (
	zone = time.FixedZone("", 9*60*60)
	now  = time.Date(2026, time.December, 26, 5, 10, 0, 0, zone)
)

func ago(d time.Duration) *time.Time {
	moment := now.Add(-d)
	return &moment
}

func askShipped(command string, ranAt *time.Time) Answer {
	return Ask(Question{CommandText: command, RanAt: ranAt, Now: now, Zone: zone}, rules.Shipped())
}

func askDemo(command string, ranAt *time.Time) Answer {
	return Ask(Question{CommandText: command, RanAt: ranAt, Now: now, Zone: zone}, rules.New(demoDelete(), demoDeleteAll()))
}

// onlyResult gives the one result that an answer has.
func onlyResult(t *testing.T, answer Answer) ThingResult {
	t.Helper()
	if len(answer.Results) != 1 {
		t.Fatalf("got %d results, want 1", len(answer.Results))
	}
	return answer.Results[0]
}

func quoted(quote string) rules.Evidence {
	return rules.Evidence{
		Quote:     quote,
		Page:      "https://example.com/demo",
		CheckedOn: rules.Date{Year: 2026, Month: time.December, Day: 1},
	}
}

func reading(text string) *rules.CommandTemplate {
	output := quoted("output of " + text)
	return &rules.CommandTemplate{Text: text, IsReadOnly: rules.Yes, CommandEvidence: quoted(text), OutputEvidence: &output}
}

// demoDelete and demoDeleteAll give a new rule each time, so a test may change it.
func demoDelete() rules.Rule { return demo.First().All()[0] }

func demoDeleteAll() rules.Rule { return demo.First().All()[1] }
