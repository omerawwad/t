// Package version holds build information injected at link time via -ldflags.
package version

// These values are overridden at build time, e.g.
// -ldflags "-X github.com/omerawwad/t/internal/version.Version=v0.1.0".
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)
