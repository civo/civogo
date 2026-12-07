package utils

import (
	"slices"
	"strings"
	"testing"
)

func TestRandomName(t *testing.T) {
	seen := map[string]bool{}
	for range 200 {
		name := RandomName()
		adjective, noun, ok := strings.Cut(name, "-")
		if !ok {
			t.Fatalf("got %q, want adjective-noun", name)
		}
		if !slices.Contains(adjectives[:], adjective) {
			t.Errorf("%q: %q is not a known adjective", name, adjective)
		}
		if !slices.Contains(nouns[:], noun) {
			t.Errorf("%q: %q is not a known noun", name, noun)
		}
		seen[name] = true
	}
	if len(seen) < 2 {
		t.Errorf("got %d distinct names from 200 calls, want variety", len(seen))
	}
}
