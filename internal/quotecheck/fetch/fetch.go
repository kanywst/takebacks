// Package fetch asks a site for one page. It is the only part of this module
// that uses the network, and takebacks does not contain it.
package fetch

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	userAgent = "takebacks-quotecheck (+https://github.com/kanywst/takebacks)"
	tryLimit  = 30 * time.Second
	maxBytes  = 10_000_000
	maxMoves  = 10
)

// waits stand between the tries, so there is one try more than there are waits.
var waits = []time.Duration{5 * time.Second, 20 * time.Second}

// Problem says why a page was not read. It is always one of our own texts,
// because an error of Go may hold a text of the site.
type Problem string

// RunOver is the problem of a page that was not done when the time of the whole
// run was over.
const RunOver Problem = "the run took more than 20 minutes"

const (
	noAnswer     Problem = "no answer within 30 seconds"
	noConnection Problem = "no connection"
	notHTML      Problem = "not HTML"
	notUTF8      Problem = "not UTF-8"
	endedEarly   Problem = "the answer ended early"
	tooLarge     Problem = "more than 10 MB"
	tooShort     Problem = "fewer than 500 characters of text"
	withoutHTTPS Problem = "moved to an address without https"
	tooManyMoves Problem = "moved more than 10 times"
)

func (p Problem) Error() string { return string(p) }

// Way is how the sites are reached. The program uses the empty one: the network
// and the issuers of certificates that the system knows. Only tests set another.
type Way struct {
	Connect func(ctx context.Context, network, address string) (net.Conn, error)
	Issuers *x509.CertPool
}

// Client asks for pages. It has no store for cookies.
type Client struct {
	http http.Client
}

// New makes a client that asks the sites in the given way.
func New(way Way) *Client {
	return &Client{http.Client{
		CheckRedirect: checkMove,
		// With settings of our own for the encryption, Go speaks only HTTP/1.1.
		Transport: &http.Transport{
			Proxy:           http.ProxyFromEnvironment,
			DialContext:     way.Connect,
			TLSClientConfig: &tls.Config{RootCAs: way.Issuers},
		},
	}}
}

// Close ends the connections that are open for a next page.
func (c *Client) Close() { c.http.CloseIdleConnections() }

// checkMove is asked before each move. What it changes is not sent.
func checkMove(next *http.Request, before []*http.Request) error {
	if next.URL.Scheme != "https" {
		return withoutHTTPS
	}
	if len(before) > maxMoves {
		return tooManyMoves
	}
	next.Header.Del("Referer")
	next.URL.User = nil
	return nil
}

// Page reads one page, with up to three tries. enough says whether the bytes of
// a page will do. The result is the last address of the page, or a problem.
func (c *Client) Page(run context.Context, address string, enough func(page []byte) bool) (last string, problem Problem) {
	for try := 0; ; try++ {
		last, problem = c.try(run, address, enough)
		if problem == "" || problem == RunOver || try == len(waits) {
			return last, problem
		}
		select {
		case <-time.After(waits[try]):
		case <-run.Done():
			return "", RunOver
		}
	}
}

func (c *Client) try(run context.Context, address string, enough func(page []byte) bool) (last string, problem Problem) {
	page, last, problem := c.get(run, address)
	switch {
	case problem != "":
		return "", problem
	case !utf8.Valid(page):
		return "", notUTF8
	case !enough(page):
		return "", tooShort
	}
	return last, ""
}

// get makes one request, with all its moves, and reads the answer to its end.
func (c *Client) get(run context.Context, address string) (page []byte, last string, problem Problem) {
	try, cancel := context.WithTimeout(run, tryLimit)
	defer cancel()
	request, err := http.NewRequestWithContext(try, http.MethodGet, address, nil)
	if err != nil || request.URL.Scheme != "https" {
		return nil, "", noConnection
	}
	request.URL.User = nil
	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("Accept", "text/html")

	response, err := c.http.Do(request)
	if err == nil {
		defer func() { _ = response.Body.Close() }() // everything that counts was read before
		page, problem = read(response)
	} else if !errors.As(err, &problem) {
		problem = noConnection
	}
	// A limit that is over is the reason for every other failure after it.
	switch {
	case run.Err() != nil:
		return nil, "", RunOver
	case try.Err() != nil:
		return nil, "", noAnswer
	case problem != "":
		return nil, "", problem
	}
	return page, lastAddress(address, response), ""
}

func read(response *http.Response) (page []byte, problem Problem) {
	if response.StatusCode != http.StatusOK {
		return nil, Problem(fmt.Sprintf("status %d", response.StatusCode))
	}
	// A mistake behind the kind, such as in the name of the characters, does not
	// matter. A kind that cannot be read is empty.
	kind, _, _ := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if kind != "text/html" && kind != "application/xhtml+xml" {
		return nil, notHTML
	}
	page, err := io.ReadAll(io.LimitReader(response.Body, maxBytes+1))
	switch {
	case len(page) > maxBytes:
		return nil, tooLarge
	case err != nil:
		return nil, endedEarly
	}
	return page, ""
}

// lastAddress gives the address of the answer. For a page that did not move, it
// is the address as the rule has it, letter for letter.
func lastAddress(address string, response *http.Response) string {
	if response.Request.Response == nil {
		return address
	}
	last, _, _ := strings.Cut(response.Request.URL.String(), "#")
	return last
}
