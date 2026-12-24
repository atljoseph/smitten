// Package layout lists the folders and files the code names in a workspace, a doc and a
// version, for the generated reference page. Each Item says which source file names it, and
// TestLayoutNamesAreInTheCode fails when that file no longer holds the name.
package layout

import (
	"strings"

	"docsmith/internal/assemble"
	"docsmith/internal/assetmeta"
	"docsmith/internal/intake"
	"docsmith/internal/settings"
)

// Item is one folder or file. Name ends in / for a folder. Owner is the file in the repo that
// holds the name as a literal or a constant.
type Item struct {
	Name  string
	Text  string
	Owner string
}

// Group is the contents of one kind of folder.
type Group struct {
	Title string
	Intro string
	Items []Item
}

// SmithFile is one settings file, a row of the table at the top of the layout page.
type SmithFile struct {
	Name  string
	Where string
	Holds string
}

// SmithFiles returns the settings files in the order a setting travels: from the user down to
// the version.
func SmithFiles() []SmithFile {
	return []SmithFile{
		{Name: "user.smith.json", Where: "Your user folder: Library/Application Support/docsmith on a Mac, .config/docsmith on Linux, AppData\\Roaming\\docsmith on Windows.", Holds: "Your workspaces, and which one is the default. It also holds your own choices: " + keyList(settings.User, "workspaces", "default") + "."},
		{Name: "work.smith.json", Where: "The top folder of a workspace.", Holds: "The names of the folders for docs, exports and roles. It also sets " + keyList(settings.Workspace, "srcDir", "outDir", "rolesDir", "themesDir", "layoutsDir", "layout") + " for every doc in the workspace."},
		{Name: "doc.smith.json", Where: "The doc's folder, beside its versions.", Holds: "Which version is current. It also sets " + keyList(settings.Doc, "current") + " for every version of the doc."},
		{Name: "manuscript.smith.json", Where: "The version's folder.", Holds: "Everything about one version: " + keyList(settings.Manuscript) + ". Its presence makes the folder a version."},
		{Name: "intake.smith.json", Where: "The version's folder, when the version was brought in from an old file.", Holds: "What the intake skill found in the old file, and what a person has still to check."},
		{Name: "assets.smith.json", Where: "Each assets folder.", Holds: "The alt text and the caption of each picture in that folder."},
		{Name: "built-in.smith.json", Where: "Inside the program; there is no copy on your disk.", Holds: "The starting values: " + keyList(settings.BuiltIn) + "."},
	}
}

// keyList names the keys a level takes, minus the ones given, as "a, b and c".
func keyList(l settings.Level, skip ...string) string {
	var ks []string
next:
	for _, k := range settings.AllowedKeys(l) {
		for _, s := range skip {
			if k == s {
				continue next
			}
		}
		ks = append(ks, k)
	}
	if len(ks) < 2 {
		return strings.Join(ks, "")
	}
	return strings.Join(ks[:len(ks)-1], ", ") + " and " + ks[len(ks)-1]
}

// Groups returns the layout, from the workspace down to the version.
func Groups() []Group {
	d := settings.DefaultDirs
	return []Group{
		{Title: "workspace", Intro: "A workspace is the folder that holds work.smith.json. docsmith finds it by walking up from the current folder, or from --workspace. The five folder names are settings in that file, and these are the defaults.",
			Items: []Item{
				{Name: "work.smith.json", Text: "The workspace's settings. Its presence is what makes the folder a workspace.", Owner: "internal/settings/workspace.go"},
				{Name: d.Src + "/", Text: "The docs, one folder each (srcDir). A folder is a doc when it holds doc.smith.json, whatever its name; a folder beginning with a dot is never a doc. vet reports a doc folder outside it as stray-doc.", Owner: "internal/settings/dirs.go"},
				{Name: d.Out + "/", Text: "The exports (outDir): one folder per doc and version.", Owner: "internal/settings/dirs.go"},
				{Name: d.Roles + "/", Text: "The roles — reviewers, proofreaders and iterators — one <name>.json file each, every file saying its type (rolesDir). Built-in ones need no file.", Owner: "internal/settings/dirs.go"},
				{Name: d.Themes + "/", Text: "The workspace's own themes, one folder each (themesDir); see themes.md.", Owner: "internal/settings/dirs.go"},
				{Name: d.Feedback + "/", Text: "The feedback files: skill-, theme-, reviewer- or docs- followed by the target, then .json. Any other name is bad-option.", Owner: "internal/settings/dirs.go"},
			}},
		{Title: "doc folder", Intro: "A doc is a folder of versions, inside the workspace's srcDir.",
			Items: []Item{
				{Name: "doc.smith.json", Text: "The doc's settings; current names the version to use.", Owner: "internal/settings/cascade.go"},
				{Name: "<version>/", Text: "One folder per version, named by its label. A folder is a version when it holds manuscript.smith.json; a label cannot be sources, roles, ABOUT.md, changelog.md or doc.smith.json.", Owner: "internal/settings/cascade.go"},
				{Name: settings.DocRoles + "/", Text: "The doc's own roles, one <name>.json file each, shared by all its versions and found before the workspace's and the built-in ones. roles new --doc writes one; docs new --from another doc copies them.", Owner: "internal/settings/dirs.go"},
				{Name: "sources/", Text: "The original file docs new --source brought in, kept under a name made from its own: lowercase letters, digits and hyphens.", Owner: "cmd/docsmith/docs/new/new.go"},
				{Name: "ABOUT.md", Text: "What the doc is and for whom, under three headings a person can read without a guide: who reads it, how they read it, and the author's choices. docs new writes it for a new doc, empty but for the headings; a doc that already has one keeps it, and docs new --from writes its own rather than copying the donor's. The intake and review skills read it first.", Owner: "cmd/docsmith/docs/new/new.go"},
			}},
		{Title: "version folder", Intro: "A version is one folder of a doc.",
			Items: []Item{
				{Name: "manuscript.smith.json", Text: "The version's settings: " + keyList(settings.Manuscript) + ". Its presence is what makes the folder a version.", Owner: "internal/settings/cascade.go"},
				{Name: assemble.Manuscript, Text: "The document. It starts with the title and includes each section.", Owner: "internal/assemble/pandoc.go"},
				{Name: "sections/", Text: "One Typst file per section, each pulled in with #include \"sections/<file>.typ\" alone on its line. vet reports a file nothing includes as dead-file. Name the files by tens in reading order, three digits (010-cover.typ, 020-contents.typ); vet warns with section-file-order when the numbers do not rise in include order. sections is also a reserved alias name.", Owner: "cmd/docsmith/vet/checks.go"},
				{Name: "assets/", Text: "The version's own images. docs new declares it as the alias local, and writes " + assetmeta.File + " in it.", Owner: "cmd/docsmith/docs/new/new.go"},
				{Name: "assets/" + assetmeta.File, Text: "The alt text and caption of each image in the folder; an assets.smith.json sits in each assets folder. See the authoring page.", Owner: "internal/assetmeta/assetmeta.go"},
				{Name: intake.File, Text: "The record the intake skill writes for a version it brought in. vet reports what is not yet checked as unchecked-intake.", Owner: "internal/intake/intake.go"},
				{Name: "extracted/", Text: "What docs new --source read out of the original. Intake reads it once to write sections/ and assets/; after that nothing reads it, so tidy removes it, and docs new --from does not copy it. The original stays in sources/, which tidy never removes.", Owner: "cmd/docsmith/tidy/tidy.go"},
				{Name: "reviews/", Text: "The review runs the review skill saves, one run folder each. docs new --from does not copy it.", Owner: "cmd/docsmith/docs/new/new.go"},
				{Name: "iterations/", Text: "The rounds the iterate skill saves. docs new --from does not copy it; tidy never touches it.", Owner: "cmd/docsmith/docs/new/new.go"},
			}},
		{Title: "leftovers", Intro: "Names docsmith makes while it works. tidy removes what a crash left.",
			Items: []Item{
				{Name: ".smith-tmp-*", Text: "A file or folder being written; it is renamed into place when it is whole.", Owner: "cmd/docsmith/tidy/tidy.go"},
				{Name: ".smith-old-*", Text: "An extract result set aside by a run that crashed.", Owner: "cmd/docsmith/tidy/tidy.go"},
			}},
	}
}
