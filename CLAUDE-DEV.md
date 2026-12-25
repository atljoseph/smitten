# smitten development

The development side of the smitten repo. CLAUDE.md points here and imports this file (@CLAUDE-DEV.md), so every session sees it. The block in CLAUDE.md between the smitten markers is the sample `smitten install agent claude <folder>` writes; this file is what the repo adds on top.

## Layout

- `main.go`: the thin root `main`; it calls `smitten.Main` in `cmd/smitten`, so `go install .` at the root installs `smitten`.
- `cmd/smitten/`, `internal/`, `starters/`, `testdata/`: the Go code, the themes (`internal/themes/`: `smit-default`, `smit-booklet`, `smit-brochure`, `smit-card`, `smit-program` and `smit-slides`), the starters and the tests.
- `skills/`: the product's skills (approve, export, feedback, intake, intake-pdf, iterate, preview, review), one flat file each: `skills/export.md`, `skills/review.md`. `skills/shared/rules.md` holds the rules they share and what "the old file" is, once; `skills show` prints it after the skill. The binary embeds them and `smitten skills list` and `show` read them from here; nothing copies them into a workspace. `skills/README.md` is the folder's note to developers — part of the product story, not a skill: the embed carries it, `skills.All()` skips it. `smitten install agent claude <folder>` writes `<folder>/CLAUDE.md`. `TestSkillLinks` in `cmd/smitten/docs_test.go` checks each skill and its links into `docs/`.
- `art/`: the picture at the top of the README, and the same one as a PNG for GitHub's social preview.
- `docs/`: the reference pages, generated with `go run -tags dev . gendocs --out docs` (run in the repo root). Never edit them by hand. Regenerate after a command, flag, rule, theme, starter, setting, author lib function, placeholder or folder name changes. `settings.md`, `authoring.md` and `folders.md` are built from tables kept beside the code (`internal/settings/keys.go`, `internal/assemble/libdoc.go`, `internal/layout/layout.go`), and a test fails when the code has a key, function or name the table lacks.
- `examples/`: example docs for people to look at. They can change or move at any time, so no test reads them. Every workspace keeps its docs in `documents/` (`srcDir`).
- `workspaces/`: Joseph's own workspaces and the source files he brought in. The whole folder is gitignored; never commit any of it. Run with `--workspace workspaces/<name>`; smitten reads the workspace's own `work.smit.json`, no `--config` needed.
- `scripts/test-all.sh`: the full test run (see "Running Go").

## How to work in this repo

- Look here first. A command: `docs/commands.md` and its folder in `cmd/smitten/`. A rule: `docs/rules.md` and `internal/rules/`. A setting: `docs/settings.md` and `internal/settings/keys.go`. A skill: `skills/<name>.md`.
- Search the big files (`docs/commands.md`, `cmd/smitten/main.go`), then read only the part you need. Never read them whole.
- One task per session. End with a short handoff note: what changed, what was tested, what is left.
- There is no decision log. What the tool does goes in the man text, which gendocs turns into `docs/`. Why code is odd goes in a comment beside it. A rule that must hold gets a test. An idea not built goes in `TODO.md`, which Git ignores.

## Who reads what

- This folder is the tool's source. It ships into someone else's workspace; a workspace is never this repo.
- An end user's workspace is promised exactly one smitten artifact: the agent block in their CLAUDE.md, written by `smitten install agent`. Detail for their agent is on demand from the binary: `smitten <thing> man`.
- The generated `docs/` folder is the dev-side reference of this repo. Never assume an end user, or an agent working in a user's workspace, looks at it, and never build a user-facing flow that depends on someone reading it.
- The man pages are the only detail surface an end user is guaranteed to reach, because they ship inside the binary.
- Nothing copies the skills folder or the generated `docs/` into a workspace, with any command: the skills are discovered through the CLI (`smitten skills list`, `smitten skills show <name>`, `smitten <thing> man`), which the agent block points at. The one artifact `install agent` writes is the agent block, and `install fonts` writes only font folders; the generated pages are written only by `smitten gendocs`, into this repo's `docs/`.

## Running Go

`go.mod` and `go.sum` sit at the repo root, like any Go repo. The sandbox cannot read any file named `go.sum`, so Go commands run outside the sandbox:

```
# in the repo root
export PATH="$HOME/.local/bin:$PATH" SMITTEN_REQUIRE_TOOLS=1
go run -tags dev . <command> ...
```

- Typst and Pandoc live in `~/.local/bin`. poppler is not installed. To see a PDF page, render it with Typst (`#image("x.pdf", page: N)`, compiled to PNG).
- A change is proven by a test that fails without it and passes with it. While working, test only the package you changed (`go test ./cmd/smitten/export`), without `-count=1`. Once, at the end of the task, run `scripts/test-all.sh`: the full suite (`go test -count=1 ./...`) and `go vet ./...`, printing only failures, unexpected skips and a total. The only allowed skips are `TestMakeJPEG` and `TestMakeFixtures`.

## Rules

- `workspaces/` is Joseph's private work and is ignored by git on purpose. Never copy a file or any text from it into something git tracks: not `testdata/`, `examples/`, `docs/`, or a sample in Go code.
- Tests read only `testdata/`, never `examples/` or `workspaces/`. When a test needs a real file, copy one from `examples/`.
- Before you add to `internal/typsttemplates/`, `examples/` or `testdata/`, read the README.md in that folder. Templates are plain, with no brand. When Joseph asks for something made up, it is Smol Fry and goes in `examples/` or `testdata/`, never in a template.
- Never invent examples, content, or features. Use Joseph's own documents from `examples/`, never from `workspaces/`. Remove an invented fixture or rule when you find it.
- No git. Joseph commits.
- Raise the version with the change. Any change a user of `smitten` can see (a command, flag, format, setting, rule, theme, fix) gets a new number in `internal/version/VERSION`, one step per commit, in the same commit, and an entry at the top of `CHANGELOG.md` that says in plain words what changed for the user; then regenerate `docs/`, which prints the number on every page.
- Before calling work staged or ready, giving a commit message, or pushing, compare `internal/version/VERSION` with `git show origin/main:internal/version/VERSION`. If the code changed for users and the number did not, raise it first, without being asked. Say the new number in the handoff.
- Every commit message starts with the version number in `internal/version/VERSION`: `0.0.11: Add free fonts and a text setting`. A commit that does not raise the number starts with the current one.
- Exports go only to the workspace's `exports/` folder (or `$TMPDIR` for a check). A PDF never goes into a doc's own folder, review runs included.
- The contents page is titled "Table of Contents".
- Headings and body text are never colored. Color never carries meaning alone. A section never writes a color literal; the theme and `colors` in `manuscript.smit.json` own them.
- Section navigation links ("Top", "Table of Contents") live in the page footer or header, never at the end of a section.
- Author files are Typst. They never call `image(`, `read(`, `json(` or `plugin(` (or the other data readers), and never `#import`. Pictures go through `#pic`, and a QR code is `#pic("qr:URL")` or `#qr(url)`. vet reports a breach as `unsafe-code`.
- In Typst markup a `;` right after `#call(...)[...]` is swallowed. Write `\;`. vet reports it as `typst-swallowed-semicolon`.