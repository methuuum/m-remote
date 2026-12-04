package main

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"testing"
	"time"
)

func TestCertificatePersistence(t *testing.T) {
	d := t.TempDir()
	c, p, e := certificate(d)
	if e != nil {
		t.Fatal(e)
	}
	if len(p) != 64 {
		t.Fatal("bad fingerprint")
	}
	h := sha256.Sum256(c.Certificate[0])
	if p != hex.EncodeToString(h[:]) {
		t.Fatal("bad pin")
	}
	c2, p2, e := certificate(d)
	if e != nil || p2 != p || len(c2.Certificate) == 0 {
		t.Fatal("certificate not retained", e)
	}
	x, e := x509.ParseCertificate(c.Certificate[0])
	if e != nil || x.NotAfter.Before(time.Now()) {
		t.Fatal("invalid certificate", e)
	}
}
