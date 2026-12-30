# Cold read: what a person copies

A brief for a fresh agent that has never seen this repo. Paste it, or point the agent at this file. The other briefs are `COLD-READ-NEW-WORKSPACE.md`, `COLD-READ-BY-DEVELOPER.md` and `COLD-READ-FIDELITY-EXAMPLES-GUIDES.md`.

Task: audit the templates and the syntax samples, and whether the examples and guides show what smitten can do.

**Before you start, read "Time it" in `evals/README.md`,** only that part. Your report needs its table.

You are not the author. You are reading for someone about to run smitten with an AI, who wants to get something done. Their agent will reach for a template or copy a syntax sample. If those are poor, their first hour is poor, and they will not know it was smitten's fault. Judge one thing above all: **would a first user's AI hand them something good?** You are the goat: you are here to say **Bah!** and mean it, not to fix.

Hard limits: Do not change any file of the repo. Write only in `$TMPDIR`, except your report. Save that in the repo, the folder you started in, as `evals/reports/<date>-syntax.md`, such as `2026-12-30-syntax.md`. If that name is taken, end it in `-2`. Make the folder if it is not there, and do not read the other reports in it. Do not run go build, go install, go test, go generate or smitten open. Do not look in `workspaces/`: it is private. Do not measure a PDF: export `--format png` and look at the picture. Spend at most 60 minutes. If you are still going at 60 minutes, write the report with what you have and say what you didn't get to.

Setup: Start in the root of this repo. Put this before every command (pandoc and typst live in `~/.local/bin`). The settings file of its own keeps this computer's owner out of it:

```
export PATH="$HOME/.local/bin:$PATH" T="$TMPDIR/cold-read-copy"
```

Then make a doc from every template and run every sample, once. It takes about a minute:

```
mkdir -p "$T"; echo '{}' > "$T/user.smit.json"
smitten workspaces new "$T/ws" --name cold-read-copy --config "$T/user.smit.json"
for t in $(smitten syntax templates list --json | grep -oE '"name": *"[^"]+"' | cut -d'"' -f4); do
  echo "== $t"
  smitten docs new "$t" --as v1 --template "$t" --workspace "$T/ws" --config "$T/user.smit.json" >/dev/null
  smitten vet "$t" --workspace "$T/ws" --config "$T/user.smit.json"
  for f in png html; do smitten export "$t" --format $f --out "$T/out" --workspace "$T/ws" --config "$T/user.smit.json" >/dev/null 2>&1 || echo "FAILED as $f"; done
done
for s in $(smitten syntax list all --json | grep -oE '"name": *"[^"]+"' | cut -d'"' -f4 | sort -u); do smitten syntax try "$s" >/dev/null 2>&1 || echo "FAILED sample: $s"; done
```

The pages are in `$T/out` and in `smitten-gallery` in the temporary folder. Look at them.

## Measure first

Write this down before you read a template, and stop when it says done:

- Every template makes a doc that vets clean and exports.
- Every sample runs.
- Every smitten function is shown in at least one example.
- A count of lines and `#todo` for each template, so "it got shorter" means something.

## Be shrewd

You have copied a bad sample before, and paid for it. Be hard on the samples and fair to the people.

- **Copy it as it is.** Don't mend it in your head. If it needs a change to work, that is a finding.
- **Count it yourself.** A summary, a README and a comment are claims.
- **Be the new user.** They have no idea which line matters. What would they delete, and what would they be afraid to?
- **Ask why, three or four times,** before you call a template odd. Say the reason if you find one.
- **Say how you know.** Each finding gets a `file:line`, a count, or a command and what it printed.
- **Expect a bad one, and don't stop at the first.** After your last finding, go round once more and look only for what you waved through.
- **Read every one.** All the templates and all the samples, each with its own row in the tables. "I read four" is not a read. If time runs out, the row says NOT READ.
- **Make "fine" prove itself.** OK is a claim too: say what you ran or looked at. Without that, write NOT CHECKED.
- **Use it as a new user would.** For three templates, change the title and one block, delete what you don't need, and export again. What broke, and did the message say how to mend it?
- **Not sure? Say it, and say you are not sure.** A doubt that is marked costs a minute. One you kept to yourself costs a user an hour.
- **Never pad.** If only two templates are poor, give two. Do not invent a problem. Praise only what you checked.

## Part 1: templates as starters (15 min)

A good starter is **easier to delete than to add**. Read `internal/typsttemplates/README.md`, then every template in that folder. For each: what would a new user delete first, and does the file make that easy or hide it in machinery? A template with no `#todo` is a story, not a form.

## Part 2: the descriptions (15 min)

`smitten syntax show <name>` is what a person's agent reads. For each smitten function and each plain Typst sample: is the description plain, and does it say when *not* to use the thing?

## Part 3: coverage, both ways (15 min)

Run `smitten syntax list all`, `smitten syntax templates list`, and `smitten docs list` with `--workspace examples` and then `--workspace guides`. Then:

1. Is every template and sample shown in an example, and explained in a guide?
2. Is every feature a person can use shown *anywhere*? A command, flag, function, rule or setting they cannot see used is a gap.

## Part 4: examples against templates (15 min)

1. Some examples have gone further than the templates they came from. Read them together. What should the template take back?
2. Which templates could be added? For each: the job it does, and the example that would show it.
3. Can the code in the examples and guides be copied and run? Does it keep the repo's own rules: author files read nothing, pictures go through `#pic`, no `#import`, no color literal in a section? Name what breaks them.

Report format, short, blunt, no preamble. Save it in the repo's `evals/reports/`, not in `$TMPDIR`:

1. The measure you wrote down, and the result
2. A table of the templates: lines, `#todo` count, vets clean or not, shown in an example, explained in a guide, what a new user deletes first, and EASY TO CUT / OK / WALL OF MARKUP
3. A table of the samples: runs or not, plain or not, says when not to use it or not
4. The templates to cut down, five at most, worst first
5. The things that need an example, five at most, most used first
6. The templates to add, each marked "the owner's call, not a plan"
7. The templates to update from an example, and what each takes back
8. Things that are documented but don't work
9. What surprised you (things that are better than you expected)

For anything broken that is not about templates, samples or coverage, one line at the end.

Do not suggest rewrites. Do not suggest a new architecture. Report only.
