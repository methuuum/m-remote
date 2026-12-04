package main

import (
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func TestAuth(t *testing.T) {
	k, e := newKey()
	if e != nil || len(k) != 64 {
		t.Fatal(e)
	}
	now := time.Unix(1000, 0)
	v := verifier{}
	r := httptest.NewRequest("POST", "/lock", nil)
	ts := strconv.FormatInt(now.Unix(), 10)
	n := "0123456789abcdef0123456789abcdef"
	r.Header.Set("X-MR-Time", ts)
	r.Header.Set("X-MR-Nonce", n)
	r.Header.Set("X-MR-Signature", signature(k, "POST", "/lock", ts, n))
	if !v.verify(k, r, now) {
		t.Fatal("valid rejected")
	}
	if v.verify(k, r, now) {
		t.Fatal("replay accepted")
	}
	v = verifier{}
	r.URL.Path = "/shutdown"
	if v.verify(k, r, now) {
		t.Fatal("tamper accepted")
	}
	r.URL.Path = "/lock"
	if v.verify(k, r, now.Add(61*time.Second)) {
		t.Fatal("expired accepted")
	}
}
