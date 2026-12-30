package pool

// FieldDoc describes one field of a reviewer file for the generated reference page. The table
// below sits beside reviewerFile, and TestFieldDocsCoverTheCode fails when a json tag of the
// file has no row, or a row has no tag.
type FieldDoc struct {
	Name    string
	Type    string
	Needed  bool // the file must set it
	Text    string
	Example string
}

// FieldDocs is the table of every field a reviewer file takes, in the order the page lists them.
var FieldDocs = []FieldDoc{
	{Name: "type", Type: `"reviewer"`, Needed: true,
		Text:    "What the role is. A reviewer file says \"reviewer\".",
		Example: `"type": "reviewer"`},
	{Name: "description", Type: "text", Needed: true,
		Text:    "One line that says what the reviewer does. vet lists it beside the reviewer's name.",
		Example: `"description": "Checks every date and number against the source"`},
	{Name: "extends", Type: "name of a built-in reviewer",
		Text: "Starts from a built-in reviewer, so the file holds only what is different. " +
			"`check`, `alwaysMust` and `references` are added after the built-in's own. `who`, `caresAbout`, `outOfScope`, `weight`, `disposition` and `reads` replace the built-in's when they are set, and are the built-in's when they are left out, so none of the fields below is required. " +
			"Only a built-in that is not a composite can be extended, and a file has `extends` or `members`, not both; anything else is `bad-option`. " +
			"`smitten roles show <name>` prints the file and then the role filled in, as the reader gets it.",
		Example: `"extends": "smit-reviewer-what-if"`},
	{Name: "replace", Type: "list of check, alwaysMust, references",
		Text:    "Only with `extends`: the lists where the file's own takes the place of the built-in's, not after it. The file must set each list it names.",
		Example: `"replace": ["check"]`},
	{Name: "members", Type: "list of {reviewer, weight}",
		Text: "Makes the file a composite: one agent that reads the manuscript once and wears each member's role as a hat. A member is a reviewer or another composite, named as anywhere else (a file in the doc's roles/, else in rolesDir, else a built-in; any other name is `unknown-reviewer`, and a composite that contains itself is `reviewer-cycle`). " +
			"A member's `weight` is a positive number and is required: a member's share of the agent's attention is its weight over the sum of its siblings' weights (weights 2 and 1 are shares of 2/3 and 1/3), and the effective share of a member inside a nested composite is the product of the shares down the tree. " +
			"It is not the model `weight` (light, standard or heavy): a larger share only tells the agent to spend more attention on that hat and never changes what is a must. " +
			"A composite sets its own `description`, `weight`, `disposition`, `reads` and `references`; a member's own `weight`, `disposition` and `reads` are ignored inside it, never merged. " +
			"A composite may set `who`, its own personality, which the prompt writes before the hats; it takes no `caresAbout`, `check`, `outOfScope` or `alwaysMust` (each member's role is its hat) and is `bad-option` when it sets one. " +
			"Every finding of a composite names its hat. `smitten roles show <name>` prints the file as written, the role filled in with every hat, and then the tree with each member's share and effective share.",
		Example: `"members": [{"reviewer": "smit-reviewer-fact-checker", "weight": 2}, {"reviewer": "your-reviewer", "weight": 1}]`},
	{Name: "weight", Type: `"light", "standard" or "heavy"`,
		Text:    "How large a model the reviewer needs. Every built-in sets its own. Left out of a reviewer you make, it is the `reviewerWeightDefault` of the manuscript, the doc, the workspace or your own `user.smit.json`, the closest first, and with none of those it is \"standard\". `smitten roles weights` lists the weights and the model each maps to.",
		Example: `"weight": "light"`},
	{Name: "disposition", Type: `"easy", "fair", "hard" or "roast"`,
		Text:    "The reviewer disposition: how gently or bluntly this reviewer reads, the same in every doc. Left out, it is that of the built-in it extends, else the `reviewerDispositionDefault` of the manuscript, the doc, the workspace or your own `user.smit.json`, the closest first, and with none of those it is \"fair\". `smitten vet <doc> --disposition <name>` sets it for one run. What each one does: `smitten roles man`.",
		Example: `"disposition": "hard"`},
	{Name: "reads", Type: `"manuscript", "export" or {"export": format}`,
		Text:    "What the reviewer reads: the manuscript text (the default) or an export of the document, as a pdf unless a format (" + ReadableChoice() + ") is named. A reviewer that reads a format the doc does not export is listed as skipped.",
		Example: `"reads": {"export": "html"}`},
	{Name: "who", Type: "text", Needed: true,
		Text:    "Who the reviewer is, in a sentence. It opens the reviewer's role in the prompt. A composite may set it as its own personality, and the prompt writes it before the hats; there it is optional.",
		Example: `"who": "A parent reading the guide before a campout"`},
	{Name: "caresAbout", Type: "text", Needed: true,
		Text:    "What the reviewer cares about, as the question it asks of the document.",
		Example: `"caresAbout": "Can I tell what to bring and where to be?"`},
	{Name: "check", Type: "list of text", Needed: true,
		Text:    "What to look at, one item per line of the prompt. May be an empty list.",
		Example: `"check": ["Every date has a year", "Every phone number is complete"]`},
	{Name: "outOfScope", Type: "text", Needed: true,
		Text:    "What the reviewer leaves to others, so findings do not overlap.",
		Example: `"outOfScope": "Layout and wording quality"`},
	{Name: "alwaysMust", Type: "list of text", Needed: true,
		Text:    "Problems the reviewer always reports as a must. May be an empty list.",
		Example: `"alwaysMust": ["A date that contradicts another date"]`},
	{Name: "references", Type: "list of paths",
		Text:    "Text files (.md or .txt, relative to the workspace) whose text is added to the prompt. Run extract first on any other kind of file. A missing file is `missing-reference`.",
		Example: `"references": ["notes/official-policy.txt"]`},
}
