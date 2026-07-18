package store

import (
	"strings"
	"testing"
)

func TestRandomCodeUsesUnambiguousAlphabet(t *testing.T) {
	for i := 0; i < 200; i++ {
		code := randomCode(6)
		if len(code) != 6 {
			t.Fatalf("expected length 6, got %q", code)
		}
		for _, r := range code {
			if !strings.ContainsRune(codeAlphabet, r) {
				t.Fatalf("code %q contains char outside alphabet: %c", code, r)
			}
		}
		// The alphabet deliberately excludes look-alikes.
		if strings.ContainsAny(code, "01OI") {
			t.Fatalf("code %q contains an ambiguous character", code)
		}
	}
}
