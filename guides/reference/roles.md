# Roles

smitten 0.0.40

Reviewers, proofreaders and iterators are all roles: templates for the agents that read and change a document. A reviewer gives one point of view on a finished version (a parent, a fact checker) and runs when you review. A proofreader checks that no words were lost or changed by accident and runs after each iterate round, comparing the new export with the old file; it is the checker for the iterator's round. An iterator is the persona the LLM assumes when editing. All three live in roles/, one <name>.json file each, and every file says its type; list them with roles list (or with --type for one type) and make one with roles new. The built-ins are named `smit-<type>-<name>`. `smitten roles list` prints them all.

The iterator edits, the proofreader checks the words, the reviewer reads the result.

## What each role is

A reviewer is one point of view on a finished version: who they are, what they care about, what they check. smitten composes the reviewer's prompt; the review skill runs one agent per reviewer and collects findings.

A proofreader holds the old file beside the new export and checks the words, never how the pages look. The iterate skill runs it after every round, with the kind of round: `intake` (a source brought into Typst), `update` (the previous version's export against the new draft) or `edit` (a request about the current version). There is one built-in proofreader per kind, and a workspace or a doc may add its own.

An iterator is the persona the LLM assumes when editing: the voice and the care the edits are made in. The proofreader is the checker for the iterator's round.

## Which roles run

A review runs the reviewers the version's `manuscript.smit.json` names in `reviewers`, unless the person names specific ones: then only those. With none configured, it runs the default set built into smitten (below). A name is looked up in three places and the closest wins: the doc's own `roles/` folder (beside `doc.smit.json`, shared by all its versions), the workspace's `roles/` folder (`rolesDir`), then the built-in roles, so a built-in needs no copy. A role that only one doc needs goes in the doc; one that several docs share goes in the workspace. A name found nowhere is `unknown-reviewer`, and a name whose role is not a reviewer (a proofreader or an iterator) is an error.

The proofreader for a kind of round: the one the manuscript's `proofreaders` key names for it (`{"update": "guide-update"}`), else a file called after the kind in the doc's or the workspace's `roles/`, else the built-in `smit-proofreader-<kind>`. A role that is not a proofreader, a proofreader whose `kind` is not the kind asked for, or a name found nowhere, is an error. `smitten vet <doc> --proofread <kind>` prints the one chosen, with its name and where it came from (manuscript, doc, workspace or built-in).

The iterator is the one the `iterator` setting names: in `work.smit.json` for the whole workspace, `doc.smit.json` for one doc or `manuscript.smit.json` for one version, the most local winning (`{"iterator": "smit-iterator-plain-spoken"}`). `""` turns off one a less local file names. With none set the edits have no persona. A name found nowhere, or a role that is not an iterator, is an error.

## What a reviewer is made of

| What | Field | What it means | What it can be |
| --- | --- | --- | --- |
| Looks at | `reads` | What it is given to read | The text (the default), or an export: pdf, png, svg, html or pptx. png is the pages as pictures |
| Weight | `weight` | How large a model reads | light (Haiku), standard (Sonnet), heavy (Opus). Left out, it is the `reviewerWeightDefault` setting; else standard |
| Disposition | `disposition` | The temper it reads in | easy, fair, hard, roast. Left out, it is the `reviewerDispositionDefault` setting; else fair |
| Persona | `who` | Who it reads as | Your own words |
| Cares about | `caresAbout` | The one question it asks | Your own words |

It also has a list of what to check, a list of what is always a `must`, and what to leave alone. Each field is below, with an example.

## Reviewer disposition

Reviewer disposition is how gently or bluntly a reviewer reads. It adds a few lines to the prompt, and changes nothing else about the reviewer.

| Disposition | How it reads |
| --- | --- |
| `easy` | Reports only what would stop the reader, send them wrong or hurt someone. No polish. |
| `fair` | Reads as its file says, with nothing added. What a reviewer gets when nothing is set. |
| `hard` | Expects something to be wrong, goes through it more than once, and says so when it is not sure. More comments, and more small ones. |
| `roast` | A friend back from the future, who loves the writer. A few big true things no one else would say, and no small ones. |

Where it is set. The first one that is set wins:

| Order | Where | How | Who it changes |
| --- | --- | --- | --- |
| 1 | The command, for one run | `smitten vet <doc> --disposition hard` | Every reviewer in that run |
| 2 | The reviewer's own file | `"disposition": "hard"` | That reviewer, wherever it is used |
| 3 | `manuscript.smit.json` | `"reviewerDispositionDefault": "hard"` | Every reviewer of that version whose file sets none |
| 4 | `doc.smit.json` | the same line | The same, for every version of the doc |
| 5 | `work.smit.json` | the same line | The same, for every doc |
| 6 | `user.smit.json`, your own | the same line | The same, for every workspace on this computer |
| 7 | Nowhere | nothing to write | Every reviewer is `fair` |

- **A built-in at another level:** a file with `type`, `description`, `extends` and `disposition` is enough (Start from a built-in, below).
- **Every built-in sets its own,** so 3 to 6 reach only a reader you make, and not one that extends a built-in.
- **The gates** take only 1 and 2, because one reads after every change.
- **It is not the weight:** a bigger model is `weight`. That is set in the same places, 2 to 6, with `weight` and `reviewerWeightDefault`, and nowhere is `standard`.
- **To see who set it:** `smitten vet <doc>` puts a star before a weight or a disposition that is a default, and names the file.
- **To see the words** a reader gets: `smitten vet <doc> --disposition hard --json`.

## The built-in reviewers

Each looks for one kind of failure.

| Reviewer | What it catches | When it runs | Inherits from | Weight | Disposition | Reads | Source |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `smit-reviewer-gate-skeptic` | Wrong, unclear or unfinished words | After a change to the words only | - | light | fair | the text | New in 0.0.29 |
| `smit-reviewer-gate-layout` | Pages that look broken | After a change to the look only | - | light | fair | the pages (png) | New in 0.0.29 |
| `smit-reviewer-gate-combined` | Both of the above, in one read | After a change to the words and the look | `smit-reviewer-gate-skeptic` and `smit-reviewer-gate-layout` | light | fair | the pages (png) | New in 0.0.29 |
| `smit-reviewer-fact-checker` | A fact with no official source | When configured or picked, and in the default set | - | standard | hard | the text | Built in before 0.0.29 |
| `smit-reviewer-first-timer` | Where a stranger gets lost | When configured or picked, and in the default set | - | light | fair | the text | First-time readers made for earlier docs |
| `smit-reviewer-layout-checker` | A bad page, and a picture that shows the wrong thing | When configured or picked, and in the default set | `smit-reviewer-gate-layout` | standard | hard | the pages (png) | Layout readers made for earlier docs |
| `smit-reviewer-hungry-reader` | Things out of order, and threads that go nowhere, in words and pictures | When configured or picked | - | heavy | hard | the pages (png) | The example book Fry Say Less Better More |
| `smit-reviewer-strunk-and-white` | Words to cut | When configured or picked | - | standard | fair | the text | Strunk readers made for earlier docs |
| `smit-reviewer-skeptic` | A claim the page has not earned, and what it leaves out | When configured or picked | `smit-reviewer-gate-skeptic` | standard | hard | the text | New in 0.0.29 |
| `smit-reviewer-what-if` | An instruction that backfires | When configured or picked | - | standard | hard | the text | The senior developer of Fry Say Less Better More |
| `smit-reviewer-skimmer` | A page that does not get its point across in two seconds | When configured or picked | - | light | fair | the pages (png) | New in 0.0.29 |
| `smit-reviewer-safe-to-send` | Anything private, hurtful or risky, before it goes to other people | When configured or picked | - | standard | hard | the pages (png) | New in 0.0.29 |
| `smit-reviewer-fry-goat` | A barn where the reader asked for a door | When configured or picked | - | light | roast | the text | The goat of Fry Say Less Better More |

A star marks a default: the reviewer's own file does not set it, so `reviewerWeightDefault` or `reviewerDispositionDefault` can. A gate takes neither.

### Who each one is

The gates, one quick look after a change:

| Reviewer | Looks at | Weight | Disposition | Persona | Cares about |
| --- | --- | --- | --- | --- | --- |
| `smit-reviewer-gate-skeptic` | the text | light | fair | A skeptic who expects the document to be wrong somewhere and goes looking for where. | What here is wrong, would fail if a reader did what it says, or is not finished? |
| `smit-reviewer-gate-layout` | the pages | light | fair | The last person to look at each page before it goes to print. | Is anything on any page broken, or does it look like a mistake? |
| `smit-reviewer-gate-combined` | the pages | light | fair | The gates above, as one reader | What both of them care about |

In a review:

| Reviewer | Looks at | Weight | Disposition | Persona | Cares about |
| --- | --- | --- | --- | --- | --- |
| `smit-reviewer-fact-checker` | the text | standard | hard | A careful fact checker who ties every current fact in the text (a rule, a requirement, a price, a date, a limit, a contact) to an official source the workspace supplies. | Can a reader trust each fact, and can they find where it came from? |
| `smit-reviewer-first-timer` | the text | light | fair | A stranger to the subject, the author and the people named. | Can I follow this the first time, with only what the page has told me? |
| `smit-reviewer-layout-checker` | the pages | standard | hard | A picture editor and a printer in one person. | Is every page finished, and does every picture show what it should? |
| `smit-reviewer-hungry-reader` | the pages | heavy | hard | A hungry reader. Reads every page twice, remembers everything, and wants each thing that is set up to pay off. | Does every thread start somewhere, go somewhere and end, in the right order? |
| `smit-reviewer-strunk-and-white` | the text | standard | fair | Strunk and White at one desk. | Does every word earn its place? |
| `smit-reviewer-skeptic` | the text | standard | hard | A skeptic with time to read it twice. | Why should I believe this, and what is it not telling me? |
| `smit-reviewer-what-if` | the text | standard | hard | A shrewd old hand who has seen good advice go wrong. | If someone does exactly this, what goes wrong, and did the page warn them? |
| `smit-reviewer-skimmer` | the pages | light | fair | Someone standing up, phone in the other hand. | Would I stop here, and do I know what this is and what I have to do? |
| `smit-reviewer-safe-to-send` | the pages | standard | hard | A calm friend who reads it before it is sent, and pictures it in the hands of the wrong person: a stranger, the person it talks about, the whole town. | Is there anything here someone will be sorry they sent? |
| `smit-reviewer-fry-goat` | the text | light | roast | Fry and the goat, at one fire. | Fry ask for door. Is this door? |

### Which ones to name

A place to start. Copy the line into `manuscript.smit.json`, then add a reader of your own.

| The doc | The line |
| --- | --- |
| A how-to or a guide | `"reviewers": ["smit-reviewer-first-timer", "smit-reviewer-what-if", "smit-reviewer-fact-checker"]` |
| A story or a picture book | `"reviewers": ["smit-reviewer-hungry-reader", "smit-reviewer-layout-checker"]` |
| Slides, a menu or a poster | `"reviewers": ["smit-reviewer-skimmer", "smit-reviewer-layout-checker"]` |
| Something you send to other people | `"reviewers": ["smit-reviewer-safe-to-send", "smit-reviewer-strunk-and-white"]` |

### When a reviewer runs

A review runs the first of these that fits:

1. **The ones the person names,** and only those.
2. **The configured ones:** all the readers in the manuscript's `reviewers`. This is the default.
3. **The default set,** when none are configured: `smit-reviewer-fact-checker`, `smit-reviewer-first-timer`, `smit-reviewer-layout-checker`. Naming any AI reader in `reviewers` replaces it.

In the table:

- **After a change:** the iterate skill runs one gate, on any doc, before the person sees the change. No manuscript has to name it. A typo needs none. Then only the readers the change touches look.
- **Configured:** the manuscript's `reviewers` names it.
- **Picked:** the person asks for it, or the agent picks it because a change needs it, and says so. It does not have to be configured.

The skills do this, not a command: `smitten vet <doc> --json` lists only the configured readers, and `--reviewer <name>` gives any other one.

None of them says whether a document sounds like its author, is funny or is a good idea. Make a reader of your own for that.

## The built-in proofreaders and iterators

| Role | What it does | When it runs |
| --- | --- | --- |
| `smit-proofreader-intake` | Finds words lost or changed when a source is brought into Typst | After each round of bringing it in |
| `smit-proofreader-update` | Finds words lost or changed between the previous version and the new draft | After each round on a new version |
| `smit-proofreader-edit` | Finds words lost or changed that the request did not ask for | After each round on a request |
| `smit-iterator-plain-spoken` | Edits in the author's own voice, and fixes what trips a reader at its cause | When the `iterator` setting names it |
| `smit-iterator-strunk-and-white` | Edits for short, plain sentences in the active voice | When the `iterator` setting names it |

## Make one

`smitten roles new --name <name> --from <donor>` writes `roles/<name>.json` in the workspace, or with `--doc <doc>` in that doc's own `roles/`, copied from the donor. A donor is looked for in the `--doc` doc, the workspace, the built-ins, then the other docs; `<doc>/<name>` names one doc's own role. Both flags are required; with no `--from` nothing is written and the valid donors are listed, each with its source type and source name (`--json` gives the same as one JSON object). `--type <type>` is optional: when given, the donor must be a role of that type, and the donor list is held to that type. `smitten roles list --workspace <name>` shows the built-ins, the workspace's own and each doc's own with their types and the docs that use each; `--type reviewer`, `--type proofreader` or `--type iterator` lists one type. With `--from-workspace <name or folder>` the name is looked for in that workspace, then the built-ins, instead of in this one; the copy still goes into this workspace, and the flag needs `--from`. `smitten roles show <name>` prints one in full by tier (the built-in, then the workspace's own file of that name, then each doc's own, marked when it replaces the built-in), then the versions that use it. `roles list --doc <doc>[/<version>]` lists only what that version uses (a doc alone means its current version), by tier (built-in, global, workspace, doc, manuscript), each item with the file it comes from and what it replaced; it needs a workspace and cannot be used with `--all-workspaces`.

### A reviewer that pushes back

A reviewer told to say what it thinks says it is fine. Give it something to find:

- `who`: someone with a reason to doubt, and fair about it. "Has seen many of these fail" finds more than "an expert".
- `caresAbout`: one question the document can fail.
- `check`: name the failure, not the virtue. Not "The steps are clear" but "A step that needs something the page never gave".
- `alwaysMust`: one to three failures you would stop the document for. With none, everything it finds is easy to wave off.
- `outOfScope`: what it leaves alone, matters of taste first, so it does not find things only to have something to say.

To try it, put a mistake it should catch in a copy of a document and let it read. Then let it read a clean page: it should find next to nothing.

### Start from a built-in

When a built-in is nearly what you want, do not copy it. `extends` starts from it, and the file holds only what is different:

```json
{
  "type": "reviewer",
  "description": "Follows each camp step on a wet night and finds where it goes wrong",
  "extends": "smit-reviewer-what-if",
  "who": "A camp leader who has packed up in the rain too many times.",
  "check": ["A step that only works in daylight."]
}
```

- **Added to the built-in's:** `check`, `alwaysMust` and `references`. To have yours stand alone, name the list in `replace`, such as `"replace": ["check"]`.
- **Replaced when you set them:** `who`, `caresAbout`, `outOfScope`, `weight`, `disposition` and `reads`. Leave one out and the built-in's stays.
- **Only a new name:** set `type`, `description` and `extends`, and nothing else.

When the built-in gets better, so does your role. `smitten roles show <name>` prints the file and then the whole role filled in, as the reader gets it. To keep some of a list and drop a line of it, replace the list and write out the lines you keep. Use `members` (below) to put several readers in one.

### Replace a gate

A gate can be yours too, for the whole workspace or for one doc. The iterate skill asks for a gate by its name, and the closest file with that name wins, so give your file the gate's own name. This one, `roles/smit-reviewer-gate-skeptic.json`, is the built-in gate for the words with one more thing to stop for:

```json
{
  "type": "reviewer",
  "description": "The gate for the words, and it stops for a step that only works in daylight",
  "extends": "smit-reviewer-gate-skeptic",
  "alwaysMust": ["A step that only works in daylight."]
}
```

- **Where:** the workspace's `roles/` for every doc, or a doc's own `roles/` for that doc alone. The doc's wins over the workspace's.
- **The look:** the same with `smit-reviewer-gate-layout`. `smit-reviewer-gate-combined` is made of the two, so it uses yours by itself.
- **Add, do not set `who`:** the built-in's `who` holds "one quick look" and "report what is wrong, not what could be nicer". Set your own and both are gone, so write them again.
- **Harder or gentler:** set `disposition` in that file. The `reviewerDispositionDefault` setting does not reach a gate.
- **Only the gate changes:** `smit-reviewer-skeptic` and `smit-reviewer-layout-checker` start from the built-in gates, never from yours.
- **Check it:** `smitten roles list --type reviewer` says `replaces the built-in` beside it. To go back, delete the file.

## Composites

A reviewer file with `members` is a composite: one agent wearing several hats. It reads the manuscript once and wears each member's role as a hat, spending attention in proportion to the member's share, and each of its findings names its hat. A composite sets its own `description` and may set `weight`, `disposition`, `reads` and `who` — the composite's own personality, which the prompt writes before the hats; it needs no `caresAbout`, `check`, `outOfScope` or `alwaysMust` (a file that has `members` and one of those is `bad-option`), and every other reviewer still needs them. A member is a reviewer or another composite, and its own `weight`, `disposition` and `reads` are ignored inside the composite. It runs as one reviewer wherever a reviewer name goes, such as a manuscript's `reviewers`. `smitten roles show <name>` prints the file and then its tree of shares; `roles new --from <composite>` copies it. One is built in: `smit-reviewer-gate-combined`.

## Weights

A reviewer's `weight` field (`light`, `standard` or `heavy`) says how large a model it needs. Left out, it is the `reviewerWeightDefault` setting, else `standard`. `smitten roles weights [--json]` prints each weight, what it means and the model it maps to.

## Fields

What a role file may hold, field by field with an example of each: `smitten man show role-fields`.

# Role fields

What a role is and how one is chosen: `smitten roles man`.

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

### extends

Type: name of a built-in reviewer. Optional.

Starts from a built-in reviewer, so the file holds only what is different. `check`, `alwaysMust` and `references` are added after the built-in's own. `who`, `caresAbout`, `outOfScope`, `weight`, `disposition` and `reads` replace the built-in's when they are set, and are the built-in's when they are left out, so none of the fields below is required. Only a built-in that is not a composite can be extended, and a file has `extends` or `members`, not both; anything else is `bad-option`. `smitten roles show <name>` prints the file and then the role filled in, as the reader gets it.

Example: `"extends": "smit-reviewer-what-if"`

### replace

Type: list of check, alwaysMust, references. Optional.

Only with `extends`: the lists where the file's own takes the place of the built-in's, not after it. The file must set each list it names.

Example: `"replace": ["check"]`

### members

Type: list of {reviewer, weight}. Optional.

Makes the file a composite: one agent that reads the manuscript once and wears each member's role as a hat. A member is a reviewer or another composite, named as anywhere else (a file in the doc's roles/, else in rolesDir, else a built-in; any other name is `unknown-reviewer`, and a composite that contains itself is `reviewer-cycle`). A member's `weight` is a positive number and is required: a member's share of the agent's attention is its weight over the sum of its siblings' weights (weights 2 and 1 are shares of 2/3 and 1/3), and the effective share of a member inside a nested composite is the product of the shares down the tree. It is not the model `weight` (light, standard or heavy): a larger share only tells the agent to spend more attention on that hat and never changes what is a must. A composite sets its own `description`, `weight`, `disposition`, `reads` and `references`; a member's own `weight`, `disposition` and `reads` are ignored inside it, never merged. A composite may set `who`, its own personality, which the prompt writes before the hats; it takes no `caresAbout`, `check`, `outOfScope` or `alwaysMust` (each member's role is its hat) and is `bad-option` when it sets one. Every finding of a composite names its hat. `smitten roles show <name>` prints the file as written, the role filled in with every hat, and then the tree with each member's share and effective share.

Example: `"members": [{"reviewer": "smit-reviewer-fact-checker", "weight": 2}, {"reviewer": "your-reviewer", "weight": 1}]`

### weight

Type: "light", "standard" or "heavy". Optional.

How large a model the reviewer needs. Every built-in sets its own. Left out of a reviewer you make, it is the `reviewerWeightDefault` of the manuscript, the doc, the workspace or your own `user.smit.json`, the closest first, and with none of those it is "standard". `smitten roles weights` lists the weights and the model each maps to.

Example: `"weight": "light"`

### disposition

Type: "easy", "fair", "hard" or "roast". Optional.

The reviewer disposition: how gently or bluntly this reviewer reads, the same in every doc. Left out, it is that of the built-in it extends, else the `reviewerDispositionDefault` of the manuscript, the doc, the workspace or your own `user.smit.json`, the closest first, and with none of those it is "fair". `smitten vet <doc> --disposition <name>` sets it for one run. What each one does: `smitten roles man`.

Example: `"disposition": "hard"`

### reads

Type: "manuscript", "export" or {"export": format}. Optional.

What the reviewer reads: the manuscript text (the default) or an export of the document, as a pdf unless a format (pdf, png, svg, html or pptx) is named. A reviewer that reads a format the doc does not export is listed as skipped.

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

Generated by `go generate` from the same text `smitten <thing> man` prints and from the field tables in the code. Do not edit.
