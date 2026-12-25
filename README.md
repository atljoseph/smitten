# smitten

![Night. Clawd, a blocky orange creature, holds up a finished page with a heart on it. Fry, small, singed and smoking, stands by the fire with his tea. The goat chews grass on the hill and looks the other way, under one bright star. Below the goat, bigfoot and grug are on a seesaw, with grug up in the air. Above them, the word smitten.](art/smitten.svg)

`smitten` turns the documents you already have into finished, publishable files, and checks word for word that nothing got lost.

It works with an AI agent, and it saves tokens: the agent writes only the content in Typst, not a new script for every document.

<table>
<tr>
<td align="center" valign="bottom">
<a href="examples/exports/clawd-picture-book/v1/clawd-picture-book.pdf"><img src="art/pages/picture-book.png" height="190" alt="The cover of the picture book Clawd and Smol Fry: the friends by the cave at night, and Santa crossing the moon"><br>Clawd and Smol Fry Picture Book</a>
</td>
<td align="center" valign="bottom">
<a href="examples/exports/clawd-and-smol-fry/v1/clawd-and-smol-fry.pdf"><img src="art/pages/clawd-and-smol-fry.png" height="190" alt="The cover of the book Clawd and Smol Fry: the goat on the cave at night, Clawd saying done, and Fry with his tea"><br>Clawd and Smol Fry</a>
</td>
<td align="center" valign="bottom">
<a href="examples/exports/chili-book/v1/chili-book.pdf"><img src="art/pages/chili-book.png" height="190" alt="The cover of the Chili Recipe Book, with a pot of chili"><br>Chili Recipe Book</a>
</td>
<td align="center" valign="bottom">
<a href="examples/exports/strunk-elements-of-style/v1/strunk-elements-of-style.pdf"><img src="art/pages/elements-of-style.png" height="190" alt="The title page of The Elements of Style by William Strunk, Jr."><br>The Elements of Style</a>
</td>
</tr>
<tr>
<td align="center" valign="bottom">
<a href="examples/exports/clawd-second-barn-menu/v1/clawd-second-barn-menu.pdf"><img src="art/pages/barn-menu.png" height="190" alt="The outside of a folded menu for the Second Barn, with a red barn at night on its cover"><br>Second Barn</a>
</td>
<td align="center" valign="bottom">
<a href="examples/exports/nail-salon-menu/v1/nail-salon-menu.pdf"><img src="art/pages/nail-menu.png" height="190" alt="A one-page menu for the Painted Nail Salon, with prices"><br>Painted Nail Salon</a>
</td>
<td colspan="2" align="center" valign="bottom">
<a href="examples/exports/meet-smitten/v1/meet-smitten.pdf"><img src="art/pages/meet-smitten.png" height="190" alt="The first slide of Meet smitten"><br>Meet smitten</a>
</td>
</tr>
</table>

[See all 17 examples](examples/README.md)

The skills and the man pages are inside the program, and the agent loads one only when it needs it.

Each document is kept as Typst source. Typst makes the PDF, PNG and SVG. Pandoc makes the HTML, DOCX, PPTX, EPUB, Markdown, AsciiDoc and plain text. What you already have can come in as a Word, PowerPoint, HTML or PDF file, or from a web address.

## Examples

Books:

- [Clawd and Smol Fry](examples/exports/clawd-and-smol-fry/v1/clawd-and-smol-fry.pdf): seven short stories about working with an AI. Also as an [EPUB](examples/exports/clawd-and-smol-fry/v1/clawd-and-smol-fry.epub), [Markdown](examples/exports/clawd-and-smol-fry/v1/clawd-and-smol-fry-md/clawd-and-smol-fry.md), [AsciiDoc](examples/exports/clawd-and-smol-fry/v1/clawd-and-smol-fry-adoc/clawd-and-smol-fry.adoc), a [booklet](examples/exports/clawd-booklet/v1/clawd-booklet.pdf) to fold and staple, and a [picture book](examples/exports/clawd-picture-book/v1/clawd-picture-book.pdf).
- [Chili Recipe Book](examples/exports/chili-book/v1/chili-book.pdf): for home cooks who want a good pot of chili without fuss. Also as [Markdown](examples/exports/chili-book/v1/chili-book-md/chili-book.md).
- [The Elements of Style](examples/exports/strunk-elements-of-style/v1/strunk-elements-of-style.pdf): Chapter II, seven rules of usage. It shows how an old document is brought in. Also as [Markdown](examples/exports/strunk-elements-of-style/v1/strunk-elements-of-style-md/strunk-elements-of-style.md).

Smaller things:

- Menus: [Second Barn](examples/exports/clawd-second-barn-menu/v1/clawd-second-barn-menu.pdf), where Fry likes to eat, the [Painted Nail Salon](examples/exports/nail-salon-menu/v1/nail-salon-menu.pdf), and [another](examples/exports/clawd-nail-salon-menu/v1/clawd-nail-salon-menu.pdf) where Fry gets nails done.
- Certificates: [Goat's](examples/exports/clawd-goat-certificate/v1/clawd-goat-certificate.pdf) and a [gift certificate](examples/exports/nail-salon-gift-certificate/v1/nail-salon-gift-certificate.pdf).
- Checklists: the [Clawd and Smol Fry Travel Checklist](examples/exports/clawd-fry-travel-checklist/v1/clawd-fry-travel-checklist.pdf), and [Two Lists](examples/exports/clawd-fry-two-lists/v1/clawd-fry-two-lists.pdf), where Clawd plans and Fry waits.
- Cards: seven [recipe cards](examples/exports/chili-card/v1/chili-card.pdf) and [Strunk's rules](examples/exports/strunk-rule-cards/v1/strunk-rule-cards.pdf) to cut out.
- For the wall: [Which chili tonight?](examples/exports/chili-wall-chart/v1/chili-wall-chart.pdf) and the [rules of usage](examples/exports/strunk-rules-poster/v1/strunk-rules-poster.pdf).
- Slides: [Meet smitten](examples/exports/meet-smitten/v1/meet-smitten.pdf), also as [PowerPoint](examples/exports/meet-smitten/v1/meet-smitten.pptx).

The source of each is in [examples/documents](examples/documents).

## What a review looks like

The reviewers are AI too. Each one reads the finished version as one kind of reader, and writes down what got in the way. A review changes nothing by itself.

This one is from the [Chili Recipe Book](examples/exports/chili-book/v1/chili-book.pdf). The `first-timer` has never done this before and follows each step exactly as written. It stopped at this one:

> Cover and cook for 2 hours, stirring now and then, until a fork pulls the beef apart.

and wrote:

> No heat level is given for the 2-hour cook, so I do not know whether to keep medium-high from the browning step.

The book now says:

> Cover, turn the heat to low and cook for 2 hours, stirring now and then, until a fork pulls the beef apart.

That run had six findings from two reviewers, and all six were fixed. They are kept with the book: [first-timer](examples/documents/chili-book/v1/reviews/2026-12-17-021731/first-timer.json) and [fact-checker](examples/documents/chili-book/v1/reviews/2026-12-17-021731/fact-checker.json).

Then there is the word check. [The Elements of Style](examples/exports/strunk-elements-of-style/v1/strunk-elements-of-style.pdf) came in from an old web page of 2,034 words. `smitten compare` read that page and the new PDF, and found none missing.

## How a document is kept

A document is a folder of versions. A version holds:

- `manuscript.typ`, which starts with the title and includes each section with `#include "sections/<file>.typ"`.
- `sections/*.typ`, one Typst file per section.
- `manuscript.smit.json`, the settings for this version: title, theme, reviewers, proofreaders, page header and footer, colors, links and formats.
- `assets/`, with `assets.smit.json` for the alt text and caption of each image.

Authors write pictures with `#pic("logos/pot.png", width: 40%)` and QR codes with `#pic("qr:https://...", width: 3cm)`. The theme owns the colors, so a section never writes one. What a version holds in full is in [folders.md](docs/folders.md); the functions an author calls are in [authoring.md](docs/authoring.md).

## Installing smitten

Building needs Go 1.24.1 or newer, the `go` line in `go.mod`. Get it from https://go.dev/dl/ and check it with `go version`. Running needs Pandoc and Typst too: see "Getting Pandoc and Typst" below.

smitten is not on your PATH until you build it once. Run this in a terminal:

```
git clone https://github.com/atljoseph/smitten.git
cd smitten
go install .
```

Go puts it in `~/go/bin`. If your terminal cannot find `smitten`, add `export PATH="$HOME/go/bin:$PATH"` to your shell profile.

Then run `smitten install deps` to check Pandoc and Typst and see how to get them. Run `smitten install agent claude <dir>` to add smitten's rules to `<dir>/CLAUDE.md`; the skills themselves stay inside the binary and `smitten skills show <name>` prints them on demand. Without a system it lists the systems you can name. Only `claude` is built in. If your agent reads another file, such as `AGENTS.md`, copy the block there. A reinstall asks `Overwrite? [y/N]` before it replaces the block; `--yes` skips the question.

The themes are bundled in the binary, so nothing else is needed. Five free fonts are there if you want them: `smitten install fonts` downloads them, and `smitten themes fonts gallery` makes a PDF that shows the fonts you have. `SMITTEN_HOME` is optional: set it only to use your own themes folder.

Run `go install` again after the Go code changes. The binary does not update itself.

The skills are in `skills/`, one flat file each (`skills/export.md`, `skills/review.md`). The binary embeds them; `smitten skills list` and `smitten skills show <name>` read them from there. Nothing is symlinked into `.claude/`.

smitten finds the workspace by walking up from the current folder to the first `work.smit.json`. Run it from inside a workspace, or pass `--workspace`.

To set up the rest of your computer, see the short [set-up guide](internal/manual/setup.md), also in `smitten man show setup`: VS Code, its `code` command and extensions, and LibreOffice for office files.

smitten logs each command it runs to a file on your computer, one file per day. `smitten man show logs` says where they are and how to turn that off.

## First steps

- `smitten workspaces new <folder>` makes a workspace.
- `smitten docs new <doc> --as v1` starts a document.
- `smitten vet` checks the documents.
- `smitten preview <doc>` shows the doc as a web page.
- `smitten export <doc>` makes the finished files.
- `smitten open <doc>` opens it.

Each of these has more flags: see the reference below.

**To bring in an old Word, PowerPoint, HTML or PDF file, or a website,** ask your agent: "bring in this document". `smitten docs new <doc> --as v1 --source <file or web address>` pulls the text and pictures out into the version's `extracted/` folder. The agent then writes the sections from them and compares the result with the original word for word, following the `intake` skill (`smitten skills show intake`).

## Words used here

- **Workspace:** the folder that holds your documents and the settings they share.
- **Version:** a folder holding one full state of a document, such as `v1`.
- **Round:** one pass of editing a version and checking the result. Saved in `iterations/`.
- **Review run:** one time the reviewers read a version. Saved in `reviews/`. It changes nothing.
- **Reviewer:** gives an opinion on a finished version.
- **Proofreader:** checks that a round lost or broke no words.
- **Iterator:** the voice that edits.

Rounds and review runs are files, so you can stop and pick up later: tell your agent "continue".

## Reference

These pages are generated from the code (`smitten gendocs`), so they are current whenever `gendocs --check` passes. The README does not repeat them.

- [commands.md](docs/commands.md): every command and flag, on one page.
- [skills.md](docs/skills.md): each skill Claude follows, and the words that start it.
- [templates.md](docs/templates.md): the Typst templates a doc can start from.
- [settings.md](docs/settings.md): every setting, with the header and footer placeholders.
- [authoring.md](docs/authoring.md): every function an author calls.
- [folders.md](docs/folders.md): every folder and file a workspace, doc and version holds.
- [rules.md](docs/rules.md): what vet checks.
- [themes.md](docs/themes.md): the themes and the formats each makes.
- [roles.md](docs/roles.md): what a reviewer, a proofreader and an iterator are.
- [starters.md](docs/starters.md): the built-in role starters, each a donor for `roles new --from`.

From the terminal, `smitten man` prints the whole manual and `smitten man list` names its topics.

What changed in each version is in [CHANGELOG.md](CHANGELOG.md). The rules for working on smitten itself are in [CLAUDE-DEV.md](CLAUDE-DEV.md).

## Getting Pandoc and Typst

Run `smitten install deps` for the official pages, search terms, commands per system and the version pairs.

smitten needs both programs on PATH. The lowest versions it accepts are Pandoc 3.14 and Typst 0.15.1 (`internal/defaults/tools.json`). Those are the only versions tried. Install Typst from its GitHub release or Homebrew, never from npm or pip.

On a Mac where Homebrew has no prebuilt package, it builds 19 formulae from source and may complain about old Xcode. Download the prebuilt binaries instead. These steps are for Apple Silicon.

1. Typst: https://github.com/typst/typst/releases/latest, file `typst-aarch64-apple-darwin.tar.xz`.
2. Pandoc: https://github.com/jgm/pandoc/releases/latest, the file ending `-arm64-macOS.zip`.
3. Compare each file's SHA-256 with the digest GitHub shows: `shasum -a 256 <file>`.
4. Install:
   ```
   mkdir -p ~/.local/bin
   tar -xJf typst-aarch64-apple-darwin.tar.xz
   cp typst-aarch64-apple-darwin/typst ~/.local/bin/
   unzip pandoc-*-arm64-macOS.zip
   cp pandoc-*/bin/pandoc ~/.local/bin/
   ```
5. Add `export PATH="$HOME/.local/bin:$PATH"` to your shell profile.
6. If macOS blocks the first run: `xattr -d com.apple.quarantine ~/.local/bin/typst ~/.local/bin/pandoc`.
7. Check: `smitten --version`. It prints one line for smitten (its version, when it was built in UTC, and the system), then one for each program.

Without the programs, the tests that need them print a skip. `SMITTEN_REQUIRE_TOOLS=1` turns a skip into a failure.

## License

MIT. See [LICENSE](LICENSE). Two of the Typst templates came from elsewhere and carry their own license (MIT-0) at the top of the file. The example `strunk-elements-of-style` is a chapter of William Strunk's own book, which is in the public domain in the United States. The example `clawd-and-smol-fry` and the seven made from it, `clawd-booklet`, `clawd-picture-book`, `clawd-second-barn-menu`, `clawd-nail-salon-menu`, `clawd-goat-certificate`, `clawd-fry-travel-checklist` and `clawd-fry-two-lists`, the picture in `art/` and the book cover shown in `meet-smitten`, are not under the MIT license: they are © 2026 Joseph Gill, all rights reserved. See [its LICENSE](examples/documents/clawd-and-smol-fry/LICENSE).
