package utils

import (
	"runtime/debug"
	"testing"
)

func TestGetVersionDefaultsToDev(t *testing.T) {
	// Inside its own module civogo is the main module rather than a
	// dependency, so the build info has no version for it.
	if got := GetVersion(); got != "dev" {
		t.Errorf("got %q, want dev", got)
	}
}

func TestModuleVersion(t *testing.T) {
	tests := []struct {
		name      string
		deps      []*debug.Module
		want      string
		wantFound bool
	}{
		{name: "not a dependency", deps: []*debug.Module{{Path: "example.com/other", Version: "v1.0.0"}}},
		{
			name:      "dependency",
			deps:      []*debug.Module{{Path: "example.com/other", Version: "v1.0.0"}, {Path: packagePath, Version: "v0.3.0"}},
			want:      "v0.3.0",
			wantFound: true,
		},
		{
			name:      "replaced by a module version",
			deps:      []*debug.Module{{Path: packagePath, Version: "v0.3.0", Replace: &debug.Module{Path: "example.com/fork", Version: "v0.3.1-fork"}}},
			want:      "v0.3.1-fork",
			wantFound: true,
		},
		{
			name:      "replaced by a local directory",
			deps:      []*debug.Module{{Path: packagePath, Version: "v0.3.0", Replace: &debug.Module{Path: "../civogo"}}},
			want:      "v0.3.0",
			wantFound: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, found := moduleVersion(tt.deps)
			if got != tt.want || found != tt.wantFound {
				t.Errorf("got (%q, %v), want (%q, %v)", got, found, tt.want, tt.wantFound)
			}
		})
	}
}
