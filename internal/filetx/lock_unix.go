//go:build unix

package filetx

import (
	"errors"
	"os"
	"syscall"
)

// tryLock takes an exclusive flock(2) on f without waiting; busy says
// another holds it.
func tryLock(f *os.File) (busy bool, err error) {
	err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	return errors.Is(err, syscall.EWOULDBLOCK), err
}

// fsync writes f's data to the disk with fsync(2), not the F_FULLFSYNC
// that os.File.Sync asks of macOS (replace says why).
func fsync(f *os.File) error { return syscall.Fsync(int(f.Fd())) }
