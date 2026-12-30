package reference

import (
	"bytes"
	"encoding/json"
	"strings"

	"smitten/internal/cli"
	"smitten/internal/settings"
)

// Item is one entry of a reference table: its name, its one line in a list, and its section of the
// page, from the "## " line down. The page is built from the sections and show prints one, so the
// two cannot differ.
type Item struct {
	Name, Line, Section string
}

// Kind is a reference the pages and the commands read from one table: the settings (config), the
// vet rules and the syntax an author can use. Cmd is the command the
// verbs hang on: "config list", "vet rules list", "syntax list".
type Kind struct {
	Name, Cmd string
	// Head is the headings of the list. With three, Line starts with the second column and two spaces.
	Head  []string
	Items func() []Item
}

// Kinds returns the reference kinds.
func Kinds() []Kind {
	return []Kind{
		{"settings", "config", nil, settingsItems}, // its list is RunSettingsList,
		{"rules", "vet rules", []string{"RULE", "LEVEL", "WHAT IT FINDS"}, rulesItems},
		{"syntax", "syntax", []string{"NAME", "WHAT IT IS"}, functionsItems},
	}
}

// page joins a page's head and its sections.
func page(head string, items []Item) string {
	var b strings.Builder
	b.WriteString(head)
	for _, it := range items {
		b.WriteString("\n" + it.Section)
	}
	return b.String()
}

// firstSentence cuts text at its first full stop that ends a sentence.
func firstSentence(text string) string {
	if i := strings.Index(text, ". "); i >= 0 {
		return text[:i+1]
	}
	return text
}

func pointer(cmd, what string) string {
	return "\nThe detail is behind two commands, so this page stays short: `smitten " + cmd + " list` prints one line per " + what + ", and `smitten " + cmd + " show <name>...` prints the full text of each one named (spaces or commas between names).\n"
}

// ConfigMan is the man text of config: what it prints, and the settings behind config list and show.
func ConfigMan() string {
	return "# Config\n\n`smitten config [<doc> [<version>]]` prints the settings a workspace, a doc or a version ends up with, and who set each.\n\nIt names the settings file of each level first, least local to most local, then one line per value:\n\n```\ntheme: \"smit-card\" (from doc, over workspace, built-in)\n```\n\nHere the doc set the theme, and the workspace and the built-in settings had one too and lost. To change a value, edit the file of the level after `from`, or set it in a more local file. The folder names, the header and footer templates and the keys that only `user.smit.json` takes are not in the list.\n\n## Change one\n\n`smitten config set <setting> \"<value>\"` saves one setting. What you name picks the file:\n\n| Run | It is for | The file |\n| --- | --- | --- |\n| `smitten config set reviewerDispositionDefault hard` | You, in every workspace on this computer | your own `user.smit.json` |\n| the same with `--workspace <name>` | One workspace | its `work.smit.json` |\n| the same with `--doc <doc>` | One doc | its `doc.smit.json` |\n| the same with `--doc <doc>/<version>` | One version | its `manuscript.smit.json` |\n\nAn empty value, `\"\"`, takes the setting out of that file. A setting that holds a list or a group, such as `formats` or `page`, you write in the file.\n\nThe levels and what each file takes: `smitten man show settings`.\n" + pointer("config", "key")
}

// VetMan is the man text of vet: what it checks, and the rules behind vet rules list and show.
func VetMan() string {
	return "# Vet\n\n`smitten vet [<doc> [<version>]]` runs the rules on a doc, confirms Pandoc can read the manuscript, finds dead files and lists the reviewers. Each rule has a name and a severity (an error stops an export, a warning does not). The rules are not the reviewers that read it (`smitten roles man`). A version brought in from an old file also keeps `intake.smit.json`, and vet reads it back to list what a person has not checked: its whole shape is in `smitten man show intake`." + pointer("vet rules", "rule")
}

// ExportMan is the man text of export: what it makes, and the formats behind export formats list.
func ExportMan() string {
	return "# Export\n\n`smitten export [<doc> [<version>]]` makes the finished files of a doc, in the formats the settings name, into the workspace's exports folder. `smitten export formats list` prints the formats it can make, the program that makes each (Typst or Pandoc), the theme file it needs and the built-in themes that hold that file.\n" + `
| To | Run |
| --- | --- |
| Make every format of a doc's current version | ` + "`smitten export <doc>`" + ` |
| Make one version | ` + "`smitten export <doc> <version>`" + ` |
| Make one format only | ` + "`smitten export <doc> --format pdf`" + ` |
| Get the PDF on another paper, such as a small book on letter | ` + "`smitten export <doc> --sheet us-letter`" + ` |
| Print it as a small book: letter or A4 paper, folded and stapled | ` + "`smitten export <doc> --format pdf-booklet`" + ` |
| See that small book lying open, two pages side by side | ` + "`smitten export <doc> --format pdf-booklet-seq`" + ` |
| Look at the small book as pictures before you print it | ` + "`smitten export <doc> --format png-booklet-seq`, `--format png-booklet`" + ` |
| Get PNG pages, smaller or larger (144 pixels to an inch when unset) | ` + "`smitten export <doc> --format png --ppi 72`" + ` |
| Look over a long doc fast: four pages on each picture, with their numbers | ` + "`smitten export <doc> --per-image 4`" + ` |
| Look at it without touching the exports folder | ` + "`smitten export <doc> --preview`" + ` |
| Put the files somewhere else, such as a temporary folder for a check | ` + "`smitten export <doc> --out <folder>`" + ` |
| Remake the files on every save, until Ctrl+C | ` + "`smitten export <doc> --watch`" + ` |
| Make every version, or every doc | ` + "`smitten export <doc> --all-versions`, `smitten export`" + ` |

Each doc has a folder in the exports folder, with every version in it: ` + "`<doc>/<doc>-<version>.<format>`" + `. An export replaces the files it made before of the same version. Markdown and AsciiDoc link to their pictures, which are in one folder beside them, ` + "`<doc>-<version>-assets/`" + `. A web page is one file with its pictures inside; for a website, set ` + "`\"formats\": {\"html\": {\"folder\": true}}`" + ` and it links to the same folder.

**Which formats.** The ` + "`formats`" + ` setting of the workspace, the doc or the version names them; ` + "`smitten config <doc>`" + ` prints the ones in use and where each was set. ` + "`--format`" + ` makes one format for this run only and changes no setting.

**What each keeps.** PDF, PNG and SVG come from Typst and show the page as designed; PNG and SVG are one file per page, in a folder of their own. HTML and PPTX come from Pandoc: they keep the text, headings, lists, tables, links and pictures, but page layout is lost or flattened. smitten brings Word files in but does not make them: send the PDF.

**Which size do I set?** There are three, and most docs need only the first.

- ` + "`papersize`" + ` in ` + "`formats.pdf`" + `: the page the doc is laid out on, such as ` + "`us-letter`, `us-digest` or `a5`" + `. PNG and SVG pages follow it.
- ` + "`#set page(width: 5in, height: 3in)`" + ` in the doc: a size with no name, such as a card. It wins over ` + "`papersize`" + `. So does a theme with a page of its own, such as ` + "`smit-slides`" + `. ` + "`smitten vet <doc>`" + ` says when a ` + "`papersize`" + ` does nothing.
- ` + "`sheet`" + ` in ` + "`formats.pdf`" + `, or ` + "`--sheet`" + `: the paper in your printer, when it is not the size of the page. Only the PDF is made that large; a PNG shows the page before that.

**The sheet.** To print a small page on the paper you have, add ` + "`\"sheet\": \"us-letter\"`" + `: the page grows to the shape of a letter sheet, and is then made as large as the sheet. Text flows to the new width. A picture that runs to the edges has to be drawn wide enough, so look before you print. The file's name says the paper: ` + "`<doc>-<version>-us-letter.pdf`" + `. ` + "`--sheet`" + ` does the same for one run. The papers are ` + settings.SheetChoice() + `.

**The booklet.** The doc is laid out again on half-size pages, and two go on each side of a sheet, in folding order: ` + "`<doc>-<version>-booklet.pdf`" + `. Print it two-sided, flip on the short edge, keep the sheets in the order they come out, fold the stack and staple the fold. Text flows to fit the small page. A picture or a cover drawn for a full page may be cut off, so look before you print. The pages must be taller than wide, so of the built-in themes only ` + "`smit-default`" + ` makes one; ` + "`smit-booklet`" + ` is for a doc written as a booklet from the start. Mark the covers with ` + "`#cover(\"front\")` and `#cover(\"back\")`" + `, and the pages inside them with ` + "`#inner-cover(\"front\")` and `#inner-cover(\"back\")`" + `. ` + "`#inner-cover-opposite(\"back\")`" + ` marks the page that faces the inside of the back cover. A marked page stays in its place, and the white pages go before the marked ones at the back. The sheets are hard to read in folding order, so ` + "`--format pdf-booklet-seq`" + ` makes ` + "`<doc>-<version>-booklet-seq.pdf`" + `: the same pages, white ones too, as the open book shows them, with the back and front cover first. ` + "`--format png-booklet` and `--format png-booklet-seq`" + ` make the sheets of each as pictures, one PNG for each side, in ` + "`<doc>-<version>-png-booklet/` and `<doc>-<version>-png-booklet-seq/`" + `: look at them before you print. Each of the four is made only when you ask, unless ` + "`formats`" + ` lists it.

**Plan a booklet's pages in fours.** One folded sheet holds 4 pages, so a booklet has 4, 8, 12 or 16, and so on, covers and all. Count the small pages, not the full-size ones: the export says how many white pages it added to get there, and where. With them you can:

- **Leave them.** They go at the end, or before the marked pages at the back. The inside of a marked cover is white too, until you mark a page for it.
- **Place them.** Write ` + "`#page(header: none, footer: none)[]`" + ` where you want an empty page, such as after the front cover or before the back one. The full-size PDF gets it too.
- **Fill them, now or later.** A picture, room for notes, a QR code or a word about the author.
- **Cut back.** When only a few lines run past a multiple of 4, trim them and save a sheet.

` + PerImageTimes + `
**When it stops.** An error in the doc stops the export, and nothing is written; a warning does not stop it. ` + "`smitten vet <doc>`" + ` lists both.
`
}

// FoldersMan is the man text of folders: the folders and files smitten names in a workspace, a doc
// and a version, from the table the folders page is built from.
func FoldersMan() string {
	return page("# Folders\n\nThe folders and files smitten names in a workspace, a doc and a version, and the settings files, each named for the level it sets.\n", layoutItems())
}

// SettingsMan is the man text of settings: the levels, how they cascade and one line per key. The full
// text of a key is behind config show, which prints the same section the settings page holds. settings
// is no command, so this man is read with `smitten man show settings`.
func SettingsMan() string {
	var b strings.Builder
	b.WriteString("# Settings\n" + settingsLevels() + settingsCascade())
	b.WriteString("\n## keys\n\n`smitten config show <key>...` prints one in full: what it takes, its own keys and what is refused. The placeholders a header or footer may hold are in `smitten config show page`.\n\n| Key | What it is |\n| --- | --- |\n")
	for _, k := range settings.KeyDocs {
		b.WriteString("| `" + k.Name + "` | " + firstSentence(k.Text) + " |\n")
	}
	return b.String()
}

// intakeExample, findingsExample and roundExample are whole save files, each copied as it stands
// from a real one, so a man shows a file that fits its schema rather than
// a shape guessed from a refusal. TestIntakeManHoldsEveryKeyAndAWholeFile and
// TestReviewsAndIterationsManHoldAWholeFile in cmd/smitten check each against the schema that reads
// it (intake.Load, journal.ValidateFindings, journal.ValidateRound).
//
//   - intakeExample: the elements-of-style doc, v1/intake.smit.json
//   - findingsExample: testdata/journal/reviews/2026-12-24-225205/goat.json
//   - roundExample: testdata/journal/iterations/2026-12-24-225206.json
//
// Both are the samples of clawd-and-smol-fry v1 in examples/: the round's "review" names the run
// folder the findings file sits in, and its fixes answer those findings.
const (
	intakeExample = `{
  "source": "elements-of-style-rules-of-usage.html",
  "sections": [
    { "file": "sections/010-cover.typ", "pages": [1] },
    { "file": "sections/030-possessives.typ", "pages": [7] },
    { "file": "sections/040-series-commas.typ", "pages": [7] },
    { "file": "sections/050-parenthetic-commas.typ", "pages": [8, 10] },
    { "file": "sections/060-comma-before-conjunction.typ", "pages": [10, 11] },
    { "file": "sections/070-no-comma-splice.typ", "pages": [11, 12] },
    { "file": "sections/080-no-broken-sentences.typ", "pages": [12, 13] },
    { "file": "sections/090-participial-phrases.typ", "pages": [13, 14] }
  ],
  "flags": [
    { "issue": "hidden text not checked in html" },
    { "issue": "the source is a web page, so the page numbers are those of the printed book" },
    { "page": 1, "issue": "the publisher's mark on the title page was left out" },
    { "issue": "Rules 14, 16 and 18 are named but sit in a chapter that was not brought in, so those names are plain text, not links" }
  ],
  "hidden": [],
  "links": [],
  "personal": [],
  "proven": { "clean": true, "rounds": 1 }
}`

	findingsExample = `{
  "reviewer": "goat",
  "manuscriptHash": "0112f07a5c0fa4d6b2d2394c103a8ccbe64c04fc6dfe616d4f0ef773534b05f6",
  "from": "manuscript",
  "reads": "manuscript",
  "summary": "Sample review, made up to show what a review looks like. goat read book. goat eat page nine. page nine good.",
  "findings": [
    {
      "where": "goat look away",
      "quote": "goat say \"chair bad.\"",
      "issue": "goat no talk. goat never talk. goat look away. that is whole review.",
      "fix": "goat look away. goat go down hill. fry find out about chair alone.",
      "severity": "must",
      "decision": "accept",
      "result": "done"
    },
    {
      "where": "this fry book",
      "quote": "fry ask goat move over. goat no move.",
      "issue": "goat in good spot. goat stay.",
      "fix": "change nothing. goat not moving.",
      "severity": "could",
      "decision": "accept",
      "result": "done"
    }
  ]
}`

	roundExample = `{
  "round": 1,
  "intended": "Sample round, made up to show how a round answers a review. Fix what grug, goat and strunk-and-fry found. Fry edits, in his own voice.",
  "whatChanged": [
    "hang hat on nail: three lines about the barn are now \"nice barn.\"",
    "fry learn count: fry sees that he never said how many",
    "clawd make door: \"fry eye get wet. no rain today.\"",
    "goat look away: the goat says nothing and walks off",
    "ten rule, goat no read: ten rules, not forty"
  ],
  "clean": true,
  "review": "2026-12-24-225205",
  "fixes": [
    {
      "reviewers": [
        "grug"
      ],
      "request": "\"why only clawd bad? grug do same thing last week.\"",
      "done": "Fry takes blame: \"fry only say 'fix hole.' no say how many.\""
    },
    {
      "reviewers": [
        "grug"
      ],
      "request": "\"forty too many. grug head hurt at rule six.\"",
      "done": "Ten rules. Goat still no read."
    },
    {
      "reviewers": [
        "goat"
      ],
      "request": "\"goat no talk. goat never talk.\"",
      "done": "Goat looks away and goes down the hill."
    },
    {
      "reviewers": [
        "goat"
      ],
      "request": "\"goat in good spot. goat stay.\"",
      "done": "Goat stays."
    },
    {
      "reviewers": [
        "strunk-and-fry"
      ],
      "request": "\"three line to say barn. reader know barn.\"",
      "done": "\"nice barn.\""
    },
    {
      "reviewers": [
        "strunk-and-fry"
      ],
      "request": "\"fry never say gratitude. fry no can spell gratitude.\"",
      "done": "\"fry eye get wet. no rain today.\""
    }
  ]
}`
)

// IntakeMan is the man text of intake: the shape of intake.smit.json, the record the intake skill
// writes into a version it brought in from an old file. intake is no command — the skill writes the
// file and vet reads it back — so this man is read with `smitten man show intake`.
func IntakeMan() string {
	return "# Intake\n\n" +
		"`intake.smit.json` is the record of a version that was brought in from an old file: a PDF, a DOCX, anything Pandoc or the intake skills can read. The intake skill writes it into the version's own folder as it works, and `smitten vet <doc> <version>` reads it back to list what a person has not yet checked. There is no `smitten intake`; the file is read with `smitten man show intake` and checked by vet.\n\n" +
		"A version with no such file is fine: vet says nothing. A file that does not fit is reported by vet as `bad-json` (it does not parse), `unknown-field` (a key the record does not hold) or `bad-option` (a required key is missing, or a value is outside its list), each naming the key.\n\n" +
		"| Key | Required | What it holds |\n| --- | --- | --- |\n" +
		"| `source` | yes | The name of the file the version came in from. |\n" +
		"| `sections` | yes | One `{file, pages}` per section file: the pages of the source that section came from, first and last, repeated where a page serves two sections. A Word, PowerPoint or HTML file comes in without page numbers: write `[1]`. |\n" +
		"| `flags` | no | What could not be read: `{page, issue}`. `page` is left out for a flag that is not about one page. |\n" +
		"| `hidden` | no | Text found hidden in the source, copied from `extract.json` and never acted on: `{page, text, kind}`. |\n" +
		"| `links` | no | Every link and QR code in the source: `{page, url, from, checked}`. `from` is `text`, `link`, `qr` or `qr-page`. |\n" +
		"| `personal` | no | Faces, names, phone numbers and emails a person must clear: `{page, kind, file, text, checked}`. `kind` is `face`, `name`, `phone` or `email`; `file` names the picture when the kind is `face`. |\n" +
		"| `proven` | no | `{clean, rounds}`: whether an iterate round proved the words match the source, and how many rounds ran. |\n\n" +
		"Only `checked: true` clears an item. vet gives an `unchecked-intake` warning for every link and every personal detail whose `checked` is false or missing, and the approve skill will not pass over one; `proven.clean` false, or no `proven` at all, means the intake was never proved against the source.\n\n" +
		"A whole file, from the elements-of-style example:\n\n```json\n" + intakeExample + "\n```\n"
}

// FindingsExample is the tail of the man of reviews: one whole findings file, so the shape is read
// rather than guessed from what `reviews save` refuses.
func FindingsExample() string {
	return "\n## A whole findings file\n\n" +
		"`reviews save <doc> <version> --reviewer <name> --file <path>` checks the file against the findings schema before it writes anything, and lists every way it does not fit. This one fits; it is the file the run `2026-12-24-225205` of the example `clawd-and-smol-fry` v1 holds for the reviewer `goat`:\n\n" +
		"```json\n" + findingsExample + "\n```\n\n" +
		"`reviewer` is its name, `manuscriptHash` the `contextHash` vet printed for the version it read, `from` where the reviewer came from (`manuscript`, `workspace` or `iterate`) and `reads` what it read, as plain text: `manuscript`, or `export:png` for a role whose `reads` is `{\"export\": \"png\"}`. Every finding needs `where`, `quote`, `issue`, `fix` and `severity` (`must`, `should` or `could`). `summary` is optional, and a reviewer that found nothing says so in it, because an empty list alone reads as a reader that never ran. `hat`, `result` (`done` or `failed`) and `decision` (`accept`, `reject` or `later`) are filled in later, by saving the same file again with `reviews save --run <run>`.\n"
}

// RoundExample is the tail of the man of iterations: one whole round file.
func RoundExample() string {
	return "\n## A whole round file\n\n" +
		"`iterations save <doc> <version> --file <path>` checks the file against the round schema and lists every way it does not fit. This one fits; it is round 1 of the example `clawd-and-smol-fry` v1, the round that answered the review whose findings file is in the reviews man above:\n\n" +
		"```json\n" + roundExample + "\n```\n\n" +
		"Only `round`, `intended` (one string or a list of strings) and `clean` are required, because a round says what it did. The rest record how: `oldFile` with `oldFileNote` when it is a temporary export, `vet` the result in words, `compare` the word check, `proofreader` its result, `whatChanged` or `changed` the edits, `feedbackEntriesUsed` the feedback the round spent, and `whyNotClean` when `clean` is false. `review` names the run under `reviews/` the round answered, and `fixes` says what was done for each reviewer: `reviewers`, `request` in their quoted words, `done`.\n"
}

// SyntaxMan is the man text of syntax: the functions an author calls in a section.
func SyntaxMan() string {
	return "# Syntax\n\nEvery section file is Typst and can call the functions smitten adds with no import (`#pic`, `#go`, `#qr`, `#todo`, `#swatch`); an author's own `#import` is `unsafe-code`. smitten also names the `<contents>` label and the assets.smit.json file that holds each image's alt text.\n\nThe list has two branches, kept apart. `smitten` is what only works in smitten. `typst` is snippets of plain Typst, which work with or without it, by type: tables, layout, forms, links and styling.\n\n- `smitten syntax list` prints the branches; `list smitten`, `list typst`, `list typst tables` and `list all` go down from there.\n- `smitten syntax find <words>` searches both, also by words the list does not show.\n- `smitten syntax show <name>...` prints the code.\n- `smitten syntax try <name>` renders one to PNG in the temp folder and prints the path.\n- `smitten syntax gallery [typst|smitten|all] [--out <file.pdf>]` makes a PDF with the code at the left and what it gives at the right.\n\nThe Typst templates smitten carries (a letter, a paper) are starter documents, not themes: `smitten syntax templates list [--json]` lists them, `smitten syntax templates show <name>` prints one in full, `--out <file.typ>` writes it to a file that does not exist yet, `smitten syntax templates gallery` makes a PDF with every page of each, and `smitten docs new <doc> --as <label> --template <name>` starts a doc whose manuscript.typ is that template. More Typst templates are at https://typst.app/universe/search/?kind=templates; smitten carries only the ones that pass vet and export.\n"
}

// RunList prints one line per entry of a kind, or a JSON array of {name, summary}.
func RunList(kind Kind, flags []cli.Flag, args []string, c cli.IO) int {
	cmd := kind.Cmd + " list"
	fs := cli.NewFlagSet(cmd, flags)
	pos, err := cli.Parse(fs, args)
	if err != nil || len(pos) > 0 {
		c.Errf("%s: takes only --json", cmd)
		return 2
	}
	items := kind.Items()
	if fs.Lookup("json").Value.String() == "true" {
		type row struct {
			Name    string `json:"name"`
			Summary string `json:"summary"`
		}
		rows := []row{}
		for _, it := range items {
			rows = append(rows, row{it.Name, it.Line})
		}
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(rows); err != nil {
			c.Errf("%s: %v", cmd, err)
			return 2
		}
		c.Stdout.Write(b.Bytes())
		return 0
	}
	t := cli.Table{Head: kind.Head, Cut: true}
	for _, it := range items {
		row := []string{it.Name, it.Line}
		if len(kind.Head) == 3 {
			second, text, _ := strings.Cut(it.Line, "  ")
			row = []string{it.Name, second, text}
		}
		t.Rows = append(t.Rows, row)
	}
	c.Table(t)
	c.Outf("")
	c.Outf("Run smitten %s show <name> for one in full.", kind.Cmd)
	return 0
}

// RunShow prints the section of each entry named, as the page holds it. A name the table lacks
// prints nothing and exits 2.
func RunShow(kind Kind, args []string, c cli.IO) int {
	cmd := kind.Cmd + " show"
	fs := cli.NewFlagSet(cmd, nil)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	var want []string
	for _, a := range pos {
		for _, n := range strings.Split(a, ",") {
			if n != "" {
				want = append(want, n)
			}
		}
	}
	if len(want) == 0 {
		c.Errf("%s: name an entry; use %s <name>... (see %s list)", cmd, cmd, kind.Cmd)
		return 2
	}
	byName := map[string]Item{}
	var valid []string
	for _, it := range kind.Items() {
		byName[it.Name] = it
		valid = append(valid, it.Name)
	}
	var parts, bad []string
	for _, n := range want {
		if it, ok := byName[n]; ok {
			parts = append(parts, it.Section)
		} else {
			bad = append(bad, n)
		}
	}
	if len(bad) > 0 {
		c.Errf("%s: unknown %s entry %s; the entries are %s", cmd, kind.Name, strings.Join(bad, ", "), strings.Join(valid, ", "))
		return 2
	}
	c.Outf("%s", strings.TrimRight(strings.Join(parts, "\n"), "\n"))
	return 0
}
