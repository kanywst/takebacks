package fetch_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kanywst/takebacks/internal/quotecheck/fetch"
	"github.com/kanywst/takebacks/internal/quotecheck/localsites"
)

const (
	host = "site.example"
	page = "https://site.example/page"
	good = "<p>a page</p>"
)

func answer(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, body) // the reader may be gone, and that is part of some tests
}

func goodPage(w http.ResponseWriter, _ *http.Request) { answer(w, good) }

func moveTo(address string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", address)
		w.WriteHeader(http.StatusMovedPermanently)
	}
}

// inTurn answers the first request with the first handler, and so on. The last
// one stays.
func inTurn(handlers ...http.HandlerFunc) http.HandlerFunc {
	turn := 0 // a site is asked for one page at a time
	return func(w http.ResponseWriter, r *http.Request) {
		now := handlers[min(turn, len(handlers)-1)]
		turn++
		now(w, r)
	}
}

func willDo(page []byte) bool { return string(page) == good }

func anything([]byte) bool { return true }

type outcome struct {
	last    string
	problem fetch.Problem
	took    time.Duration
}

// ask fetches one page on the clock of the test.
func ask(t *testing.T, setUp func(*localsites.Sites), enough func([]byte) bool) (got outcome) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		sites := localsites.StartInMemory(t.Errorf)
		defer sites.Close()
		setUp(sites)
		client := fetch.New(sites.Way())
		defer client.Close()
		start := time.Now()
		got.last, got.problem = client.Page(t.Context(), page, enough)
		got.took = time.Since(start)
	})
	return got
}

// failures has every problem that a single try can have.
var failures = []struct {
	what    string
	fail    http.HandlerFunc
	problem fetch.Problem
	each    time.Duration // how long one try takes
}{
	{"an error of the site", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(503) }, "status 503", 0},
	{"an error page that looks good", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(404)
		_, _ = io.WriteString(w, good)
	}, "status 404", 0},
	{"a success without a page", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }, "status 204", 0},
	{"a move to nowhere", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(302) }, "status 302", 0},
	{"no answer", func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }, "no answer within 30 seconds", 30 * time.Second},
	{"one byte at a time", drip, "no answer within 30 seconds", 30 * time.Second},
	{"a connection that breaks before the answer", func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }, "no connection", 0},
	{"plain text", typed("text/plain", good), "not HTML", 0},
	{"no kind", typed("", good), "not HTML", 0},
	{"a kind that only starts like HTML", typed("text/htmlx", good), "not HTML", 0},
	{"bytes that are not UTF-8", typed("text/html; charset=utf-8", good+"\xff"), "not UTF-8", 0},
	{"fewer bytes than announced", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "1000")
		answer(w, good)
	}, "the answer ended early", 0},
	{"a page in pieces that breaks off", func(w http.ResponseWriter, _ *http.Request) {
		answer(w, good)
		_ = http.NewResponseController(w).Flush()
		panic(http.ErrAbortHandler)
	}, "the answer ended early", 0},
	{"packed bytes that break off", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		whole := packed(good)
		answer(w, whole[:len(whole)-4])
	}, "the answer ended early", 0},
	{"too many bytes", typed("text/html", strings.Repeat("x", 10_000_001)), "more than 10 MB", 0},
	{"too many bytes, and not UTF-8", typed("text/html", strings.Repeat("\xff", 10_000_001)), "more than 10 MB", 0},
	{"too little text", typed("text/html", "Checking your browser"), "fewer than 500 characters of text", 0},
	{"a move without https", moveTo("http://site.example/page"), "moved to an address without https", 0},
	{"a move to a file", moveTo("file:///etc/passwd"), "moved to an address without https", 0},
	{"moves without end", moveTo(page), "moved more than 10 times", 0},
}

func typed(kind, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header()["Content-Type"] = []string{kind}
		_, _ = io.WriteString(w, body) // the reader stops when a page is too large
	}
}

func drip(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	for range 100 {
		if _, err := io.WriteString(w, "x"); err != nil {
			return
		}
		_ = http.NewResponseController(w).Flush()
		select {
		case <-time.After(10 * time.Second):
		case <-r.Context().Done():
			return
		}
	}
}

func packed(text string) string {
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	_, err := io.WriteString(w, text)
	if err := w.Close(); err != nil {
		panic(err)
	}
	if err != nil {
		panic(err)
	}
	return b.String()
}

func TestAPageThatFailsThreeTimesIsNotRead(t *testing.T) {
	for _, test := range failures {
		got := ask(t, func(s *localsites.Sites) { s.Add(host, test.fail) }, willDo)
		if want := (outcome{"", test.problem, 25*time.Second + 3*test.each}); got != want {
			t.Errorf("%s: got %+v, want %+v", test.what, got, want)
		}
	}
	got := ask(t, func(s *localsites.Sites) { s.Add(host, goodPage); s.Refuse(host, 3) }, willDo)
	if want := (outcome{"", "no connection", 25 * time.Second}); got != want {
		t.Errorf("a site that is down: got %+v", got)
	}
}

func TestAPageThatFailsTwiceIsRead(t *testing.T) {
	for _, test := range failures {
		tries := 0
		site := func(w http.ResponseWriter, r *http.Request) {
			tries++
			// A move without end asks for the same page 11 times in one try.
			perTry := 1
			if test.problem == "moved more than 10 times" {
				perTry = 11
			}
			if tries <= 2*perTry {
				test.fail(w, r)
				return
			}
			goodPage(w, r)
		}
		got := ask(t, func(s *localsites.Sites) { s.Add(host, site) }, willDo)
		if want := (outcome{page, "", 25*time.Second + 2*test.each}); got != want {
			t.Errorf("%s: got %+v, want %+v", test.what, got, want)
		}
	}
	got := ask(t, func(s *localsites.Sites) { s.Add(host, goodPage); s.Refuse(host, 2) }, willDo)
	if want := (outcome{page, "", 25 * time.Second}); got != want {
		t.Errorf("a site that is down: got %+v", got)
	}
}

func TestTheProblemOfTheLastTryIsReported(t *testing.T) {
	status := func(code int) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(code) }
	}
	got := ask(t, func(s *localsites.Sites) { s.Add(host, inTurn(status(500), status(404), status(410), goodPage)) }, willDo)
	if want := (outcome{"", "status 410", 25 * time.Second}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestAPageThatAnswersIsAskedForOnce(t *testing.T) {
	asked := 0
	got := ask(t, func(s *localsites.Sites) {
		s.Add(host, func(w http.ResponseWriter, r *http.Request) { asked++; goodPage(w, r) })
	}, willDo)
	if got != (outcome{page, "", 0}) || asked != 1 {
		t.Errorf("got %+v after %d requests", got, asked)
	}
}

func TestTheThirtySecondsHoldForAllMovesOfATry(t *testing.T) {
	slow := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-time.After(20 * time.Second):
				next(w, r)
			case <-r.Context().Done():
			}
		}
	}
	got := ask(t, func(s *localsites.Sites) {
		s.Add(host, slow(moveTo("https://new.example/page")))
		s.Add("new.example", slow(goodPage))
	}, willDo)
	if want := (outcome{"", "no answer within 30 seconds", 115 * time.Second}); got != want {
		t.Errorf("40 seconds with a move: got %+v, want %+v", got, want)
	}
	got = ask(t, func(s *localsites.Sites) { s.Add(host, slow(goodPage)) }, willDo)
	if want := (outcome{page, "", 20 * time.Second}); got != want {
		t.Errorf("20 seconds: got %+v, want %+v", got, want)
	}
}

func TestTheEndOfTheRunEndsATryAndAWait(t *testing.T) {
	for what, test := range map[string]struct {
		handler http.HandlerFunc
		limit   time.Duration
	}{
		"during a try":         {func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }, 10 * time.Second},
		"during the wait":      {func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(503) }, 3 * time.Second},
		"during the next wait": {func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(503) }, 15 * time.Second},
	} {
		synctest.Test(t, func(t *testing.T) {
			sites := localsites.StartInMemory(t.Errorf)
			defer sites.Close()
			sites.Add(host, test.handler)
			client := fetch.New(sites.Way())
			defer client.Close()
			start := time.Now()
			run, cancel := context.WithTimeout(t.Context(), test.limit)
			defer cancel()
			last, problem := client.Page(run, page, willDo)
			if took := time.Since(start); last != "" || problem != fetch.RunOver || took != test.limit {
				t.Errorf("%s: got %q, %q after %v", what, last, problem, took)
			}
		})
	}
	if fetch.RunOver != "the run took more than 20 minutes" {
		t.Errorf("got %q", fetch.RunOver)
	}
}

func TestAPageMayMove(t *testing.T) {
	// moves answers /1 with a move to /2 and so on, up to the last one.
	moves := func(count int) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			step := 0
			_, _ = fmt.Sscanf(r.URL.Path, "/%d", &step) // the first page has no number
			if step == count {
				goodPage(w, r)
				return
			}
			moveTo(fmt.Sprintf("/%d", step+1))(w, r)
		}
	}
	for what, test := range map[string]struct {
		setUp func(*localsites.Sites)
		want  outcome
	}{
		"10 times":      {func(s *localsites.Sites) { s.Add(host, moves(10)) }, outcome{last: "https://site.example/10"}},
		"11 times":      {func(s *localsites.Sites) { s.Add(host, moves(11)) }, outcome{problem: "moved more than 10 times", took: 25 * time.Second}},
		"without https": {func(s *localsites.Sites) { s.Add(host, moveTo("http://not-asked.example/")) }, outcome{problem: "moved to an address without https", took: 25 * time.Second}},
		// An address without a site belongs to the site that sent it.
		"to another site and on from there": {func(s *localsites.Sites) {
			s.Add(host, moveTo("https://new.example/page"))
			s.Add("new.example", inTurn(moveTo("/new/page"), goodPage))
		}, outcome{last: "https://new.example/new/page"}},
		"to a part of a page": {func(s *localsites.Sites) {
			s.Add(host, inTurn(moveTo("/new#part"), goodPage))
		}, outcome{last: "https://site.example/new"}},
	} {
		if got := ask(t, test.setUp, willDo); got != test.want {
			t.Errorf("%s: got %+v, want %+v", what, got, test.want)
		}
	}
}

func TestThePageMayHaveTenMillionBytes(t *testing.T) {
	const limit = 10_000_000
	for _, pack := range []bool{false, true} {
		for size, want := range map[int]outcome{
			limit:     {last: page},
			limit + 1: {problem: "more than 10 MB", took: 25 * time.Second},
		} {
			body := strings.Repeat("x", size)
			site := typed("text/html", body)
			if pack {
				body = packed(body)
				site = func(w http.ResponseWriter, _ *http.Request) {
					w.Header().Set("Content-Encoding", "gzip")
					answer(w, body)
				}
			}
			got := ask(t, func(s *localsites.Sites) { s.Add(host, site) }, func(page []byte) bool { return len(page) == size })
			if got != want {
				t.Errorf("%d bytes, packed %v: got %+v", size, pack, got)
			}
		}
	}
}

func TestEveryKindOfHTMLIsTaken(t *testing.T) {
	for _, kind := range []string{"text/html", "TEXT/HTML; Charset=UTF-8", "application/xhtml+xml", "text/html; charset", "text/html; charset=iso-8859-1"} {
		if got := ask(t, func(s *localsites.Sites) { s.Add(host, typed(kind, good)) }, willDo); got != (outcome{last: page}) {
			t.Errorf("%s: got %+v", kind, got)
		}
	}
}

func TestASiteLearnsOnlyWhichProgramAsks(t *testing.T) {
	var got []http.Header
	noted := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			got = append(got, r.Header.Clone())
			w.Header().Add("Set-Cookie", "who=you; Path=/; Secure")
			w.Header().Add("Set-Cookie", "who=you; Domain=example; Path=/")
			next(w, r)
		}
	}
	sites := localsites.Start(t.Errorf)
	defer sites.Close()
	sites.Add(host, noted(inTurn(moveTo("/second"), moveTo("https://name:word@new.example/third"), goodPage)))
	sites.Add("new.example", noted(goodPage))
	client := fetch.New(sites.Way())
	defer client.Close()
	for _, address := range []string{page, "https://name:word@site.example/again"} {
		if _, problem := client.Page(t.Context(), address, willDo); problem != "" {
			t.Errorf("%s: %s", address, problem)
		}
	}
	if len(got) != 4 {
		t.Fatalf("got %d requests", len(got))
	}
	want := map[string]string{
		"User-Agent":      "takebacks-quotecheck (+https://github.com/kanywst/takebacks)",
		"Accept":          "text/html",
		"Accept-Encoding": "gzip",
	}
	for i, header := range got {
		for name, values := range header {
			if name == "Connection" {
				continue
			}
			if len(values) != 1 || values[0] != want[name] {
				t.Errorf("request %d has %s: %q", i, name, values)
			}
		}
		if len(header) < len(want) {
			t.Errorf("request %d has only %v", i, header)
		}
	}
}

func TestALoginInAnAddressIsNotRemembered(t *testing.T) {
	got := ask(t, func(s *localsites.Sites) {
		s.Add(host, moveTo("https://name:word@new.example/page"))
		s.Add("new.example", goodPage)
	}, willDo)
	if got.last != "https://new.example/page" {
		t.Errorf("got %+v", got)
	}
}

func TestOnlyAValidCertificateIsTaken(t *testing.T) {
	for kind, want := range map[localsites.Certificate]outcome{
		localsites.Valid:         {last: page},
		localsites.WrongName:     {problem: "no connection", took: 25 * time.Second},
		localsites.UnknownIssuer: {problem: "no connection", took: 25 * time.Second},
		localsites.Old:           {problem: "no connection", took: 25 * time.Second},
	} {
		asked := 0
		got := ask(t, func(s *localsites.Sites) {
			s.AddWith(kind, host, func(w http.ResponseWriter, r *http.Request) { asked++; goodPage(w, r) })
		}, willDo)
		if got != want || (want.problem != "" && asked != 0) {
			t.Errorf("kind %d: got %+v after %d requests", kind, got, asked)
		}
	}
	// Without the list that only tests set, the issuer of the tests is not known.
	sites := localsites.Start(t.Errorf)
	defer sites.Close()
	sites.Add(host, func(http.ResponseWriter, *http.Request) { t.Error("the page was asked for") })
	way := sites.Way()
	way.Issuers = nil
	client := fetch.New(way)
	defer client.Close()
	run, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	if last, problem := client.Page(run, page, anything); last != "" || problem == "" {
		t.Errorf("got %q, %q", last, problem)
	}
}

func TestAnAddressWithoutHTTPSIsNotAsked(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sites := localsites.StartInMemory(t.Errorf)
		defer sites.Close()
		client := fetch.New(sites.Way())
		defer client.Close()
		for _, address := range []string{"http://site.example/page", "site.example/page", "", "https://", "https://[", "file:///etc/passwd"} {
			if last, problem := client.Page(t.Context(), address, anything); last != "" || problem != "no connection" {
				t.Errorf("%q: got %q, %q", address, last, problem)
			}
		}
	})
}
