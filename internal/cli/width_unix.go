//go:build darwin || linux

package cli

import (
	"os"
	"syscall"
	"unsafe"
)

// TerminalWidth is how many characters fit on a line of f, or 0 when f is no terminal.
func TerminalWidth(f *os.File) int {
	var size struct{ rows, cols, x, y uint16 }
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), uintptr(syscall.TIOCGWINSZ), uintptr(unsafe.Pointer(&size))); errno != 0 {
		return 0
	}
	return int(size.cols)
}
