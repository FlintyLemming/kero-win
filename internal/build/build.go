// Package build tells what build of Kero runs.
package build

import "github.com/egoist/mygo"

// Version is the version of Kero that runs.
func Version() string { return mygo.App.Version() }
