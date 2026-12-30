# Working on smitten

Everything about working on smitten itself is here, for people and for Claude. `CLAUDE.md` points here and does not load it. `examples/CLAUDE.md` and `guides/CLAUDE.md` show what a workspace has: the block `smitten install agent claude <folder>` writes, and a few rules of its own. The rules in that block hold for every doc in this repo and are not repeated here.

## Layout

- `main.go`: calls `smitten.Main` in `cmd/smitten`, so `go install .` at the root installs `smitten`.
- `cmd/smitten/`, `internal/`, `starters/`, `testdata/`: the Go code, the themes (`internal/themes/`), the starters and the tests.
- `skills/`: the product's skills, one flat file each (`skills/export.md`). `skills/shared/rules.md` holds the rules they share and what "the old file" is; `skills show` prints it after the skill. The binary embeds them. `skills/README.md` is a note to developers, not a skill: `skills.All()` skips it. Nothing is symlinked into `.claude/`. `TestSkillLinks` in `cmd/smitten/pages_test.go` checks each skill and its links into `guides/reference/`.
- `art/`: the picture at the top of the README, and a PNG of it for GitHub's social preview. `profile.svg` there is Fry and the goat as a GitHub profile picture, with its PNG. `examples/covers/` holds page 1 of each example PDF, for the README and the examples page. `go generate` makes them, from the version `current` names, and moves the links to that version too. It reads the PDF in `exports/`, so export a doc after you change it.
- `guides/`: everything to read about smitten. It is a smitten workspace with two docs, `smitten-guide` and `smitten-slides`, right in it (`srcDir` is `.`). `README.md` and `internal/manual/setup.md` are the main sections of `smitten-guide`, written by `go generate`, never edited by hand. Change the text in `guides/smitten-guide/v1/sections/`, then run it; it makes the PDF too. A test fails when one of them is out of date. Write a link to a file of the repo with `#repo("<path>")[text]`.
- `guides/reference/`: the reference pages, written by `go generate`, never edited by hand. Run it after a command, flag, rule, theme, starter, setting, author lib function, placeholder, folder name or version changes. `settings.md`, `authoring.md` and `folders.md` come from tables beside the code (`internal/settings/keys.go`, `internal/assemble/libdoc.go`, `internal/folders/folders.go`); a test fails when a table lacks a key, function or name the code has.
- `examples/`: example docs for people to look at. They can change or move at any time. `examples/README.md` shows all of them, and `examples/index.html` is that README as a web page. It keeps its docs in `documents/` (`srcDir`). Its rules are in `examples/CLAUDE.md`.
- `workspaces/`: Joseph's private work and the source files he brought in, ignored by git on purpose. Never commit any of it, and never copy a file or any text from it into something git tracks: not `testdata/`, `examples/`, `guides/`, or a sample in Go code. Run with `--workspace workspaces/<name>`; no `--config` needed.
- `evals/`: checks Go cannot do, because a model has to do the reading and reasoning: the cold reads, and the test of how reviewers read. Not part of smitten. `evals/README.md` lists them.
- `cmd/gen/`: the Go program behind `go generate`. It is not part of smitten.
- `go generate`: makes every generated file: the pictures, the README, the set-up page, the PDF of the guide, `guides/reference/`, the examples page, and the smitten block in `examples/CLAUDE.md` and `guides/CLAUDE.md`.
- `./test.sh`: every test, then `go vet`. Go, Typst and Pandoc are all this repo uses: no Python or any other tool.

## How to work in this repo

- Look here first. A command: `guides/reference/commands.md` and its folder in `cmd/smitten/`. A rule: `guides/reference/rules.md` and `internal/rules/`. A setting: `guides/reference/settings.md` and `internal/settings/keys.go`. A skill: `skills/<name>.md`.
- Search the big files (`guides/reference/commands.md`, `cmd/smitten/main.go`), then read only the part you need. Never read them whole.
- Put a backup directly beside the repo folder, never inside it and nowhere else: `../smitten-backup-<date>`, with a word for what is in it when it is only a part (`../smitten-backup-<date>-workspaces`). Make one of `workspaces/` before you change many of its files, since git does not have them.
- One task per session. End with a short handoff note: what changed, what was tested, what `smitten version` says now, what is left.
- There is no decision log. What the tool does goes in the man text, which `go generate` turns into `guides/reference/`. Why code is odd goes in a comment beside it. A rule that must hold gets a test. An idea not built goes in `TODO.md`, which Git ignores.

## Working with Fry, and sometimes with Go

Fry is the person at the keyboard.

- Work by the book, *Fry Say Less Better More* (`examples/documents/fry-say-less-better-more/`): speak plainly, cut needless words, answer first, keep asking why, look it up before you ask, stay on mission, only work on what you can measure. "Bah!" means one was broken: answer again, better.
- The last message says what you did and what you need, in about five lines. Fry may not see anything written before it.
- An idea is not an order. Pick one way, give the reason, and show something small.
- Never take out Fry's content without a yes. No answer is a no.
- Show it early: export after every change. Fry watches the PDF in VS Code, so never `open` it.

## Who reads what

- This folder is the tool's source. A user's workspace is never this repo.
- A user's workspace is promised exactly one smitten artifact: the agent block in their CLAUDE.md. No command copies the skills or `guides/reference/` into a workspace; `install fonts` writes only font folders.
- The rest is on demand from the binary, the only detail a user or their agent is sure to reach: `smitten <thing> man`, `smitten skills list` and `smitten skills show <name>`.
- `guides/reference/` is for developers of this repo. Never build a user-facing flow that depends on someone reading it.

## Running Go

In the repo root:

```
export PATH="$HOME/.local/bin:$PATH" SMITTEN_REQUIRE_TOOLS=1
go run -tags dev . <command> ...
```

- `go run` ends with 1 whatever number smitten ended with. To check an exit code, build smitten and run that.

- An AI in Claude's sandbox: start Claude in the repo root, so it reads `.claude/settings.json`. That file lets the tests open a local port, and runs `go install` and `smitten open` outside the sandbox: give each as its own command, with nothing before it. Go also needs a build cache it can write: `export GOCACHE="$TMPDIR/gocache"`.
- Typst and Pandoc live in `~/.local/bin`. Without them, the tests that need them print a skip; `SMITTEN_REQUIRE_TOOLS=1` turns a skip into a failure. poppler is not installed. To see a PDF page, render it with Typst (`#image("x.pdf", page: N)`, compiled to PNG).
- A change is proven by a test that fails without it and passes with it. While working, test only the package you changed (`go test ./cmd/smitten/export`), without `-count=1`. Once, at the end of the task, run `./test.sh`: the full suite (`go test -count=1 ./...`) and `go vet ./...`. The only allowed skips are `TestMakeJPEG` and `TestMakeFixtures`.
- If only docs changed since the last full run (`guides/`, `examples/`, `CHANGELOG.md`, `TODO.md`), do not run it again. Run `go generate ./...`, `smitten vet` on the docs, and the tests that read them: `go test ./cmd/gen ./internal/manual ./internal/version` and `go test ./cmd/smitten -run 'Payload|StartHere|RepoClaudeMd'`.

## Rules

- No git. Joseph commits.
- Tests read only `testdata/`, never `examples/` or `workspaces/`. When a test needs a real file, copy one from `examples/`.
- Before you add to `internal/typsttemplates/` or `testdata/`, read the README.md in that folder. For `examples/`, read `examples/CLAUDE.md`. Templates are plain, with no brand. When Joseph asks for something made up, it is Smol Fry and goes in `examples/` or `testdata/`, never in a template.
- Never invent examples, content, or features. Use Joseph's own documents from `examples/`. Remove an invented fixture or rule when you find it.
- Raise the version with the change. Any change a user of `smitten` can see (a command, flag, format, setting, rule, theme, fix) gets a new number in `internal/version/VERSION`, one step per commit, in the same commit, and an entry at the top of `CHANGELOG.md` that says in plain words what changed for the user.
- **Rebuild the Go binary before you say done:** `go install .` in the repo root, after the last change to code, a skill, the agent text or the version. Joseph runs the installed `smitten`, not `go run` and not a copy in a temporary folder. `smitten version` must show the number in `internal/version/VERSION`.
- Before calling work staged or ready, giving a commit message, or pushing, compare `internal/version/VERSION` with `git show origin/main:internal/version/VERSION`. If the code changed for users and the number did not, raise it first, without being asked. Say the new number in the handoff.
- Every commit message starts with the version number: `0.0.11: Add free fonts and a text setting`. A commit that does not raise the number starts with the current one.
- Exports go only to the workspace's `exports/` folder (or `$TMPDIR` for a check). A PDF never goes into a doc's own folder, review runs included.
- The contents page is titled "Table of Contents". Section navigation links ("Top", "Table of Contents") live in the page header or footer, never at the end of a section.
- Color never carries meaning alone.
