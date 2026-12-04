//go:build !windows

package daemon

import (
	"os"
	"syscall"
)

// lockFile takes an exclusive lock of f, failing when another has it.
func lockFile(f *os.File) error {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}
