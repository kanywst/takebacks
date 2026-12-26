// Package localsites holds the sites that the tests of the quote check ask in
// place of the real ones. Every name leads to this computer, and a name that a
// test did not set up fails the test. No program contains this package.
package localsites

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"

	"github.com/kanywst/takebacks/internal/quotecheck/fetch"
)

// Fail reports a mistake of a test, such as t.Errorf.
type Fail func(format string, values ...any)

// Sites is a group of sites behind one server.
type Sites struct {
	fail    Fail
	issuer  issuer
	server  *httptest.Server
	connect func(ctx context.Context) (net.Conn, error)

	lock  sync.Mutex
	sites map[string]*site
}

type site struct {
	handler     http.Handler
	certificate *tls.Certificate
	refusals    int // how many more connections are refused
}

// Start gives sites that listen on this computer.
func Start(fail Fail) *Sites {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	return start(fail, listener, connectTo(listener.Addr().String()))
}

// StartInMemory gives sites for a test with the clock of testing/synctest. Such
// a clock stands still while a real connection waits.
func StartInMemory(fail Fail) *Sites {
	memory := &memoryListener{connections: make(chan net.Conn), closed: make(chan struct{})}
	return start(fail, memory, memory.connect)
}

func start(fail Fail, listener net.Listener, connect func(context.Context) (net.Conn, error)) *Sites {
	leaveOutProxies()
	s := &Sites{fail: fail, issuer: newIssuer(), connect: connect, sites: map[string]*site{}}
	s.server = &httptest.Server{Listener: listener, Config: &http.Server{
		Handler:  http.HandlerFunc(s.answer),
		ErrorLog: log.New(io.Discard, "", 0), // refused certificates are part of the tests
	}}
	s.server.TLS = &tls.Config{GetCertificate: s.certificateFor}
	s.server.StartTLS()
	return s
}

// leaveOutProxies keeps the settings of the system out of the tests. Go reads
// them once, at the first request.
func leaveOutProxies() {
	for _, name := range []string{"HTTP_PROXY", "HTTPS_PROXY", "http_proxy", "https_proxy"} {
		if err := os.Unsetenv(name); err != nil {
			panic(err)
		}
	}
}

// Close ends every connection.
func (s *Sites) Close() {
	s.server.CloseClientConnections()
	s.server.Close()
}

// Add sets up a site with a valid certificate.
func (s *Sites) Add(host string, handler http.HandlerFunc) { s.AddWith(Valid, host, handler) }

// AddWith sets up a site with a certificate of the given kind.
func (s *Sites) AddWith(kind Certificate, host string, handler http.HandlerFunc) {
	certificate := s.issuer.certificate(kind, host)
	s.lock.Lock()
	defer s.lock.Unlock()
	s.sites[host] = &site{handler: handler, certificate: certificate}
}

// Refuse makes the next connections to a site fail.
func (s *Sites) Refuse(host string, times int) {
	s.lock.Lock()
	defer s.lock.Unlock()
	s.sites[host].refusals = times
}

// Way gives the way to these sites, in place of the one to the real sites.
func (s *Sites) Way() fetch.Way {
	return fetch.Way{Connect: s.connectByName, Issuers: s.issuer.list()}
}

var errRefused = errors.New("connection refused")

func (s *Sites) connectByName(ctx context.Context, _, address string) (net.Conn, error) {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	s.lock.Lock()
	found := s.sites[host]
	refused := found == nil || found.refusals > 0
	if found != nil && refused {
		found.refusals--
	}
	s.lock.Unlock()
	if found == nil {
		s.fail("the test did not set up %s", address)
	}
	if refused {
		return nil, errRefused
	}
	return s.connect(ctx)
}

func (s *Sites) certificateFor(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
	s.lock.Lock()
	found := s.sites[hello.ServerName]
	s.lock.Unlock()
	if found == nil {
		s.fail("the test did not set up %s", hello.ServerName)
		return nil, errRefused
	}
	return found.certificate, nil
}

func (s *Sites) answer(w http.ResponseWriter, r *http.Request) {
	s.lock.Lock()
	found := s.sites[r.Host]
	s.lock.Unlock()
	if found == nil {
		s.fail("the test did not set up %s", r.Host)
		w.WriteHeader(http.StatusNotFound)
		return
	}
	found.handler.ServeHTTP(w, r)
}

// Shared is what another process needs to reach these sites, as one text.
func (s *Sites) Shared() string {
	list := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: s.issuer.own.Raw})
	return s.server.Listener.Addr().String() + "\n" + string(list)
}

// Join gives the way to the sites of another process.
func Join(shared string) fetch.Way {
	address, list, _ := strings.Cut(shared, "\n")
	issuers := x509.NewCertPool()
	if !issuers.AppendCertsFromPEM([]byte(list)) {
		panic("there is no issuer in the shared text")
	}
	connect := connectTo(address)
	return fetch.Way{
		Connect: func(ctx context.Context, _, _ string) (net.Conn, error) { return connect(ctx) },
		Issuers: issuers,
	}
}

func connectTo(address string) func(context.Context) (net.Conn, error) {
	return func(ctx context.Context) (net.Conn, error) {
		return new(net.Dialer).DialContext(ctx, "tcp", address)
	}
}

// memoryListener hands over one end of a pipe for each connection.
type memoryListener struct {
	connections chan net.Conn
	closing     sync.Once
	closed      chan struct{}
}

func (l *memoryListener) connect(ctx context.Context) (net.Conn, error) {
	ours, theirs := net.Pipe()
	select {
	case l.connections <- theirs:
		return &reader{Conn: ours, buffer: bufio.NewReaderSize(ours, 1<<16)}, nil
	case <-l.closed:
		return nil, net.ErrClosed
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// reader takes all that the other end writes at once. A pipe holds nothing by
// itself, so without this, two ends that write at the same time wait for each
// other. That happens when a certificate is refused.
type reader struct {
	net.Conn
	buffer *bufio.Reader
}

func (r *reader) Read(p []byte) (int, error) { return r.buffer.Read(p) }

func (l *memoryListener) Accept() (net.Conn, error) {
	select {
	case connection := <-l.connections:
		return connection, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}

func (l *memoryListener) Close() error {
	l.closing.Do(func() { close(l.closed) })
	return nil
}

func (l *memoryListener) Addr() net.Addr { return &net.TCPAddr{} }
