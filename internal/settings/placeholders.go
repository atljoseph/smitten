package settings

// Placeholder is one word in braces that a page header or footer text may hold.
type Placeholder struct {
	Name string // without the braces
	Text string // what it becomes
	PDF  bool   // the html leaves it out: a page number means nothing on a web page
}

// Placeholders is the one list of what a header or footer text may hold. The html fill reads it
// (a PDF-only one is dropped with its " · "-separated piece), the generated reference reads it, and
// a test checks the smith-default theme's template swaps exactly these names.
var Placeholders = []Placeholder{
	{Name: "title", Text: "the manuscript's title"},
	{Name: "section", Text: "the title of the level 2 heading the page or the part is in; empty before the first one"},
	{Name: "top", Text: "a \"Top\" link to that heading; nothing before the first one"},
	{Name: "prev", Text: "a \"Previous\" link to the level 2 heading before that one; nothing on the first section"},
	{Name: "next", Text: "a \"Next\" link to the level 2 heading after that one; nothing on the last section (and before the first one it links to the first)"},
	{Name: "toc", Text: "a \"Table of Contents\" link to the first #outline, else to the heading labeled <contents>; nothing when the document has neither"},
	{Name: "version", Text: "the version folder's name, such as v1"},
	{Name: "date", Text: "the manuscript's date, else the export date, as YYYY-MM-DD"},
	{Name: "page", Text: "the page number", PDF: true},
	{Name: "pages", Text: "the number of pages", PDF: true},
}
