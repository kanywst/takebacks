// Package quotecheck looks up every quote of the rules on its page and says what
// became of it.
package quotecheck

import (
	"cmp"
	"maps"
	"net/url"
	"slices"
	"strings"

	"github.com/kanywst/takebacks/internal/rules"
)

// Result says what became of a quote or a page. The first value is "not read",
// so that a forgotten step can never show a quote as found.
type Result int

// The values of Result. Found and Missing are for quotes, Read is for pages.
const (
	NotRead Result = iota
	Missing
	Found
	Read
)

// QuoteResult is what became of one quote on one page.
type QuoteResult struct {
	Quote, Page string // the page is without the part after #
	Result      Result
	Detail      string // the problem of the page, or the new address of a page that moved
	Uses        []rules.QuoteUse
}

// PageResult says whether a page under "pages read" is still at its address.
type PageResult struct {
	Page   string // without the part after #
	Result Result
	Detail string // why it was not read
	Uses   []rules.PageUse
}

// Report is the outcome of a run, sorted by page and then by quote.
type Report struct {
	Quotes []QuoteResult
	Pages  []PageResult
}

// newReport puts together what belongs together. Nothing is read yet.
func newReport(quotes []rules.QuoteUse, pages []rules.PageUse) Report {
	type place struct{ page, quote string }
	quotesAt := map[place]*QuoteResult{}
	for _, use := range quotes {
		at := place{withoutPart(use.Page), use.Quote}
		if quotesAt[at] == nil {
			quotesAt[at] = &QuoteResult{Quote: at.quote, Page: at.page}
		}
		quotesAt[at].Uses = append(quotesAt[at].Uses, use)
	}
	pagesAt := map[string]*PageResult{}
	for _, use := range pages {
		page := withoutPart(use.Page)
		if pagesAt[page] == nil {
			pagesAt[page] = &PageResult{Page: page}
		}
		pagesAt[page].Uses = append(pagesAt[page].Uses, use)
	}

	var report Report
	for _, result := range quotesAt {
		report.Quotes = append(report.Quotes, *result)
	}
	for _, result := range pagesAt {
		report.Pages = append(report.Pages, *result)
	}
	slices.SortFunc(report.Quotes, func(a, b QuoteResult) int {
		return cmp.Or(cmp.Compare(a.Page, b.Page), cmp.Compare(a.Quote, b.Quote))
	})
	slices.SortFunc(report.Pages, func(a, b PageResult) int { return cmp.Compare(a.Page, b.Page) })
	return report
}

// withoutPart leaves out the part of an address after #. It names a place on the
// page and is never sent to a site.
func withoutPart(address string) string {
	page, _, _ := strings.Cut(address, "#")
	return page
}

// sites gives every page once, together with the other pages of the same site.
func (r Report) sites() [][]string {
	pages := map[string]bool{}
	for _, quote := range r.Quotes {
		pages[quote.Page] = true
	}
	for _, page := range r.Pages {
		pages[page.Page] = true
	}
	var sites [][]string
	at := map[string]int{}
	for _, page := range slices.Sorted(maps.Keys(pages)) {
		host := hostOf(page)
		if _, known := at[host]; !known {
			at[host] = len(sites)
			sites = append(sites, nil)
		}
		sites[at[host]] = append(sites[at[host]], page)
	}
	return sites
}

// hostOf gives the host name of an address. An address that cannot be read is a
// site of its own, and asking for it fails.
func hostOf(address string) string {
	parsed, err := url.Parse(address)
	if err != nil {
		return address
	}
	return strings.ToLower(parsed.Hostname())
}

// passes counts what is good, so that anything else is a failure.
func (r Report) passes() bool {
	return len(r.Quotes) > 0 &&
		!slices.ContainsFunc(r.Quotes, func(q QuoteResult) bool { return q.Result != Found }) &&
		!slices.ContainsFunc(r.Pages, func(p PageResult) bool { return p.Result != Read })
}
