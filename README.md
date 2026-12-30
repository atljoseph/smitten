# smitten

![Night. Clawd, a blocky orange creature, holds up a finished page with a heart on it. Fry, small, singed and smoking, stands by the fire with his tea. The goat chews grass on the hill and looks the other way, under one bright star. Below the goat, bigfoot and grug are on a seesaw, with grug up in the air. Above them, the word smitten.](art/smitten.svg)

`smitten` turns the documents you already have into finished, publishable files, and checks, word for word, that no words got lost.

It works with an AI agent, and it saves tokens: the agent writes only the content in Typst, not a new script for every document.

<table>
<tr>
<td align="center" valign="bottom">
<a href="examples/exports/clawd-picture-book/clawd-picture-book-v1.pdf"><img src="examples/covers/picture-book.png" height="190" alt="The cover of the picture book Clawd and Smol Fry: the friends by the cave at night, and Santa crossing the moon"><br>Clawd and Smol Fry Picture Book</a>
</td>
<td align="center" valign="bottom">
<a href="examples/exports/clawd-and-smol-fry/clawd-and-smol-fry-v1.pdf"><img src="examples/covers/clawd-and-smol-fry.png" height="190" alt="The cover of the book Clawd and Smol Fry: the goat on the cave at night, Clawd saying done, and Fry with his tea"><br>Clawd and Smol Fry</a>
</td>
<td align="center" valign="bottom">
<a href="examples/exports/chili-book/chili-book-v1.pdf"><img src="examples/covers/chili-book.png" height="190" alt="The cover of the Chili Recipe Book, with a pot of chili"><br>Chili Recipe Book</a>
</td>
<td align="center" valign="bottom">
<a href="examples/exports/strunk-elements-of-style/strunk-elements-of-style-v1.pdf"><img src="examples/covers/elements-of-style.png" height="190" alt="The title page of The Elements of Style by William Strunk, Jr."><br>The Elements of Style</a>
</td>
</tr>
<tr>
<td align="center" valign="bottom">
<a href="examples/exports/clawd-second-barn-menu/clawd-second-barn-menu-v1.pdf"><img src="examples/covers/barn-menu.png" height="190" alt="The outside of a folded menu for the Second Barn, with a red barn at night on its cover"><br>Second Barn</a>
</td>
<td align="center" valign="bottom">
<a href="examples/exports/nail-salon-menu/nail-salon-menu-v1.pdf"><img src="examples/covers/nail-menu.png" height="190" alt="A one-page menu for the Painted Nail Salon, with prices"><br>Painted Nail Salon</a>
</td>
<td colspan="2" align="center" valign="bottom">
<a href="guides/exports/smitten-slides/smitten-slides-v1.pdf"><img src="examples/covers/smitten-slides.png" height="190" alt="The first slide of Meet smitten"><br>Meet smitten</a>
</td>
</tr>
</table>

[See all 20 examples](examples/README.md)

The skills and the man pages are inside the program, and the agent loads one only when it needs it.

Each document is kept as Typst source. Typst makes the PDF, PNG and SVG, and a booklet to print, fold and staple. Pandoc makes the HTML, PPTX, EPUB, Markdown, AsciiDoc and plain text: those keep the words and pictures (plain text has each picture's description), but not the page layout. PowerPoint also needs a [theme](guides/reference/themes.md) that makes it. What you already have can come in as a Word, PowerPoint, HTML or PDF file, or from a web address.

## Examples

Books:

- [Clawd and Smol Fry](examples/exports/clawd-and-smol-fry/clawd-and-smol-fry-v1.pdf): seven short stories about working with an AI. Also as an [EPUB](examples/exports/clawd-and-smol-fry/clawd-and-smol-fry-v1.epub), [Markdown](examples/exports/clawd-and-smol-fry/clawd-and-smol-fry-v1.md), [AsciiDoc](examples/exports/clawd-and-smol-fry/clawd-and-smol-fry-v1.adoc), a [booklet](examples/exports/clawd-and-smol-fry/clawd-and-smol-fry-v1-booklet.pdf) to fold and staple, and a [picture book](examples/exports/clawd-picture-book/clawd-picture-book-v1.pdf).
- [Fry Say Less Better More](examples/exports/fry-say-less-better-more/fry-say-less-better-more-v1-us-letter.pdf): seven rules for your AI. Also as an [EPUB](examples/exports/fry-say-less-better-more/fry-say-less-better-more-v1.epub), [Markdown](examples/exports/fry-say-less-better-more/fry-say-less-better-more-v1.md) and [AsciiDoc](examples/exports/fry-say-less-better-more/fry-say-less-better-more-v1.adoc).
- [Chili Recipe Book](examples/exports/chili-book/chili-book-v1.pdf): for home cooks who want a good pot of chili without fuss. Also as [Markdown](examples/exports/chili-book/chili-book-v1.md).
- [The Elements of Style](examples/exports/strunk-elements-of-style/strunk-elements-of-style-v1.pdf): Chapter II, seven rules of usage. It shows how an old document is brought in. Also as [Markdown](examples/exports/strunk-elements-of-style/strunk-elements-of-style-v1.md).
- [Painted Nail Salon: book of nail design](examples/exports/clawd-fry-nail-styles/clawd-fry-nail-styles-v1.pdf): a picture book of 18 designs, one to a page. Also as [Markdown](examples/exports/clawd-fry-nail-styles/clawd-fry-nail-styles-v1.md).

Smaller things:

- Menus: [Second Barn](examples/exports/clawd-second-barn-menu/clawd-second-barn-menu-v1.pdf), where Fry likes to eat, the [Painted Nail Salon](examples/exports/nail-salon-menu/nail-salon-menu-v1.pdf), and [another](examples/exports/clawd-fry-nail-salon-menu/clawd-fry-nail-salon-menu-v1.pdf) where Fry gets nails done, with [a picture of every nail style](examples/exports/clawd-fry-nail-salon-menu-2/clawd-fry-nail-salon-menu-2-v1.pdf).
- Certificates: [Goat's](examples/exports/clawd-goat-certificate/clawd-goat-certificate-v1.pdf) and a [gift certificate](examples/exports/nail-salon-gift-certificate/nail-salon-gift-certificate-v1.pdf).
- Checklists: the [Clawd and Smol Fry Travel Checklist](examples/exports/clawd-fry-travel-checklist/clawd-fry-travel-checklist-v1.pdf), and [Two Lists](examples/exports/clawd-fry-two-lists/clawd-fry-two-lists-v1.pdf), where Clawd plans and Fry waits.
- Cards: seven [recipe cards](examples/exports/chili-card/chili-card-v1.pdf) and [Strunk's rules](examples/exports/strunk-rule-cards/strunk-rule-cards-v1.pdf) to cut out.
- For the wall: [Which chili tonight?](examples/exports/chili-wall-chart/chili-wall-chart-v1.pdf) and the [rules of usage](examples/exports/strunk-rules-poster/strunk-rules-poster-v1.pdf).
- Slides: [Meet smitten](guides/exports/smitten-slides/smitten-slides-v1.pdf), also as [PowerPoint](guides/exports/smitten-slides/smitten-slides-v1.pptx).

The source of each is in [examples/documents](examples/documents), and of the slides in [guides/smitten-slides](guides/smitten-slides).

## What a review looks like

The reviewers are AI too. Each one reads a version as one kind of reader, and writes down what got in the way. A review never changes the document. To get one, tell your agent "review it".

This one is from the [Chili Recipe Book](examples/exports/chili-book/chili-book-v1.pdf). The `first-timer` has never done this before and follows each step exactly as written. It stopped at this one:

> Cover and cook for 2 hours, stirring now and then, until a fork pulls the beef apart.

and wrote:

> No heat level is given for the 2-hour cook, so I do not know whether to keep medium-high from the browning step.

The book now says:

> Cover, turn the heat to low and cook for 2 hours, stirring now and then, until a fork pulls the beef apart.

Six findings from that run are kept with the book as an example, and all six were fixed: [first-timer](examples/documents/chili-book/v1/reviews/2026-12-17-021731/first-timer.json) and [fact-checker](examples/documents/chili-book/v1/reviews/2026-12-17-021731/fact-checker.json).

Then there is the word check. [The Elements of Style](examples/exports/strunk-elements-of-style/strunk-elements-of-style-v1.pdf) came in from an old web page of 2,034 words. `smitten compare` read that page and the new PDF, and found none missing.

## How a document is kept

A document is a folder of versions. A version holds:

- `manuscript.typ`, which starts with the title and includes each section with `#include "sections/<file>.typ"`.
- `sections/*.typ`, one Typst file per section.
- `manuscript.smit.json`, the settings for this version: title, theme, reviewers, proofreaders, page header and footer, colors, links and formats.
- `assets/`, with `assets.smit.json` for the alt text and caption of each image.

Authors write pictures with `#pic("logos/pot.png", width: 40%)` and QR codes with `#pic("qr:https://...", width: 3cm)`. The theme owns the colors, so a section should not write one, and `smitten vet` warns when it does. The folders and files smitten knows are in [folders.md](guides/reference/folders.md); the functions an author calls are in [authoring.md](guides/reference/authoring.md).

## Installing smitten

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

To set up the rest of your computer, see the short [set-up guide](internal/manual/setup.md), also in `smitten man show setup`: VS Code, its `code` command and extensions, an AI agent, and LibreOffice for office files.

smitten logs each command it runs to a file on your computer, one file per day. `smitten man show logs` says where they are and how to turn that off.

## First steps

1. `smitten workspaces new <folder>` makes a workspace. Then `cd <folder>`: the rest runs from inside it.

2. `smitten docs new <doc> --as v1` starts a document.

3. Write it. Open your agent in that folder and say what you want, or edit `documents/<doc>/v1/manuscript.typ` yourself.

4. `smitten vet` checks the documents.

5. `smitten preview <doc>` makes a web page of the doc and prints its address, for a quick look at the words.

6. `smitten export <doc>` makes the finished files, in `exports/`.

7. `smitten open <doc>` opens it.

Each of these has more flags: see the reference below.

**To bring in an old Word, PowerPoint, HTML or PDF file, or a website,** open your agent in the workspace, tell it which file or address, and ask: "bring in this document". `smitten docs new <doc> --as v1 --source <file or web address>` pulls the text and pictures out into the version's `extracted/` folder. The document holds only a title until the text goes in: copy the files of `extracted/sections/` to `sections/`, and add a line such as `#include "sections/010-start.typ"` to `manuscript.typ` for each. The pictures are already in `assets/`. The agent does this for you, and compares the result with the original word for word, following the `intake` skill (`smitten skills show intake`). A Word or PowerPoint file comes in without its look: to keep that, save it as a PDF too and give your agent both.

## Words used here

- **Workspace:** the folder that holds your documents and the settings they share.
- **Version:** a folder holding one full state of a document, such as `v1`.
- **Round:** one pass of editing a version and checking the result. Saved in `iterations/`.
- **Review run:** one time the reviewers read a version. Saved in `reviews/`. It never changes the document.
- **Reviewer:** gives an opinion on a version.
- **Proofreader:** checks that a round lost or broke no words.
- **Iterator:** the voice your agent edits in.

Rounds and review runs are files, so you can stop and pick up later: tell your agent "continue".

## Reference

- [commands.md](guides/reference/commands.md): every command and flag, on one page.
- [skills.md](guides/reference/skills.md): each skill Claude follows, and the words that start it.
- [templates.md](guides/reference/templates.md): the Typst templates a doc can start from.
- [settings.md](guides/reference/settings.md): every setting, with the header and footer placeholders.
- [authoring.md](guides/reference/authoring.md): every function an author calls.
- [folders.md](guides/reference/folders.md): the folders and files smitten knows in a workspace, doc and version.
- [rules.md](guides/reference/rules.md): what vet checks.
- [themes.md](guides/reference/themes.md): the themes and the formats each makes.
- [roles.md](guides/reference/roles.md): what a reviewer, a proofreader and an iterator are.
- [reviewers.md](guides/reference/reviewers.md): who reads each example and guide, how large a model, and in what temper.
- [starters.md](guides/reference/starters.md): the built-in role starters, each a donor for `roles new --from`.

From the terminal, `smitten man` prints the whole manual and `smitten man list` names its topics.

What changed in each version is in [CHANGELOG.md](CHANGELOG.md). To work on smitten itself, see [Working on smitten](DEVELOPING.md).

## Getting Pandoc and Typst

Run `smitten install deps` for the official pages, search terms, commands per system and the version pairs.

smitten needs both programs on PATH. The lowest versions it accepts are Pandoc 3.14 and Typst 0.15.1 (`internal/defaults/tools.json`). Those are the only versions tried. Install Typst from its GitHub release or Homebrew, never from npm or pip.

On a Mac where Homebrew has no prebuilt package, it builds 19 formulae from source and may complain about old Xcode. Download the prebuilt binaries instead. These steps are for Apple Silicon (Apple menu, About This Mac: the chip is an Apple M1 or newer). They take the versions tried here.

1. Typst: https://github.com/typst/typst/releases/tag/v0.15.1, file `typst-aarch64-apple-darwin.tar.xz`.

2. Pandoc: https://github.com/jgm/pandoc/releases/tag/3.14, the file ending `-arm64-macOS.zip`.

3. Go to the folder they landed in: `cd ~/Downloads`.

4. Compare each file's SHA-256 with the digest GitHub shows: `shasum -a 256 <file>`. If they differ, do not install it: delete the file and download it again.

5. Install:

    ```
    mkdir -p ~/.local/bin
    tar -xJf typst-aarch64-apple-darwin.tar.xz
    cp typst-aarch64-apple-darwin/typst ~/.local/bin/
    unzip pandoc-*-arm64-macOS.zip
    cp pandoc-*/bin/pandoc ~/.local/bin/
    ```

6. Add `export PATH="$HOME/.local/bin:$PATH"` to your shell profile, and open a new terminal.

7. If macOS blocks the first run:

    ```
    xattr -d com.apple.quarantine ~/.local/bin/typst ~/.local/bin/pandoc
    ```

8. Check: `smitten --version`. It prints one line for smitten (its version, when it was built in UTC, and the system), then one for each program.

## License

MIT. See [LICENSE](LICENSE). The example `strunk-elements-of-style` is a chapter of William Strunk's own book, which is in the public domain in the United States. The example `clawd-and-smol-fry` and the eleven made from it, `fry-say-less-better-more`, `clawd-picture-book`, `clawd-second-barn-menu`, `clawd-fry-nail-salon-menu`, `clawd-fry-nail-salon-menu-2`, `clawd-fry-nail-styles`, `clawd-goat-certificate`, `clawd-fry-travel-checklist`, `clawd-fry-two-lists`, `smol-fry-business-cards` and `clawd-hopper-business-cards`, the picture in `art/` and the pictures of them in the slides (`guides/smitten-slides`), are not under the MIT license: they are © 2026 Joseph Gill, all rights reserved. See [its LICENSE](examples/documents/clawd-and-smol-fry/LICENSE).
