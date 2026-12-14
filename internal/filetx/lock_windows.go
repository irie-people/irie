//go:build windows

package filetx

import (
	"errors"
	"os"

	"golang.org/x/sys/windows"
)

// tryLock takes an exclusive lock on f's first byte without waiting, by
// LockFileEx, which Windows lets go when the handle closes or its process
// ends, as flock(2) is let go elsewhere; busy says another holds it.
func tryLock(f *os.File) (busy bool, err error) {
	err = windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, new(windows.Overlapped))
	return errors.Is(err, windows.ERROR_LOCK_VIOLATION), err
}

// fsync writes f's data to the disk.
func fsync(f *os.File) error { return f.Sync() }
