package export

import (
	"os/exec"
	"syscall"
)

// shell runs a command line as the Command Prompt reads it. Go's own quoting is not cmd's, so the
// line is given whole; /s takes off only the outer quotes.
func shell(command string) *exec.Cmd {
	cmd := exec.Command("cmd")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `cmd /s /c "` + command + `"`}
	return cmd
}
