# gen

Makes every generated file in this repo. It is for people who work on smitten, and is not part of smitten itself.

## When, from where and why

- **When:** only when a person, or an agent working for them, runs it. Nothing runs it for you: not `go build`, not `go install`, not `./test.sh`, not GitHub. Run it before a commit, after you change a command, a setting, a rule, a theme, a starter, the version number, the guide or an example.
- **From where:** the repo root. Type `go generate`. Go finds the one `go:generate` line in `main.go`, which runs `go run ./cmd/gen`.
- **Why:** these files repeat what the code, the guide and the examples already say. Written by hand, they would go out of date. They are kept in git because people read them on GitHub, and `setup.md` is built into smitten.

It takes no arguments and needs Typst and Pandoc.

## What it makes

In this order:

| File | Made from | Code |
| --- | --- | --- |
| `art/smitten.png`, the picture GitHub shows for a shared link | `art/smitten.svg` | `covers.go` |
| `art/profile.png`, a profile picture for GitHub | `art/profile.svg` | `covers.go` |
| `examples/covers/*.png`, page 1 of each example | the PDFs that `examples/README.md` shows | `covers.go` |
| `README.md` and `internal/manual/setup.md` | `guides/smitten-guide` | `guide.go` |
| the PDF of `smitten-guide`, in `guides/exports/` | `guides/smitten-guide` | `guide.go` |
| `guides/reference/*.md`, the reference pages | the code: commands, settings, rules, themes, starters | `reference.go` |
| `examples/index.html` | `examples/README.md` | `covers.go` |

Never edit these by hand. Change what they are made from, then run it again.

## Good to know

- It uses the version each doc marks as `current` in its `doc.smit.json`. It also moves the links in `examples/README.md` and in the guide to that version.
- The covers come from the PDFs in `exports/`. It exports a PDF that is missing, but not one that is out of date. After you change an example or the slides, export it first.
- `go test ./cmd/gen` fails when `README.md`, `setup.md` or a page in `guides/reference/` is out of date. Nothing checks the pictures or `examples/index.html`.
