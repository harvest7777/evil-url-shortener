package shortener

import (
	"strings"
	"testing"
)

func TestNewCode(t *testing.T) {
	const draws = 1000
	const obviouslyBrokenBelow = 990

	seen := make(map[string]bool)
	for range draws {
		code := newCode()
		if len(code) != codeLen {
			t.Fatalf("len(%q) = %d, want %d", code, len(code), codeLen)
		}
		for _, c := range code {
			if !strings.ContainsRune(alphabet, c) {
				t.Fatalf("code %q has non-base62 char %q", code, c)
			}
		}
		seen[code] = true
	}
	if len(seen) < obviouslyBrokenBelow {
		t.Fatalf("got %d unique codes out of %d", len(seen), draws)
	}
}
