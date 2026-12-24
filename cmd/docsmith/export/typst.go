package export

import (
	"fmt"
	"os"
	"path/filepath"

	"docsmith/internal/cli"
)

// StageFiles runs the same steps as a PDF export up to Typst and returns three files of the
// stage folder: _main.typ, _docsmith/settings.json and _docsmith/lib.typ. The saved-stage test uses
// it; docsmith has no flag for it.
func StageFiles(c cli.IO, workspace, configPath, doc, version string) (mainTyp, settingsJSON, lib string, err error) {
	s, e := newSession(c, options{workspace: workspace, config: configPath})
	if e != nil {
		return "", "", "", fmt.Errorf("%s", e.msg+rulesText(e))
	}
	j, e := s.job(doc, version, "pdf")
	if e != nil {
		return "", "", "", fmt.Errorf("%s", e.msg+rulesText(e))
	}
	defer j.close()
	p, e := j.prepare()
	if e != nil {
		return "", "", "", fmt.Errorf("%s", e.msg+rulesText(e))
	}
	dir, err := j.stage(p, "pdf")
	if err != nil {
		return "", "", "", err
	}
	read := func(name string) string {
		b, rerr := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		if rerr != nil && err == nil {
			err = rerr
		}
		return string(b)
	}
	return read("_main.typ"), read("_docsmith/settings.json"), read("_docsmith/lib.typ"), err
}

func rulesText(e *exitErr) string {
	var b []byte
	for _, f := range e.findings {
		b = append(b, "\n"+f.Line()...)
	}
	return string(b)
}
