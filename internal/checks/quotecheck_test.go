package checks

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

const (
	quotePackage = module + "cmd/quotecheck"
	quoteSample  = "internal/checks/testdata/quotecheck"
)

// quoteTargets are the systems that the quote check is built for: the runner on
// GitHub, and a Mac.
var quoteTargets = []string{"linux/amd64", "darwin/arm64"}

// quoteAllowed is what each part of the quote check may use, apart from what is
// free for all of our code. A new line needs a reason in the pull request.
var quoteAllowed = map[string]map[string][]string{
	"cmd/quotecheck": {
		"os":        {"Args", "Stdout", "Stderr", "Exit"},
		"os/signal": {"Ignore"},
		"syscall":   {"SIGPIPE"},
		"log":       {"SetOutput"},
	},
	"internal/quotecheck": {
		"net/url": {"Parse", "URL", "URL.Hostname"},
		"context": everything, "sync": everything,
	},
	// The only part that asks the network.
	"internal/quotecheck/fetch": {
		"net/http": {
			"Client", "Client.Do", "Client.CloseIdleConnections", "Transport", "ProxyFromEnvironment",
			"Request", "NewRequestWithContext", "MethodGet", "Response", "StatusOK", "Header", "Header.Get", "Header.Set", "Header.Del",
		},
		"net":         {"Conn"},
		"crypto/tls":  {"Config"},
		"crypto/x509": {"CertPool"},
		"net/url":     {"URL", "URL.String"},
		"mime":        {"ParseMediaType"},
		"context":     everything, "sync": everything,
	},
	"internal/quotecheck/text": {"html": {"UnescapeString"}},
}

// quoteArrows says which of our packages each part of the quote check may use.
var quoteArrows = map[string][]string{
	"cmd/quotecheck":            {"internal/quotecheck", "internal/rules"},
	"internal/quotecheck":       {"internal/quotecheck/fetch", "internal/quotecheck/text", "internal/rules", "internal/safe"},
	"internal/quotecheck/fetch": nil,
	"internal/quotecheck/text":  nil,
	"internal/rules":            nil,
	"internal/safe":             nil,
}

// quoteLimits gives the list for one of our packages.
func quoteLimits(lists map[string]map[string][]string) func(ours string) map[string][]string {
	return func(ours string) map[string][]string {
		limits := map[string][]string{}
		for path, names := range allowed {
			if slices.Equal(names, everything) {
				limits[path] = names
			}
		}
		maps.Copy(limits, lists[ours])
		return limits
	}
}

func TestTheQuoteCheckUsesOnlyWhatIsAllowed(t *testing.T) {
	for _, target := range quoteTargets {
		if found := forbiddenUses(t, target, quotePackage, quoteLimits(quoteAllowed)); len(found) > 0 {
			t.Errorf("%s: %q", target, found)
		}
	}
}

func TestSamplesOfAForbiddenQuoteCheckAreFound(t *testing.T) {
	// The two samples get the lists of the parts that they stand for.
	got := forbiddenUses(t, "linux/amd64", module+quoteSample, quoteLimits(map[string]map[string][]string{
		quoteSample:            quoteAllowed["cmd/quotecheck"],
		quoteSample + "/check": quoteAllowed["internal/quotecheck"],
	}))
	want := []string{
		"the name InsecureSkipVerify in main.go",
		"syscall.Exec", "os.Remove", "crypto/tls", "crypto/tls.Config", "crypto/tls.Listen",
		"net/http", "net/http.ListenAndServe",
		"net/http.Client", "net/http.Client.Do", "net/http.MethodGet", "net/http.NewRequestWithContext", // the request outside the part for it
	}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
}

func TestEachPartOfTheQuoteCheckUsesOnlyTheOnesItMayKnow(t *testing.T) {
	// Waits and deadlines need the clock. No time gets into the report.
	if found := brokenArrows(t, quotePackage, quoteArrows, mayUseTheClock); len(found) > 0 {
		t.Errorf("%q", found)
	}
	got := brokenArrows(t, module+quoteSample, map[string][]string{quoteSample: nil}, mayUseTheClock)
	want := []string{quoteSample + " uses " + quoteSample + "/check", quoteSample + "/check is not on the list"}
	if !slices.Equal(got, want) {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
}

// overTheBorder names every package of the quote check in a program.
func overTheBorder(t *testing.T, target, path string) []string {
	t.Helper()
	var found []string
	for name := range list(t, target, path) {
		if strings.HasPrefix(name+"/", module+"internal/quotecheck/") || strings.HasPrefix(name+"/", quotePackage+"/") {
			found = append(found, strings.TrimPrefix(name, module))
		}
	}
	slices.Sort(found)
	return found
}

func TestTakebacksHasNothingOfTheQuoteCheck(t *testing.T) {
	for _, target := range targets {
		if found := overTheBorder(t, target, mainPackage); len(found) > 0 {
			t.Errorf("%s: takebacks has %q", target, found)
		}
	}
	want := []string{"internal/quotecheck", "internal/quotecheck/fetch", "internal/quotecheck/text"}
	if got := overTheBorder(t, "linux/amd64", samples+"border"); !slices.Equal(got, want) {
		t.Errorf("in the sample, got %q, want %q", got, want)
	}
}
