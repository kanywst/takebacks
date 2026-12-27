package main

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	maxBytes = 65536
	limit    = 200 * time.Millisecond
)

// judge needs 100 times, of which 95 have to be within the limit.
func judge(t *testing.T, what string, times []time.Duration) {
	t.Helper()
	slices.Sort(times)
	t.Logf("%s: the middle one took %v, the slowest five %v", what, times[len(times)/2], times[len(times)-5:])
	if len(times) != 100 || times[94] > limit {
		t.Errorf("%s: 95 of 100 runs have to take %v or less, but number 95 took %v", what, limit, times[94])
	}
}

func timed(t *testing.T, input string, code int, arguments ...string) time.Duration {
	t.Helper()
	c := command(arguments...)
	if input != "" {
		c.Stdin = strings.NewReader(input)
	}
	start := time.Now()
	r := run(t, c)
	took := time.Since(start)
	if r.code != code {
		t.Fatalf("got exit code %d, want %d", r.code, code)
	}
	return took
}

func TestSpeedOfAnswers(t *testing.T) {
	if os.Getenv("TAKEBACKS_RUNNER_TESTS") == "" {
		t.Skip("it measures time, and runs only when TAKEBACKS_RUNNER_TESTS is set")
	}
	for what, options := range forms {
		var times []time.Duration
		for range 20 {
			for _, test := range demo[:5] {
				times = append(times, timed(t, "", test.code, append([]string{test.command}, options...)...))
			}
		}
		judge(t, "the five commands "+what, times)
	}
}

var forms = map[string][]string{"as text": nil, "as JSON": {"--json"}}

// manyNames fills the longest command with the shortest names there are.
func manyNames() string {
	const signs = "abcdefghijklmnopqrstuvwxyz0123456789"
	var names []string
	for _, a := range signs {
		names = append(names, string(a))
		for _, b := range signs {
			names = append(names, string(a)+string(b))
			for _, c := range signs {
				names = append(names, string(a)+string(b)+string(c))
			}
		}
	}
	slices.SortFunc(names, func(a, b string) int { return len(a) - len(b) })
	text := "docker volume rm " + strings.Join(names, " ")
	return text[:strings.LastIndexByte(text[:maxBytes+1], ' ')]
}

func TestSpeedOfManyThings(t *testing.T) {
	if os.Getenv("TAKEBACKS_RUNNER_TESTS") == "" {
		t.Skip("it measures time, and runs only when TAKEBACKS_RUNNER_TESTS is set")
	}
	text := manyNames()
	if count := len(strings.Fields(text)); len(text) < maxBytes-4 || len(text) > maxBytes || count < 16000 {
		t.Fatalf("the text has %d bytes and %d words", len(text), count)
	}
	for what, options := range forms {
		var times []time.Duration
		for range 100 {
			times = append(times, timed(t, text, 4, options...))
		}
		judge(t, "many things "+what, times)
	}
}

func TestSpeedOfLongText(t *testing.T) {
	if os.Getenv("TAKEBACKS_RUNNER_TESTS") == "" {
		t.Skip("it measures time, and runs only when TAKEBACKS_RUNNER_TESTS is set")
	}
	const oneName, manyPieces = "aws s3 rm s3://my-bucket/", "docker volume rm "
	pieces := strings.Repeat(`'a'"a"`, maxBytes/6)
	pieces = manyPieces + pieces[:(maxBytes-len(manyPieces))/6*6]
	for what, test := range map[string]struct {
		text string
		code int
	}{
		"one long name":     {oneName + strings.Repeat("k", maxBytes-len(oneName)), 3},
		"many small pieces": {pieces + strings.Repeat("a", maxBytes-len(pieces)), 4},
	} {
		if len(test.text) != maxBytes {
			t.Fatalf("%s: the text has %d bytes", what, len(test.text))
		}
		var times []time.Duration
		for range 100 {
			times = append(times, timed(t, test.text, test.code))
		}
		judge(t, what, times)
	}
}
