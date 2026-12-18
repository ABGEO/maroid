// Package buildinfo holds the facts of the hub build and of its process.
package buildinfo

import "time"

// Version is the release of the hub. The build sets it with -ldflags -X.
//
//nolint:gochecknoglobals // The linker writes the value, and it reaches only a package variable.
var Version = "dev"

// Revision is the commit of the hub. The build sets it with -ldflags -X.
//
//nolint:gochecknoglobals // The linker writes the value, and it reaches only a package variable.
var Revision = "unknown"

//nolint:gochecknoglobals // The initialization of the package is the start of the process.
var startedAt = time.Now().UTC()

// StartedAt answers the start of the hub process, in UTC.
func StartedAt() time.Time {
	return startedAt
}
