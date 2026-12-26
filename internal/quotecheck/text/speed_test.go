package text

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestSpeedOfLargePages(t *testing.T) {
	if os.Getenv("TAKEBACKS_RUNNER_TESTS") == "" {
		t.Skip("it measures time, and runs only when TAKEBACKS_RUNNER_TESTS is set")
	}
	const size, limit = 10_000_000, 5 * time.Second
	var quotes []string
	for i := range 50 {
		quotes = append(quotes, fmt.Sprintf("Quote %d says that nothing can be undone after %d days", i, i))
	}
	for _, shape := range []struct{ name, piece string }{
		{"many short paragraphs", "<p>Nothing can be undone.</p>\n"},
		{"only <", "<"},
		{"templates that are never closed", "<template>"},
		{"comments that are never closed", "<!-- "},
		{"only references", "&amp;"},
	} {
		page := []byte(strings.Repeat(shape.piece, size/len(shape.piece)+1)[:size])
		start := time.Now()
		text := Read(page)
		for _, quote := range quotes {
			if Has(text, quote) {
				t.Errorf("%s: %q was found", shape.name, quote)
			}
		}
		took := time.Since(start)
		t.Logf("%s: %v", shape.name, took)
		if took > limit {
			t.Errorf("%s: it took %v, and %v is the limit", shape.name, took, limit)
		}
	}
}
