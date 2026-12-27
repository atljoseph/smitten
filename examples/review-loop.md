# The review loop

A prompt to reuse. Fill in the four lines, paste the rest as it is.

```
Book:     <doc>/<version>
Goal:     <what "better" means this time, in one line you can check>
Rounds:   <number, or "until clean", at most 5>
Readers:  <names, or "everyone on the list">
```

---

Improve this book in rounds with smitten. Read `smitten skills show iterate` and `smitten skills show review` first, then the doc's `ABOUT.md`, its `CHANGELOG.md` and the handoff note if there is one.

## Where to run it

Start Claude in the workspace folder, the one with `work.smit.json` (here, `examples/`), not at the root of the development repo. This is writing work, not work on the tool: use `smitten`, change only the workspace's own files, and leave the tool's code and `DEVELOPING.md` alone. If smitten itself misbehaves, say so in a line instead of fixing it.

## Watching the changes

Before you start the run, open the mod that shows Git changes in a panel on the right. It lists each file as it changes, with the lines added and removed, so you can stop a round early. Claude: edit files in the repo itself, not in copies, so every change shows there.

**Staged means a finished round. Unstaged means the round in progress**, so if a round goes wrong, `git restore <those files>` goes back to the last good one. In the panel, staged files should show a green name instead of a gray one.

## Before round 1

1. **Keep a way back.** Copy the whole repo to a dated folder beside it.
2. **Keep the old file.** Export the PDF to a temporary folder. It does not change during the run.
3. **Look at the real pages.** Check the page count and size of the PDF itself. A PNG export can use a different page size from the PDF, so render the PDF's own pages for your eyes and for the readers who look.
4. **Read what was decided.** What I said yes to, what I said no to, and which words are mine. My words stay unless I say otherwise.
5. **Check the reader list.** The manuscript's `reviewers` names everyone who should read. Say who they are. Add one if a job has nobody doing it.

## Each round

1. **Read.** One agent per reader, side by side, each at its own weight. Save every report with `reviews save`, all in one run. A reader who failed is reported as failed, never as "no findings".
2. **Sort.** Put each finding in one of these:
   - **Fix:** plainly wrong, confusing to two or more readers, or a `must` that is true.
   - **Mine:** it changes my words, my look or a rule. Pick one answer, give the reason, leave it alone.
   - **False:** the reader misread, or judged by another book's rules. Say why. If it will come back, put the missing fact in that reader's file.
   - **Idea:** an offer, not an order (the `idea-guy` reader brings many). Take the one or two that fix a real problem at the smallest size, and list the rest for the person. Never take them all.
3. **Find the cause.** Ask why three or four times. Many findings often have one cause. Fix the cause once.
4. **Edit.** Smallest change that fixes it, in the voice of the doc's iterator. Never add a fact nobody supplied.
5. **Check.** `vet`, then export the PDF to `exports/`, **every round**, so I can watch. Count the pages. Look at every page that changed, and its neighbors.
6. **Word check.** `compare` the old file with the new one. Account for every lost word. Run the proofreader (`vet <doc> --json --proofread edit`) and fix each `must`.
7. **Measure.** Anything the book claims to have measured, measure again if you changed what it measured. Read the answers, not only the count.
8. **Record.** Save the round with `iterations save`. What I ask for along the way goes in one `human` review, with the time of each request, until the whole panel reads again. My small requests in a row are one round. Mark `done` only what you saw fixed. A `decision` is mine to give.
9. **Stage the round.** Only when its checks pass, `git add` the files this run changed, by name. Never `git add .`, never anything else in the repo, never commit or push.
10. **Say one line:** round number, findings fixed, pages, and what is left.

## Stop when

- a round is clean: no true `must` is left and nothing changed that was not meant to,
- the same finding comes back twice,
- a round made it worse (then go back to the best one and say so), or
- the rounds are used up.

## Final stop

- Close nothing and approve nothing. Never commit or push.
- Update the handoff note so a new chat can go on from it.
- Tell me in about five lines: what changed, what you need from me, what you got wrong, and where to look.

## While you work

- Do not stop to ask. Pick, do it, and tell me how to undo it.
- When I add something in the middle, fold it in and carry on.
- A word of mine that makes no sense may be a dictation slip. Say what you think I meant.
- Speak plainly. Answer first.
