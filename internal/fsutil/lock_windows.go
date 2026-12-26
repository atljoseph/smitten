package fsutil

import (
	"errors"
	"path/filepath"
	"syscall"
)

const (
	deleteOnClose    = 0x04000000                  // FILE_FLAG_DELETE_ON_CLOSE
	sharingViolation = syscall.Errno(32)           // another run has the file open
	deletePending    = syscall.ERROR_ACCESS_DENIED // another run is just closing it
)

// tryLock opens a file in the folder that nobody else may open. Windows cannot lock a folder; it
// deletes the file when it is closed.
func tryLock(dir string) (unlock func(), busy bool, err error) {
	name, err := syscall.UTF16PtrFromString(filepath.Join(dir, ".smit-lock"))
	if err != nil {
		return nil, false, err
	}
	h, err := syscall.CreateFile(name, syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, deleteOnClose, 0)
	if err != nil {
		return nil, errors.Is(err, sharingViolation) || errors.Is(err, deletePending), err
	}
	return func() { syscall.CloseHandle(h) }, false, nil
}
