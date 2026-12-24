// Package version holds build-time version metadata injected via ldflags.
package version

import "fmt"

// Build-time variables overridden by -ldflags.
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

// String formats version metadata for CLI output.
func String() string {
	return fmt.Sprintf("reset-magic-trackpad %s (commit=%s, built=%s)", Version, Commit, Date)
}
