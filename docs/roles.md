# Roles

docsmith 0.0.8

Reviewers, proofreaders and iterators are all roles: templates for the agents that read and change a document. A reviewer gives one point of view on a finished version (a parent, a fact checker) and runs when you review. A proofreader checks that no words were lost or changed by accident and runs after each iterate round, comparing the new export with the old file; it is the checker for the iterator's round. An iterator is the persona the LLM assumes when editing. All three live in roles/, one <name>.json file each, and every file says its type; list them with roles list (or with --type for one type) and make one with roles new. The built-ins are named `smith-role-<type>-<name>`: `smith-role-reviewer-fact-checker`, `smith-role-proofreader-intake`, `smith-role-proofreader-update` and `smith-role-proofreader-edit`. The built-in iterators are `smith-role-iterator-strunk-and-white` and `smith-role-iterator-plain-spoken`.

The iterator edits, the proofreader checks the words, the reviewer reads the result.

## What each role is

A reviewer is one point of view on a finished version: who they are, what they care about, what they check. docsmith composes the reviewer's prompt; the review skill runs one agent per reviewer and collects findings.

A proofreader holds the old file beside the new export and checks the words, never how the pages look. The iterate skill runs it after every round, with the kind of round: `intake` (a source brought into Typst), `update` (the previous version's export against the new draft) or `edit` (a request about the current version). There is one built-in proofreader per kind, and a workspace or a doc may add its own.

An iterator is the persona the LLM assumes when editing: the voice and the care the edits are made in. The proofreader is the checker for the iterator's round.

## Which roles run

The reviewers are the ones the version's `manuscript.smith.json` names in `reviewers`. A name is looked up in three places and the closest wins: the doc's own `roles/` folder (beside `doc.smith.json`, shared by all its versions), the workspace's `roles/` folder (`rolesDir`), then the built-in roles, so a built-in needs no copy. A role that only one doc needs goes in the doc; one that several docs share goes in the workspace. A name found nowhere is `unknown-reviewer`, and a name whose role is not a reviewer (a proofreader or an iterator) is an error.

The proofreader for a kind of round: the one the manuscript's `proofreaders` key names for it (`{"update": "guide-update"}`), else a file called after the kind in the doc's or the workspace's `roles/`, else the built-in `smith-role-proofreader-<kind>`. A role that is not a proofreader, a proofreader whose `kind` is not the kind asked for, or a name found nowhere, is an error. `docsmith vet <doc> --proofread <kind>` prints the one chosen, with its name and where it came from (manuscript, doc, workspace or built-in).

The iterator is the one the `iterator` setting names: in `work.smith.json` for the whole workspace, `doc.smith.json` for one doc or `manuscript.smith.json` for one version, the most local winning (`{"iterator": "smith-role-iterator-plain-spoken"}`). `""` turns off one a less local file names. With none set the edits have no persona. A name found nowhere, or a role that is not an iterator, is an error.

## Make one

`docsmith roles new --name <name> --from <donor>` writes `roles/<name>.json` in the workspace, or with `--doc <doc>` in that doc's own `roles/`, copied from the donor. A donor is looked for in the `--doc` doc, the workspace, the built-ins, then the other docs; `<doc>/<name>` names one doc's own role. Both flags are required; with no `--from` nothing is written and the valid donors are listed, each with its source type and source name (`--json` gives the same as one JSON object). `--type <type>` is optional: when given, the donor must be a role of that type, and the donor list is held to that type. `docsmith roles list --workspace <name>` shows the built-ins, the workspace's own and each doc's own with their types and the docs that use each; `--type reviewer`, `--type proofreader` or `--type iterator` lists one type. With `--from-workspace <name or folder>` the name is looked for in that workspace, then the built-ins, instead of in this one; the copy still goes into this workspace, and the flag needs `--from`. `docsmith roles show <name>` prints one in full by tier (the built-in, then the workspace's own file of that name, then each doc's own, marked when it replaces the built-in), then the versions that use it. `roles list --doc <doc>[/<version>]` lists only what that version uses (a doc alone means its current version), by tier (built-in, global, workspace, doc, manuscript), each item with the file it comes from and what it replaced; it needs a workspace and cannot be used with `--all-workspaces`.

## Composites

A reviewer file with `members` is a composite: one agent wearing several hats. It reads the manuscript once and wears each member's role as a hat, spending attention in proportion to the member's share, and each of its findings names its hat. A composite sets its own `description` and may set `weight`, `reads` and `who` — the composite's own personality, which the prompt writes before the hats; it needs no `caresAbout`, `check`, `outOfScope` or `alwaysMust` (a file that has `members` and one of those is `bad-option`), and every other reviewer still needs them. A member is a reviewer or another composite, and its own `weight` and `reads` are ignored inside the composite. It runs as one reviewer wherever a reviewer name goes, such as a manuscript's `reviewers`. `docsmith roles show <name>` prints the file and then its tree of shares; `roles new --from <composite>` copies it. No composite is built in.

## Weights

A reviewer's `weight` field (`light`, `standard` or `heavy`, `standard` when left out) says how large a model it needs. `docsmith roles weights [--json]` prints each weight, what it means and the model it maps to.

## Fields

What a role file may hold, field by field with an example of each: `docsmith man show role-fields`.

# Role fields

What a role is and how one is chosen: `docsmith roles man`.

The file name is the role's name. A field not listed is `unknown-field`; `baseline` was removed with the reviewer that used it. A field marked required must be set.

## A reviewer file

### type

Type: "reviewer". Required.

What the role is. A reviewer file says "reviewer".

Example: `"type": "reviewer"`

### description

Type: text. Required.

One line that says what the reviewer does. vet lists it beside the reviewer's name.

Example: `"description": "Checks every date and number against the source"`

### members

Type: list of {reviewer, weight}. Optional.

Makes the file a composite: one agent that reads the manuscript once and wears each member's role as a hat. A member is a reviewer or another composite, named as anywhere else (a file in the doc's roles/, else in rolesDir, else a built-in; any other name is `unknown-reviewer`, and a composite that contains itself is `reviewer-cycle`). A member's `weight` is a positive number and is required: a member's share of the agent's attention is its weight over the sum of its siblings' weights (weights 2 and 1 are shares of 2/3 and 1/3), and the effective share of a member inside a nested composite is the product of the shares down the tree. It is not the model `weight` (light, standard or heavy): a larger share only tells the agent to spend more attention on that hat and never changes what is a must. A composite sets its own `description`, `weight`, `reads` and `references`; a member's own `weight` and `reads` are ignored inside it, never merged. A composite may set `who`, its own personality, which the prompt writes before the hats; it takes no `caresAbout`, `check`, `outOfScope` or `alwaysMust` (each member's role is its hat) and is `bad-option` when it sets one. Every finding of a composite names its hat. `docsmith roles show <name>` prints the file as written and then the tree with each member's share and effective share.

Example: `"members": [{"reviewer": "smith-role-reviewer-fact-checker", "weight": 2}, {"reviewer": "your-reviewer", "weight": 1}]`

### weight

Type: "light", "standard" or "heavy". Optional.

How large a model the reviewer needs. Left out, it is "standard". `docsmith roles weights` lists the weights and the model each maps to.

Example: `"weight": "light"`

### reads

Type: "manuscript", "export" or {"export": format}. Optional.

What the reviewer reads: the manuscript text (the default) or an export of the document, as a pdf unless a format (pdf, html, docx or pptx) is named. A reviewer that reads a format the doc does not export is listed as skipped.

Example: `"reads": {"export": "html"}`

### who

Type: text. Required.

Who the reviewer is, in a sentence. It opens the reviewer's role in the prompt. A composite may set it as its own personality, and the prompt writes it before the hats; there it is optional.

Example: `"who": "A parent reading the guide before a campout"`

### caresAbout

Type: text. Required.

What the reviewer cares about, as the question it asks of the document.

Example: `"caresAbout": "Can I tell what to bring and where to be?"`

### check

Type: list of text. Required.

What to look at, one item per line of the prompt. May be an empty list.

Example: `"check": ["Every date has a year", "Every phone number is complete"]`

### outOfScope

Type: text. Required.

What the reviewer leaves to others, so findings do not overlap.

Example: `"outOfScope": "Layout and wording quality"`

### alwaysMust

Type: list of text. Required.

Problems the reviewer always reports as a must. May be an empty list.

Example: `"alwaysMust": ["A date that contradicts another date"]`

### references

Type: list of paths. Optional.

Text files (.md or .txt, relative to the workspace) whose text is added to the prompt. Run extract first on any other kind of file. A missing file is `missing-reference`.

Example: `"references": ["notes/official-policy.txt"]`

## A proofreader file

Every field of a proofreader file is required; the prompt keeps the slots `{{context}}` (the round's intended changes and the passages `compare` listed) and `{{oldFile}}` (the old file's passages), which the iterate skill fills.

### type

Type: "proofreader". Required.

What the role is. A proofreader file says "proofreader"; the kind beside it says which iterate run it checks.

Example: `"type": "proofreader"`

### description

Type: text. Required.

One line that says what the proofreader does. roles list shows it beside the name.

Example: `"description": "Compares an update with the last version, word for word"`

### kind

Type: "intake", "update" or "edit". Required.

The kind of iterate run the proofreader is for: intake (a source brought into Typst), update (the previous version's export against the new draft) or edit (a request about the current version). vet <doc> --proofread <kind> only picks a proofreader of that kind.

Example: `"kind": "update"`

### who

Type: text. Required.

Who the proofreader is, in a sentence. It opens the proofreader's role in the prompt.

Example: `"who": "A careful proofreader holding the old file beside the new export"`

### caresAbout

Type: text. Required.

What the proofreader cares about, as the question it asks of the two files.

Example: `"caresAbout": "Are the new words the old words?"`

### check

Type: list of text. Required.

What to look at, one item per line of the prompt. May be an empty list.

Example: `"check": ["A number, date, name or unit that changed"]`

### outOfScope

Type: text. Required.

What the proofreader leaves to others. A proofreader checks words, never how the pages look.

Example: `"outOfScope": "Style, wording quality and layout"`

### alwaysMust

Type: list of text. Required.

Problems the proofreader always reports as a must. May be an empty list.

Example: `"alwaysMust": ["Words lost from the old file that the rules above do not explain"]`

## An iterator file

### type

Type: "iterator". Required.

What the role is. An iterator file says "iterator".

Example: `"type": "iterator"`

### description

Type: text. Required.

One line that says what the iterator does. roles list shows it beside the name.

Example: `"description": "The editing persona for this document"`

### who

Type: text. Required.

The persona the LLM assumes when editing, in a sentence or more: the voice and the care the edits are made in. The proofreader is the checker for the iterator's round.

Example: `"who": "The document's own editor, keeping its voice"`

Generated by `docsmith gendocs` from the same text `docsmith <thing> man` prints and from the field tables in the code. Do not edit.
