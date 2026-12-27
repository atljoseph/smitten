---
name: smitten-iterate
description: Change a document, from the person's request or from review findings, then check the result, in rounds. Use when the person says "fix this", "make it shorter", "change this", "fix what the readers found", "check that nothing was lost", "run another round", "up to 100 rounds", "continue" or "stop", and for the word check of an intake. To only look, use smitten-review.
---

# smitten-iterate

Loop in rounds: edit, run the word check, fix what it found, then again or stop. Review is the checking half of this loop, and it can be run by itself: `smitten skills show review` has its steps.

Come in where the person's words put you:

- **A change** ("make the safety section shorter"): Start, then rounds of Edit and Check, then a Quick read. Offer the whole panel at the end; do not run that unasked.
- **Fixing a review:** Start, then the findings that are `must` or accepted, as the intended change. When the person asked for rounds of review and fixes, run the review again after each round.
- **An intake's word check:** Start, then Check, then Edit what it found.
- **"Continue"** in a new chat: `iterations list --doc <doc>/<version>` and `reviews list --doc <doc>/<version> --open` name what is there. Say in one line which doc, which job and which round you pick up after, then go on. If the old file was temporary and is gone, say so and offer to start again from the current draft.

Use plain words: "round", "the word check", "the old file", "make the PDF".

## Start

1. **Read what is known:** `ABOUT.md`, `feedback/skill-iterate.json` and the entries `vet` lists, `smitten config <doc> <version> --json`, and the rounds so far: `iterations show <doc> <version> <file>` prints one.
2. **Stay in this version.** A round is not a version. Never make a new version because a round ran or a finding was fixed, and never merge manuscripts. Two exceptions: the person asks for a new draft, or the version is approved: the doc's `CHANGELOG.md` has an `approve` line for it. Even a one-word fix to an approved version goes in a new draft; a version not approved yet is edited in place. (`current` does not mean approved: it is the version a command uses when none is named, and a new doc has it from the start.) Then run `docs new <doc> --as <label> --from <version>`, following the doc's labels, and say "I made a new draft so the approved version stays as it was". `current` stays on the approved version until the new draft is approved, so name the draft in every command. It stamps `"date"` with today.
3. **Save the person's request** before you edit, word for word, as findings of the reader `human`, so it can be checked off later: `reviews save <doc> <version> --reviewer human --file <path>`. Every request goes in the same `human` run, with its time at the start of `issue`: read the file, add the new one, and save with `--run <run>`. Start a new run only after the whole panel has read. When strangers can see the workspace, such as a public repo, write the request in plain words and leave out anything private. If the request is unclear, such as "make it better", ask one plain question first. A standing wish goes in the doc's `TODO.md`. A request about the font or the text sizes is the `text` setting (`smitten themes fonts man`), not a change to the sections. Any other request about the look (colors, a logo, page size) belongs to the theme: save a note for the theme, and never change the text to imitate it (`smitten themes man`).
4. **Know the old file,** and make it now for an edit.
5. **Who edits.** `settings.iterator` in `config --json` names the iterator, the voice of every edit in this run. Read it with `smitten roles show <name>` (when it prints more than one, use the doc's own, else the workspace's), edit as its `who` says, and name it to the person in one line. The person's request comes first. When it is missing or `""`, edit without one.
6. **Say the number of rounds:** the person's, or else 2 (for an intake you may suggest 5). Do not save it. Say that if the chat closes, "continue" picks it up.

## Each round

1. **Edit.** Make the intended change in the first round, and fix findings in later ones. Edit only the text the request or a finding names. The manuscript is `manuscript.typ` and the files in `sections/`, numbered by tens in reading order (`010-cover.typ`, `020-contents.typ`); when a new section breaks that order, renumber the files and the includes.
2. **Check.** Run `vet <doc>`; an error blocks export, so fix it first. Run `export --out <temporary folder>`, then `compare <old file> <export>`. It lists each `lost` word with its page, what `moved`, and the `diffs`. Look up each lost word: fix a real loss, and name an intended change as one. `furniture` and `repeatedHeaders` are not losses.
3. **Run the proofreader:** `vet <doc> --json --proofread <kind>` gives its prompt in `proofreader`. The kind is `intake`, `update` or `edit`, the same as the old file's. Fill `{{oldFile}}` with the passages `compare` listed, not whole texts, and `{{context}}` with those passages, the round's intended changes and the header and footer text from `config --json`. Say by name which proofreader ran. If vet exits 2 for it, tell the person what it said (`smitten roles man`). After the first round, recheck only the sections just edited.
4. **Fix each `must`.** An intended change is not a finding. The rest goes to the person as a numbered list, each item ending with what you need.
5. **Print one line:** "Round 1: 4 differences, 3 fixed". After the first, say how long it took, the longest the run could take, and that the person can say "stop".
6. **Save the round** with `iterations save <doc> <version> --file <path>` (every key is in `smitten man show iterations`): what was intended, the old file, the findings, what changed, and whether it came back clean. Small requests in a row from the person are one round, not one each: save it when they are done, or before the panel reads. When it answers a review, `human` included, add `review` (the run) and `fixes`: for each change, `reviewers` (who asked), `request` (their words, quoted) and `done`. Then set `result` to `done` or `failed` on each of those findings, with `reviews save --run <run>`. A file either command refuses is fixed and saved again, never written around.

## Quick read

The person should never have to find what a reader would have found. Before they see a change, do this without being asked:

1. **Pick one or two of the doc's readers** that fit the change, `light` or `standard` ones; the `heavy` ones wait for a review. When the doc names none, pick from `smitten roles list --type reviewer` (`vet <doc> --json --reviewer <name>` gives the prompt), and offer to add them to the manuscript's `reviewers`.
2. **One agent each, side by side,** with its own prompt, the way `smitten skills show review` runs one, on the pages or sections that changed. It takes about a minute. Save what each one found with `reviews save`.
3. **Fix what is plainly wrong,** run `vet`, set `result` to `done` on it, and have a reader who had a `must` look once more. Then stop.
4. **Say the rest in a line each,** with your pick: a matter of taste is the person's call, and so is anything that goes against what they said. It has no `decision` until they give one. Name the readers who looked, and say they are AI.

## When to stop

Go on without waiting for an answer until one of these, and say which in these words:

- **"a round came back clean"**: nothing differs from the old file but the intended changes and the header and footer, and `lostPercent` is under the flag. When you are fixing a review, no `must` is left either.
- **"the same problem came back, so more rounds would not help"**: the same finding twice (reader, `where` and `quote`).
- **"the rounds were getting worse"**: the differences or the `must` findings rose two rounds in a row. Name the best round and offer to start over from the version this one came from, or for an intake from the source. Keep the old doc until the person says to drop it.
- **"you said stop"**: finish and save the round you are in.
- **"I used all the rounds you set"**: say what is left and offer the same number again.

Then add a line to the doc's `CHANGELOG.md`: `YYYY-MM-DD · <version> · iterate · <the rounds, the change, how it ended>`. For an intake, set `proven` in `intake.smit.json`: `clean` is true only if a round came back clean and every page had text. For a change, show the passage before and after. When it answered a review, bring its `report.md` up to date. Open the draft with `export --preview`, and say which doc and draft this is and one or two things to say next.

**When the person edits a file themselves:** give the full path of the section file, ask them not to edit while you work, and wait for "done". Then run one round with their edit as the intended change.
