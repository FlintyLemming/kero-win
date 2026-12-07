//go:build !windows

package daemon

import "os"

// baseEnvironment returns the base OS environment for a new pane.
func baseEnvironment() []string {
	return os.Environ()
}

// lookPathFresh is only needed on Windows where the process PEB PATH can lag
// behind registry updates.
func lookPathFresh(string) (string, bool) {
	return "", false
}
