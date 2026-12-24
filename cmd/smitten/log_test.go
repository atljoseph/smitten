package smitten

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"smitten/internal/cli"
)

func TestLogIsOneFilePerDay(t *testing.T) {
	c := cli.IO{ConfigDir: t.TempDir(), WorkDir: "/work"}
	day := time.Date(2026, 12, 24, 23, 59, 58, 0, time.Local)
	logCommand([]string{"vet", "chili-book"}, 0, day, 1200*time.Millisecond, c)
	logCommand([]string{"image", "add", "--alt=two\nlines here"}, 2, day, 0, c)
	logCommand([]string{"tidy"}, 0, day.Add(2*time.Second), 0, c)
	logCommand([]string{"__complete", "v"}, 0, day, 0, c)
	off := c
	off.Env = []string{logOff}
	logCommand([]string{"version"}, 0, day, 0, off)

	for name, want := range map[string]string{
		"smitten-2026-12-24.log": "2026-12-24 23:59:58  exit 0  1.2s  smitten vet chili-book  (in /work)\n" +
			`2026-12-24 23:59:58  exit 2  0.0s  smitten image add "--alt=two\nlines here"  (in /work)` + "\n",
		"smitten-2026-12-25.log": "2026-12-25 00:00:00  exit 0  0.0s  smitten tidy  (in /work)\n",
	} {
		b, err := os.ReadFile(filepath.Join(logDir(c), name))
		if err != nil || string(b) != want {
			t.Errorf("%s: %v\n%s\nwant\n%s", name, err, b, want)
		}
	}
	if es, _ := os.ReadDir(logDir(c)); len(es) != 2 {
		t.Errorf("%d log files, want 2", len(es))
	}
}

func TestLogsManNamesTheFolder(t *testing.T) {
	c := cli.IO{ConfigDir: "/cfg"}
	if m := logsMan(c, ""); !strings.Contains(m, logDir(c)) || !strings.Contains(m, logOff) {
		t.Errorf("the man of logs does not name the folder and the off switch:\n%s", m)
	}
}
