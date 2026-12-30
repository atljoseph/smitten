// Command gen makes every generated file of this repo: the PNGs in art, the pictures in
// examples/covers, README.md, the set-up page, the PDF of guides/smitten-guide, guides/reference/, the examples
// page and the smitten block in the CLAUDE.md of examples and guides. It is not part of smitten. go generate runs it.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"smitten/internal/jsonc"
)

func main() {
	if _, err := os.Stat("go.mod"); err != nil {
		exit(fmt.Errorf("run it in the repo root"))
	}
	if home, err := os.UserHomeDir(); err == nil { // where Typst and Pandoc are
		os.Setenv("PATH", filepath.Join(home, ".local", "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	exit(errors.Join(artPictures(), covers(), guide(), referencePages(), examplesSite(), agentBlocks()))
}

// exit ends the program, with 1 and the error when there is one.
func exit(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
	os.Exit(0)
}

// agentBlocks puts today's smitten block in the CLAUDE.md of the two workspaces of the repo, as a person
// would. The rest of each file stays.
func agentBlocks() error {
	for _, workspace := range []string{"examples", "guides"} {
		if _, err := run("", "go", "run", ".", "install", "agent", "claude", workspace, "--yes"); err != nil {
			return err
		}
	}
	return nil
}

// run runs a program in the repo root and returns what it printed.
func run(stdin string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	var out, se bytes.Buffer
	cmd.Stdin, cmd.Stdout, cmd.Stderr = strings.NewReader(stdin), &out, &se
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s %s: %v\n%s", name, strings.Join(args[:min(len(args), 6)], " "), err, se.String())
	}
	return out.String(), nil
}

// export runs smitten export with empty user settings, so nobody's own settings change the result.
func export(workspace, doc, format string, more ...string) (string, error) {
	tmp, err := os.MkdirTemp("", "gen-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	config := filepath.Join(tmp, "user.smit.json")
	if err := os.WriteFile(config, []byte("{}"), 0o644); err != nil {
		return "", err
	}
	args := []string{"run", ".", "export", doc, "--workspace", workspace, "--config", config, "--format", format}
	return run("", "go", append(args, more...)...)
}

// current is the version that "current" names in the doc's doc.smit.json.
func current(workspace, doc string) (string, error) {
	folder := workspace
	if workspace == "examples" {
		folder = "examples/documents"
	}
	var v struct {
		Current string `json:"current"`
	}
	path := filepath.Join(folder, doc, "doc.smit.json")
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if err := jsonc.Unmarshal(b, &v); err != nil && !jsonc.IsUnknownField(err) {
		return "", fmt.Errorf("%s: %v", path, err)
	}
	if v.Current == "" {
		return "", fmt.Errorf("%s names no current version", path)
	}
	return v.Current, nil
}
