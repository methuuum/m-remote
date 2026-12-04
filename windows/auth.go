package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const port = 43821

func newKey() (string, error) {
	b := make([]byte, 32)
	_, e := rand.Read(b)
	return hex.EncodeToString(b), e
}
func signature(key, method, path, stamp, nonce string) string {
	b, _ := hex.DecodeString(key)
	h := hmac.New(sha256.New, b)
	fmt.Fprintf(h, "%s\n%s\n%s\n%s", method, path, stamp, nonce)
	return hex.EncodeToString(h.Sum(nil))
}

type verifier struct {
	mu   sync.Mutex
	seen map[string]int64
}

func (v *verifier) verify(key string, r *http.Request, now time.Time) bool {
	ts, n, s := r.Header.Get("X-MR-Time"), r.Header.Get("X-MR-Nonce"), r.Header.Get("X-MR-Signature")
	stamp, e := strconv.ParseInt(ts, 10, 64)
	nb, ne := hex.DecodeString(n)
	sb, se := hex.DecodeString(s)
	if e != nil || ne != nil || se != nil || len(nb) != 16 || len(sb) != 32 || stamp < now.Unix()-60 || stamp > now.Unix()+60 {
		return false
	}
	expected, _ := hex.DecodeString(signature(key, r.Method, r.URL.Path, ts, n))
	if !hmac.Equal(sb, expected) {
		return false
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.seen == nil {
		v.seen = map[string]int64{}
	}
	for k, exp := range v.seen {
		if exp < now.Unix() {
			delete(v.seen, k)
		}
	}
	if _, ok := v.seen[n]; ok || len(v.seen) >= 32768 {
		return false
	}
	v.seen[n] = stamp + 60
	return true
}
