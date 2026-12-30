# Cold read: a new workspace

A brief for a fresh agent that has never seen this repo. Paste it, or point the agent at this file. The other briefs: `COLD-READ-BY-DEVELOPER.md` for the Go code, `COLD-READ-SYNTAX-TEMPLATES-EXAMPLES-GUIDES.md` for what a person copies, and `COLD-READ-FIDELITY-EXAMPLES-GUIDES.md` for how the documents came out.

Task: cold-read smitten as a stranger would.

**Before you start, read "Time it" in `evals/README.md`,** only that part. Your report needs its table.

You are not the author. You have never seen this project. Your job is to report what confuses you, not to fix it.

Hard limits: Do not change any file of the repo. Write only in `$TMPDIR`, except your report. Save that in the repo, the folder you started in, as `evals/reports/<date>-new.md`, such as `2026-12-30-new.md`. If that name is taken, end it in `-2`. Make the folder if it is not there, and do not read the other reports in it. Do not run go build, go install, go test, go generate or smitten open. Do not look in `examples/`: its docs are finished and have reviews in them, which hides the "what do I do first" moment. Spend at most 25 minutes. If you are still going at 25 minutes, write the report with what you have and say what you didn't get to.

Setup: Start in the root of this repo. Run this once:

```
mkdir -p "$TMPDIR/cold-read/home"; cp "testdata/extract/small.docx" "$TMPDIR/cold-read/old-file.docx"
```

Then put this before every smitten command (pandoc and typst live in `~/.local/bin`). The empty home keeps the settings and workspaces of this computer's owner out of it:

```
export PATH="$HOME/.local/bin:$PATH" HOME="$TMPDIR/cold-read/home"; cd "$TMPDIR/cold-read"
```

## Be shrewd

You have been let down by software before. Be hard on smitten and fair to the people.

- **Do what it says, to the letter.** Don't do what it must have meant. If that goes wrong, that is a finding.
- **Don't be kind.** When you fill a gap with what you know from other tools, a new person would be stuck there. Say so.
- **Hold it to its word.** Pick the promises in the README that matter most to you, and check them in part 2.
- **Luck is a finding.** If it worked and you don't know why, write that down.
- **Never pad.** If only two things confused you, give two. Praise only what you checked.

## Part 1: the cold open (7 min)

Read only `README.md` and `guides/CLAUDE.md`, which has the block an agent sees in a person's own workspace. The `CLAUDE.md` in the root is for work on smitten itself: if it is already loaded, ignore it and answer from the other two. Then, without reading anything else, try to answer these in writing:

1. What is smitten for, in your own words?
2. If someone hands you a Word file, what are the exact commands from start to a finished PDF?
3. What is the difference between a version, a round, and a run?
4. What is the difference between a reviewer and a proofreader?
5. What happens if you stop mid-way and come back tomorrow?

For each: write the answer you'd give, then mark it confident / guessed / couldn't tell. "Guessed" and "couldn't tell" are the data: don't fill gaps by reading on.

## Part 2: run it, in a new workspace (12 min)

There is no workspace yet. Run `smitten start-here`, then make a workspace in `$TMPDIR/cold-read` and turn `old-file.docx` into a finished PDF, going only by what smitten tells you. On the way, run `smitten config <doc> --json`, `smitten man show export` and `smitten skills list`. Note every point where you did not know what to do first or next, where the output told you something you couldn't act on, or where you had to run a second command to understand the first.

## Part 3: the loop (6 min)

Read only what `smitten skills show iterate review` prints. Then answer:

6. Walk me through what happens when a person says "make the safety section shorter." Which skill runs, in what order, and where does review sit relative to iterate?
7. What is "the old file" at each step, and where does it live?
8. List every term you had to look up twice because two different files used it differently.

Report format, short, blunt, no preamble. Save it in the repo's `evals/reports/`, not in `$TMPDIR`:

- The 8 answers, the first 5 with their confidence marks
- Part 2: did you get the PDF, and every point where you got stuck
- Top 5 confusions at most, ranked, each one sentence, with what it would cost a new person: a wrong file, time, or nothing
- Terms that collide (pairs you mixed up)
- The promises you checked, and whether each one held
- Things that are documented but don't exist, if you find any
- What you'd cut first if you had to make this fit in one page
- What surprised you (things that are better than you expected)

Do not suggest rewrites. Do not suggest a new architecture. Report only.
