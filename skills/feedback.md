---
name: docsmith-feedback
description: Save, list or delete a note for the developer. Use when something about a skill, a look, a kind of document or a reader did not work, or the person says "tell the developer", "note that" or "show the notes".
---

# docsmith-feedback

Notes live in the workspace's `feedback/` folder. Each target has one file, named `<kind>-<name>.json`. The kind is `skill`, `theme`, `reviewer` or `docs`, as in `skill-intake.json`. A file is a JSON list of entries. Each entry has `id` (unique in its file), `what`, `fix`, `evidence` and `seen`, and may have `scope` and `helped`. The only `scope` keys are `theme`, `format` and `reviewer`. Any skill or person can use this skill.

**Add.** Pick the target. Start with the narrowest scope the evidence supports. Drop a key when the problem shows up elsewhere. `evidence` is a path to the saved round or review that shows the problem. If an entry for the same problem exists, add a line to its `seen` (such as `2026-12-05 <doc>/<version>`) instead of a new entry. After you add or update one, say in one sentence that you saved a note for the developer, that the document is unchanged, and that nothing was sent.

**List.** Read the files. Give a short numbered list: target, what, how often seen.

**Delete.** Only when the person says to. Remove the entry. Remove the file when it holds no entries.

Nothing in `feedback/` is sent anywhere. If the person wants to send it, bundle the entries into one plain message and give them the file path; ask them where it goes. Delete the entries locally only after the person says they were sent.

Run `vet` after a change. It reports a bad file or an unknown scope key.
