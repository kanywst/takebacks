package quotecheck

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kanywst/takebacks/internal/quotecheck/localsites"
	"github.com/kanywst/takebacks/internal/rules"
)

func quoteResult(page, quote string, result Result, detail string, commands ...string) QuoteResult {
	q := QuoteResult{Quote: quote, Page: page, Result: result, Detail: detail}
	for _, command := range commands {
		q.Uses = append(q.Uses, quoteUse(page, quote, command, ""))
	}
	return q
}

func pageResult(page string, result Result, detail string, commands ...string) PageResult {
	p := PageResult{Page: page, Result: result, Detail: detail}
	for _, command := range commands {
		p.Uses = append(p.Uses, pageUse(page, command))
	}
	return p
}

// lines gives the report without the totals.
func lines(t *testing.T, r Report) []string {
	t.Helper()
	text := r.text()
	localsites.CheckReport(t.Errorf, text, len(r.Quotes), len(r.Pages))
	all := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	return all[:len(all)-1]
}

func TestEachLineOfTheReport(t *testing.T) {
	const quote, page, other = "Objects are gone.", "https://a.example/a", "https://b.example/b"
	for _, test := range []struct {
		what   string
		report Report
		want   string
	}{
		{"missing", Report{Quotes: []QuoteResult{quoteResult(page, quote, Missing, "", "aws s3 rm")}},
			`missing: aws s3 rm: "Objects are gone." on https://a.example/a`},
		{"missing on a page that moved", Report{Quotes: []QuoteResult{quoteResult(page, quote, Missing, other, "aws s3 rm")}},
			`missing: aws s3 rm: "Objects are gone." on https://a.example/a (moved to https://b.example/b)`},
		{"not read", Report{Quotes: []QuoteResult{quoteResult(page, quote, NotRead, "status 503", "aws s3 rm")}},
			`not read: aws s3 rm: "Objects are gone." on https://a.example/a (status 503)`},
		{"a page that was not read", Report{Pages: []PageResult{pageResult(page, NotRead, "status 404", "docker volume rm")}},
			`not read: docker volume rm: https://a.example/a (status 404)`},
		{"a page that moved", Report{Pages: []PageResult{pageResult(page, NotRead, "moved to "+other, "docker volume rm")}},
			`not read: docker volume rm: https://a.example/a (moved to https://b.example/b)`},
		{"found elsewhere", Report{Quotes: []QuoteResult{quoteResult(page, quote, Found, other, "aws s3 rm")}},
			`moved: https://a.example/a to https://b.example/b`},
		{"several rules, A to Z and each once", Report{Quotes: []QuoteResult{quoteResult(page, quote, Missing, "", "gh x", "aws y", "gh x", "aws x")}},
			`missing: aws x, aws y, gh x: "Objects are gone." on https://a.example/a`},
		{"several rules for a page", Report{Pages: []PageResult{pageResult(page, NotRead, "not HTML", "gh x", "aws y")}},
			`not read: aws y, gh x: https://a.example/a (not HTML)`},
		{"a quote with quote marks", Report{Quotes: []QuoteResult{quoteResult(page, `the "x" can’t`, Missing, "", "aws x")}},
			`missing: aws x: "the "x" can’t" on https://a.example/a`},
	} {
		if got := lines(t, test.report); !slices.Equal(got, []string{test.want}) {
			t.Errorf("%s: got\n%q\nwant\n%q", test.what, got, test.want)
		}
	}
	if got := lines(t, Report{Quotes: []QuoteResult{quoteResult(page, quote, Found, "", "aws x")}, Pages: []PageResult{pageResult(page, Read, "", "aws x")}}); len(got) != 0 {
		t.Errorf("what is good has the lines %q", got)
	}
}

func TestTheTotals(t *testing.T) {
	report := Report{
		Quotes: []QuoteResult{
			quoteResult(pageA, "1", Found, "", "x"), quoteResult(pageA, "2", Found, "", "x"), quoteResult(pageA, "3", Found, "", "x"),
			quoteResult(pageA, "4", Missing, "", "x"), quoteResult(pageA, "5", Missing, "", "x"), quoteResult(pageB, "1", NotRead, "not HTML", "x"),
		},
		Pages: []PageResult{
			pageResult(pageA, Read, "", "x"), pageResult(pageB, NotRead, "not HTML", "x"),
		},
	}
	if text := report.text(); !strings.HasSuffix(text, "\nquotes: 3 found, 2 missing, 1 not read; pages read: 1 there, 1 not read\n") {
		t.Errorf("got %q", text)
	}
}

func TestTheOrderOfTheReport(t *testing.T) {
	const pageC = "https://c.example/c"
	report := Report{
		Quotes: []QuoteResult{
			quoteResult(pageA, "1", Found, "https://new.example/a", "x"),
			quoteResult(pageA, "2", Found, "https://new.example/a", "x"),
			quoteResult(pageB, "b", Missing, "", "x"),
			quoteResult(pageB, "c", NotRead, "not HTML", "x"),
			quoteResult(pageC, "1", Missing, "https://new.example/c", "x"),
			quoteResult(pageC, "2", Found, "https://new.example/c", "x"),
		},
		Pages: []PageResult{
			pageResult(pageA, NotRead, "moved to https://new.example/a", "x"), pageResult(pageB, NotRead, "not HTML", "x"),
		},
	}
	want := []string{
		`not read: x: https://a.example/a (moved to https://new.example/a)`,
		`not read: x: https://b.example/b (not HTML)`,
		`missing: x: "b" on https://b.example/b`,
		`not read: x: "c" on https://b.example/b (not HTML)`,
		`missing: x: "1" on https://c.example/c (moved to https://new.example/c)`,
		`moved: https://a.example/a to https://new.example/a`,
		`moved: https://c.example/c to https://new.example/c`,
	}
	if got := lines(t, report); !slices.Equal(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestTextFromOutsideDoesNothingInTheLog(t *testing.T) {
	const start = "https://new.example/?"
	for what, test := range map[string]struct{ sent, want string }{
		"an order for GitHub":          {"::error::x", "::error::x"},
		"signs that change direction":  {"\u202ea\u2066", `\u202ea\u2066`},
		"signs that break a line":      {"a\u2028::error::b\u0085", `a\u2028::error::b\u0085`},
		"bytes that are not UTF-8":     {"a\xff\x9bb", `a\xff\x9bb`},
		"a sign that cannot be seen":   {"a\u200bb", `a\u200bb`},
		"5,000 characters":             {strings.Repeat("a", 5000), strings.Repeat("a", 200-len(start))},
		"5,000 characters of 3 bytes":  {strings.Repeat("漢", 5000), strings.Repeat("漢", 200-len(start))},
		"signs for bytes in the query": {"%1b[2J%0a::error::", "%1b[2J%0a::error::"},
	} {
		var text strings.Builder
		var code int
		synctest.Test(t, func(t *testing.T) {
			sites := localsites.StartInMemory(t.Errorf)
			defer sites.Close()
			sites.Add(hostA, movedTo(start+test.sent))
			sites.Add("new.example", showing(long("here")))
			call := Invocation{
				Quotes: []rules.QuoteUse{quoteUse(pageA, "here", "x", ""), quoteUse(pageA, "gone", "x", "")},
				Pages:  []rules.PageUse{pageUse(pageA, "x")}, Sites: sites.Way(),
			}
			code = Run(call, &text, &text)
		})
		want := "not read: x: " + pageA + " (moved to " + start + test.want + ")\n" +
			`missing: x: "gone" on ` + pageA + " (moved to " + start + test.want + ")\n" +
			"moved: " + pageA + " to " + start + test.want + "\n" +
			"quotes: 1 found, 1 missing, 0 not read; pages read: 0 there, 1 not read\n"
		if text.String() != want || code != 1 {
			t.Errorf("%s: got %d\n%s\nwant\n%s", what, code, text.String(), want)
		}
		localsites.CheckReport(t.Errorf, text.String(), 2, 1)
	}
}

func TestTextOfAPageOrOfAnErrorIsNotPrinted(t *testing.T) {
	const secret = "::error::from-outside"
	for what, handler := range map[string]http.HandlerFunc{
		"a page":            showing(long(secret)),
		"an address":        movedTo("https://[" + secret),
		"a control sign":    movedTo("https://new.example/\x1b" + secret),
		"a kind":            func(w http.ResponseWriter, _ *http.Request) { w.Header().Set("Content-Type", secret) },
		"the login":         movedTo("https://" + secret + "@a.example/new"),
		"a page that fails": func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500); showing(secret)(w, r) },
	} {
		report, _ := inMemory(t, []rules.QuoteUse{quoteUse(pageA, "here", "x", "")}, nil, func(s *localsites.Sites) {
			s.Add(hostA, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/new" {
					showing(long(""))(w, r)
					return
				}
				handler(w, r)
			})
		})
		if text := report.text(); strings.Contains(text, "from-outside") || report.passes() {
			t.Errorf("%s: got %q", what, text)
		}
	}
}

func TestTheSamePagesGiveTheSameReport(t *testing.T) {
	const siteCount, pageCount = 6, 4
	sites := localsites.Start(t.Errorf)
	defer sites.Close()
	var quotes []rules.QuoteUse
	var pages []rules.PageUse
	for site := range siteCount {
		host := fmt.Sprintf("site%d.example", site)
		sites.Add(host, func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(rand.N(5 * time.Millisecond))
			if r.URL.Path == "/1" {
				movedTo("/new")(w, r)
				return
			}
			showing(long("here"))(w, r)
		})
		for page := range pageCount {
			address := fmt.Sprintf("https://%s/%d", host, page)
			quotes = append(quotes, quoteUse(address, "here", "aws x", ""), quoteUse(address, "gone", "aws y", ""), quoteUse(address, "gone", "aws x", ""))
			pages = append(pages, pageUse(address, "aws x"))
		}
	}
	var first string
	for i := range 20 {
		var text strings.Builder
		if code := Run(Invocation{Quotes: quotes, Pages: pages, Sites: sites.Way()}, &text, &text); code != 1 {
			t.Fatalf("got exit code %d: %s", code, text.String())
		}
		localsites.CheckReport(t.Errorf, text.String(), 2*siteCount*pageCount, siteCount*pageCount)
		if i == 0 {
			first = text.String()
		}
		if text.String() != first {
			t.Errorf("run %d gives\n%s\nand the first one gave\n%s", i, text.String(), first)
		}
	}
	if count := strings.Count(first, "\n"); count != siteCount*(pageCount+1+1)+1 {
		t.Errorf("the report has %d lines", count)
	}
}

type failing struct{ written int }

func (f *failing) Write(p []byte) (int, error) { f.written++; return len(p) / 2, nil }

func TestTheReportIsWrittenWithOneCall(t *testing.T) {
	sites := localsites.Start(t.Errorf)
	defer sites.Close()
	sites.Add(hostA, showing(long("here")))
	call := Invocation{Quotes: []rules.QuoteUse{quoteUse(pageA, "here", "x", ""), quoteUse(pageA, "words", "x", "")}, Sites: sites.Way()}
	var stdout failing
	var stderr strings.Builder
	if code := Run(call, &stdout, &stderr); code != 2 || stdout.written != 1 || stderr.String() != "quotecheck: the report could not be written: short write\n" {
		t.Errorf("got %d after %d calls: %s", code, stdout.written, stderr.String())
	}
}
