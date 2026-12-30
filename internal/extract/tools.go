package extract

import (
	"fmt"
	"path/filepath"

	"smitten/internal/cli"
	"smitten/internal/tools"
)

// ToolsFor finds Pandoc when the type needs it. A PDF needs no program, so it never fails for a
// missing one; it only looks for Typst, which lets extract read a QR code drawn as shapes, and
// leaves Typst empty when there is none. An error here is a command that could not run (exit 2).
func ToolsFor(c cli.IO, needsPandoc bool) (Tools, error) {
	t := Tools{Env: c.Env}
	h := tools.Home{Env: c.Env, Executable: c.Executable, Temp: c.TempDir}
	if !needsPandoc {
		if ti := tools.Inspect(h, "typst"); ti.Path != "" && ti.Problem() == "" {
			t.Typst, _ = filepath.Abs(ti.Path)
		}
		return t, nil
	}
	pi := tools.Inspect(h, "pandoc")
	if msg := pi.Problem(); msg != "" {
		return t, fmt.Errorf("%s", msg)
	}
	t.Pandoc, _ = filepath.Abs(pi.Path)
	return t, nil
}
