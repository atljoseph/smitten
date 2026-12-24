package export

import (
	"runtime"
	"time"
)

func exeSuffix() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

func sleep() { time.Sleep(50 * time.Millisecond) }
