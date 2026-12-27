package quotecheck

import (
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kanywst/takebacks/internal/quotecheck/localsites"
	"github.com/kanywst/takebacks/internal/rules"
)

const (
	hostA = "a.example"
	hostB = "b.example"
)

// long makes a page with enough text.
func long(text string) string {
	return "<html><title>x</title><p>" + text + "</p>" + strings.Repeat("<p>more words</p>", 60)
}

func showing(page string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, page) // the reader may be gone
	}
}

func movedTo(address string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", address)
		w.WriteHeader(http.StatusFound)
	}
}

func broken(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) }

// paths answers each path with its own handler. Any other path is a mistake.
func paths(t *testing.T, handlers map[string]http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		handler := handlers[r.URL.Path]
		if handler == nil {
			t.Errorf("%s was asked for", r.URL)
			handler = broken
		}
		handler(w, r)
	}
}

// inMemory looks up a list on the clock of the test.
func inMemory(t *testing.T, quotes []rules.QuoteUse, pages []rules.PageUse, setUp func(*localsites.Sites)) (report Report, took time.Duration) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		sites := localsites.StartInMemory(t.Errorf)
		defer sites.Close()
		setUp(sites)
		start := time.Now()
		report = lookUp(newReport(quotes, pages), sites.Way())
		took = time.Since(start)
	})
	return report, took
}

// outcomes gives one short text for each result, in the order of the report.
func outcomes(r Report) (all []string) {
	names := map[Result]string{NotRead: "not read", Missing: "missing", Found: "found", Read: "read"}
	for _, q := range r.Quotes {
		all = append(all, strings.TrimSpace(names[q.Result]+" "+q.Detail))
	}
	for _, p := range r.Pages {
		all = append(all, strings.TrimSpace(names[p.Result]+" "+p.Detail))
	}
	return all
}

func compare(t *testing.T, what string, got Report, want ...string) {
	t.Helper()
	if all := outcomes(got); !slices.Equal(all, want) {
		t.Errorf("%s: got\n%q\nwant\n%q", what, all, want)
	}
}

func TestEachQuoteIsFoundMissingOrNotRead(t *testing.T) {
	const command = "EnableKey enables a key"
	quotes := []rules.QuoteUse{
		quoteUse(pageA, "it can't be undone", "aws x", "a claim"),
		quoteUse(pageA, "It can't be undone", "aws x", "a claim"),
		quoteUse(pageA, command, "aws x", "aws enable-key --key-id <key>"),
		quoteUse("https://a.example/command", command, "aws x", "aws enable-key --key-id <key>"),
		quoteUse(pageB, "it can't be undone", "aws x", "a claim"),
	}
	report, took := inMemory(t, quotes, []rules.PageUse{pageUse("https://a.example/read", "aws x"), pageUse("https://b.example/gone", "aws x")}, func(s *localsites.Sites) {
		s.Add(hostA, paths(t, map[string]http.HandlerFunc{
			"/a":       showing(long("<b>It</b> can&rsquo;t\nbe undone. <code>EnableKey</code> enables  a key.")),
			"/command": showing(long("EnableKey does something else.")),
			"/read":    showing(long("")),
		}))
		s.Add(hostB, broken)
	})
	compare(t, "every kind", report,
		"found",   // the command quote on the first page
		"found",   // with a capital letter
		"missing", // with a small letter
		"missing", // the command quote that is gone
		"not read status 503",
		"read",
		"not read status 503",
	)
	if report.passes() {
		t.Error("it passes")
	}
	if want := 2 * 25 * time.Second; took != want {
		t.Errorf("two pages that fail took %v, want %v", took, want)
	}
}

func TestAPageThatMoved(t *testing.T) {
	const elsewhere = "https://new.example/new"
	twice := quoteUse("https://a.example/both", "still here", "docker x", "")
	quotes := []rules.QuoteUse{quoteUse(pageA, "still here", "aws x", ""), quoteUse(pageA, "gone", "aws x", ""), twice, quoteUse("https://a.example/slash", "still here", "aws x", "")}
	pages := []rules.PageUse{pageUse("https://a.example/both", "docker x"), pageUse("https://a.example/less/", "aws x"), pageUse("https://a.example/read", "aws x"), pageUse("https://a.example/slash", "aws x")}
	here := showing(long("still here"))
	report, _ := inMemory(t, quotes, pages, func(s *localsites.Sites) {
		s.Add(hostA, paths(t, map[string]http.HandlerFunc{
			"/a": movedTo(elsewhere), "/both": movedTo(elsewhere), "/read": movedTo(elsewhere),
			"/slash": movedTo("/slash/"), "/slash/": here,
			"/less/": movedTo("/less"), "/less": here,
		}))
		s.Add("new.example", here)
	})
	compare(t, "moved", report,
		"missing "+elsewhere, "found "+elsewhere, "found "+elsewhere, "found",
		"not read moved to "+elsewhere, "read", "not read moved to "+elsewhere, "read",
	)
}

func TestOneSlashAtTheEndDoesNotCount(t *testing.T) {
	for _, test := range []struct {
		a, b string
		want bool
	}{
		{"https://a.example/a", "https://a.example/a", true},
		{"https://a.example/a", "https://a.example/a/", true},
		{"https://a.example", "https://a.example/", true},
		{"https://a.example/a", "https://a.example/a//", false},
		{"https://a.example/a", "https://a.example/A", false},
		{"https://a.example/a", "https://b.example/a", false},
		{"https://a.example/a", "https://a.example/a?b", false},
		{"https://a.example/a", "", false},
	} {
		if sameAddress(test.a, test.b) != test.want || sameAddress(test.b, test.a) != test.want {
			t.Errorf("%s and %s: want %v", test.a, test.b, test.want)
		}
	}
}

func TestAShortPageIsNotRead(t *testing.T) {
	for size, want := range map[int]string{499: "not read fewer than 500 characters of text", 500: "found"} {
		// Each of these letters has two bytes, and only what a reader sees counts.
		page := "<title>" + strings.Repeat("x", 500) + "</title> \n" + strings.Repeat("é", size-2) + "&#32; <b>!</b>\n"
		report, _ := inMemory(t, []rules.QuoteUse{quoteUse(pageA, "!", "x", "")}, nil, func(s *localsites.Sites) { s.Add(hostA, showing(page)) })
		compare(t, fmt.Sprint(size), report, want)
	}
}

func TestAPageThatIsShortOnlyOnceIsRead(t *testing.T) {
	asked := 0
	report, _ := inMemory(t, []rules.QuoteUse{quoteUse(pageA, "here", "x", "")}, nil, func(s *localsites.Sites) {
		s.Add(hostA, func(w http.ResponseWriter, r *http.Request) {
			if asked++; asked == 1 {
				showing("here, but wait")(w, r)
				return
			}
			showing(long("here"))(w, r)
		})
	})
	compare(t, "short once", report, "found")
}

func TestOnePageAtATimeForEachSite(t *testing.T) {
	const siteCount, pageCount = 13, 3
	var quotes []rules.QuoteUse
	var lock sync.Mutex
	open, asked := map[string]int{}, map[string]int{}
	handler := func(w http.ResponseWriter, r *http.Request) {
		lock.Lock()
		asked[r.Host+r.URL.Path]++
		if open[r.Host]++; open[r.Host] > 1 {
			t.Errorf("%s has %d open requests", r.Host, open[r.Host])
		}
		lock.Unlock()
		time.Sleep(time.Second)
		lock.Lock()
		open[r.Host]--
		lock.Unlock()
		showing(long("here"))(w, r)
	}
	for site := range siteCount {
		for page := range pageCount {
			quotes = append(quotes, quoteUse(fmt.Sprintf("https://site%d.example/%d", site, page), "here", "x", ""))
		}
	}
	report, took := inMemory(t, quotes, nil, func(s *localsites.Sites) {
		for site := range siteCount {
			s.Add(fmt.Sprintf("site%d.example", site), handler)
		}
	})
	if took != pageCount*time.Second {
		t.Errorf("the sites do not go side by side: %v", took)
	}
	if !report.passes() || len(asked) != siteCount*pageCount {
		t.Errorf("%d pages were asked for, and it passes: %v", len(asked), report.passes())
	}
	for page, count := range asked {
		if count != 1 {
			t.Errorf("%s was asked for %d times", page, count)
		}
	}
}

func TestManyPagesOfOneSite(t *testing.T) {
	const count = 200
	var open, asked atomic.Int64
	sites := localsites.Start(t.Errorf)
	defer sites.Close()
	sites.Add(hostA, func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		if now := open.Add(1); now > 1 {
			t.Errorf("there are %d open requests", now)
		}
		time.Sleep(time.Millisecond)
		open.Add(-1)
		showing(long("here"))(w, r)
	})
	var quotes []rules.QuoteUse
	for page := range count {
		address := fmt.Sprintf("https://a.example/%d", page)
		quotes = append(quotes, quoteUse(address, "here", "x", ""), quoteUse(address+"#part", "more words", "x", ""))
	}
	if report := lookUp(newReport(quotes, nil), sites.Way()); !report.passes() || asked.Load() != count {
		t.Errorf("%d requests, and it passes: %v", asked.Load(), report.passes())
	}
}

func TestTheRunEndsAfterTwentyMinutes(t *testing.T) {
	var quotes []rules.QuoteUse
	var pages []rules.PageUse
	for page := range 12 {
		quotes = append(quotes, quoteUse(fmt.Sprintf("https://a.example/%02d", page), "here", "x", ""))
		pages = append(pages, pageUse(fmt.Sprintf("https://b.example/%02d", page), "x"))
	}
	report, took := inMemory(t, quotes, pages, func(s *localsites.Sites) {
		s.Add(hostA, func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
		s.Add(hostB, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			for r.Context().Err() == nil {
				_, _ = io.WriteString(w, "x")
				_ = http.NewResponseController(w).Flush() // the reader may be gone
				time.Sleep(10 * time.Second)
			}
		})
	})
	if took < 20*time.Minute || took > 20*time.Minute+5*time.Second {
		t.Errorf("it took %v", took)
	}
	// One page takes 115 seconds, so ten of them are done after 19:10.
	var want []string
	for range 2 {
		want = append(want, slices.Repeat([]string{"not read no answer within 30 seconds"}, 10)...)
		want = append(want, slices.Repeat([]string{"not read the run took more than 20 minutes"}, 2)...)
	}
	compare(t, "two dead sites", report, want...)
}

func TestWhatWasReadBeforeTheEndStays(t *testing.T) {
	quotes := []rules.QuoteUse{quoteUse(pageB, "here", "x", "")}
	for page := range 12 {
		quotes = append(quotes, quoteUse(fmt.Sprintf("https://a.example/%02d", page), "here", "x", ""))
	}
	report, _ := inMemory(t, quotes, nil, func(s *localsites.Sites) {
		s.Add(hostA, func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
		s.Add(hostB, showing(long("here")))
	})
	if last := report.Quotes[len(report.Quotes)-1]; last.Page != pageB || last.Result != Found {
		t.Errorf("got %+v", last)
	}
}
