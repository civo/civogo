package utils

import "testing"

func TestGetVersionDefaultsToDev(t *testing.T) {
	// Inside its own module civogo is the main module rather than a
	// dependency, so the build info has no version for it.
	if got := GetVersion(); got != "dev" {
		t.Errorf("got %q, want dev", got)
	}
}
