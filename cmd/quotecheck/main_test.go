package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kanywst/takebacks/internal/quotecheck"
	"github.com/kanywst/takebacks/internal/quotecheck/localsites"
	"github.com/kanywst/takebacks/internal/rules"
)

const (
	caseVariable  = "QUOTECHECK_TEST_CASE"
	sitesVariable = "QUOTECHECK_TEST_SITES"
)

// program is the path of the built program. It has the shipped rules and would
// ask the real sites, so the tests start it only in ways that end before that.
var program string

// TestMain also plays the part of a process of its own, for what a test cannot
// survive. See inAnotherProcess.
func TestMain(m *testing.M) {
	if name := os.Getenv(caseVariable); name != "" {
		os.Exit(play(name))
	}
	folder, err := os.MkdirTemp("", "quotecheck")
	if err != nil {
		panic(err)
	}
	program = filepath.Join(folder, "quotecheck")
	build := exec.Command("go", "build", "-buildvcs=false", "-o", program, ".")
	if output, err := build.CombinedOutput(); err != nil {
		panic(string(output))
	}
	code := m.Run()
	if err := os.RemoveAll(folder); err != nil {
		panic(err)
	}
	os.Exit(code)
}

func play(name string) int {
	sites := localsites.Start(func(format string, values ...any) { panic(fmt.Sprintf(format, values...)) })
	sites.Add("a.example", showing(long("here")))
	call := quotecheck.Invocation{Quotes: quotesOf("https://a.example/a"), Sites: sites.Way()}
	switch name {
	case "all found":
	case "a crash":
		call.Sites.Connect = func(context.Context, string, string) (net.Conn, error) { panic("this part crashes") }
	case "more bytes after the answer":
		call.Quotes = quotesOf("https://a.example/a", "https://a.example/b")
		sites.Add("a.example", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/b" {
				time.Sleep(300 * time.Millisecond) // until the bytes after the first answer are noticed
				showing(long("here"))(w, r)
				return
			}
			sendMoreThanAsked(w, long("here"))
		})
	case "large pages":
		call = largeList(os.Getenv(sitesVariable))
	default:
		panic("there is no case " + name)
	}
	return start(call, os.Stdout, os.Stderr)
}

func sendMoreThanAsked(w http.ResponseWriter, page string) {
	connection, _, err := http.NewResponseController(w).Hijack()
	if err != nil {
		panic(err)
	}
	_, err = fmt.Fprintf(connection, "HTTP/1.1 200 OK\r\nContent-Type: text/html\r\nContent-Length: %d\r\n\r\n%s::error::from outside\n", len(page), page)
	if err != nil {
		panic(err)
	}
}

// inAnotherProcess starts this test program once more, as one of the cases.
func inAnotherProcess(name string) *exec.Cmd {
	c := exec.Command(os.Args[0])
	c.Env = append(os.Environ(), caseVariable+"="+name)
	return c
}

type result struct {
	code           int
	stdout, stderr string
}

func run(t *testing.T, c *exec.Cmd) result {
	t.Helper()
	var stdout, stderr bytes.Buffer
	if c.Stdout == nil {
		c.Stdout = &stdout
	}
	c.Stderr = &stderr
	err := c.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatalf("it did not run: %v", err)
	}
	return result{c.ProcessState.ExitCode(), stdout.String(), stderr.String()}
}

func long(text string) string { return text + strings.Repeat("<p>more words</p>", 60) }

func showing(page string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, page) // the reader may be gone
	}
}

// quotesOf makes a list with the quote "here" on each of the pages.
func quotesOf(pages ...string) (all []rules.QuoteUse) {
	for _, page := range pages {
		all = append(all, rules.QuoteUse{Evidence: rules.Evidence{Quote: "here", Page: page}, CommandName: "aws x"})
	}
	return all
}

func pagesRead(pages ...string) (all []rules.PageUse) {
	for _, page := range pages {
		all = append(all, rules.PageUse{PageRead: rules.PageRead{Page: page}, CommandName: "aws x"})
	}
	return all
}

func TestAnyArgumentIsWrongUsage(t *testing.T) {
	for _, arguments := range [][]string{{"--help"}, {"-h"}, {""}, {"--"}, {"https://a.example/a"}, {"a", "b"}} {
		want := result{2, "", "quotecheck: it takes no arguments\nusage: quotecheck\n"}
		if r := run(t, exec.Command(program, arguments...)); r != want {
			t.Errorf("%q: got %+v", arguments, r)
		}
	}
}

func TestTheCallHasEveryShippedQuoteAndTheRealSites(t *testing.T) {
	got, shipped := shippedCall([]string{"a"}), rules.Shipped()
	if len(got.Quotes) == 0 || !slices.Equal(got.Quotes, shipped.Quotes()) {
		t.Errorf("got the quotes %v", got.Quotes)
	}
	if len(got.Pages) == 0 || !slices.Equal(got.Pages, shipped.PagesRead()) {
		t.Errorf("got the pages %v", got.Pages)
	}
	// Any other way to the sites would let a program answer in their place.
	if got.Sites.Connect != nil || got.Sites.Issuers != nil {
		t.Errorf("it does not ask the real sites: %+v", got.Sites)
	}
	if !slices.Equal(got.Arguments, []string{"a"}) {
		t.Errorf("got the arguments %q", got.Arguments)
	}
}

// called runs the start function on the clock of the test.
func called(t *testing.T, quotes []rules.QuoteUse, pages []rules.PageUse, setUp func(*localsites.Sites)) (got result, took time.Duration) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		sites := localsites.StartInMemory(t.Errorf)
		defer sites.Close()
		setUp(sites)
		var stdout, stderr strings.Builder
		begin := time.Now()
		got.code = start(quotecheck.Invocation{Quotes: quotes, Pages: pages, Sites: sites.Way()}, &stdout, &stderr)
		took = time.Since(begin)
		got.stdout, got.stderr = stdout.String(), stderr.String()
	})
	if len(quotes) > 0 {
		localsites.CheckReport(t.Errorf, got.stdout, len(quotes), len(pages))
	}
	return got, took
}

func TestWithoutAQuoteNothingIsAsked(t *testing.T) {
	want := result{2, "", "quotecheck: there is no quote in the rules\n"}
	for _, pages := range [][]rules.PageUse{nil, pagesRead("https://a.example/a")} {
		// No site is set up, so a request would fail the test.
		if r, _ := called(t, nil, pages, func(*localsites.Sites) {}); r != want {
			t.Errorf("got %+v", r)
		}
	}
}

func TestOnlyAPerfectRunGivesZero(t *testing.T) {
	quotes := quotesOf("https://a.example/1", "https://a.example/2", "https://b.example/1", "https://b.example/2")
	pages := pagesRead("https://a.example/read", "https://b.example/1")
	good := showing(long("here"))
	bad := func(kind, body string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", kind)
			_, _ = io.WriteString(w, body) // the reader stops when a page is too large
		}
	}
	moved := func(address string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Location", address)
			w.WriteHeader(http.StatusMovedPermanently)
		}
	}
	for _, test := range []struct {
		what, path string
		handler    http.HandlerFunc
		code       int
		line       string // the first one of the report
	}{
		{"all found", "/1", good, 0, `quotes: 4 found, 0 missing, 0 not read; pages read: 2 there, 0 not read`},
		{"a quote moved", "/2", moved("/new"), 0, `moved: https://b.example/2 to https://b.example/new`},
		{"one is missing", "/2", showing(long("Here")), 1, `missing: aws x: "here" on https://b.example/2`},
		{"a page under pages read moved", "/1", moved("/new"), 1, `not read: aws x: https://b.example/1 (moved to https://b.example/new)`},
		{"an error", "/2", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(503) }, 1, `not read: aws x: "here" on https://b.example/2 (status 503)`},
		{"no answer", "/2", func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }, 1, `not read: aws x: "here" on https://b.example/2 (no answer within 30 seconds)`},
		{"no connection", "/2", func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }, 1, `not read: aws x: "here" on https://b.example/2 (no connection)`},
		{"not HTML", "/2", bad("text/plain", long("here")), 1, `not read: aws x: "here" on https://b.example/2 (not HTML)`},
		{"not UTF-8", "/2", bad("text/html", long("here")+"\xff"), 1, `not read: aws x: "here" on https://b.example/2 (not UTF-8)`},
		{"too few bytes", "/2", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "100000")
			good(w, r)
		}, 1, `not read: aws x: "here" on https://b.example/2 (the answer ended early)`},
		{"too large", "/2", bad("text/html", long("here")+strings.Repeat("x", 10_000_000)), 1, `not read: aws x: "here" on https://b.example/2 (more than 10 MB)`},
		{"too short", "/2", bad("text/html", "here"), 1, `not read: aws x: "here" on https://b.example/2 (fewer than 500 characters of text)`},
		{"moved without https", "/2", moved("http://b.example/2"), 1, `not read: aws x: "here" on https://b.example/2 (moved to an address without https)`},
		{"moved for ever", "/2", moved("/2"), 1, `not read: aws x: "here" on https://b.example/2 (moved more than 10 times)`},
	} {
		r, _ := called(t, quotes, pages, func(s *localsites.Sites) {
			s.Add("a.example", good)
			s.Add("b.example", func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == test.path {
					test.handler(w, r)
					return
				}
				good(w, r)
			})
		})
		if line, _, _ := strings.Cut(r.stdout, "\n"); r.code != test.code || line != test.line || r.stderr != "" {
			t.Errorf("%s: got %d, %q, %q", test.what, r.code, r.stdout, r.stderr)
		}
	}
}

func TestTheRunIsOverAfterTwentyMinutes(t *testing.T) {
	var dead, dripping []string
	for page := range 12 {
		dead = append(dead, fmt.Sprintf("https://a.example/%02d", page))
		dripping = append(dripping, fmt.Sprintf("https://b.example/%02d", page))
	}
	r, took := called(t, quotesOf(append(dead, dripping...)...), nil, func(s *localsites.Sites) {
		s.Add("a.example", func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
		s.Add("b.example", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			for r.Context().Err() == nil {
				_, _ = io.WriteString(w, "x")
				_ = http.NewResponseController(w).Flush() // the reader may be gone
				time.Sleep(10 * time.Second)
			}
		})
	})
	if took < 20*time.Minute || took > 20*time.Minute+5*time.Second || r.code != 1 {
		t.Errorf("got %d after %v", r.code, took)
	}
	for problem, want := range map[string]int{"(no answer within 30 seconds)\n": 20, "(the run took more than 20 minutes)\n": 4} {
		if got := strings.Count(r.stdout, problem); got != want {
			t.Errorf("%d lines with %q, want %d", got, problem, want)
		}
	}
}

func TestAReportThatCannotBeWritten(t *testing.T) {
	const totals = "quotes: 1 found, 0 missing, 0 not read; pages read: 0 there, 0 not read\n"
	if r := run(t, inAnotherProcess("all found")); r != (result{0, totals, ""}) {
		t.Fatalf("with a reader, got %+v", r)
	}

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	c := inAnotherProcess("all found")
	c.Stdout = writer
	if r := run(t, c); r.code != 2 || !strings.HasPrefix(r.stderr, "quotecheck: the report could not be written: ") {
		t.Errorf("without a reader, got %+v", r)
	}
	if err := writer.Close(); err != nil {
		t.Error(err)
	}
}

func TestADeviceThatIsFull(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("only Linux has /dev/full")
	}
	full, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	c := inAnotherProcess("all found")
	c.Stdout = full
	if r := run(t, c); r.code != 2 || !strings.HasPrefix(r.stderr, "quotecheck: the report could not be written: ") {
		t.Errorf("got %+v", r)
	}
	if err := full.Close(); err != nil {
		t.Error(err)
	}
}

func TestACrashGivesNoReport(t *testing.T) {
	r := run(t, inAnotherProcess("a crash"))
	if r.code != 2 || r.stdout != "" || !strings.Contains(r.stderr, "this part crashes") {
		t.Errorf("got %+v", r)
	}
}

func TestBytesAfterAnAnswerAreNotPrinted(t *testing.T) {
	const totals = "quotes: 2 found, 0 missing, 0 not read; pages read: 0 there, 0 not read\n"
	if r := run(t, inAnotherProcess("more bytes after the answer")); r != (result{0, totals, ""}) {
		t.Errorf("got %+v", r)
	}
}
