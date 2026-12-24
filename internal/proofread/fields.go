package proofread

// FieldDoc describes one field of a proofreader file for the generated reference page. The table
// sits beside proofreaderFile, and TestFieldDocsCoverTheCode fails when a json tag of the file
// has no row, or a row has no tag.
type FieldDoc struct {
	Name    string
	Type    string
	Needed  bool // the file must set it
	Text    string
	Example string
}

// FieldDocs is the table of every field a proofreader file takes, in the order the page lists them.
var FieldDocs = []FieldDoc{
	{Name: "type", Type: `"proofreader"`, Needed: true,
		Text:    "What the role is. A proofreader file says \"proofreader\"; the kind beside it says which iterate run it checks.",
		Example: `"type": "proofreader"`},
	{Name: "description", Type: "text", Needed: true,
		Text:    "One line that says what the proofreader does. roles list shows it beside the name.",
		Example: `"description": "Compares an update with the last version, word for word"`},
	{Name: "kind", Type: `"intake", "update" or "edit"`, Needed: true,
		Text:    "The kind of iterate run the proofreader is for: intake (a source brought into Typst), update (the previous version's export against the new draft) or edit (a request about the current version). vet <doc> --proofread <kind> only picks a proofreader of that kind.",
		Example: `"kind": "update"`},
	{Name: "who", Type: "text", Needed: true,
		Text:    "Who the proofreader is, in a sentence. It opens the proofreader's role in the prompt.",
		Example: `"who": "A careful proofreader holding the old file beside the new export"`},
	{Name: "caresAbout", Type: "text", Needed: true,
		Text:    "What the proofreader cares about, as the question it asks of the two files.",
		Example: `"caresAbout": "Are the new words the old words?"`},
	{Name: "check", Type: "list of text", Needed: true,
		Text:    "What to look at, one item per line of the prompt. May be an empty list.",
		Example: `"check": ["A number, date, name or unit that changed"]`},
	{Name: "outOfScope", Type: "text", Needed: true,
		Text:    "What the proofreader leaves to others. A proofreader checks words, never how the pages look.",
		Example: `"outOfScope": "Style, wording quality and layout"`},
	{Name: "alwaysMust", Type: "list of text", Needed: true,
		Text:    "Problems the proofreader always reports as a must. May be an empty list.",
		Example: `"alwaysMust": ["Words lost from the old file that the rules above do not explain"]`},
}
