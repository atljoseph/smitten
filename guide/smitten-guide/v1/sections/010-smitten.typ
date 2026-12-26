// Code that shows #pic is written with raw(), or vet would look for its picture.
// A file of the repo, by its path from the top of the repo.
#let repo(path, body) = link("https://github.com/atljoseph/smitten/blob/main/" + path, body)

== smitten

#pic("art/smitten.svg", width: 100%, caption: none)

`smitten` turns the documents you already have into finished, publishable files, and checks word for word that nothing got lost.

It works with an AI agent, and it saves tokens: the agent writes only the content in Typst, not a new script for every document.

#align(center, grid(columns: 4, gutter: 10pt, align: center + bottom,
  repo("examples/exports/clawd-picture-book/v1/clawd-picture-book.pdf")[#pic("pages/picture-book.png", height: 1.25in, caption: none) Clawd and Smol Fry Picture Book],
  repo("examples/exports/clawd-and-smol-fry/v1/clawd-and-smol-fry.pdf")[#pic("pages/clawd-and-smol-fry.png", height: 1.25in, caption: none) Clawd and Smol Fry],
  repo("examples/exports/chili-book/v1/chili-book.pdf")[#pic("pages/chili-book.png", height: 1.25in, caption: none) Chili Recipe Book],
  repo("examples/exports/strunk-elements-of-style/v1/strunk-elements-of-style.pdf")[#pic("pages/elements-of-style.png", height: 1.25in, caption: none) The Elements of Style],
  repo("examples/exports/clawd-second-barn-menu/v1/clawd-second-barn-menu.pdf")[#pic("pages/barn-menu.png", height: 1.25in, caption: none) Second Barn],
  repo("examples/exports/nail-salon-menu/v1/nail-salon-menu.pdf")[#pic("pages/nail-menu.png", height: 1.25in, caption: none) Painted Nail Salon],
  repo("guide/exports/meet-smitten/v1/meet-smitten.pdf")[#pic("pages/meet-smitten.png", height: 0.85in, caption: none) Meet smitten],
))

#repo("examples/README.md")[See all 17 examples]

The skills and the man pages are inside the program, and the agent loads one only when it needs it.

Each document is kept as Typst source. Typst makes the PDF, PNG and SVG. Pandoc makes the HTML, DOCX, PPTX, EPUB, Markdown, AsciiDoc and plain text. What you already have can come in as a Word, PowerPoint, HTML or PDF file, or from a web address.

=== Examples

Books:

- #repo("examples/exports/clawd-and-smol-fry/v1/clawd-and-smol-fry.pdf")[Clawd and Smol Fry]: seven short stories about working with an AI. Also as an #repo("examples/exports/clawd-and-smol-fry/v1/clawd-and-smol-fry.epub")[EPUB], #repo("examples/exports/clawd-and-smol-fry/v1/clawd-and-smol-fry-md/clawd-and-smol-fry.md")[Markdown], #repo("examples/exports/clawd-and-smol-fry/v1/clawd-and-smol-fry-adoc/clawd-and-smol-fry.adoc")[AsciiDoc], a #repo("examples/exports/clawd-booklet/v1/clawd-booklet.pdf")[booklet] to fold and staple, and a #repo("examples/exports/clawd-picture-book/v1/clawd-picture-book.pdf")[picture book].
- #repo("examples/exports/chili-book/v1/chili-book.pdf")[Chili Recipe Book]: for home cooks who want a good pot of chili without fuss. Also as #repo("examples/exports/chili-book/v1/chili-book-md/chili-book.md")[Markdown].
- #repo("examples/exports/strunk-elements-of-style/v1/strunk-elements-of-style.pdf")[The Elements of Style]: Chapter II, seven rules of usage. It shows how an old document is brought in. Also as #repo("examples/exports/strunk-elements-of-style/v1/strunk-elements-of-style-md/strunk-elements-of-style.md")[Markdown].

Smaller things:

- Menus: #repo("examples/exports/clawd-second-barn-menu/v1/clawd-second-barn-menu.pdf")[Second Barn], where Fry likes to eat, the #repo("examples/exports/nail-salon-menu/v1/nail-salon-menu.pdf")[Painted Nail Salon], and #repo("examples/exports/clawd-nail-salon-menu/v1/clawd-nail-salon-menu.pdf")[another] where Fry gets nails done.
- Certificates: #repo("examples/exports/clawd-goat-certificate/v1/clawd-goat-certificate.pdf")[Goat's] and a #repo("examples/exports/nail-salon-gift-certificate/v1/nail-salon-gift-certificate.pdf")[gift certificate].
- Checklists: the #repo("examples/exports/clawd-fry-travel-checklist/v1/clawd-fry-travel-checklist.pdf")[Clawd and Smol Fry Travel Checklist], and #repo("examples/exports/clawd-fry-two-lists/v1/clawd-fry-two-lists.pdf")[Two Lists], where Clawd plans and Fry waits.
- Cards: seven #repo("examples/exports/chili-card/v1/chili-card.pdf")[recipe cards] and #repo("examples/exports/strunk-rule-cards/v1/strunk-rule-cards.pdf")[Strunk's rules] to cut out.
- For the wall: #repo("examples/exports/chili-wall-chart/v1/chili-wall-chart.pdf")[Which chili tonight?] and the #repo("examples/exports/strunk-rules-poster/v1/strunk-rules-poster.pdf")[rules of usage].
- Slides: #repo("guide/exports/meet-smitten/v1/meet-smitten.pdf")[Meet smitten], also as #repo("guide/exports/meet-smitten/v1/meet-smitten.pptx")[PowerPoint].

The source of each is in #repo("examples/documents")[examples/documents], and of the slides in #repo("guide/meet-smitten")[guide/meet-smitten].

=== What a review looks like

The reviewers are AI too. Each one reads the finished version as one kind of reader, and writes down what got in the way. A review changes nothing by itself.

This one is from the #repo("examples/exports/chili-book/v1/chili-book.pdf")[Chili Recipe Book]. The `first-timer` has never done this before and follows each step exactly as written. It stopped at this one:

#quote(block: true)[
Cover and cook for 2 hours, stirring now and then, until a fork pulls the beef apart.
]

and wrote:

#quote(block: true)[
No heat level is given for the 2-hour cook, so I do not know whether to keep medium-high from the browning step.
]

The book now says:

#quote(block: true)[
Cover, turn the heat to low and cook for 2 hours, stirring now and then, until a fork pulls the beef apart.
]

That run had six findings from two reviewers, and all six were fixed. They are kept with the book: #repo("examples/documents/chili-book/v1/reviews/2026-12-17-021731/first-timer.json")[first-timer] and #repo("examples/documents/chili-book/v1/reviews/2026-12-17-021731/fact-checker.json")[fact-checker].

Then there is the word check. #repo("examples/exports/strunk-elements-of-style/v1/strunk-elements-of-style.pdf")[The Elements of Style] came in from an old web page of 2,034 words. `smitten compare` read that page and the new PDF, and found none missing.

=== How a document is kept

A document is a folder of versions. A version holds:

- `manuscript.typ`, which starts with the title and includes each section with #raw("\u{23}include \"sections/<file>.typ\"").
- `sections/*.typ`, one Typst file per section.
- `manuscript.smit.json`, the settings for this version: title, theme, reviewers, proofreaders, page header and footer, colors, links and formats.
- `assets/`, with `assets.smit.json` for the alt text and caption of each image.

Authors write pictures with #raw("#pic(\"logos/pot.png\", width: 40%)") and QR codes with #raw("#pic(\"qr:https://...\", width: 3cm)"). The theme owns the colors, so a section never writes one. What a version holds in full is in #repo("docs/folders.md")[folders.md]\; the functions an author calls are in #repo("docs/authoring.md")[authoring.md].

=== Installing smitten

Building needs Go 1.24.1 or newer, the `go` line in `go.mod`. Get it from https://go.dev/dl/ and check it with `go version`. Running needs Pandoc and Typst too: see "Getting Pandoc and Typst" below.

smitten is not on your PATH until you build it once. Run this in a terminal:

```
git clone https://github.com/atljoseph/smitten.git
cd smitten
go install .
```

Go puts it in `~/go/bin`. If your terminal cannot find `smitten`, add `export PATH="$HOME/go/bin:$PATH"` to your shell profile.

Then run `smitten install deps` to check Pandoc and Typst and see how to get them. Run `smitten install agent claude <dir>` to add smitten's rules to `<dir>/CLAUDE.md`\; the skills themselves stay inside the binary and `smitten skills show <name>` prints them on demand. Without a system it lists the systems you can name. Only `claude` is built in. If your agent reads another file, such as `AGENTS.md`, copy the block there. A reinstall asks `Overwrite? [y/N]` before it replaces the block; `--yes` skips the question.

The themes are bundled in the binary, so nothing else is needed. Five free fonts are there if you want them: `smitten install fonts` downloads them, and `smitten themes fonts gallery` makes a PDF that shows the fonts you have. `SMITTEN_HOME` is optional: set it only to use your own themes folder.

Run `go install` again after the Go code changes. The binary does not update itself.

smitten finds the workspace by walking up from the current folder to the first `work.smit.json`. Run it from inside a workspace, or pass `--workspace`.

To set up the rest of your computer, see the short #link(<setting-up>)[set-up guide], also in `smitten man show setup`: VS Code, its `code` command and extensions, an AI agent, and LibreOffice for office files.

smitten logs each command it runs to a file on your computer, one file per day. `smitten man show logs` says where they are and how to turn that off.

=== First steps

- `smitten workspaces new <folder>` makes a workspace.
- `smitten docs new <doc> --as v1` starts a document.
- `smitten vet` checks the documents.
- `smitten preview <doc>` shows the doc as a web page.
- `smitten export <doc>` makes the finished files.
- `smitten open <doc>` opens it.

Each of these has more flags: see the reference below.

*To bring in an old Word, PowerPoint, HTML or PDF file, or a website,* ask your agent: "bring in this document". `smitten docs new <doc> --as v1 --source <file or web address>` pulls the text and pictures out into the version's `extracted/` folder. The agent then writes the sections from them and compares the result with the original word for word, following the `intake` skill (`smitten skills show intake`).

=== Words used here

- *Workspace:* the folder that holds your documents and the settings they share.
- *Version:* a folder holding one full state of a document, such as `v1`.
- *Round:* one pass of editing a version and checking the result. Saved in `iterations/`.
- *Review run:* one time the reviewers read a version. Saved in `reviews/`. It changes nothing.
- *Reviewer:* gives an opinion on a finished version.
- *Proofreader:* checks that a round lost or broke no words.
- *Iterator:* the voice that edits.

Rounds and review runs are files, so you can stop and pick up later: tell your agent "continue".

=== Reference

- #repo("docs/commands.md")[commands.md]: every command and flag, on one page.
- #repo("docs/skills.md")[skills.md]: each skill Claude follows, and the words that start it.
- #repo("docs/templates.md")[templates.md]: the Typst templates a doc can start from.
- #repo("docs/settings.md")[settings.md]: every setting, with the header and footer placeholders.
- #repo("docs/authoring.md")[authoring.md]: every function an author calls.
- #repo("docs/folders.md")[folders.md]: every folder and file a workspace, doc and version holds.
- #repo("docs/rules.md")[rules.md]: what vet checks.
- #repo("docs/themes.md")[themes.md]: the themes and the formats each makes.
- #repo("docs/roles.md")[roles.md]: what a reviewer, a proofreader and an iterator are.
- #repo("docs/starters.md")[starters.md]: the built-in role starters, each a donor for `roles new --from`.

From the terminal, `smitten man` prints the whole manual and `smitten man list` names its topics.

What changed in each version is in #repo("CHANGELOG.md")[CHANGELOG.md]. To work on smitten itself, see #repo("DEVELOPING.md")[Working on smitten].

=== Getting Pandoc and Typst

Run `smitten install deps` for the official pages, search terms, commands per system and the version pairs.

smitten needs both programs on PATH. The lowest versions it accepts are Pandoc 3.14 and Typst 0.15.1 (`internal/defaults/tools.json`). Those are the only versions tried. Install Typst from its GitHub release or Homebrew, never from npm or pip.

On a Mac where Homebrew has no prebuilt package, it builds 19 formulae from source and may complain about old Xcode. Download the prebuilt binaries instead. These steps are for Apple Silicon.

+ Typst: https://github.com/typst/typst/releases/latest, file `typst-aarch64-apple-darwin.tar.xz`.
+ Pandoc: https://github.com/jgm/pandoc/releases/latest, the file ending `-arm64-macOS.zip`.
+ Compare each file's SHA-256 with the digest GitHub shows: `shasum -a 256 <file>`.
+ Install:
  ```
  mkdir -p ~/.local/bin
  tar -xJf typst-aarch64-apple-darwin.tar.xz
  cp typst-aarch64-apple-darwin/typst ~/.local/bin/
  unzip pandoc-*-arm64-macOS.zip
  cp pandoc-*/bin/pandoc ~/.local/bin/
  ```
+ Add `export PATH="$HOME/.local/bin:$PATH"` to your shell profile.
+ If macOS blocks the first run: `xattr -d com.apple.quarantine ~/.local/bin/typst ~/.local/bin/pandoc`.
+ Check: `smitten --version`. It prints one line for smitten (its version, when it was built in UTC, and the system), then one for each program.

=== License

MIT. See #repo("LICENSE")[LICENSE]. Two of the Typst templates came from elsewhere and carry their own license (MIT-0) at the top of the file. The example `strunk-elements-of-style` is a chapter of William Strunk's own book, which is in the public domain in the United States. The example `clawd-and-smol-fry` and the seven made from it, `clawd-booklet`, `clawd-picture-book`, `clawd-second-barn-menu`, `clawd-nail-salon-menu`, `clawd-goat-certificate`, `clawd-fry-travel-checklist` and `clawd-fry-two-lists`, the picture in `art/` and the book cover shown in `meet-smitten`, are not under the MIT license: they are © 2026 Joseph Gill, all rights reserved. See #repo("examples/documents/clawd-and-smol-fry/LICENSE")[its LICENSE].
