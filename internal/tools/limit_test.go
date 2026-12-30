package tools_test

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"smitten/internal/testutil"
	"smitten/internal/tools"
)

// stuck never ends. With a word it starts a copy of itself first, which keeps the output open after the
// first one is stopped, as a program behind a wrapper does.
const stuck = `package main

import (
	"fmt"
	"os"
	"os/exec"
	"time"
)

func main() {
	fmt.Fprintln(os.Stderr, "working on it")
	if len(os.Args) > 1 {
		c := exec.Command(os.Args[0])
		c.Stdout, c.Stderr = os.Stdout, os.Stderr
		c.Start()
	}
	time.Sleep(20 * time.Second)
}
`

// A Typst or Pandoc that never ends is stopped, and the error says so.
func TestAStuckProgramIsStopped(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "typst")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	testutil.BuildProgram(t, stuck, bin)
	defer func(d time.Duration) { tools.RunLimit = d }(tools.RunLimit)
	tools.RunLimit = 2 * time.Second
	for _, args := range [][]string{nil, {"with-a-child"}} {
		start := time.Now()
		_, stderr, err := tools.Run(bin, args, "", os.Environ(), nil)
		if took := time.Since(start); took > 12*time.Second {
			t.Errorf("%v: it waited %s", args, took)
		}
		if !errors.Is(err, tools.ErrTooLong) || !strings.Contains(err.Error(), "still running after 2s") {
			t.Errorf("%v: error %v", args, err)
		}
		if !strings.Contains(string(stderr), "working on it") {
			t.Errorf("%v: what it said before is gone: %q", args, stderr)
		}
	}
}

// A program that fails by itself keeps its own error.
func TestAProgramThatFailsIsNotCalledStuck(t *testing.T) {
	if _, _, err := tools.Run(filepath.Join(t.TempDir(), "gone"), nil, "", nil, nil); err == nil || errors.Is(err, tools.ErrTooLong) {
		t.Errorf("error %v", err)
	}
}
