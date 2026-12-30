package settings

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"smitten/internal/defaults"
	"smitten/internal/devpath"
	"smitten/internal/rules"
)

// CouldNotRun is an error that makes a command exit 2: the command could not run.
type CouldNotRun struct{ Msg string }

func (e *CouldNotRun) Error() string { return e.Msg }

func couldNot(format string, a ...any) error { return &CouldNotRun{fmt.Sprintf(format, a...)} }

// UserConfigPath is the user's user.smit.json: --config when given, else the operating
// system's config folder plus smitten/user.smit.json.
func UserConfigPath(flagValue, home, cwd, configDir string) (string, error) {
	if flagValue != "" {
		return AbsFrom(home, cwd, flagValue), nil
	}
	d := configDir
	if d == "" {
		return "", fmt.Errorf("no user config folder is known")
	}
	return filepath.Join(d, "smitten", "user.smit.json"), nil
}

// LoadBuiltIn reads the built-in.smit.json.
func LoadBuiltIn() (*Layer, []rules.Finding) {
	return ReadBytes(defaults.SmittenJSON(), BuiltIn, "built-in:built-in.smit.json", "")
}

// LoadUser reads the user's user.smit.json; a missing file reads as {"workspaces": {}}.
func LoadUser(path string) (*Layer, []rules.Finding) {
	l, fs := Read(path, User, "user:user.smit.json")
	if l.Workspaces == nil {
		l.Workspaces = map[string]string{}
	}
	return l, fs
}

// DevWorkspaces is the workspaces a dev build registers in code: `sample`.
func DevWorkspaces() map[string]string {
	if root := devpath.Root(); root != "" {
		return map[string]string{"sample": filepath.Join(root, "examples")}
	}
	return nil
}

func isWorkspace(dir string) bool {
	st, err := os.Stat(filepath.Join(dir, "work.smit.json"))
	return err == nil && !st.IsDir()
}

// FindWorkspace picks the workspace folder: --workspace with a registered name or a folder
// path, then walking up from cwd to the first work.smit.json, then the default in the
// user's user.smit.json. A name or folder that does not lead to a workspace is exit 2.
func FindWorkspace(flagValue string, user *Layer, cwd, home string) (string, error) {
	if flagValue != "" {
		dir, ok := user.Workspaces[flagValue]
		if !ok {
			dir, ok = DevWorkspaces()[flagValue]
		}
		if ok {
			dir = AbsFrom(home, cwd, dir)
		} else {
			dir = AbsFrom(home, cwd, flagValue)
		}
		if !isWorkspace(dir) {
			return "", couldNot("--workspace %q is not a workspace: no work.smit.json in %s", flagValue, dir)
		}
		return dir, nil
	}
	for d := cwd; ; d = filepath.Dir(d) {
		if isWorkspace(d) {
			return d, nil
		}
		if filepath.Dir(d) == d {
			break
		}
	}
	if user.Default != "" {
		if dir, ok := user.Workspaces[user.Default]; ok {
			dir = AbsFrom(home, cwd, dir)
			if isWorkspace(dir) {
				return dir, nil
			}
			return "", couldNot("the default workspace %q points at %s, which holds no work.smit.json", user.Default, dir)
		}
	}
	return "", couldNot("no workspace found: use --workspace <name or folder>, run from inside a workspace, or set a default in the user's user.smit.json")
}

// Resolved is everything export needs to know about one doc version.
type Resolved struct {
	Workspace  string
	Doc        string
	DocDir     string
	Version    string
	VersionDir string
	Layers     struct{ BuiltIn, User, Workspace, Doc, Manuscript *Layer }
	Settings   Settings
	Aliases    []AliasDecl
	Findings   []rules.Finding
}

// Resolve loads the layers for one doc and version and runs the cascade. A missing doc or
// version is exit 2. Problems inside the files are findings, not errors.
func Resolve(ws, doc, version string, builtIn, user *Layer, userFindings []rules.Finding, assetsDir, home string) (*Resolved, error) {
	r := &Resolved{Workspace: ws, Doc: doc, DocDir: DocDir(ws, doc)}
	if _, err := os.Stat(filepath.Join(r.DocDir, "doc.smit.json")); err != nil || strings.HasPrefix(doc, ".") {
		return nil, couldNot("the doc %q does not exist in %s", doc, ws)
	}
	docLayer, docFs := Read(filepath.Join(r.DocDir, "doc.smit.json"), Doc, "../doc.smit.json")
	fromCurrent := false
	if version == "" {
		version = docLayer.Current
		fromCurrent = true
	}
	if version == "" {
		// A missing required field is a bad-option finding (exit 1), not a missing version.
		docLayer.Label = "../doc.smit.json"
		r.Findings = append(r.Findings, userFindings...)
		r.Findings = append(r.Findings, docFs...)
		r.Findings = append(r.Findings, rules.Finding{Rule: rules.BadOption, File: "../doc.smit.json",
			Message: "current is required and is missing; set it, or name a version on the command line"})
		return r, nil
	}
	r.VersionDir = filepath.Join(r.DocDir, version)
	if _, err := os.Stat(filepath.Join(r.VersionDir, "manuscript.smit.json")); err != nil {
		if fromCurrent {
			// A wrong current is a bad-option finding (exit 1), so export goes on to the next doc.
			r.Findings = append(r.Findings, userFindings...)
			r.Findings = append(r.Findings, docFs...)
			r.Findings = append(r.Findings, rules.Finding{Rule: rules.BadOption, File: "../doc.smit.json",
				Message: fmt.Sprintf("current names the version %q, which has no manuscript.smit.json in %s", version, r.DocDir)})
			return r, nil
		}
		return nil, couldNot("the version %q does not exist in the doc %q", version, doc)
	}
	r.Version = version
	label := func(abs string) string {
		rel, err := filepath.Rel(r.VersionDir, abs)
		if err != nil {
			return filepath.ToSlash(abs)
		}
		return filepath.ToSlash(rel)
	}
	wsLayer, wsFs := Read(filepath.Join(ws, "work.smit.json"), Workspace, label(filepath.Join(ws, "work.smit.json")))
	docLayer.Label = label(filepath.Join(r.DocDir, "doc.smit.json"))
	for i := range docFs {
		docFs[i].File = docLayer.Label
	}
	msLayer, msFs := Read(filepath.Join(r.VersionDir, "manuscript.smit.json"), Manuscript, "manuscript.smit.json")
	r.Layers.BuiltIn, r.Layers.User, r.Layers.Workspace, r.Layers.Doc, r.Layers.Manuscript = builtIn, user, wsLayer, docLayer, msLayer
	wsFs = append(wsFs, applyTemplates(wsLayer, wsLayer)...)
	docFs = append(docFs, applyTemplates(wsLayer, docLayer)...)
	msFs = append(msFs, applyTemplates(wsLayer, msLayer)...)
	r.Findings = append(r.Findings, userFindings...)
	r.Findings = append(r.Findings, wsFs...)
	r.Findings = append(r.Findings, docFs...)
	r.Findings = append(r.Findings, msFs...)
	r.Settings = Merge(builtIn, user, wsLayer, docLayer, msLayer)
	var fs []rules.Finding
	r.Aliases, fs = Aliases(home, assetsDir, msLayer, docLayer, wsLayer, user)
	r.Findings = append(r.Findings, fs...)
	return r, nil
}

// DocFile is the settings file --doc names, with its level: doc.smit.json for <doc>, and
// manuscript.smit.json for <doc>/<version>. A doc or version that is not there is an error.
func DocFile(ws, arg string) (string, Level, error) {
	doc, version, _ := strings.Cut(arg, "/")
	dir := DocDir(ws, doc)
	file := filepath.Join(dir, "doc.smit.json")
	if st, err := os.Stat(file); err != nil || st.IsDir() || doc == "" || strings.HasPrefix(doc, ".") {
		return "", Doc, fmt.Errorf("the doc %q does not exist in %s", doc, ws)
	}
	if version == "" {
		return file, Doc, nil
	}
	file = filepath.Join(dir, version, "manuscript.smit.json")
	if _, err := os.Stat(file); err != nil {
		return "", Manuscript, fmt.Errorf("the version %q does not exist in the doc %q", version, doc)
	}
	return file, Manuscript, nil
}
