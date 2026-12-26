package localsites

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"time"
)

// Certificate is a kind of certificate that a site shows.
type Certificate int

// The kinds of certificates. Only the first one may be accepted.
const (
	Valid Certificate = iota
	WrongName
	UnknownIssuer
	Old
)

// The clock of testing/synctest starts in the year 2000, so the certificates are
// valid then and now.
var (
	validFrom  = time.Date(1999, time.January, 1, 0, 0, 0, 0, time.UTC)
	validUntil = time.Date(2099, time.January, 1, 0, 0, 0, 0, time.UTC)
	oldFrom    = time.Date(1990, time.January, 1, 0, 0, 0, 0, time.UTC)
)

// issuer makes the certificates. It is new for every group of sites, and nothing
// but the tests knows it.
type issuer struct {
	own *x509.Certificate
	key *ecdsa.PrivateKey
}

func newIssuer() issuer {
	key := newKey()
	form := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "tests of the quote check"},
		NotBefore: validFrom, NotAfter: validUntil,
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	signed, err := x509.CreateCertificate(rand.Reader, form, form, &key.PublicKey, key)
	if err != nil {
		panic(err)
	}
	own, err := x509.ParseCertificate(signed)
	if err != nil {
		panic(err)
	}
	return issuer{own: own, key: key}
}

func (i issuer) list() *x509.CertPool {
	list := x509.NewCertPool()
	list.AddCert(i.own)
	return list
}

func (i issuer) certificate(kind Certificate, host string) *tls.Certificate {
	form := &x509.Certificate{
		SerialNumber: big.NewInt(2), DNSNames: []string{host}, NotBefore: validFrom, NotAfter: validUntil,
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	switch kind {
	case WrongName:
		form.DNSNames = []string{"another-name.example"}
	case UnknownIssuer:
		i = newIssuer()
	case Old:
		form.NotBefore, form.NotAfter = oldFrom, validFrom
	}
	key := newKey()
	signed, err := x509.CreateCertificate(rand.Reader, form, i.own, &key.PublicKey, i.key)
	if err != nil {
		panic(err)
	}
	return &tls.Certificate{Certificate: [][]byte{signed}, PrivateKey: key}
}

func newKey() *ecdsa.PrivateKey {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		panic(err)
	}
	return key
}
