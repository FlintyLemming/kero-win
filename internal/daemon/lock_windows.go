package daemon

import (
	"os"

	"golang.org/x/sys/windows"
)

// lockFile takes an exclusive lock of f, failing when another has it.
func lockFile(f *os.File) error {
	var o windows.Overlapped
	return windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &o)
}
