package docsmith

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"docsmith/internal/cli"
)

// logOff is the environment entry that turns the command log off.
const logOff = "DOCSMITH_LOG=off"

// logDir is the folder of the command log, beside user.smith.json; "" when there is no user folder.
func logDir(c cli.IO) string {
	if c.ConfigDir == "" {
		return ""
	}
	return filepath.Join(c.ConfigDir, "docsmith", "logs")
}

// logName is the log file of a day, in local time: docsmith-2026-12-24.log.
func logName(t time.Time) string { return "docsmith-" + t.Format("2006-01-02") + ".log" }

// logCommand adds one line for a finished command to the file of the day it started. Only Main
// calls it, so a test that calls Run logs nothing. A log that cannot be written never stops or
// changes a command, so every failure is silent.
func logCommand(args []string, code int, start time.Time, took time.Duration, c cli.IO) {
	dir := logDir(c)
	// the shell runs __complete at each Tab; nobody typed it
	if dir == "" || slices.Contains(c.Env, logOff) || (len(args) > 0 && strings.HasPrefix(args[0], "__")) {
		return
	}
	if os.MkdirAll(dir, 0o700) != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(dir, logName(start)), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	f.WriteString(logLine(args, code, start, took, c.WorkDir))
}

// logLine is one line of the log. An argument with a space, a quote or a line break in it is
// quoted, so a command is always one line.
func logLine(args []string, code int, start time.Time, took time.Duration, dir string) string {
	words := []string{"docsmith"}
	for _, a := range args {
		if q := strconv.Quote(a); a == "" || strings.Contains(a, " ") || q != `"`+a+`"` {
			a = q
		}
		words = append(words, a)
	}
	return fmt.Sprintf("%s  exit %d  %.1fs  %s  (in %s)\n", start.Format("2006-01-02 15:04:05"), code, took.Seconds(), strings.Join(words, " "), dir)
}

// logsMan is the man text of logs. It names the folder on this machine.
func logsMan(c cli.IO, _ string) string {
	where := "There is no user folder on this machine, so nothing is logged."
	if d := logDir(c); d != "" {
		where = "On this machine they are in:\n\n```\n" + d + "\n```"
	}
	return "# Logs\n\ndocsmith adds one line to a log file for every command it runs: when it started, its exit code, how long it took, the command as typed and the folder it ran in. There is one file per day, named for the day: `docsmith-2026-12-24.log`.\n\n" + where + "\n\n```\n2026-12-24 09:20:31  exit 0  1.2s  docsmith vet chili-book  (in /Users/me/docs)\n```\n\nThe line is written when the command ends, so a command that is killed leaves none. What a command printed is not in the log. The files stay on this computer, and docsmith never deletes them; delete any you do not want.\n\nSet `" + logOff + "` in the environment to log nothing.\n"
}
