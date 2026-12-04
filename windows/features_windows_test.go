package main

import "testing"

func TestSafeFile(t *testing.T) {
	for _, s := range []string{"photo.jpg", "test (2).zip", "A.txt"} {
		if !safeFile(s) {
			t.Fatalf("rejected %q", s)
		}
	}
	for _, s := range []string{"../abc", "a/b", "a\\b", "CON.txt", "NUL", "a.", "a ", "C:foo", ""} {
		if safeFile(s) {
			t.Fatalf("accepted %q", s)
		}
	}
}
