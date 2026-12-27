package quotecheck

import (
	"context"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/kanywst/takebacks/internal/quotecheck/fetch"
	"github.com/kanywst/takebacks/internal/quotecheck/text"
	"github.com/kanywst/takebacks/internal/safe"
)

const (
	runLimit        = 20 * time.Minute
	leastCharacters = 500
	mostFromOutside = 200 // characters of a new address in the report
	newPlace        = "moved to "
)

// pageText is what one page gave after all its tries: a problem, or the last
// address and which of its quotes are in the text. The text itself is not kept,
// because all of them together would fill the memory.
type pageText struct {
	page        string
	lastAddress string
	problem     fetch.Problem
	found       map[string]bool
}

// run is one look at all pages.
type run struct {
	client  *fetch.Client
	quotes  map[string][]string // by page
	reading sync.Mutex          // one page at a time is turned into text, for the same reason
}

// lookUp gives every quote and every page its result. What is not proven within
// the time stays "not read".
func lookUp(report Report, way fetch.Way) Report {
	r := &run{client: fetch.New(way), quotes: map[string][]string{}}
	defer r.client.Close()
	for _, quote := range report.Quotes {
		r.quotes[quote.Page] = append(r.quotes[quote.Page], quote.Quote)
	}

	limit, cancel := context.WithTimeout(context.Background(), runLimit)
	defer cancel()
	done := make(chan pageText)
	pageCount := 0
	for _, pages := range report.sites() {
		pageCount += len(pages)
		go func() {
			for _, page := range pages {
				select {
				case done <- r.readPage(limit, page):
				case <-limit.Done():
					return
				}
			}
		}()
	}

	// Only this goroutine writes results, and it never waits for a site alone.
	for range pageCount {
		select {
		case got := <-done:
			if limit.Err() == nil {
				report.settle(got)
			}
		case <-limit.Done():
		}
	}
	report.closeOpen()
	return report
}

func (r *run) readPage(limit context.Context, page string) pageText {
	got := pageText{page: page}
	got.lastAddress, got.problem = r.client.Page(limit, page, func(content []byte) bool {
		r.reading.Lock()
		defer r.reading.Unlock()
		readable := text.Read(content)
		if utf8.RuneCountInString(readable) < leastCharacters {
			return false
		}
		got.found = map[string]bool{}
		for _, quote := range r.quotes[page] {
			got.found[quote] = text.Has(readable, quote)
		}
		return true
	})
	return got
}

// settle gives the results of one page.
func (r Report) settle(got pageText) {
	detail := string(got.problem)
	moved := got.problem == "" && !sameAddress(got.page, got.lastAddress)
	if moved {
		detail = shortened(got.lastAddress)
	}
	for i := range r.Quotes {
		quote := &r.Quotes[i]
		if quote.Page != got.page {
			continue
		}
		quote.Detail = detail
		switch {
		case got.problem != "":
		case got.found[quote.Quote]:
			quote.Result = Found
		default:
			quote.Result = Missing
		}
	}
	for i := range r.Pages {
		page := &r.Pages[i]
		if page.Page != got.page {
			continue
		}
		page.Detail = detail
		switch {
		case moved:
			page.Detail = newPlace + detail
		case got.problem == "":
			page.Result = Read
		}
	}
}

// closeOpen names the reason for everything that did not come in before the end.
func (r Report) closeOpen() {
	for i := range r.Quotes {
		if r.Quotes[i].Result == NotRead && r.Quotes[i].Detail == "" {
			r.Quotes[i].Detail = string(fetch.RunOver)
		}
	}
	for i := range r.Pages {
		if r.Pages[i].Result == NotRead && r.Pages[i].Detail == "" {
			r.Pages[i].Detail = string(fetch.RunOver)
		}
	}
}

// sameAddress says whether two addresses are equal. One slash more or less at the
// end does not count.
func sameAddress(a, b string) bool {
	return a == b || a == b+"/" || b == a+"/"
}

// shortened makes an address from outside ready for the report.
func shortened(address string) string {
	count := 0
	for i := range address {
		if count++; count > mostFromOutside {
			address = address[:i]
			break
		}
	}
	return safe.Make(address).String()
}
