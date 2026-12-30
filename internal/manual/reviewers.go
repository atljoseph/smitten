package manual

import (
	"cmp"
	"fmt"
	"strings"

	"smitten/internal/pool"
	"smitten/internal/review"
	"smitten/starters"
)

// When a built-in reviewer runs, in the words of the table.
const (
	runsPicked  = "When configured or picked"
	runsDefault = "When configured or picked, and in the default set"
)

// BuiltInReviewer is one row of the table of built-in reviewers. What its role file says (the weight,
// what it reads) is read from the file.
type BuiltInReviewer struct {
	Name, Catches, Runs, Source string
}

// BuiltInReviewers are the built-in reviewers in the order of the table: the gates, the default set,
// then the others.
var BuiltInReviewers = []BuiltInReviewer{
	{"smit-reviewer-gate-skeptic", "Wrong, unclear or unfinished words", "After a change to the words only", "New in 0.0.29"},
	{"smit-reviewer-gate-layout", "Pages that look broken", "After a change to the look only", "New in 0.0.29"},
	{"smit-reviewer-gate-combined", "Both of the above, in one read", "After a change to the words and the look", "New in 0.0.29"},
	{"smit-reviewer-fact-checker", "A fact with no official source", runsDefault, "Built in before 0.0.29"},
	{"smit-reviewer-first-timer", "Where a stranger gets lost", runsDefault, "First-time readers made for earlier docs"},
	{"smit-reviewer-layout-checker", "A bad page, and a picture that shows the wrong thing", runsDefault, "Layout readers made for earlier docs"},
	{"smit-reviewer-hungry-reader", "Things out of order, and threads that go nowhere, in words and pictures", runsPicked, "The example book Fry Say Less Better More"},
	{"smit-reviewer-strunk-and-white", "Words to cut", runsPicked, "Strunk readers made for earlier docs"},
	{"smit-reviewer-skeptic", "A claim the page has not earned, and what it leaves out", runsPicked, "New in 0.0.29"},
	{"smit-reviewer-what-if", "An instruction that backfires", runsPicked, "The senior developer of Fry Say Less Better More"},
	{"smit-reviewer-skimmer", "A page that does not get its point across in two seconds", runsPicked, "New in 0.0.29"},
	{"smit-reviewer-safe-to-send", "Anything private, hurtful or risky, before it goes to other people", runsPicked, "New in 0.0.29"},
	{"smit-reviewer-fry-goat", "A barn where the reader asked for a door", runsPicked, "The goat of Fry Say Less Better More"},
}

// ReviewersFor are the readers to name for a kind of doc: a place to start.
var ReviewersFor = []struct {
	Doc   string
	Names []string
}{
	{"A how-to or a guide", []string{"smit-reviewer-first-timer", "smit-reviewer-what-if", "smit-reviewer-fact-checker"}},
	{"A story or a picture book", []string{"smit-reviewer-hungry-reader", "smit-reviewer-layout-checker"}},
	{"Slides, a menu or a poster", []string{"smit-reviewer-skimmer", "smit-reviewer-layout-checker"}},
	{"Something you send to other people", []string{"smit-reviewer-safe-to-send", "smit-reviewer-strunk-and-white"}},
}

// OtherBuiltIns are the built-in proofreaders and iterators.
var OtherBuiltIns = []struct{ Name, Does, Runs string }{
	{"smit-proofreader-intake", "Finds words lost or changed when a source is brought into Typst", "After each round of bringing it in"},
	{"smit-proofreader-update", "Finds words lost or changed between the previous version and the new draft", "After each round on a new version"},
	{"smit-proofreader-edit", "Finds words lost or changed that the request did not ask for", "After each round on a request"},
	{"smit-iterator-plain-spoken", "Edits in the author's own voice, and fixes what trips a reader at its cause", "When the `iterator` setting names it"},
	{"smit-iterator-strunk-and-white", "Edits for short, plain sentences in the active voice", "When the `iterator` setting names it"},
}

// StarNote says what a star means, under every table that has one.
const StarNote = "A star marks a default: the reviewer's own file does not set it, so `reviewerWeightDefault` or `reviewerDispositionDefault` can. A gate takes neither.\n"

// Tuning is the weight and the disposition of a reviewer as its file gives them, with a star before a default,
// for a table in Markdown.
func Tuning(r *pool.Reviewer) (weight, disposition string) {
	return MarkdownStar(review.Starred(cmp.Or(r.Weight, review.Standard), r.Weight == "")),
		MarkdownStar(review.Starred(cmp.Or(r.Disposition, review.Fair), r.Disposition == ""))
}

// MarkdownStar keeps a star a star in Markdown.
func MarkdownStar(s string) string { return strings.ReplaceAll(s, "*", `\*`) }

// DefaultReviewers names the default set: the readers of a review when the manuscript names none.
func DefaultReviewers() []string {
	var out []string
	for _, r := range BuiltInReviewers {
		if r.Runs == runsDefault {
			out = append(out, r.Name)
		}
	}
	return out
}

// builtInReviewers is the section of the roles page about them.
func builtInReviewers() string {
	var b strings.Builder
	b.WriteString("\n## The built-in reviewers\n\nEach looks for one kind of failure.\n\n| Reviewer | What it catches | When it runs | Inherits from | Weight | Disposition | Reads | Source |\n| --- | --- | --- | --- | --- | --- | --- | --- |\n")
	for _, r := range BuiltInReviewers {
		from, weight, disposition, reads := "-", "", "", "the text"
		if data, ok := starters.Get(starters.Roles, r.Name); ok {
			if role, _ := pool.ParseReviewer(data, r.Name, r.Name); role != nil {
				weight, disposition = Tuning(role)
				if role.Extends != "" {
					from = "`" + role.Extends + "`"
				}
				if role.Composite() {
					var members []string
					for _, m := range role.Members {
						members = append(members, "`"+m.Reviewer+"`")
					}
					from = strings.Join(members, " and ")
				}
				if role.Export {
					reads = "the pages (" + role.Format + ")"
				}
			}
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s | %s | %s | %s | %s | %s |\n", r.Name, r.Catches, r.Runs, from, weight, disposition, reads, r.Source)
	}
	b.WriteString("\n" + StarNote)
	b.WriteString("\n### Who each one is\n\n" + whoTheyAre())
	b.WriteString("\n### Which ones to name\n\nA place to start. Copy the line into `manuscript.smit.json`, then add a reader of your own.\n\n| The doc | The line |\n| --- | --- |\n")
	for _, d := range ReviewersFor {
		fmt.Fprintf(&b, "| %s | `\"reviewers\": [\"%s\"]` |\n", d.Doc, strings.Join(d.Names, `", "`))
	}
	b.WriteString("\n### When a reviewer runs\n\n" +
		"A review runs the first of these that fits:\n\n" +
		"1. **The ones the person names,** and only those.\n" +
		"2. **The configured ones:** all the readers in the manuscript's `reviewers`. This is the default.\n" +
		"3. **The default set,** when none are configured: `" + strings.Join(DefaultReviewers(), "`, `") + "`. Naming any AI reader in `reviewers` replaces it.\n" +
		"\nIn the table:\n\n" +
		"- **After a change:** the iterate skill runs one gate, on any doc, before the person sees the change. No manuscript has to name it. A typo needs none. Then only the readers the change touches look.\n" +
		"- **Configured:** the manuscript's `reviewers` names it.\n" +
		"- **Picked:** the person asks for it, or the agent picks it because a change needs it, and says so. It does not have to be configured.\n" +
		"\nThe skills do this, not a command: `smitten vet <doc> --json` lists only the configured readers, and `--reviewer <name>` gives any other one.\n" +
		"\nNone of them says whether a document sounds like its author, is funny or is a good idea. Make a reader of your own for that.\n")
	b.WriteString("\n## The built-in proofreaders and iterators\n\n| Role | What it does | When it runs |\n| --- | --- | --- |\n")
	for _, r := range OtherBuiltIns {
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n", r.Name, r.Does, r.Runs)
	}
	return b.String()
}

// reviewerSettings are the things that make a reader who it is, and the field of the file that sets each.
var reviewerSettings = []struct{ What, Field, Means, Choices string }{
	{"Looks at", "reads", "What it is given to read", "The text (the default), or an export: " + pool.ReadableChoice() + ". png is the pages as pictures"},
	{"Weight", "weight", "How large a model reads", weightChoice() + ". Left out, it is the `reviewerWeightDefault` setting; else standard"},
	{"Disposition", "disposition", "The temper it reads in", strings.Join(review.DispositionNames(), ", ") + ". Left out, it is the `reviewerDispositionDefault` setting; else fair"},
	{"Persona", "who", "Who it reads as", "Your own words"},
	{"Cares about", "caresAbout", "The one question it asks", "Your own words"},
}

// weightChoice is every weight with its model.
func weightChoice() string {
	var out []string
	for _, w := range pool.Weights {
		s := w.Weight + " (" + w.Models[0].Model
		out = append(out, s+")")
	}
	return strings.Join(out, ", ")
}

// madeOf is the section of the roles page about reviewerSettings.
func madeOf() string {
	var b strings.Builder
	b.WriteString("\n## What a reviewer is made of\n\n| What | Field | What it means | What it can be |\n| --- | --- | --- | --- |\n")
	for _, s := range reviewerSettings {
		fmt.Fprintf(&b, "| %s | `%s` | %s | %s |\n", s.What, s.Field, s.Means, s.Choices)
	}
	b.WriteString("\nIt also has a list of what to check, a list of what is always a `must`, and what to leave alone. Each field is below, with an example.\n")
	return b.String()
}

// dispositions is the section of the roles page about them: what each one does, and where one is set.
func dispositions() string {
	var b strings.Builder
	b.WriteString("\n## Reviewer disposition\n\nReviewer disposition is how gently or bluntly a reviewer reads. It adds a few lines to the prompt, and changes nothing else about the reviewer.\n\n| Disposition | How it reads |\n| --- | --- |\n")
	for _, d := range review.Dispositions {
		fmt.Fprintf(&b, "| `%s` | %s |\n", d.Name, d.Means)
	}
	b.WriteString("\nWhere it is set. The first one that is set wins:\n\n| Order | Where | How | Who it changes |\n| --- | --- | --- | --- |\n" +
		"| 1 | The command, for one run | `smitten vet <doc> --disposition hard` | Every reviewer in that run |\n" +
		"| 2 | The reviewer's own file | `\"disposition\": \"hard\"` | That reviewer, wherever it is used |\n" +
		"| 3 | `manuscript.smit.json` | `\"reviewerDispositionDefault\": \"hard\"` | Every reviewer of that version whose file sets none |\n" +
		"| 4 | `doc.smit.json` | the same line | The same, for every version of the doc |\n" +
		"| 5 | `work.smit.json` | the same line | The same, for every doc |\n" +
		"| 6 | `user.smit.json`, your own | the same line | The same, for every workspace on this computer |\n" +
		"| 7 | Nowhere | nothing to write | Every reviewer is `fair` |\n" +
		"\n- **A built-in at another level:** a file with `type`, `description`, `extends` and `disposition` is enough (Start from a built-in, below).\n" +
		"- **Every built-in sets its own,** so 3 to 6 reach only a reader you make, and not one that extends a built-in.\n" +
		"- **The gates** take only 1 and 2, because one reads after every change.\n" +
		"- **It is not the weight:** a bigger model is `weight`. That is set in the same places, 2 to 6, with `weight` and `reviewerWeightDefault`, and nowhere is `standard`.\n" +
		"- **To see who set it:** `smitten vet <doc>` puts a star before a weight or a disposition that is a default, and names the file.\n" +
		"- **To see the words** a reader gets: `smitten vet <doc> --disposition hard --json`.\n")
	return b.String()
}

// whoTheyAre is one table for the gates and one for the other built-in reviewers: what each looks at, how
// large a model it takes, who it is and what it cares about. All of it is read from the role files.
func whoTheyAre() string {
	const head = "| Reviewer | Looks at | Weight | Disposition | Persona | Cares about |\n| --- | --- | --- | --- | --- | --- |\n"
	var gates, rest strings.Builder
	for _, r := range BuiltInReviewers {
		data, _ := starters.Get(starters.Roles, r.Name)
		role, _ := pool.ParseReviewer(data, r.Name, r.Name)
		if role == nil {
			continue
		}
		reads, who, cares := "the text", persona(role.Who), role.CaresAbout
		if role.Export {
			reads = "the pages"
		}
		if role.Composite() {
			who, cares = "The gates above, as one reader", "What both of them care about"
		}
		b := &rest
		if pool.IsGate(r.Name) {
			b = &gates
		}
		weight, disposition := Tuning(role)
		fmt.Fprintf(b, "| `%s` | %s | %s | %s | %s | %s |\n", r.Name, reads, weight, disposition, who, cares)
	}
	return "The gates, one quick look after a change:\n\n" + head + gates.String() + "\nIn a review:\n\n" + head + rest.String()
}

// persona is the start of a reader's who: its first sentence, and the next when the first says very little.
func persona(who string) string {
	const little = 20
	for i := range who {
		if i >= little && strings.HasPrefix(who[i:], ". ") {
			return who[:i+1]
		}
	}
	return who
}

// startFromBuiltIn is the section of the roles page about extends.
const startFromBuiltIn = "\n### Start from a built-in\n\nWhen a built-in is nearly what you want, do not copy it. `extends` starts from it, and the file holds only what is different:\n\n```json\n{\n  \"type\": \"reviewer\",\n  \"description\": \"Follows each camp step on a wet night and finds where it goes wrong\",\n  \"extends\": \"smit-reviewer-what-if\",\n  \"who\": \"A camp leader who has packed up in the rain too many times.\",\n  \"check\": [\"A step that only works in daylight.\"]\n}\n```\n\n" +
	"- **Added to the built-in's:** `check`, `alwaysMust` and `references`. To have yours stand alone, name the list in `replace`, such as `\"replace\": [\"check\"]`.\n" +
	"- **Replaced when you set them:** `who`, `caresAbout`, `outOfScope`, `weight`, `disposition` and `reads`. Leave one out and the built-in's stays.\n" +
	"- **Only a new name:** set `type`, `description` and `extends`, and nothing else.\n" +
	"\nWhen the built-in gets better, so does your role. `smitten roles show <name>` prints the file and then the whole role filled in, as the reader gets it. To keep some of a list and drop a line of it, replace the list and write out the lines you keep. Use `members` (below) to put several readers in one.\n"

// replaceAGate is the section of the roles page about a workspace's or a doc's own gate.
const replaceAGate = "\n### Replace a gate\n\nA gate can be yours too, for the whole workspace or for one doc. The iterate skill asks for a gate by its name, and the closest file with that name wins, so give your file the gate's own name. This one, `roles/smit-reviewer-gate-skeptic.json`, is the built-in gate for the words with one more thing to stop for:\n\n```json\n{\n  \"type\": \"reviewer\",\n  \"description\": \"The gate for the words, and it stops for a step that only works in daylight\",\n  \"extends\": \"smit-reviewer-gate-skeptic\",\n  \"alwaysMust\": [\"A step that only works in daylight.\"]\n}\n```\n\n" +
	"- **Where:** the workspace's `roles/` for every doc, or a doc's own `roles/` for that doc alone. The doc's wins over the workspace's.\n" +
	"- **The look:** the same with `smit-reviewer-gate-layout`. `smit-reviewer-gate-combined` is made of the two, so it uses yours by itself.\n" +
	"- **Add, do not set `who`:** the built-in's `who` holds \"one quick look\" and \"report what is wrong, not what could be nicer\". Set your own and both are gone, so write them again.\n" +
	"- **Harder or gentler:** set `disposition` in that file. The `reviewerDispositionDefault` setting does not reach a gate.\n" +
	"- **Only the gate changes:** `smit-reviewer-skeptic` and `smit-reviewer-layout-checker` start from the built-in gates, never from yours.\n" +
	"- **Check it:** `smitten roles list --type reviewer` says `replaces the built-in` beside it. To go back, delete the file.\n"
