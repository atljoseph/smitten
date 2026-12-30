// Package manual holds the explanation of each kind of file smitten reads (roles,
// themes) and of the docs and workspaces lists. The generated reference pages
// (guides/reference/) and the man verb of each group print the same text from here, so the two
// cannot drift apart.
package manual

import (
	"fmt"
	"strings"

	"smitten/internal/fonts"
	"smitten/internal/pool"
	"smitten/internal/proofread"
	"smitten/internal/settings"
)

// Distinction tells the three role types apart. The roles page opens with it.
const Distinction = "Reviewers, proofreaders and iterators are all roles: templates for the agents that read and change a document. A reviewer gives one point of view on a finished version (a parent, a fact checker) and runs when you review. A proofreader checks that no words were lost or changed by accident and runs after each iterate round, comparing the new export with the old file; it is the checker for the iterator's round. An iterator is the persona the LLM assumes when editing. All three live in roles/, one <name>.json file each, and every file says its type; list them with roles list (or with --type for one type) and make one with roles new."

// Themes tell a theme from the agents.
const themeDistinction = "A theme is how a document looks: the page, the fonts, the header and footer, the tables. It is not an agent: roles read a document (see `smitten man show roles`), a theme only lays it out."

// EndMarker closes a man on the command line, before the list.
const EndMarker = "--- end of man ---"

func fieldSection(b *strings.Builder, name, typ string, needed bool, text, example string) {
	req := "Optional"
	if needed {
		req = "Required"
	}
	fmt.Fprintf(b, "\n### %s\n\nType: %s. %s.\n\n%s\n\nExample: `%s`\n", name, typ, req, text, example)
}

// Roles is the man of roles: reviewers, proofreaders and iterators, the one folder. The roles page is
// this and then RoleFields.
func Roles() string {
	var b strings.Builder
	b.WriteString("# Roles\n\n" + Distinction + " The built-ins are named `smit-<type>-<name>`. `smitten roles list` prints them all.\n\nThe iterator edits, the proofreader checks the words, the reviewer reads the result.\n")
	b.WriteString("\n## What each role is\n\nA reviewer is one point of view on a finished version: who they are, what they care about, what they check. smitten composes the reviewer's prompt; the review skill runs one agent per reviewer and collects findings.\n\nA proofreader holds the old file beside the new export and checks the words, never how the pages look. The iterate skill runs it after every round, with the kind of round: `intake` (a source brought into Typst), `update` (the previous version's export against the new draft) or `edit` (a request about the current version). There is one built-in proofreader per kind, and a workspace or a doc may add its own.\n\nAn iterator is the persona the LLM assumes when editing: the voice and the care the edits are made in. The proofreader is the checker for the iterator's round.\n")
	b.WriteString("\n## Which roles run\n\nA review runs the reviewers the version's `manuscript.smit.json` names in `reviewers`, unless the person names specific ones: then only those. With none configured, it runs the default set built into smitten (below). A name is looked up in three places and the closest wins: the doc's own `roles/` folder (beside `doc.smit.json`, shared by all its versions), the workspace's `roles/` folder (`rolesDir`), then the built-in roles, so a built-in needs no copy. A role that only one doc needs goes in the doc; one that several docs share goes in the workspace. A name found nowhere is `unknown-reviewer`, and a name whose role is not a reviewer (a proofreader or an iterator) is an error.\n\nThe proofreader for a kind of round: the one the manuscript's `proofreaders` key names for it (`{\"update\": \"guide-update\"}`), else a file called after the kind in the doc's or the workspace's `roles/`, else the built-in `smit-proofreader-<kind>`. A role that is not a proofreader, a proofreader whose `kind` is not the kind asked for, or a name found nowhere, is an error. `smitten vet <doc> --proofread <kind>` prints the one chosen, with its name and where it came from (manuscript, doc, workspace or built-in).\n\nThe iterator is the one the `iterator` setting names: in `work.smit.json` for the whole workspace, `doc.smit.json` for one doc or `manuscript.smit.json` for one version, the most local winning (`{\"iterator\": \"smit-iterator-plain-spoken\"}`). `\"\"` turns off one a less local file names. With none set the edits have no persona. A name found nowhere, or a role that is not an iterator, is an error.\n")
	b.WriteString(madeOf())
	b.WriteString(dispositions())
	b.WriteString(builtInReviewers())
	b.WriteString("\n## Make one\n\n`smitten roles new --name <name> --from <donor>` writes `roles/<name>.json` in the workspace, or with `--doc <doc>` in that doc's own `roles/`, copied from the donor. A donor is looked for in the `--doc` doc, the workspace, the built-ins, then the other docs; `<doc>/<name>` names one doc's own role. Both flags are required; with no `--from` nothing is written and the valid donors are listed, each with its source type and source name (`--json` gives the same as one JSON object). `--type <type>` is optional: when given, the donor must be a role of that type, and the donor list is held to that type. `smitten roles list --workspace <name>` shows the built-ins, the workspace's own and each doc's own with their types and the docs that use each; `--type reviewer`, `--type proofreader` or `--type iterator` lists one type. With `--from-workspace <name or folder>` the name is looked for in that workspace, then the built-ins, instead of in this one; the copy still goes into this workspace, and the flag needs `--from`. `smitten roles show <name>` prints one in full by tier (the built-in, then the workspace's own file of that name, then each doc's own, marked when it replaces the built-in), then the versions that use it. `roles list --doc <doc>[/<version>]` lists only what that version uses (a doc alone means its current version), by tier (built-in, global, workspace, doc, manuscript), each item with the file it comes from and what it replaced; it needs a workspace and cannot be used with `--all-workspaces`.\n\n### A reviewer that pushes back\n\nA reviewer told to say what it thinks says it is fine. Give it something to find:\n\n- `who`: someone with a reason to doubt, and fair about it. \"Has seen many of these fail\" finds more than \"an expert\".\n- `caresAbout`: one question the document can fail.\n- `check`: name the failure, not the virtue. Not \"The steps are clear\" but \"A step that needs something the page never gave\".\n- `alwaysMust`: one to three failures you would stop the document for. With none, everything it finds is easy to wave off.\n- `outOfScope`: what it leaves alone, matters of taste first, so it does not find things only to have something to say.\n\nTo try it, put a mistake it should catch in a copy of a document and let it read. Then let it read a clean page: it should find next to nothing.\n")
	b.WriteString(startFromBuiltIn)
	b.WriteString(replaceAGate)
	b.WriteString("\n## Composites\n\nA reviewer file with `members` is a composite: one agent wearing several hats. It reads the manuscript once and wears each member's role as a hat, spending attention in proportion to the member's share, and each of its findings names its hat. A composite sets its own `description` and may set `weight`, `disposition`, `reads` and `who` — the composite's own personality, which the prompt writes before the hats; it needs no `caresAbout`, `check`, `outOfScope` or `alwaysMust` (a file that has `members` and one of those is `bad-option`), and every other reviewer still needs them. A member is a reviewer or another composite, and its own `weight`, `disposition` and `reads` are ignored inside the composite. It runs as one reviewer wherever a reviewer name goes, such as a manuscript's `reviewers`. `smitten roles show <name>` prints the file and then its tree of shares; `roles new --from <composite>` copies it. One is built in: `smit-reviewer-gate-combined`.\n")
	b.WriteString("\n## Weights\n\nA reviewer's `weight` field (`light`, `standard` or `heavy`, `standard` when left out) says how large a model it needs. `smitten roles weights [--json]` prints each weight, what it means and the model it maps to.\n")
	b.WriteString("\n## Fields\n\nWhat a role file may hold, field by field with an example of each: `smitten man show role-fields`.\n")
	return b.String()
}

// RoleFields is the man of role-fields: every field of the three role files.
func RoleFields() string {
	var b strings.Builder
	b.WriteString("# Role fields\n\nWhat a role is and how one is chosen: `smitten roles man`.\n\nThe file name is the role's name. A field not listed is `unknown-field`; `baseline` was removed with the reviewer that used it. A field marked required must be set.\n\n## A reviewer file\n")
	for _, d := range pool.FieldDocs {
		fieldSection(&b, d.Name, d.Type, d.Needed, d.Text, d.Example)
	}
	b.WriteString("\n## A proofreader file\n\nEvery field of a proofreader file is required; the prompt keeps the slots `{{context}}` (the round's intended changes and the passages `compare` listed) and `{{oldFile}}` (the old file's passages), which the iterate skill fills.\n")
	for _, d := range proofread.FieldDocs {
		fieldSection(&b, d.Name, d.Type, d.Needed, d.Text, d.Example)
	}
	b.WriteString("\n## An iterator file\n")
	for _, d := range pool.IteratorFieldDocs {
		fieldSection(&b, d.Name, d.Type, d.Needed, d.Text, d.Example)
	}
	return b.String()
}

// ThemeFiles are the files a theme folder holds and the formats each one makes, in listing order.
func ThemeFiles() []struct{ File, Text string } {
	return []struct{ File, Text string }{
		{settings.ThemeFile("pdf"), "The Typst template: the layout of pdf, png, svg and the booklets. It must define `conf(s, body)` (below)."},
		{settings.ThemeFile("html"), "The style sheet of the html and epub exports."},
		{settings.ThemeFile("docx"), "The Word document whose styles the docx export takes (Pandoc's reference document)."},
		{settings.ThemeFile("pptx"), "The PowerPoint document whose layouts the pptx export takes (Pandoc's reference document)."},
	}
}

// ThemeSettings are the keys of the dictionary `s` that conf receives, with what each holds.
var ThemeSettings = []struct{ Key, Text string }{
	{"title", "The version's title (text)."},
	{"version", "The version's label (text)."},
	{"date", "The release date, as written, or empty."},
	{"lang", "The text language for hyphenation and quotes (default `en`)."},
	{"paper", "The Typst paper name (default `us-letter`)."},
	{"authors", "A list of the authors' names."},
	{"skip", "A list holding `first` and/or `toc`: pages that print no header and footer."},
	{"header", "Left out when the header is off; else a string (left-aligned) or a list of 2 (left, right) or 3 (left, center, right) strings. `{date}` is already filled; `{title}`, `{version}`, `{section}`, `{page}`, `{pages}`, `{top}`, `{prev}`, `{next}` and `{toc}` are left for the theme to fill."},
	{"footer", "As `header`."},
	{"colors", "Left out when none is set; else a dictionary of the optional keys `accent`, `tableHeader`, `tableHeaderText`, `tableRule`, `note` and `codeFill` (each `#rrggbb`) and `named` (a name-to-colour dictionary the author's `swatch()` reads)."},
	{"text", "Left out when none is set; else a dictionary of the optional keys `font`, `size`, `h1`, `h2` and `h3` (text). smitten applies them after `conf`, so a theme need not read them; give a heading its size with a set rule (`show heading.where(level: 2): set text(size: 16pt)`), so the setting can change it."},
}

// FormatList writes formats as prose: "pdf, png, svg and html".
func FormatList(f []string) string {
	switch len(f) {
	case 0:
		return "none"
	case 1:
		return f[0]
	}
	return strings.Join(f[:len(f)-1], ", ") + " and " + f[len(f)-1]
}

// Themes is the part of the themes page that explains themes.
func Themes() string {
	var b strings.Builder
	b.WriteString("# Themes\n\n" + themeDistinction + "\n")
	b.WriteString("\n## Which theme a version uses\n\nThe `theme` key of the version's `manuscript.smit.json`, else the doc, workspace or user level, else `smit-default`. A name is a folder in the workspace's `themes/` folder (`themesDir`), else a built-in theme of that name (`smit-default`, `smit-booklet`, `smit-brochure`, `smit-card`, `smit-program` or `smit-slides`), so a built-in needs no copy; a folder with a built-in's name replaces it for that workspace. A name that is neither is `unknown-theme`.\n")
	b.WriteString("\n## Making your own theme\n\n`smitten themes new --name <name> --from <donor>` copies a theme a manuscript or doc uses, one in the workspace, or a built-in one (`smit-default`, `smit-booklet`, `smit-brochure`, `smit-card`, `smit-program` or `smit-slides`) to `themes/<name>/`; both flags are required, and with no `--from` nothing is written and the valid donors are listed with their source type and source name; set `\"theme\": \"<name>\"` in the manuscript and edit the copy. `smitten themes list --workspace <name>` shows the built-ins and the workspace's own, each with its files, the formats it can make and the docs that use it. The fonts, colors, headers and footers the themes name or read have their own pages: `smitten themes fonts man`, `smitten themes colors man`, `smitten themes headers man` and `smitten themes footers man`. `smitten themes show <name>` prints one in full by tier (the built-in, then the workspace's own file of that name, marked when it replaces the built-in), then the versions that use it. `themes list --doc <doc>[/<version>]` lists only what that version uses (a doc alone means its current version), by tier (built-in, global, workspace, doc, manuscript), each item with the file it comes from and what it replaced; it needs a workspace and cannot be used with `--all-workspaces`. The same `--doc` is on `themes fonts list`, `themes colors list`, `themes headers list` and `themes footers list`.\n")
	b.WriteString("\n### What a theme folder holds\n\nA theme makes a format only when the folder holds that format's file (md, adoc and txt need none, so every theme makes them); a doc that exports a format the theme has no file for is `unknown-theme`. With no `--format`, export makes the formats the settings name (pdf and html unless a level sets others), so a theme needs the files for those: a theme with no `style.css` cannot make html, and `preview` (which makes html) refuses it. `smitten themes list` shows what each theme makes, and the built-in themes are listed below with the same rule.\n\n| File | Makes | What it is |\n| --- | --- | --- |\n")
	makes := map[string]string{}
	for _, f := range settings.FormatOrder {
		file := settings.ThemeFile(f)
		makes[file] += ", " + f
	}
	for _, f := range ThemeFiles() {
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n", f.File, strings.TrimPrefix(makes[f.File], ", "), f.Text)
	}
	b.WriteString("\nOther files in the folder are copied beside the template, so the template can use them.\n")
	b.WriteString("\n### The `conf(s, body)` contract\n\n`template.typ` must define one function, `#let conf(s, body) = { ... body }`. smitten's generated main file does `#import \"/_theme/template.typ\": conf` and `#show: conf.with(json(\"/_smitten/settings.json\"))`, so `conf` is called once with the settings dictionary `s` and the whole document as `body`, and it must return `body` (set and show rules around it). Read a key with `s.at(\"key\", default: ...)`: a key may be missing. Start from a copy of the default theme, which draws the header and footer, the contents page, tables, notes and code blocks.\n")
	b.WriteString("\nThe keys of `s`:\n\n| Key | Holds |\n| --- | --- |\n")
	for _, k := range ThemeSettings {
		fmt.Fprintf(&b, "| `%s` | %s |\n", k.Key, k.Text)
	}
	b.WriteString("\n### What a workspace theme may not do\n\nThe template is Typst you write, so vet and export hold it to the rules for author files: no call to `image`, `read`, `json`, `yaml`, `csv`, `toml`, `xml`, `cbor` or `plugin`, and no import, or the finding is `unsafe-code` and export stops. The built-in themes need none of these. Typst also runs with its root on the stage folder, so nothing outside it can be read. The style sheet and the reference documents are not read by vet.\n")
	return b.String()
}

// Docs is the man of docs.
func Docs() string {
	return "# Docs\n\nA doc is a folder of versions in the workspace's `documents/` folder (`srcDir`); a version is a folder holding `manuscript.smit.json`. `docs list [<words>...]` finds docs and prints a table, one line per version: the doc's name, the version (`*` marks the current one of a doc with several), its date, the formats `export` makes for it with no `--format`, and its title. `--paths` prints its folder and its export folder instead. `--workspace` picks a workspace by name or folder, `--all-workspaces` lists every registered one, and `--json` is the form to parse. The roles and themes a doc uses are listed by `roles list` and `themes list`. `docs new <doc> --as <label>` starts a doc (with `--source <file>` from a PDF, DOCX, PPTX or HTML file) or, with `--from <version>`, a new draft of one; `--from <doc>/<version>` starts the new doc as a copy of another doc's version, dated today. `--template <name>` (a new doc only, not with `--from`) starts the doc from one of the Typst templates smitten carries (`smitten syntax templates list` names them): `manuscript.typ` is that template's file, and the doc exports pdf only, because Pandoc cannot read a template. With `--from-workspace <name or folder>` the version is read from that workspace (a plain `<version>` is a version of the doc of the same name there) and the new doc goes into this one.\n\n## When an edit needs a new draft\n\n- **Not approved yet:** edit the version in place, however many rounds it takes.\n- **Approved:** make a new draft first, even for a one-word fix (`docs new <doc> --as v1.1 --from v1`), so the approved version stays as it was.\n\nA version is approved when the doc's `CHANGELOG.md` has an `approve` line for it, which the approve skill writes (`smitten skills show approve`). Current is something else: `current` in `doc.smit.json` is the version a command uses when you name none. A new doc's first version is current from the start, approved or not. A new draft does not become current until it is approved, so name it until then: `smitten export <doc> v1.1`.\n"
}

// Workspaces is the man of workspaces.
func Workspaces() string {
	return "# Workspaces\n\nA workspace is a folder that holds `work.smit.json`, with the docs in `documents/` and its own roles and themes. The user's `user.smit.json` registers workspaces by name (`workspaces new` adds one); `--workspace <name>` takes a name from it. `workspaces list` prints each registered name with its folder, in name order, and marks the default, the one used when no `--workspace` is given and the current folder is in none. `--json` prints the same as an object. `workspaces show <name or folder>` prints the workspace as a tree: each doc, and under it each version folder in version order (v1, v1.1, v2, v10), the doc's current version marked `current`; `--current` prints only each doc's current version. `workspaces new <folder> [--name <name>]` makes a workspace in a folder and registers it; `--from <workspace>` also copies that workspace's `work.smit.json` and the files of its roles and themes folders (never its documents, exports or feedback); `--install-agent` writes the smitten block into its agent file, the same file `smitten install agent claude` writes, so the folder carries its own copy instead of a `~` install.\n\nEvery folder and file smitten names in a workspace, a doc and a version: `smitten man show folders`.\n"
}

// extraFonts names the extra fonts in one line.
func extraFonts() string {
	var names []string
	for _, f := range fonts.Extra {
		names = append(names, f.Family)
	}
	return strings.Join(names, ", ")
}

// Fonts is the man of themes fonts.
func Fonts() string {
	var b strings.Builder
	b.WriteString("# Fonts\n\nA document uses its theme's font until a settings file names another: `\"text\": {\"font\": \"smit-modern\", \"size\": \"11pt\", \"h1\": \"24pt\", \"h2\": \"16pt\", \"h3\": \"12pt\"}`, every key optional, in `user.smit.json` for all your workspaces, in `work.smit.json` for one, or closer to one doc. It applies to pdf, png, svg, html and epub. A size or font written in a section still wins there.\n\n## The basic set\n\n| Easy name | Font | Good for |\n|---|---|---|\n")
	for _, f := range fonts.Set {
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n", f.Name, f.Family, f.Use)
	}
	b.WriteString("\n`smitten install fonts` downloads all five from Google Fonts, about 3.5 MB, once. `smitten install fonts smit-book` downloads one, and `smitten install fonts \"Lato\"` any other font there. `smitten install fonts --extra` adds the extra fonts: " + extraFonts() + ". All five are free to use and share, under the SIL Open Font License, and each comes with its license. They are the same files on every computer. The easy names work in the `text` setting; in a section or a theme write the font's own name.\n\nsmitten downloads a font only when you ask. A font that is not there never stops an export: the text comes out in the default font, export prints a note and vet reports `missing-font`, both with the command that gets it.\n\n## Where a font comes from\n\nWhen two have one name, the first of these wins:\n\n1. **The workspace's `fonts/` folder.** A `.ttf` or `.otf` file in it works with no setting, and goes where the workspace goes. `smitten install fonts <font> --workspace <name>` downloads into it. Check that the license of your own files lets you share them.\n2. **Your own fonts folder**, `fonts/` beside your `user.smit.json`, for every workspace. `smitten install fonts` downloads into it, and you can put font files in it yourself.\n3. **The computer, then Typst.** Typst carries fonts of its own, such as Libertinus Serif and DejaVu Sans Mono, which the built-in themes use. A font only this computer has works, and vet prints a note, because the document may look different on another one.\n\nA character the font cannot draw comes from the default font. The pdf, html and epub carry the fonts of 1 and 2 inside the file. The html and epub only name a font of 3, so a reader without it sees another.\n\n## The list\n\n`smitten themes fonts list` asks Typst for the fonts there are, and lists them with the themes that name each and where it comes from, then the basic set and whether each font of it is downloaded, and the extra fonts the same way. It takes `--workspace` to add the workspace's own themes and fonts, `--all-workspaces` for every registered workspace, `--doc <doc>[/<version>]` for only what that version uses (it needs a workspace and cannot be used with `--all-workspaces`), `--computer` to add the fonts installed on this computer, and `--json` for the form to parse.\n")
	return b.String()
}

// Colors is the man of themes colors.
func Colors() string {
	return "# Colors\n\n`smitten themes colors list` lists the colors the themes read, with each default and whether a manuscript can change it with `colors`. It takes `--workspace` to add the workspace's own themes and the colors `work.smit.json` sets, `--all-workspaces`, `--doc <doc>[/<version>]` and `--json`.\n\n`smitten themes colors new <name> <#rrggbb>` writes `colors.named.<name>` into `work.smit.json`, so every doc of the workspace can call `#swatch(\"<name>\")` (a manuscript's own value wins); `--from <doc>[/<version>] [<name>...]` copies a manuscript's named colors there instead. With `--from-workspace <name or folder>` the name is looked for in that workspace, then the built-ins, instead of in this one; the copy still goes into this workspace, and the flag needs `--from`.\n"
}

// Headers is the man of themes headers.
func Headers() string { return templates("header") }

// Footers is the man of themes footers.
func Footers() string { return templates("footer") }

// templates is the page of one kind of page template, header or footer.
func templates(kind string) string {
	var b strings.Builder
	plural := kind + "s"
	fmt.Fprintf(&b, "# %s%s\n\nA %s is a template: the text of `page.%s`, named once and used by many docs, listed beside fonts and colors. A template is a string, or a list of 2 (left and right) or 3 (left, center and right) strings. The built-ins are `smit-%s-nav`, where the navigation links are in the footer, and `smit-%s-nav-alt`, where they are at the top right. A header and a footer are picked one by one; `smit-header-nav-alt` and `smit-footer-nav-alt` are made to go together. How the page looks is the theme's job; which pages are left bare is `page.skip`, which stays a page key.\n", strings.ToUpper(plural[:1]), plural[1:], kind, kind, kind, kind)
	fmt.Fprintf(&b, "\n`smitten themes %s list` prints each template in full with its source: the built-ins, and with `--workspace <name>` the ones in the workspace's `work.smit.json`, each with the docs that use it. `--doc <doc>[/<version>]` lists the template that version names and the level that named it. `smitten themes %s gallery [--workspace <name>]` makes a PDF that shows each on a page.\n", plural, plural)
	fmt.Fprintf(&b, "\n## Which template a version uses\n\nA name in place of the text: `\"page\": {\"header\": \"smit-header-nav\", \"footer\": \"smit-footer-nav\", \"skip\": [\"first\"]}`, in the version's `manuscript.smit.json`, the doc's `doc.smit.json` or the workspace's `work.smit.json`; the most local level that sets one wins, as for any `page` key. A string of lowercase letters, digits and hyphens is read as a name: it is in `%s` of `work.smit.json`, else a built-in of that name, so a built-in needs no copy, and a workspace template with a built-in's name replaces it. A name that is neither is `unknown-template`. Any other string, and a written-out list, is the text itself. A `page` object inside `formats` takes written-out text only.\n", plural)
	fmt.Fprintf(&b, "\n## Make one\n\n`smitten themes %s new <name> [--from <%s>]` writes `%s.<name>` into the workspace's `work.smit.json`, copied from a workspace or built-in %s (default `smit-%s-nav`); `--from <doc>[/<version>]` copies that version's own `page.%s` instead. A name already in `%s` is left as it is (exit 1). With `--from-workspace <name or folder>` the name is looked for in that workspace, then the built-ins, instead of in this one; the template still goes into this workspace, and the flag needs `--from`.\n", plural, kind, plural, kind, kind, kind, plural)
	b.WriteString("\n## Keys\n\nA key other than `headers` and `footers` here is `unknown-field`; a template that is not text is `bad-option`; vet checks every template in `work.smit.json`. The `page` keys:\n")
	kd, _ := settings.KeyDocFor("page")
	for _, k := range kd.Sub {
		fmt.Fprintf(&b, "\n### %s\n\nType: %s.\n\n%s\n", k.Name, k.Type, k.Text)
	}
	b.WriteString("\n## Placeholders\n\nA header or footer text may hold these words in braces; the rest of the text is printed as typed.\n\n| Placeholder | Becomes | In the html |\n| --- | --- | --- |\n")
	for _, p := range settings.Placeholders {
		html := "kept"
		if p.PDF {
			html = "left out"
		}
		fmt.Fprintf(&b, "| `{%s}` | %s | %s |\n", p.Name, p.Text, html)
	}
	return b.String()
}

// Word is one word smitten uses in its own sense.
type Word struct{ Name, Text string }

// Words are the words a user meets, each with the one thing it means. README.md holds the same list,
// and a test fails when the two differ.
var Words = []Word{
	{"Workspace", "the folder that holds your documents and the settings they share."},
	{"Version", "a folder holding one full state of a document, such as `v1`."},
	{"Round", "one pass of editing a version and checking the result. Saved in `iterations/`."},
	{"Review run", "one time the reviewers read a version. Saved in `reviews/`. It never changes the document."},
	{"Reviewer", "gives an opinion on a version."},
	{"Proofreader", "checks that a round lost or broke no words."},
	{"Iterator", "the voice your agent edits in."},
}

// WordList is the list of Words in Markdown.
func WordList() string {
	var b strings.Builder
	for _, w := range Words {
		fmt.Fprintf(&b, "- **%s:** %s\n", w.Name, w.Text)
	}
	return b.String()
}

// WordsMan is the man of words.
func WordsMan() string {
	return "# Words\n\nThe words smitten uses in its own sense. Some sound alike, and each means one thing.\n\n" + WordList() +
		"\nTwo pairs to keep apart:\n\n- **A round edits, a review run only reads.** What a review run finds is fixed in the next round.\n- **Reviewer, proofreader and iterator are roles:** AI agents, each kept in a file (`smitten roles man`). In plain talk the reviewers are also called the readers.\n"
}
