// Code that shows #pic is written with raw(), or vet would look for its picture.
// A file of the repo, by its path from the top of the repo.
#let repo(path, body) = link("https://github.com/atljoseph/smitten/blob/main/" + path, body)

== smitten

#pic("art/smitten.svg", width: 100%, caption: none)

`smitten` turns the documents you already have into finished, publishable files, and checks, word for word, that no words got lost.

It works with an AI agent, and it saves tokens: the agent writes only the content in Typst, not a new script for every document.

#align(center, grid(columns: 4, gutter: 10pt, align: center + bottom,
  repo("examples/exports/clawd-picture-book/clawd-picture-book-v1.pdf")[#pic("covers/picture-book.png", height: 1.25in, caption: none) Clawd and Smol Fry Picture Book],
  repo("examples/exports/clawd-and-smol-fry/clawd-and-smol-fry-v1.pdf")[#pic("covers/clawd-and-smol-fry.png", height: 1.25in, caption: none) Clawd and Smol Fry],
  repo("examples/exports/chili-book/chili-book-v1.pdf")[#pic("covers/chili-book.png", height: 1.25in, caption: none) Chili Recipe Book],
  repo("examples/exports/strunk-elements-of-style/strunk-elements-of-style-v1.pdf")[#pic("covers/elements-of-style.png", height: 1.25in, caption: none) The Elements of Style],
  repo("examples/exports/clawd-second-barn-menu/clawd-second-barn-menu-v1.pdf")[#pic("covers/barn-menu.png", height: 1.25in, caption: none) Second Barn],
  repo("examples/exports/nail-salon-menu/nail-salon-menu-v1.pdf")[#pic("covers/nail-menu.png", height: 1.25in, caption: none) Painted Nail Salon],
  repo("guides/exports/smitten-slides/smitten-slides-v1.pdf")[#pic("covers/smitten-slides.png", height: 0.85in, caption: none) Meet smitten],
))

#repo("examples/README.md")[See all 20 examples]

The skills and the man pages are inside the program, and the agent loads one only when it needs it.

Each document is kept as Typst source. Typst makes the PDF, PNG and SVG, and a booklet to print, fold and staple. Pandoc makes the HTML, PPTX, EPUB, Markdown, AsciiDoc and plain text: those keep the words and pictures (plain text has each picture’s description), but not the page layout. PowerPoint also needs a #repo("guides/reference/themes.md")[theme] that makes it. What you already have can come in as a Word, PowerPoint, HTML or PDF file, or from a web address.

=== Examples

Books:

- #repo("examples/exports/clawd-and-smol-fry/clawd-and-smol-fry-v1.pdf")[Clawd and Smol Fry]: seven short stories about working with an AI. Also as an #repo("examples/exports/clawd-and-smol-fry/clawd-and-smol-fry-v1.epub")[EPUB], #repo("examples/exports/clawd-and-smol-fry/clawd-and-smol-fry-v1.md")[Markdown], #repo("examples/exports/clawd-and-smol-fry/clawd-and-smol-fry-v1.adoc")[AsciiDoc], a #repo("examples/exports/clawd-and-smol-fry/clawd-and-smol-fry-v1-booklet.pdf")[booklet] to fold and staple, and a #repo("examples/exports/clawd-picture-book/clawd-picture-book-v1.pdf")[picture book].
- #repo("examples/exports/fry-say-less-better-more/fry-say-less-better-more-v1-us-letter.pdf")[Fry Say Less Better More]: seven rules for your AI. Also as an #repo("examples/exports/fry-say-less-better-more/fry-say-less-better-more-v1.epub")[EPUB], #repo("examples/exports/fry-say-less-better-more/fry-say-less-better-more-v1.md")[Markdown] and #repo("examples/exports/fry-say-less-better-more/fry-say-less-better-more-v1.adoc")[AsciiDoc].
- #repo("examples/exports/chili-book/chili-book-v1.pdf")[Chili Recipe Book]: for home cooks who want a good pot of chili without fuss. Also as #repo("examples/exports/chili-book/chili-book-v1.md")[Markdown].
- #repo("examples/exports/strunk-elements-of-style/strunk-elements-of-style-v1.pdf")[The Elements of Style]: Chapter II, seven rules of usage. It shows how an old document is brought in. Also as #repo("examples/exports/strunk-elements-of-style/strunk-elements-of-style-v1.md")[Markdown].
- #repo("examples/exports/clawd-fry-nail-styles/clawd-fry-nail-styles-v1.pdf")[Painted Nail Salon: book of nail design]: a picture book of 18 designs, one to a page. Also as #repo("examples/exports/clawd-fry-nail-styles/clawd-fry-nail-styles-v1.md")[Markdown].

Smaller things:

- Menus: #repo("examples/exports/clawd-second-barn-menu/clawd-second-barn-menu-v1.pdf")[Second Barn], where Fry likes to eat, the #repo("examples/exports/nail-salon-menu/nail-salon-menu-v1.pdf")[Painted Nail Salon], and #repo("examples/exports/clawd-fry-nail-salon-menu/clawd-fry-nail-salon-menu-v1.pdf")[another] where Fry gets nails done, with #repo("examples/exports/clawd-fry-nail-salon-menu-2/clawd-fry-nail-salon-menu-2-v1.pdf")[a picture of every nail style].
- Certificates: #repo("examples/exports/clawd-goat-certificate/clawd-goat-certificate-v1.pdf")[Goat's] and a #repo("examples/exports/nail-salon-gift-certificate/nail-salon-gift-certificate-v1.pdf")[gift certificate].
- Checklists: the #repo("examples/exports/clawd-fry-travel-checklist/clawd-fry-travel-checklist-v1.pdf")[Clawd and Smol Fry Travel Checklist], and #repo("examples/exports/clawd-fry-two-lists/clawd-fry-two-lists-v1.pdf")[Two Lists], where Clawd plans and Fry waits.
- Cards: seven #repo("examples/exports/chili-card/chili-card-v1.pdf")[recipe cards] and #repo("examples/exports/strunk-rule-cards/strunk-rule-cards-v1.pdf")[Strunk's rules] to cut out.
- For the wall: #repo("examples/exports/chili-wall-chart/chili-wall-chart-v1.pdf")[Which chili tonight?] and the #repo("examples/exports/strunk-rules-poster/strunk-rules-poster-v1.pdf")[rules of usage].
- Slides: #repo("guides/exports/smitten-slides/smitten-slides-v1.pdf")[Meet smitten], also as #repo("guides/exports/smitten-slides/smitten-slides-v1.pptx")[PowerPoint].

The source of each is in #repo("examples/documents")[examples/documents], and of the slides in #repo("guides/smitten-slides")[guides/smitten-slides].

=== What a review looks like

The reviewers are AI too. Each one reads a version as one kind of reader, and writes down what got in the way. A review never changes the document. To get one, tell your agent "review it".

This one is from the #repo("examples/exports/chili-book/chili-book-v1.pdf")[Chili Recipe Book]. The `first-timer` has never done this before and follows each step exactly as written. It stopped at this one:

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

Six findings from that run are kept with the book as an example, and all six were fixed: #repo("examples/documents/chili-book/v1/reviews/2026-12-17-021731/first-timer.json")[first-timer] and #repo("examples/documents/chili-book/v1/reviews/2026-12-17-021731/fact-checker.json")[fact-checker].

Then there is the word check. #repo("examples/exports/strunk-elements-of-style/strunk-elements-of-style-v1.pdf")[The Elements of Style] came in from an old web page of 2,034 words. `smitten compare` read that page and the new PDF, and found none missing.

=== How a document is kept

A document is a folder of versions. A version holds:

- `manuscript.typ`, which starts with the title and includes each section with #raw("\u{23}include \"sections/<file>.typ\"").
- `sections/*.typ`, one Typst file per section.
- `manuscript.smit.json`, the settings for this version: title, theme, reviewers, proofreaders, page header and footer, colors, links and formats.
- `assets/`, with `assets.smit.json` for the alt text and caption of each image.

Authors write pictures with #raw("#pic(\"logos/pot.png\", width: 40%)") and QR codes with #raw("#pic(\"qr:https://...\", width: 3cm)"). The theme owns the colors, so a section should not write one, and `smitten vet` warns when it does. The folders and files smitten knows are in #repo("guides/reference/folders.md")[folders.md]\; the functions an author calls are in #repo("guides/reference/authoring.md")[authoring.md].

=== Installing smitten

Building needs Git and Go 1.24.1 or newer, the `go` line in `go.mod`. Get Git from https://git-scm.com/downloads and Go from https://go.dev/dl/, and check them with `git --version` and `go version`. Running needs Pandoc and Typst too: see "Getting Pandoc and Typst" below.

smitten is not on your PATH until you build it once. Run this in a terminal:

```
git clone https://github.com/atljoseph/smitten.git
cd smitten
go install .
```

Go puts it in `~/go/bin` unless you told Go otherwise. If your terminal cannot find `smitten`, add `export PATH="$HOME/go/bin:$PATH"` to your shell profile (`~/.zshrc` on a Mac) and open a new terminal.

Then run `smitten install deps`. It installs nothing: it says whether you have Pandoc and Typst and how to get them. Get both before you go on.

Run `smitten install agent claude <dir>` to add smitten's rules to `<dir>/CLAUDE.md`, where `<dir>` is the folder for your documents. Only `claude` is built in. If your agent reads another file, such as `AGENTS.md`, copy the block there: everything from the `smitten:begin` line to the `smitten:end` line. The skills themselves stay inside the binary and `smitten skills show <name>` prints them on demand. A reinstall asks `Overwrite? [y/N]` before it replaces the block; `--yes` skips the question.

The themes are bundled in the binary, so nothing else is needed. Five free fonts are there if you want them: `smitten install fonts` downloads them, and `smitten themes fonts gallery` makes a PDF that shows them. Your own themes go in the workspace's `themes/` folder. `SMITTEN_HOME` is optional: it names a folder smitten looks in first, and a `themes` folder there takes the place of all the built-in themes.

Run `go install .` again after you update the repo. The binary does not update itself.

smitten finds the workspace by walking up from the current folder to the first `work.smit.json`. Run it from inside a workspace, or pass `--workspace`. Anywhere else it uses your default workspace, if you have one.

To set up the rest of your computer, see the short #link(<setting-up>)[set-up guide], also in `smitten man show setup`: VS Code, its `code` command and extensions, an AI agent, and LibreOffice for office files.

smitten logs each command it runs to a file on your computer, one file per day. `smitten man show logs` says where they are and how to turn that off.

=== First steps

+ `smitten workspaces new <folder>` makes a workspace. Then `cd <folder>`: the rest runs from inside it.
+ `smitten docs new <doc> --as v1` starts a document.
+ Write it. Open your agent in that folder and say what you want, or edit `documents/<doc>/v1/manuscript.typ` yourself.
+ `smitten vet` checks the documents.
+ `smitten preview <doc>` makes a web page of the doc and prints its address, for a quick look at the words.
+ `smitten export <doc>` makes the finished files, in `exports/`.
+ `smitten open <doc>` opens it.

Each of these has more flags: see the reference below.

*To bring in an old Word, PowerPoint, HTML or PDF file, or a website,* open your agent in the workspace, tell it which file or address, and ask: "bring in this document". `smitten docs new <doc> --as v1 --source <file or web address>` pulls the text and pictures out into the version's `extracted/` folder. The document holds only a title until the text goes in: copy the files of `extracted/sections/` to `sections/`, and add a line such as #raw("\u{23}include \"sections/010-start.typ\"") to `manuscript.typ` for each. The pictures are already in `assets/`. The agent does this for you, and compares the result with the original word for word, following the `intake` skill (`smitten skills show intake`). A Word or PowerPoint file comes in without its look: to keep that, save it as a PDF too and give your agent both.

=== Words used here

- *Workspace:* the folder that holds your documents and the settings they share.
- *Version:* a folder holding one full state of a document, such as `v1`.
- *Round:* one pass of editing a version and checking the result. Saved in `iterations/`.
- *Review run:* one time the reviewers read a version. Saved in `reviews/`. It never changes the document.
- *Reviewer:* gives an opinion on a version.
- *Proofreader:* checks that a round lost or broke no words.
- *Iterator:* the voice your agent edits in.

Rounds and review runs are files, so you can stop and pick up later: tell your agent "continue".

=== Reference

- #repo("guides/reference/commands.md")[commands.md]: every command and flag, on one page.
- #repo("guides/reference/skills.md")[skills.md]: each skill Claude follows, and the words that start it.
- #repo("guides/reference/templates.md")[templates.md]: the Typst templates a doc can start from.
- #repo("guides/reference/settings.md")[settings.md]: every setting, with the header and footer placeholders.
- #repo("guides/reference/authoring.md")[authoring.md]: every function an author calls.
- #repo("guides/reference/folders.md")[folders.md]: the folders and files smitten knows in a workspace, doc and version.
- #repo("guides/reference/rules.md")[rules.md]: what vet checks.
- #repo("guides/reference/themes.md")[themes.md]: the themes and the formats each makes.
- #repo("guides/reference/roles.md")[roles.md]: what a reviewer, a proofreader and an iterator are.
- #repo("guides/reference/reviewers.md")[reviewers.md]: who reads each example and guide, how large a model, and in what temper.
- #repo("guides/reference/starters.md")[starters.md]: the built-in role starters, each a donor for `roles new --from`.

From the terminal, `smitten man` prints the whole manual and `smitten man list` names its topics.

What changed in each version is in #repo("CHANGELOG.md")[CHANGELOG.md]. To work on smitten itself, see #repo("DEVELOPING.md")[Working on smitten].

=== Getting Pandoc and Typst

Run `smitten install deps` for the official pages, search terms, commands per system and the version pairs.

smitten needs both programs on PATH. The lowest versions it accepts are Pandoc 3.14 and Typst 0.15.1 (`internal/defaults/tools.json`). Those are the only versions tried. Install Typst from its GitHub release or Homebrew, never from npm or pip.

On a Mac where Homebrew has no prebuilt package, it builds 19 formulae from source and may complain about old Xcode. Download the prebuilt binaries instead. These steps are for Apple Silicon (Apple menu, About This Mac: the chip is an Apple M1 or newer). They take the versions tried here.

+ Typst: https://github.com/typst/typst/releases/tag/v0.15.1, file `typst-aarch64-apple-darwin.tar.xz`.
+ Pandoc: https://github.com/jgm/pandoc/releases/tag/3.14, the file ending `-arm64-macOS.zip`.
+ Go to the folder they landed in: `cd ~/Downloads`.
+ Compare each file's SHA-256 with the digest GitHub shows: `shasum -a 256 <file>`. If they differ, do not install it: delete the file and download it again.
+ Install:
  ```
  mkdir -p ~/.local/bin
  tar -xJf typst-aarch64-apple-darwin.tar.xz
  cp typst-aarch64-apple-darwin/typst ~/.local/bin/
  unzip pandoc-*-arm64-macOS.zip
  cp pandoc-*/bin/pandoc ~/.local/bin/
  ```
+ Add `export PATH="$HOME/.local/bin:$PATH"` to your shell profile, and open a new terminal.
+ If macOS blocks the first run:
  ```
  xattr -d com.apple.quarantine ~/.local/bin/typst ~/.local/bin/pandoc
  ```
+ Check: `smitten --version`. It prints one line for smitten (its version, when it was built in UTC, and the system), then one for each program.

=== License

MIT. See #repo("LICENSE")[LICENSE]. The example `strunk-elements-of-style` is a chapter of William Strunk's own book, which is in the public domain in the United States. The example `clawd-and-smol-fry` and the eleven made from it, `fry-say-less-better-more`, `clawd-picture-book`, `clawd-second-barn-menu`, `clawd-fry-nail-salon-menu`, `clawd-fry-nail-salon-menu-2`, `clawd-fry-nail-styles`, `clawd-goat-certificate`, `clawd-fry-travel-checklist`, `clawd-fry-two-lists`, `smol-fry-business-cards` and `clawd-hopper-business-cards`, the picture in `art/` and the pictures of them in the slides (`guides/smitten-slides`), are not under the MIT license: they are © 2026 Joseph Gill, all rights reserved. See #repo("examples/documents/clawd-and-smol-fry/LICENSE")[its LICENSE].
