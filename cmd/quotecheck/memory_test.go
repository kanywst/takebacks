package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/kanywst/takebacks/internal/quotecheck"
	"github.com/kanywst/takebacks/internal/quotecheck/localsites"
)

const siteCount = 13

func largeAddress(page int) string {
	return fmt.Sprintf("https://site%d.example/%d", page%siteCount, page)
}

// largeList is the part of the process that is measured. It asks the sites of the
// test for as many pages as the first line says.
func largeList(from string) quotecheck.Invocation {
	first, shared, _ := strings.Cut(from, "\n")
	count, err := strconv.Atoi(first)
	if err != nil {
		panic(err)
	}
	var pages []string
	for page := range count {
		pages = append(pages, largeAddress(page))
	}
	return quotecheck.Invocation{Quotes: quotesOf(pages...), Sites: localsites.Join(shared)}
}

func TestMemoryOfARun(t *testing.T) {
	if os.Getenv("TAKEBACKS_RUNNER_TESTS") == "" {
		t.Skip("it measures memory, and runs only when TAKEBACKS_RUNNER_TESTS is set")
	}
	if runtime.GOOS != "linux" {
		t.Skip("the size is read as Linux gives it")
	}
	// The quote stands at the end, and the page is just below the limit.
	const size, end = 9_999_999, "<p>here</p>"
	paragraph := "<p>Nothing <b>can</b> be undone.</p>\n"
	page := []byte(strings.Repeat(paragraph, size/len(paragraph)+1)[:size-len(end)] + end)
	packedPage := pack(t, page)
	large := func(w http.ResponseWriter, packed bool) {
		content := page
		if packed {
			content = packedPage
		}
		_, _ = w.Write(content) // a failure would show as a page that is not read
	}
	withoutEnd := func(w http.ResponseWriter, packed bool) {
		var to io.Writer = w
		if packed {
			to = gzip.NewWriter(w)
		}
		for {
			if _, err := to.Write(page); err != nil {
				return // the check has stopped reading
			}
		}
	}
	for _, test := range []struct {
		what   string
		pages  int
		answer func(w http.ResponseWriter, packed bool)
		code   int
		totals string
	}{
		{"large pages", 200, large, 0, "quotes: 200 found, 0 missing, 0 not read; pages read: 0 there, 0 not read\n"},
		{"pages without end", siteCount, withoutEnd, 1, "quotes: 0 found, 0 missing, 13 not read; pages read: 0 there, 0 not read\n"},
	} {
		r, most, took := measure(t, test.pages, test.answer)
		t.Logf("%s: %d MB, %v", test.what, most/1_000_000, took)
		if most > 1_000_000_000 {
			t.Errorf("%s: it held %d bytes, and 1 GB is the limit", test.what, most)
		}
		if r.code != test.code || !strings.HasSuffix(r.stdout, test.totals) || r.stderr != "" ||
			strings.Count(r.stdout, "(more than 10 MB)\n") != strings.Count(r.stdout, "\n")-1 {
			t.Errorf("%s: got %+v", test.what, r)
		}
	}
}

// measure lets a process of its own ask for the pages and gives the highest use
// of memory of that process. Every second page is packed.
func measure(t *testing.T, pages int, answer func(w http.ResponseWriter, packed bool)) (r result, most int64, took time.Duration) {
	t.Helper()
	sites := localsites.Start(t.Errorf)
	defer sites.Close()
	for site := range siteCount {
		sites.Add(fmt.Sprintf("site%d.example", site), func(w http.ResponseWriter, r *http.Request) {
			number, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/"))
			if err != nil {
				t.Errorf("%s was asked for", r.URL)
			}
			packed := number%2 == 1
			w.Header().Set("Content-Type", "text/html")
			if packed {
				w.Header().Set("Content-Encoding", "gzip")
			}
			answer(w, packed)
		})
	}
	c := inAnotherProcess("large pages")
	c.Env = append(c.Env, fmt.Sprintf("%s=%d\n%s", sitesVariable, pages, sites.Shared()))
	start := time.Now()
	r = run(t, c)
	took = time.Since(start)
	usage, known := c.ProcessState.SysUsage().(*syscall.Rusage)
	if !known {
		t.Fatal("the system does not say how much memory was used")
	}
	return r, int64(usage.Maxrss) * 1024, took
}

func pack(t *testing.T, content []byte) []byte {
	t.Helper()
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	if _, err := w.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
