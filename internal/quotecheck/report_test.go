package quotecheck

import (
	"reflect"
	"testing"

	"github.com/kanywst/takebacks/internal/rules"
)

func quoteUse(page, quote, command, supports string) rules.QuoteUse {
	return rules.QuoteUse{Evidence: rules.Evidence{Quote: quote, Page: page}, CommandName: command, Supports: supports}
}

func pageUse(page, command string) rules.PageUse {
	return rules.PageUse{PageRead: rules.PageRead{Page: page}, CommandName: command}
}

const (
	pageA = "https://a.example/a"
	pageB = "https://b.example/b"
)

func TestTheSameQuoteOnTheSamePageHasOneResult(t *testing.T) {
	first := quoteUse(pageA+"#top", "one", "aws x", "a claim")
	second := quoteUse(pageA+"#end", "one", "aws y", "another claim")
	other := quoteUse(pageA, "two", "aws x", "a claim")
	elsewhere := quoteUse(pageB, "one", "aws x", "a claim")
	got := newReport([]rules.QuoteUse{other, first, elsewhere, second}, nil)
	want := Report{Quotes: []QuoteResult{
		{Quote: "one", Page: pageA, Uses: []rules.QuoteUse{first, second}},
		{Quote: "two", Page: pageA, Uses: []rules.QuoteUse{other}},
		{Quote: "one", Page: pageB, Uses: []rules.QuoteUse{elsewhere}},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%+v\nwant\n%+v", got, want)
	}
}

func TestQuotesThatDifferInOneSignStayApart(t *testing.T) {
	report := newReport([]rules.QuoteUse{quoteUse(pageA, "One", "aws x", ""), quoteUse(pageA, "one", "aws x", "")}, nil)
	if len(report.Quotes) != 2 {
		t.Errorf("got %+v", report.Quotes)
	}
}

func TestAPageWithQuotesAlsoStandsUnderPagesRead(t *testing.T) {
	first, second := pageUse(pageA+"#part", "docker x"), pageUse(pageA, "docker y")
	report := newReport([]rules.QuoteUse{quoteUse(pageA, "one", "docker x", "")}, []rules.PageUse{first, second})
	want := []PageResult{{Page: pageA, Uses: []rules.PageUse{first, second}}}
	if len(report.Quotes) != 1 || !reflect.DeepEqual(report.Pages, want) {
		t.Errorf("got %+v", report)
	}
	if sites := report.sites(); !reflect.DeepEqual(sites, [][]string{{pageA}}) {
		t.Errorf("the page is asked for once, got %q", sites)
	}
}

func TestPagesArePutTogetherByHostName(t *testing.T) {
	const upper, port = "https://A.example/c", "https://a.example:444/d"
	report := newReport(
		[]rules.QuoteUse{quoteUse(pageB, "one", "x", ""), quoteUse(upper, "one", "x", ""), quoteUse(pageA, "one", "x", ""), quoteUse(pageA, "two", "x", "")},
		[]rules.PageUse{pageUse(port, "x")},
	)
	want := [][]string{{upper, pageA, port}, {pageB}}
	if got := report.sites(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEverythingStartsAsNotRead(t *testing.T) {
	var quote QuoteResult
	var page PageResult
	if quote.Result != NotRead || page.Result != NotRead {
		t.Error("the first value of a result has to be not read")
	}
	report := newReport([]rules.QuoteUse{quoteUse(pageA, "one", "x", "")}, []rules.PageUse{pageUse(pageB, "x")})
	if report.Quotes[0].Result != NotRead || report.Pages[0].Result != NotRead {
		t.Errorf("got %+v", report)
	}
}

func TestAReportPassesOnlyWhenEverythingIsGood(t *testing.T) {
	quotes := func(results ...Result) (all []QuoteResult) {
		for _, r := range results {
			all = append(all, QuoteResult{Result: r})
		}
		return all
	}
	pages := func(results ...Result) (all []PageResult) {
		for _, r := range results {
			all = append(all, PageResult{Result: r})
		}
		return all
	}
	for _, test := range []struct {
		what   string
		report Report
		want   bool
	}{
		{"all found", Report{Quotes: quotes(Found, Found)}, true},
		{"all found and read", Report{Quotes: quotes(Found), Pages: pages(Read, Read)}, true},
		{"one missing", Report{Quotes: quotes(Found, Missing), Pages: pages(Read)}, false},
		{"one quote not read", Report{Quotes: quotes(NotRead, Found), Pages: pages(Read)}, false},
		{"one page not read", Report{Quotes: quotes(Found), Pages: pages(Read, NotRead)}, false},
		{"read is no result of a quote", Report{Quotes: quotes(Read)}, false},
		{"found is no result of a page", Report{Quotes: quotes(Found), Pages: pages(Found)}, false},
		{"no quote", Report{Pages: pages(Read)}, false},
		{"nothing", Report{}, false},
	} {
		if got := test.report.passes(); got != test.want {
			t.Errorf("%s: got %v", test.what, got)
		}
	}
}
