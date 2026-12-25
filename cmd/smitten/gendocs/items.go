package gendocs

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
// vet rules and the syntax smitten adds to Typst. Cmd is the command the
// verbs hang on: "config list", "vet rules list", "syntax list".
type Kind struct {
	Name, Cmd string
	Items     func() []Item
}

// Kinds returns the reference kinds.
func Kinds() []Kind {
	return []Kind{
		{"settings", "config", settingsItems},
		{"rules", "vet rules", rulesItems},
		{"syntax", "syntax", functionsItems},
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
	return "# Config\n\n`smitten config [<doc> [<version>]]` prints the settings a workspace, a doc or a version ends up with, and who set each.\n\nIt names the settings file of each level first, least local to most local, then one line per value:\n\n```\ntheme: \"smit-card\" (from doc, over workspace, built-in)\n```\n\nHere the doc set the theme, and the workspace and the built-in settings had one too and lost. To change a value, edit the file of the level after `from`, or set it in a more local file. The folder names, the header and footer templates and the keys that only `user.smit.json` takes are not in the list.\n\nThe levels and what each file takes: `smitten man show settings`.\n" + pointer("config", "key")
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
| Look at it without touching the exports folder | ` + "`smitten export <doc> --preview`" + ` |
| Put the files somewhere else, such as a temporary folder for a check | ` + "`smitten export <doc> --out <folder>`" + ` |
| Remake the files on every save, until Ctrl+C | ` + "`smitten export <doc> --watch`" + ` |
| Make every version, or every doc | ` + "`smitten export <doc> --all-versions`, `smitten export`" + ` |

The files go in ` + "`<doc>/<version>/`" + ` of the exports folder, and an export replaces the ones it made before. Markdown and AsciiDoc link to their pictures, so each goes one folder deeper: ` + "`<doc>-md/`" + ` or ` + "`<doc>-adoc/`" + ` holds the file and its ` + "`assets/`" + ` folder.

**Which formats.** The ` + "`formats`" + ` setting of the workspace, the doc or the version names them; ` + "`smitten config <doc>`" + ` prints the ones in use and where each was set. ` + "`--format`" + ` makes one format for this run only and changes no setting.

**What each keeps.** PDF, PNG and SVG come from Typst and show the page as designed; PNG and SVG are one file per page. HTML, DOCX and PPTX come from Pandoc: they keep the text, headings, lists, tables, links and pictures, but page layout is lost or flattened.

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
//   - findingsExample: testdata/workspace/documents/dont-confuse-me/v1/reviews/2026-12-21-081113/jack-of-all-trades.json
//   - roundExample: testdata/workspace/documents/dont-confuse-me/v1/iterations/2026-12-21-093554.json
//
// The two dont-confuse-me files are the same doc and the same review: the round's "review" names the
// run folder the findings file sits in, and its fixes answer those two findings.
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
  "findings": [
    {
      "fix": "Tie the line to the place the six rules really do fit in one spot, for example \"Six rules in one table, no filler: that is the whole book.\", or drop \"one page\": \"Six rules, no filler: that is the whole book.\"",
      "hat": "first-timer",
      "issue": "A first-timer on page 1 is told the whole book is one page, but the export runs 7 pages and the Table of Contents right above the line lists 20 headings across pages 1 to 7. There is no single page that holds the whole book, so the promise has no target until the reader stumbles on \"The rules at a glance\" by chance.",
      "quote": "Six rules, one page, no filler: that is the whole book.",
      "result": "done",
      "severity": "could",
      "where": "Don't Confuse Me, contents page (the one-line paragraph under the Table of Contents)"
    },
    {
      "fix": "Move the one-sentence definition ahead of the \"Two ways to get back on mission\" list (it also sets up the template that follows), or gloss the term inside the list item itself.",
      "hat": "first-timer",
      "issue": "\"bootstrap context\" is a term a first-timer does not know. It is used in the \"Two ways to get back on mission\" list, and the definition (\"A bootstrap context is a short note that gets a new session up to speed.\") arrives only in the next paragraph, on the following page, so the term is not explained the first time it is used.",
      "quote": "Start a new session. Paste in a bootstrap context and let the AI pick up at what is next.",
      "result": "done",
      "severity": "could",
      "where": "Rule 6: Stay on mission"
    }
  ],
  "from": "manuscript",
  "manuscriptHash": "a15a40010787e3b775a36f75ccf6d32dfdaf0c4990ebbd31407ebd3a158582dc",
  "reads": "manuscript",
  "reviewer": "jack-of-all-trades"
}`

	roundExample = `{
  "round": 1,
  "oldFile": "/tmp/claude-501/dcm-check/dont-confuse-me/v1/dont-confuse-me.pdf",
  "oldFileNote": "temporary export folder; PDFs stay out of the manuscript and the documents tree",
  "intended": "Two fixes from review round 1 (reviews/2026-12-21-081113): the contents line says \"Six rules in one table\" instead of \"one page\" (the book runs seven pages), and Rule 6 glosses \"bootstrap context\" at its first use instead of defining it a page later.",
  "vet": "clean, exit 0",
  "compare": {
    "oldFile": "/tmp/claude-501/dcm-check/dont-confuse-me/v1/dont-confuse-me.pdf",
    "newFile": "$TMPDIR/dcm-round2/dont-confuse-me/v1/dont-confuse-me.pdf",
    "lostPercent": 0.4,
    "lostWords": ["rules,", "speed."],
    "note": "both lost words are punctuation artifacts of the two intended edits (the contents comma after \"rules\"; the definition sentence's period, which the new gloss ends with a parenthesis); the rest of the diffs are the intended text and the one-line reflow it caused"
  },
  "proofreader": {
    "name": "smit-proofreader-edit",
    "from": "built-in",
    "findings": 0
  },
  "whatChanged": [
    "sections/010-contents.typ: \"Six rules, one page, no filler:\" -> \"Six rules in one table, no filler:\"",
    "sections/080-rule-6-stay-on-mission.typ: the list item gains \"(a short note that gets a new session up to speed)\" and the sentence after the list becomes \"A bootstrap context has four lines.\""
  ],
  "feedbackEntriesUsed": [],
  "clean": true,
  "review": "2026-12-21-081113",
  "fixes": [
    {
      "reviewers": ["jack-of-all-trades"],
      "request": "\"A first-timer on page 1 is told the whole book is one page, but the export runs 7 pages\"",
      "done": "The contents line now ties the promise to the one-table summary of the six rules."
    },
    {
      "reviewers": ["jack-of-all-trades"],
      "request": "\"the definition arrives only in the next paragraph, on the following page\"",
      "done": "Rule 6 glosses \"bootstrap context\" inside the list item that first uses it; the following sentence keeps only what the gloss does not say."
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
		"| `sections` | yes | One `{file, pages}` per section file: the pages of the source that section came from, first and last, repeated where a page serves two sections. |\n" +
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
		"`reviews save <doc> <version> --reviewer <name> --file <path>` checks the file against the findings schema before it writes anything, and lists every way it does not fit. This one fits; it is the file the run `2026-12-21-081113` of `dont-confuse-me` v1 holds for the reviewer `jack-of-all-trades`:\n\n" +
		"```json\n" + findingsExample + "\n```\n\n" +
		"`reviewer` is its name, `manuscriptHash` the `contextHash` vet printed for the version it read, `from` where the reviewer came from (`manuscript`, `workspace` or `iterate`) and `reads` what it read. Every finding needs `where`, `quote`, `issue`, `fix` and `severity` (`must`, `should` or `could`). `summary` is optional, and a reviewer that found nothing says so in it, because an empty list alone reads as a reader that never ran. `hat`, `result` (`done` or `failed`) and `decision` (`accept`, `reject` or `later`) are filled in later, by saving the same file again with `reviews save --run <run>`.\n"
}

// RoundExample is the tail of the man of iterations: one whole round file.
func RoundExample() string {
	return "\n## A whole round file\n\n" +
		"`iterations save <doc> <version> --file <path>` checks the file against the round schema and lists every way it does not fit. This one fits; it is round 1 of `dont-confuse-me` v1, the round that answered the review whose findings file is in the reviews man above:\n\n" +
		"```json\n" + roundExample + "\n```\n\n" +
		"Only `round`, `intended` (one string or a list of strings) and `clean` are required, because a round says what it did. The rest record how: `oldFile` with `oldFileNote` when it is a temporary export, `vet` the result in words, `compare` the word check, `proofreader` its result, `whatChanged` or `changed` the edits, `feedbackEntriesUsed` the feedback the round spent, and `whyNotClean` when `clean` is false. `review` names the run under `reviews/` the round answered, and `fixes` says what was done for each reviewer: `reviewers`, `request` in their quoted words, `done`.\n"
}

// SyntaxMan is the man text of syntax: the functions an author calls in a section.
func SyntaxMan() string {
	return "# Syntax\n\nEvery section file is Typst and can call the functions smitten adds with no import (`#pic`, `#go`, `#qr`, `#todo`, `#swatch`); an author's own `#import` is `unsafe-code`. smitten also names the `<contents>` label and the assets.smit.json file that holds each image's alt text.\n\nThe Typst templates smitten carries (a letter, a paper) are starter documents, not themes: `smitten syntax templates list [--json]` lists them, `smitten syntax templates show <name>` prints one in full, `--out <file.typ>` writes it to a file that does not exist yet, and `smitten docs new <doc> --as <label> --template <name>` starts a doc whose manuscript.typ is that template. More Typst templates are at https://typst.app/universe/search/?kind=templates; smitten carries only the ones that pass vet and export." + pointer("syntax", "entry")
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
	for _, it := range items {
		c.Outf("%s  %s", it.Name, it.Line)
	}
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
