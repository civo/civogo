package utils

import (
	"runtime/debug"
)

const packagePath = "github.com/civo/civogo"

var (
	// Version is the default version of the package
	Version = "dev"
)

// GetVersion init attempts to source the version from the build info injected
// at runtime and sets the DefaultUserAgent.
func GetVersion() string {
	if buildInfo, ok := debug.ReadBuildInfo(); ok {
		if version, found := moduleVersion(buildInfo.Deps); found {
			Version = version
		}
	}

	return Version
}

// moduleVersion returns the version of this package among deps, preferring
// the version of a module that replaces it.
func moduleVersion(deps []*debug.Module) (string, bool) {
	for _, dep := range deps {
		if dep.Path != packagePath {
			continue
		}
		if dep.Replace != nil && dep.Replace.Version != "" {
			return dep.Replace.Version, true
		}
		return dep.Version, true
	}
	return "", false
}
