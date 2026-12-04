package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"time"
)

func certificate(dir string) (tls.Certificate, string, error) {
	certPath, keyPath := filepath.Join(dir, "host.crt"), filepath.Join(dir, "host.pem")
	c, e := tls.LoadX509KeyPair(certPath, keyPath)
	if e != nil {
		if _, a := os.Stat(certPath); !os.IsNotExist(a) {
			return c, "", e
		}
		if _, a := os.Stat(keyPath); !os.IsNotExist(a) {
			return c, "", e
		}
		p, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if e != nil {
			return c, "", e
		}
		serial, e := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
		if e != nil {
			return c, "", e
		}
		t := x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: "M Remote Local Host"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(10, 0, 0), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
		der, e := x509.CreateCertificate(rand.Reader, &t, &t, &p.PublicKey, p)
		if e != nil {
			return c, "", e
		}
		kb, e := x509.MarshalECPrivateKey(p)
		if e != nil {
			return c, "", e
		}
		if e = os.WriteFile(keyPath, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kb}), 0600); e != nil {
			return c, "", e
		}
		if e = os.WriteFile(certPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0600); e != nil {
			return c, "", e
		}
		c, e = tls.LoadX509KeyPair(certPath, keyPath)
		if e != nil {
			return c, "", e
		}
	}
	h := sha256.Sum256(c.Certificate[0])
	return c, hex.EncodeToString(h[:]), nil
}
