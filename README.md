# docsmith

docsmith turns the documents you already have into finished, publishable files, and checks word for word that nothing got lost.

It works with an AI agent. The skills and the man pages are inside the program, and the agent loads one only when it needs it.

Each document is kept as Typst source. Typst makes the PDF, PNG and SVG. Pandoc makes the HTML, DOCX and PPTX, and reads old DOCX, PPTX and HTML files in.

## How a document is kept

A document is a folder of versions. A version holds:

- `manuscript.typ`, which starts with the title and includes each section with `#include "sections/<file>.typ"`.
- `sections/*.typ`, one Typst file per section.
- `manuscript.smith.json`, the settings for this version: title, theme, reviewers, proofreaders, page header and footer, colors, links and formats.
- `assets/`, with `assets.smith.json` for the alt text and caption of each image.

Authors write pictures with `#pic("logos/pot.png", width: 40%)` and QR codes with `#pic("qr:https://...", width: 3cm)`. The theme owns the colors, so a section never writes one. What a version holds in full is in [folders.md](docs/folders.md); the functions an author calls are in [authoring.md](docs/authoring.md).

## Installing docsmith

Building needs Go 1.24.1 or newer, the `go` line in `go.mod`. Get it from https://go.dev/dl/ and check it with `go version`. Running needs Pandoc and Typst too: see "Getting Pandoc and Typst" below.

docsmith is not on your PATH until you build it once. Run this in a terminal:

```
go install .
```

Then run `docsmith install deps` to check Pandoc and Typst and see how to get them. Run `docsmith install agent claude <dir>` to add docsmith's rules to `<dir>/CLAUDE.md`; the skills themselves stay inside the binary and `docsmith skills show <name>` prints them on demand. Without a system it lists the systems you can name. A reinstall asks `Overwrite? [y/N]` before it replaces the block; `--yes` skips the question.

The themes are bundled in the binary, so nothing else is needed. `DOCSMITH_HOME` is optional: set it only to use your own themes folder.

Run `go install` again after the Go code changes. The binary does not update itself.

The skills are in `skills/`, one flat file each (`skills/export.md`, `skills/review.md`). The binary embeds them; `docsmith skills list` and `docsmith skills show <name>` read them from there. Nothing is symlinked into `.claude/`.

docsmith finds the workspace by walking up from the current folder to the first `work.smith.json`. Run it from inside a workspace, or pass `--workspace`.

docsmith logs each command it runs to a file on your computer, one file per day. `docsmith man show logs` says where they are and how to turn that off.

## First steps

- `docsmith workspaces new <folder>` makes a workspace.
- `docsmith docs new <doc> --as v1` starts a document.
- `docsmith vet` checks the documents.
- `docsmith preview <doc>` shows the doc as a web page.
- `docsmith export <doc>` makes the finished files.

Each of these has more flags: see the reference below.

**To bring in an old Word, PowerPoint, HTML or PDF file,** ask your agent: "bring in this document". `docsmith docs new <doc> --as v1 --source <file>` pulls the text and pictures out into the version's `extracted/` folder. The agent then writes the sections from them and compares the result with the original word for word, following the `intake` skill (`docsmith skills show intake`).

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

These pages are generated from the code (`docsmith gendocs`), so they are current whenever `gendocs --check` passes. The README does not repeat them.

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

From the terminal, `docsmith man` prints the whole manual and `docsmith man list` names its topics.

The rules for working on docsmith itself are in [CLAUDE-DEV.md](CLAUDE-DEV.md).

## Getting Pandoc and Typst

Run `docsmith install deps` for the official pages, search terms, commands per system and the version pairs.

docsmith needs both programs on PATH. The lowest versions it accepts are Pandoc 3.14 and Typst 0.15.1 (`internal/defaults/tools.json`). Those are the only versions tried. Install Typst from its GitHub release or Homebrew, never from npm or pip.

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
7. Check: `docsmith --version`. It prints one line for docsmith (its version, when it was built in UTC, and the system), then one for each program.

Without the programs, the tests that need them print a skip. `DOCSMITH_REQUIRE_TOOLS=1` turns a skip into a failure.

## License

MIT. See [LICENSE](LICENSE). Two of the Typst templates came from elsewhere and carry their own license (MIT-0) at the top of the file. The example `elements-of-style` is a chapter of William Strunk's own book, which is in the public domain in the United States.
