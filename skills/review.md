---
name: smitten-review
description: Check a document without changing it: AI readers look at it and their findings are saved. Use when the person says "check this", "review it", "what do you think of it", "have the readers look at it", "what would a parent think", "run the panel" or "continue" on a review. To fix, use smitten-iterate.
---

# smitten-review

The readers read, and you save what they found and report it. This is the checking half of the iterate loop, and it can be run by itself. It changes no document text: fixes are made with `smitten skills show iterate`.

Use plain words: "the readers", "a finding", "must fix", "should fix", "nice to have". The readers are AI, not real people or professionals; say so.

## Before the readers

1. **Read what is known:** `ABOUT.md`, any `TODO.md` of the doc and version, and `feedback/skill-review.json`. `reviews list --doc <doc>/<version> --open` names the runs still open and `reviews show <doc> <version> <run>` prints one. Say in one line what is still open. On "continue", pick up the newest open run. Read the `reject` decisions in this version and the one before: a rejected finding that is the same is not asked again.
2. **Run `vet <doc> --json`.** An error stops the review: say what it is and offer to fix it with iterate. It lists each reader with its `prompt`, `weight`, `disposition` (`weightFrom` and `dispositionFrom` are who set them) and `contextHash`, or a `skipped` reason; tell the person who was skipped. `noReviewers` says why the list is empty. Which readers run, the first that fits:
   - the person named some: only those
   - else the configured ones, the manuscript's `reviewers`: all of them, which is what `vet` lists
   - else, with none configured, the default set: `smit-reviewer-fact-checker`, `smit-reviewer-first-timer`, `smit-reviewer-layout-checker`. Say that you used it.

   When the person wants a gentler or a tougher review, add `--disposition easy`, `hard` or `roast`: every reader in that run reads that way. To keep it, put `disposition` in the reader's file. `reviewerDispositionDefault`, in the settings of the version, the doc, the workspace or the person's own `user.smit.json`, reaches only a reader that sets none, and every built-in sets its own. What each one does: `smitten roles man`.

   `vet <doc> --json --reviewer <name>` gives the prompt of a reader `vet` did not list. If it lists none, or none that would say no, also offer the ones that fit who the document is for (`smitten roles list --type reviewer`), and put those the person accepts in the manuscript's `reviewers`. Never report a review no reader ran. When the person wants a reader of their own and a built-in is close, do not copy it: write a role file that inherits from it with `extends` and holds only what is different, and show it filled in with `smitten roles show <name>`. How a reader is made and chosen: `smitten roles man`.
3. **Say the size of the run:** each reader in a phrase, with its weight in plain words (`smitten roles weights` maps each to a model), and its disposition when it is not `fair`. Put `*` before either one when it is a default: its `From` is not `reviewer` or `command`. Offer to add or drop one. Say that if the chat closes, "continue" picks it up.

## Read

1. **One agent per reader,** side by side where you can, each with its own `prompt` at its own `weight`. Fill `{{context}}` with the `context` from `vet`. For `{{export:pdf}}`, export the PDF and put in the text `extract` gives; for `{{export:png}}`, export png and give the path of every page picture. For a long doc, also export with `--per-image 4`, give those paths too, and tell it: scan the fours first, about a quarter as many pictures to open, then open the single page before you call anything wrong, because small text blurs on the fours. `smit-reviewer-layout-checker` opens every single page all the same, since that is its job. Make them all before the agent starts: it only looks, and never renders, converts or builds anything. A page it could not open is a failed read: export again and run that reader once more. Delete those folders at the end. A composite reader is one agent wearing every hat, never one agent per member; keep the `hat` on each of its findings.
2. Each agent returns only a JSON list of findings (`where`, `quote`, `issue`, `fix`, `severity`). A reply that is not valid JSON is run once more, then reported as a failed read, never as no findings.
3. **Save each reader's findings:** `reviews save <doc> <version> --reviewer <reader> --file <path> --json` (every key is in `smitten man show reviews`; `manuscriptHash` is the `contextHash` from `vet`). The first save has no `--run`; read `run` from its output and pass `--run <run>` for every other reader and every later edit. A reader who looks again after a fix is added to its own file in that run: read the file, add the new findings, set `manuscriptHash` to the text it read now, and save the whole list. The save replaces the file. Never make up a run name. A file the command refuses is fixed and saved again, never written around. A reader with no findings is saved too, with an empty list and `"summary": "no issues found"`.
4. **`human` is the person.** No agent runs for it: their own words are its findings, word for word, with the severity they give, else `must`. If the manuscript names `human` and they gave no words, save an empty list with `"summary": "the author gave no words this run"`.
5. **When every reader returns nothing,** read once more, with a sentence added to each prompt: an empty list is a verdict, not a default, so reread what you skimmed. Say you did. Only then is the review clean. Skip this for a reader that is `easy` or `roast`: an empty list is a good answer there.

## Ask

1. **List the findings** numbered, most severe first, one or two plain sentences each, with the section, a few quoted words and what you need. Findings that ask for the same thing are one item naming every reader. Passages marked "not checked against the official text" are one item. Say which ones conflict with `ABOUT.md` or another reader.
2. **Save the answers** as `decision` on each finding, and read them back in one line. "Do 1" is `accept`. "Skip 2" is `reject`: not asked again, and a skipped `must` no longer stops approval ("bring back 2" undoes it). "Not now on 4" is `later`: it comes back in the next review. A given fact or a different fix counts as "do", with their words as the change. "Sounds good" with no numbers saves nothing: ask which. An undecided `must` still stops approval.
3. Offer to make the accepted fixes with iterate.

## Report

Write `report.md` beside `manuscript.typ`, replacing the last one, and link it in one line of `ABOUT.md`. Two pages at most, in plain words, never `must` or `should`:

- the readers are AI; the title, the draft's date and whether it is approved; what "must fix", "should fix" and "nice to have" mean
- up to ten items, most severe first, each with its passage, who raised it, and the open question or, once iterate has fixed it, before and after; then how many more wait
- who was skipped and why, and any reader whose description says its wording is a draft
- what a person should still do: look at the pages (on paper or on a phone, as "How they read it" in `ABOUT.md` says), and which real person should read it for each reader that ran

Show it in chat as plain text that pastes into an email. Say how many readers ran and how many findings wait for an answer.

**Close the run** when its findings are answered or set aside and the person says it is done: `reviews close <doc> <version> <run>`. An open run is work still to do; `reviews reopen` brings one back.
