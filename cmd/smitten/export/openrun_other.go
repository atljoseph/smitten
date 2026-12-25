//go:build !windows

package export

import "os/exec"

func shell(command string) *exec.Cmd { return exec.Command("sh", "-c", command) }
