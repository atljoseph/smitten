# Cold read: bring in an old file

A brief for a fresh agent that has never seen this repo. Paste it, or point the agent at this file. The other briefs are listed in `evals/README.md`.

Task: bring four old files into smitten, going only by what smitten tells you, and say what got lost or changed on the way.

**Before you start, read "Time it" in `evals/README.md`,** only that part. Your report needs its table.

You are not the author. You have a pile of old files and a boss who will check the new ones against them. The old file is the truth. Your job is to report what went missing, not to fix smitten.

Hard limits: Do not change any file of the repo. Write only in `$TMPDIR`, except your report. Save that in the repo, the folder you started in, as `evals/reports/<date>-import.md`, such as `2026-12-30-import.md`. If that name is taken, end it in `-2`. Make the folder if it is not there, and do not read the other reports in it. Do not run go build, go install, go test, go generate or smitten open. Do not look in `workspaces/`: it is private. Do not read the Go code. Spend at most 60 minutes. If you are still going at 60 minutes, write the report with what you have and say what you didn't get to.

## The files

Start in the root of this repo. Run this once:

```
mkdir -p "$TMPDIR/cold-import/home"
cp testdata/extract/small.docx "$TMPDIR/cold-import/old-word.docx"
cp testdata/extract/small.pptx "$TMPDIR/cold-import/old-slides.pptx"
cp testdata/extract/small.html "$TMPDIR/cold-import/old-page.html"
cp testdata/extract/hostile.pdf "$TMPDIR/cold-import/old-pdf.pdf"
```

These are small on purpose. The person may give you others to use in their place, or as well: a longer file, or the address of a web page. Any file will do if it is not private. Say in the report which ones you used.

Then put this before every smitten command (pandoc and typst live in `~/.local/bin`). The empty home keeps the settings of this computer's owner out of it:

```
export PATH="$HOME/.local/bin:$PATH" HOME="$TMPDIR/cold-import/home"; cd "$TMPDIR/cold-import"
```

## Part 1: count first (10 min)

Before smitten touches a file, open it yourself and write down what is in it: headings, paragraphs, lists, tables with their rows, pictures, links and where they go, and the first and last words. Look for words a person would not see on the page too. This is your answer key. Do not change it later to fit what came out.

## Part 2: bring them in (30 min)

Run `smitten start-here`, make a workspace in `$TMPDIR/cold-import`, and turn each file into a finished PDF. Do what smitten says, to the letter, through its last step. Note each point where you did not know what to do next, and each place where one kind of file needed something the others did not.

## Part 3: hold it up to the old file (15 min)

For each file, run `smitten compare <old file> <new pdf>`. Then export it with `--format png` and look at every page beside your answer key. `compare` counts words and ignores their order, so it cannot see a lost picture, a dead link or a table that fell apart. You can.

- **Lost:** in the old file, not in the new one.
- **Changed:** a word, a number, a link or the order.
- **Added:** in the new one, never in the old.
- **Did smitten tell you?** For each of these, say whether it warned you. A loss nobody is told about is the worst thing you can find.

Report format, short, blunt, no preamble. Save it in the repo's `evals/reports/`, not in `$TMPDIR`:

1. A table, one row for each file: what `compare` said, then headings, lists, tables, pictures and links as "old / new", and SAFE TO SEND / CHECK IT / DO NOT SEND
2. What was lost, changed or added, worst first: the file, the place, the old words and the new, and whether smitten warned you
3. Where you got stuck, and what you did about it
4. What worked better than you expected
5. What you did not check

Say whether you did it or smitten did: if you dropped a line while cutting the sections, that is a finding about the instructions, not about the import.

Do not suggest rewrites. Do not suggest a new architecture. Report only.
