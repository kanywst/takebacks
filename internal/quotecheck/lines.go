package quotecheck

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/kanywst/takebacks/internal/safe"
)

// word starts a line of the report. GitHub reads a line that starts with :: as an
// order, so every line starts with one of these.
type word string

const (
	wordMissing word = "missing"
	wordNotRead word = "not read"
	wordMoved   word = "moved"
	wordTotals  word = "quotes"
)

// line is the only way to write a line.
func line(start word, format string, values ...any) string {
	return string(start) + ": " + safe.Make(fmt.Sprintf(format, values...)).String() + "\n"
}

// text writes the report: the problems, then the pages that moved, then the
// totals. What is good is only counted.
func (r Report) text() string {
	return strings.Join(slices.Concat(r.problems(), r.moves(), []string{r.totals()}), "")
}

// problems are sorted by page and then by quote. A line about the page itself has
// no quote and so comes first.
func (r Report) problems() []string {
	type problem struct{ page, quote, line string }
	var all []problem
	for _, q := range r.Quotes {
		if q.Result != Found {
			all = append(all, problem{q.Page, q.Quote, q.line()})
		}
	}
	for _, p := range r.Pages {
		if p.Result != Read {
			all = append(all, problem{p.Page, "", line(wordNotRead, "%s: %s (%s)", p.commands(), p.Page, p.Detail)})
		}
	}
	slices.SortStableFunc(all, func(a, b problem) int {
		return cmp.Or(cmp.Compare(a.page, b.page), cmp.Compare(a.quote, b.quote))
	})
	var lines []string
	for _, p := range all {
		lines = append(lines, p.line)
	}
	return lines
}

func (q QuoteResult) line() string {
	start, detail := wordNotRead, " ("+q.Detail+")"
	if q.Result == Missing {
		start, detail = wordMissing, ""
		if q.Detail != "" {
			detail = " (" + newPlace + q.Detail + ")"
		}
	}
	return line(start, `%s: "%s" on %s%s`, q.commands(), q.Quote, q.Page, detail)
}

// moves has one line for each page with a quote that was found elsewhere.
func (r Report) moves() []string {
	var lines []string
	last := ""
	for _, q := range r.Quotes {
		if q.Result == Found && q.Detail != "" && q.Page != last {
			lines = append(lines, line(wordMoved, "%s to %s", q.Page, q.Detail))
			last = q.Page
		}
	}
	return lines
}

func (r Report) totals() string {
	quotes, pages := map[Result]int{}, map[Result]int{}
	for _, q := range r.Quotes {
		quotes[q.Result]++
	}
	for _, p := range r.Pages {
		pages[p.Result]++
	}
	return line(wordTotals, "%d found, %d missing, %d not read; pages read: %d there, %d not read",
		quotes[Found], quotes[Missing], quotes[NotRead], pages[Read], pages[NotRead])
}

func (q QuoteResult) commands() string {
	var names []string
	for _, use := range q.Uses {
		names = append(names, use.CommandName)
	}
	return list(names)
}

func (p PageResult) commands() string {
	var names []string
	for _, use := range p.Uses {
		names = append(names, use.CommandName)
	}
	return list(names)
}

// list names each rule once, A to Z.
func list(names []string) string {
	slices.Sort(names)
	return strings.Join(slices.Compact(names), ", ")
}
