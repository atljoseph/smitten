package fsutil

import (
	"errors"
	"fmt"
	"io/fs"
	"time"
)

// lockWait is how long LockDir waits for another run to finish its change.
const lockWait = 10 * time.Second

// LockDir keeps every other LockDir of the folder waiting until unlock is called, so two runs that
// each read a file in it, change it and write it back do not lose a change. The system lets go of
// the lock when the program ends, however it ends. A folder that does not exist needs no lock.
func LockDir(dir string) (unlock func(), err error) {
	for end := time.Now().Add(lockWait); ; time.Sleep(20 * time.Millisecond) {
		unlock, busy, err := tryLock(dir)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return func() {}, nil
		case err == nil:
			return unlock, nil
		case !busy:
			return nil, fmt.Errorf("cannot lock %s: %w", dir, err)
		case time.Now().After(end):
			return nil, fmt.Errorf("another smitten is still changing %s; try again", dir)
		}
	}
}
