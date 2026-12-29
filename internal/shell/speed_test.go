package shell

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// middleTime reads a text 60 times, leaves out the first 10 and gives the middle
// one of the others.
func middleTime(text string) time.Duration {
	var times []time.Duration
	for i := range 60 {
		start := time.Now()
		command := Read(text)
		took := time.Since(start)
		if len(command.Words) != 4 {
			panic("the text was not read as four words")
		}
		if i >= 10 {
			times = append(times, took)
		}
	}
	slices.Sort(times)
	return times[len(times)/2]
}

func TestTimeGrowsWithLength(t *testing.T) {
	if os.Getenv("TAKEBACKS_RUNNER_TESTS") == "" {
		t.Skip("it measures time, and runs only when TAKEBACKS_RUNNER_TESTS is set")
	}
	const oneName, manyPieces = "aws s3 rm s3://my-bucket/", "docker volume rm "
	shapes := map[string]func(length int) string{
		"one long name": func(length int) string { return oneName + strings.Repeat("k", length-len(oneName)) },
		"many small pieces": func(length int) string {
			text := manyPieces + strings.Repeat(`'a'"a"`, (length-len(manyPieces))/6)
			return text + strings.Repeat("a", length-len(text))
		},
		"one long index": func(length int) string { return `aws s3 rm "$X[` + strings.Repeat("a", length-16) + `]"` },
	}
	for name, shape := range shapes {
		short, long := middleTime(shape(4096)), middleTime(shape(65536))
		t.Logf("%s: %v for 4096 bytes, %v for 65536", name, short, long)
		if long > 32*short {
			t.Errorf("%s: 16 times the length takes %.1f times as long, and 32 is the limit", name, float64(long)/float64(short))
		}
	}
}
