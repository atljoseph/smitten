//go:build !windows

package fsutil

import (
	"errors"
	"os"
	"syscall"
)

// tryLock locks the folder itself, so no lock file is left in it. Some network drives cannot lock a
// folder; there it goes on without one.
func tryLock(dir string) (unlock func(), busy bool, err error) {
	f, err := os.Open(dir)
	if err != nil {
		return nil, false, err
	}
	err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EINTR) {
		f.Close()
		return nil, true, err
	}
	return func() { f.Close() }, false, nil
}
