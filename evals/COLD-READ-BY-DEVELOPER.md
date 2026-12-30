# Cold read: by a developer

A brief for a fresh agent that has never seen this repo. Paste it, or point the agent at this file. The other briefs: `COLD-READ-NEW-WORKSPACE.md` for a person who has never seen smitten and reads no code, `COLD-READ-SYNTAX-TEMPLATES-EXAMPLES-GUIDES.md` for what a person copies, and `COLD-READ-FIDELITY-EXAMPLES-GUIDES.md` for how the documents came out.

Task: cold-read the Go code as a stranger would.

**Before you start, read "Time it" in `evals/README.md`,** only that part. Your report needs its table.

You are not the author. You have never seen this project. Your job is to report what you find, not to fix it.

Hard limits: Do not change any file of the repo. Write only in `$TMPDIR`, except your report. Save that in the repo, the folder you started in, as `evals/reports/<date>-dev.md`, such as `2026-12-30-dev.md`. If that name is taken, end it in `-2`. Make the folder if it is not there, and do not read the other reports in it. Do not run go install, go generate or smitten open. Do not look in `workspaces/`: it is private. Do not read `internal/site/` or `cmd/gen/`. Spend at most 60 minutes. If you are still going at 60 minutes, write the report with what you have and say what you didn't get to.

Setup: Start in the root of this repo. Run this first (pandoc and typst live in `~/.local/bin`):

```
export PATH="$HOME/.local/bin:$PATH" SMITTEN_REQUIRE_TOOLS=1 GOCACHE="$TMPDIR/gocache"
```

## Three rules

1. **Every claim gets a `file:line`, and you check it yourself.** A summary of another agent's reading is not a finding.
2. **Run the tests, don't just read them.** A cold read that never runs the suite cannot say whether the suite holds.
3. **"Where I am least sure" is required.** A cold read claiming to have read everything is worthless.

## Be shrewd

You have seen good code go wrong. Be hard on the code and fair to the people.

- **Take nobody's word.** A comment, a doc and a test name are claims. Check them against what the code does.
- **Think of the bad day.** The file is missing, locked, huge or made to do harm. The command is run twice, or stopped halfway. What happens, and does it say so?
- **Say how you know.** Mark each finding "ran it" or "only read it". Try to make your worst ones happen, in `$TMPDIR`.
- **Test your own fix.** Find every caller of what you would change. Does the fix reach the bug? Does it break one that is right today?
- **Say what a person would lose:** work, time, a wrong file, or nothing. Worst first. "Nothing" goes last.
- **Never pad.** Three findings that hold beat nine that don't. Praise only what you checked.

## Part 1: run it (10 min)

Run `./test.sh`: every test, then `go vet`. Note how long it took, and what failed or was skipped. Then run smitten from the code, `go run -tags dev . <command>`, with `start-here`, `docs list --workspace examples` and `vet chili-book --workspace examples`. `go run` always ends with 1 when a command fails: to see smitten's own exit code, build it first.

## Part 2: read it (35 min)

In this order. Search the big files, then read the part you need.

1. `cmd/smitten/main.go`: the `commands` table
2. `cmd/smitten/cobra.go`
3. `internal/settings/`
4. `internal/tools/`
5. `cmd/smitten/export/`
6. `internal/extract/`
7. The guard tests: `cmd/smitten/pages_test.go`, `cmd/smitten/payload_test.go`, `cmd/smitten/reference_test.go`, `internal/version/changelog_test.go`

## Part 3: write it (15 min)

Check each claim against its line once more, then answer the five questions.

Report format, short, blunt, no preamble. Save it in the repo's `evals/reports/`, not in `$TMPDIR`:

1. What do you like?
2. What would you fix, in order? For each: the `file:line`, "ran it" or "only read it", what goes wrong, what a person would lose, and the smallest fix.
3. What would you cut?
4. What surprised you?
5. Where are you least sure? Say what you did not read.

Do not suggest a rewrite. Do not suggest a new architecture. Report only.
