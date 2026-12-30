package manual

import (
	"fmt"
	"strings"

	"smitten/internal/pool"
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
	b.WriteString("\n## The built-in reviewers\n\nEach looks for one kind of failure.\n\n| Reviewer | What it catches | When it runs | Inherits from | Weight | Reads | Source |\n| --- | --- | --- | --- | --- | --- | --- |\n")
	for _, r := range BuiltInReviewers {
		from, weight, reads := "-", "", "the text"
		if data, ok := starters.Get(starters.Roles, r.Name); ok {
			if role, _ := pool.ParseReviewer(data, r.Name, r.Name); role != nil {
				weight = role.Weight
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
		fmt.Fprintf(&b, "| `%s` | %s | %s | %s | %s | %s | %s |\n", r.Name, r.Catches, r.Runs, from, weight, reads, r.Source)
	}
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

// startFromBuiltIn is the section of the roles page about extends.
const startFromBuiltIn = "\n### Start from a built-in\n\nWhen a built-in is nearly what you want, do not copy it. `extends` starts from it, and the file holds only what is different:\n\n```json\n{\n  \"type\": \"reviewer\",\n  \"description\": \"Follows each camp step on a wet night and finds where it goes wrong\",\n  \"extends\": \"smit-reviewer-what-if\",\n  \"who\": \"A camp leader who has packed up in the rain too many times.\",\n  \"check\": [\"A step that only works in daylight.\"]\n}\n```\n\n" +
	"- **Added to the built-in's:** `check`, `alwaysMust` and `references`. To have yours stand alone, name the list in `replace`, such as `\"replace\": [\"check\"]`.\n" +
	"- **Replaced when you set them:** `who`, `caresAbout`, `outOfScope`, `weight` and `reads`. Leave one out and the built-in's stays.\n" +
	"- **Only a new name:** set `type`, `description` and `extends`, and nothing else.\n" +
	"\nWhen the built-in gets better, so does your role. `smitten roles show <name>` prints the file and then the whole role filled in, as the reader gets it. To keep some of a list and drop a line of it, replace the list and write out the lines you keep. Use `members` (below) to put several readers in one.\n"

// replaceAGate is the section of the roles page about a workspace's or a doc's own gate.
const replaceAGate = "\n### Replace a gate\n\nA gate can be yours too, for the whole workspace or for one doc. The iterate skill asks for a gate by its name, and the closest file with that name wins, so give your file the gate's own name. This one, `roles/smit-reviewer-gate-skeptic.json`, is the built-in gate for the words with one more thing to stop for:\n\n```json\n{\n  \"type\": \"reviewer\",\n  \"description\": \"The gate for the words, and it stops for a step that only works in daylight\",\n  \"extends\": \"smit-reviewer-gate-skeptic\",\n  \"alwaysMust\": [\"A step that only works in daylight.\"]\n}\n```\n\n" +
	"- **Where:** the workspace's `roles/` for every doc, or a doc's own `roles/` for that doc alone. The doc's wins over the workspace's.\n" +
	"- **The look:** the same with `smit-reviewer-gate-layout`. `smit-reviewer-gate-combined` is made of the two, so it uses yours by itself.\n" +
	"- **Add, do not set `who`:** the built-in's `who` holds \"one quick look\" and \"report what is wrong, not what could be nicer\". Set your own and both are gone, so write them again.\n" +
	"- **Only the gate changes:** `smit-reviewer-skeptic` and `smit-reviewer-layout-checker` start from the built-in gates, never from yours.\n" +
	"- **Check it:** `smitten roles list --type reviewer` says `replaces the built-in` beside it. To go back, delete the file.\n"
