package localsites

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/kanywst/takebacks/internal/safe"
)

var totals = regexp.MustCompile(`^quotes: (\d+) found, (\d+) missing, (\d+) not read; pages read: (\d+) there, (\d+) not read$`)

// CheckReport looks at what holds for every report, whatever the pages were. It
// is given the number of quotes and pages in the list.
func CheckReport(fail Fail, report string, quotes, pages int) {
	all, complete := strings.CutSuffix(report, "\n")
	if !complete {
		fail("the report does not end with a whole line: %q", report)
		return
	}
	lines := strings.Split(all, "\n")
	last := len(lines) - 1
	problems := 0
	for i, line := range lines {
		word, _, _ := strings.Cut(line, ": ")
		switch {
		case word == "quotes" && i == last, word == "moved":
		case word == "missing", word == "not read":
			problems++
		default:
			fail("a line starts with another word: %q", line)
		}
		if !utf8.ValidString(line) || safe.Make(line).String() != line {
			fail("a line has a sign that must not be printed: %q", line)
		}
		if !strings.Contains(line, `"`) && !strings.Contains(line, "https://") && safe.Width(line) > 80 {
			fail("a line is wider than 80 columns: %q", line)
		}
	}
	texts := totals.FindStringSubmatch(lines[last])
	if texts == nil {
		fail("the last line has no totals: %q", lines[last])
		return
	}
	var numbers [5]int
	for i := range numbers {
		numbers[i], _ = strconv.Atoi(texts[i+1]) // these are digits
	}
	found, missing, quotesNotRead, there, pagesNotRead := numbers[0], numbers[1], numbers[2], numbers[3], numbers[4]
	if found+missing+quotesNotRead != quotes || there+pagesNotRead != pages {
		fail("the numbers do not add up to %d quotes and %d pages: %q", quotes, pages, lines[last])
	}
	if problems != missing+quotesNotRead+pagesNotRead {
		fail("there are %d lines with a problem: %q", problems, report)
	}
}
