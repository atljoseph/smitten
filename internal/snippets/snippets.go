// Package snippets holds short pieces of Typst, one job each, that the syntax commands list, print and
// render. There are two branches, kept apart: the snippets in All are plain Typst, and an example in
// Examples uses what smitten adds.
package snippets

import (
	"embed"
	"slices"
)

//go:embed *.typ smitten
var files embed.FS

// The branches of syntax list.
const (
	Smitten = "smitten"
	Typst   = "typst"
)

// Snippet is one piece of plain Typst: the name syntax show takes, its type, its one line in syntax list,
// words syntax find matches that the line does not say, a note when there is something to know before
// using it, and whether it needs a whole page to show what it does.
type Snippet struct {
	Name, Type, Summary, Words, Note string
	FullPage                         bool
}

// Types are the types of the plain Typst snippets, in the order the list shows them.
var Types = []string{"tables", "layout", "forms", "links", "styling"}

const (
	restOfFile = "The set rule holds for the rest of the file."
	ownLabel   = "A label is one of a kind in a doc: rename "
)

// All lists the plain Typst snippets by type, in the order the page shows them.
var All = []Snippet{
	{Name: "table", Type: "tables", Summary: "A two-column price table with no lines.", Words: "menu price list align borderless"},
	{Name: "table-header", Type: "tables", Summary: "A table whose header row repeats on every page it runs on to.", Words: "long title row"},
	{Name: "table-spans", Type: "tables", Summary: "Cells that span rows and columns.", Words: "merge merged rowspan colspan join"},
	{Name: "table-rules", Type: "tables", Summary: "Choose which lines a table draws, with a heavier one under the header.", Words: "borders stroke hline total", Note: "The html draws the lines of its theme."},
	{Name: "table-loop", Type: "tables", Summary: "Build table rows from a list of data.", Words: "for array repeat generate"},
	{Name: "columns", Type: "layout", Summary: "Two columns of text with a column break.", Words: "newsletter newspaper colbreak", Note: "The html shows one column.", FullPage: true},
	{Name: "grid", Type: "layout", Summary: "Things side by side, in columns of unequal width.", Words: "two column beside sidebar"},
	{Name: "cards", Type: "layout", Summary: "Cards to cut apart along dashed lines.", Words: "flashcards coupon tickets dashed cut", Note: "The html loses the dashed lines."},
	{Name: "keep-together", Type: "layout", Summary: "Keep a heading and its list on one page.", Words: "orphan widow break breakable"},
	{Name: "box-note", Type: "layout", Summary: "A note set off by a bar at the left.", Words: "callout tip warning admonition aside", Note: "The html loses the bar."},
	{Name: "place", Type: "layout", Summary: "Pin text to a corner or the foot of the page.", Words: "absolute position float watermark stamp", Note: "The html puts the text where it stands in the file.", FullPage: true},
	{Name: "push-apart", Type: "layout", Summary: "Push text to the far side, with dot leaders, or to the foot of the page.", Words: "space fill spread justify leader dots", Note: "The html loses the space and the dots, so the two texts sit side by side.", FullPage: true},
	{Name: "bars", Type: "layout", Summary: "Bars drawn to scale beside their labels.", Words: "chart graph shapes rect plot", Note: "The html keeps the labels and loses the bars, so say the numbers in the labels."},
	{Name: "title-page", Type: "layout", Summary: "A centered title page of its own.", Words: "cover front", Note: "The html loses the space and the size.", FullPage: true},
	{Name: "big-text", Type: "layout", Summary: "Big text with the gap you choose under it.", Words: "heading title space spacing empty descent below block v", Note: "The gap after a paragraph grows with its text size. A #v() adds to that gap, and below: replaces it. The html loses the size and the gap."},
	{Name: "page-one-off", Type: "layout", Summary: "One page turned sideways, with its own margins.", Words: "landscape flipped rotate wide paper", FullPage: true},
	{Name: "form-lines", Type: "forms", Summary: "Blanks to fill in and signature lines.", Words: "form sign date underline field", Note: "The html puts each line under its words."},
	{Name: "tick-list", Type: "forms", Summary: "A to-do checklist: a list with boxes to tick.", Words: "checklist checkbox todo packing shopping", Note: restOfFile + " The html shows plain bullets."},
	{Name: "lists", Type: "forms", Summary: "Numbered, nested and term lists.", Words: "steps bullets ordered glossary definitions"},
	{Name: "figure-ref", Type: "links", Summary: "A captioned table the text refers to by label.", Words: "caption cross-reference number", Note: ownLabel + "<times>. The html says [times] where the pdf says Table 1."},
	{Name: "section-link", Type: "links", Summary: "A link to a heading in the same doc.", Words: "anchor jump internal cross-reference", Note: ownLabel + "<start>."},
	{Name: "footnote", Type: "links", Summary: "A footnote.", Words: "endnote source cite"},
	{Name: "quote", Type: "links", Summary: "A block quotation with its author.", Words: "blockquote attribution cite"},
	{Name: "heading-numbers", Type: "styling", Summary: "Numbered headings.", Words: "numbering sections chapters", Note: restOfFile + " The html shows no numbers."},
	{Name: "restyle", Type: "styling", Summary: "Change text, headings and one word with set and show rules.", Words: "font size small caps style", Note: "The rules hold for the rest of the file. To limit them, put them and their text inside #[ ]. The html keeps the small caps and loses the sizes."},
	{Name: "helper", Type: "styling", Summary: "Name a layout once with #let and use it again.", Words: "function variable macro reuse expression plus continue lines", Note: "Put an expression that runs over more than one line inside ( ): without them, a next line that starts with + is a numbered list. The html loses the space between the two."},
	{Name: "math", Type: "styling", Summary: "Math in a line and on its own line.", Words: "equation formula fraction"},
	{Name: "code", Type: "styling", Summary: "Code in a line and in a block.", Words: "monospace raw command listing"},
	{Name: "escapes", Type: "styling", Summary: "Write $, #, @ and other marks as text, and a ; after a call.", Words: "dollar hash backslash special characters semicolon"},
}

// Get finds a plain Typst snippet by its name.
func Get(name string) (Snippet, bool) {
	i := slices.IndexFunc(All, func(s Snippet) bool { return s.Name == name })
	if i < 0 {
		return Snippet{}, false
	}
	return All[i], true
}

// Example is one thing smitten adds, with one use of it: its name and its one line in syntax list, words
// syntax find matches that the line does not say, and what the file named SettingsFile holds for it.
type Example struct {
	Name, Summary, Words, SettingsFile, Settings string
	Landscape                                    bool
	Booklet                                      bool   // shown as the printed sheet of the folded booklet
	Note                                         string // a line under the code, for what the result does not say
	Options                                      []Option
}

// Option is one thing the call takes, in a line for a person; syntax show has the whole of it.
type Option struct{ Name, Text string }

// Examples has one for each thing smitten adds.
var Examples = []Example{
	{Name: "pic", Summary: "A picture from an assets folder, with its alt text and caption.", Words: "image photo picture figure caption png jpg", Options: []Option{
		{"width:, height:", "The size. Without them, the image.width setting, if there is one."},
		{"alt:", "The words for people who cannot see the picture. Without it, the ones in assets.smit.json."},
		{"caption:", "The text under it. Without it, the one in assets.smit.json; none shows nothing."},
		{"caption-size:", "The text size of the caption, such as 9pt."},
		{"caption-wrap:", "false keeps the caption on one line."},
		{"caption-width:", "How wide the caption may be, such as 6cm. Without it, as wide as the picture."},
		{"caption-align:", "left or center."},
		{"margin:", "On a QR code, 0 leaves its white border out."},
	}},
	{Name: "go", Summary: "A link by the name manuscript.smit.json gives its address.", Words: "url web address hyperlink", SettingsFile: "manuscript.smit.json",
		Settings: "\"links\": {\n  \"usda-safe-temperatures\": \"https://www.fsis.usda.gov/food-safety/safe-food-handling-and-preparation/food-safety-basics/safe-temperature-chart\"\n}", Options: []Option{
			{"[text]", "The words of the link. Without them, the address shows."},
		}},
	{Name: "qr", Summary: "The QR code of a link, with the link under it.", Words: "scan barcode link code", Options: []Option{
		{"size:", "How wide the picture is, its white border included; the code is about three quarters of that. Without it, the qr.size setting, or 2.5cm."},
		{"margin:", "0 leaves the white border out, so size is exactly the code."},
		{"caption:", "The text under it. Without it, the link; none shows nothing."},
		{"alt:, caption-size:, caption-wrap:, caption-width:, caption-align:", "As for pic."},
	}},
	{Name: "todo", Summary: "A To-do note.", Words: "note missing reminder unfinished"},
	{Name: "landscape", Summary: "A wide table or picture on landscape pages of its own.", Words: "wide table sideways rotate", Landscape: true},
	{Name: "cover", Summary: "The front or back cover of the folded booklet.", Words: "booklet book front back outside page mark blank white fold", Booklet: true, Note: coverNote, Options: []Option{
		{"\"front\"", "This page is the front cover."},
		{"\"back\"", "This page is the back cover."},
	}},
	{Name: "inner-cover", Summary: "The inside of the front or back cover of the folded booklet.", Words: "booklet book inside page mark blank white fold endpaper", Booklet: true, Note: coverNote, Options: []Option{
		{"\"front\"", "This page is the inside of the front cover."},
		{"\"back\"", "This page is the inside of the back cover."},
	}},
	{Name: "inner-cover-opposite", Summary: "The page that faces the inside of the front or back cover of the open booklet.", Words: "booklet book facing beside spread page mark blank white fold", Booklet: true,
		Note: "The other pages of the book go before the one marked here. Only the booklet changes: smitten export <doc> --format pdf-booklet.", Options: []Option{
			{"\"front\"", "This page faces the inside of the front cover."},
			{"\"back\"", "This page faces the inside of the back cover."},
		}},
	{Name: "swatch", Summary: "A color by the name manuscript.smit.json gives it.", Words: "color colour fill palette", SettingsFile: "manuscript.smit.json",
		Settings: "\"colors\": {\n  \"named\": {\"paper\": \"#f4f4f2\", \"paper-edge\": \"#b9b9b4\"}\n}"},
	{Name: "contents", Summary: "The label that {toc} in a header or footer links to when there is no #outline.", Words: "toc table of contents outline"},
	{Name: "assets.smit.json", Summary: "The file that holds the alt text and caption of each picture in its folder.", Words: "alt text caption accessibility pictures", SettingsFile: "assets.smit.json",
		Settings: "{\n  \"pot.png\": {\n    \"alt\": \"A steaming pot of chili with beans, sour cream and herbs, a wooden spoon, and a red chili pepper on the front\",\n    \"caption\": \"A pot of chili\"\n  }\n}"},
}

// coverNote goes with both cover marks, which make one sheet together.
const coverNote = "The other pages of the book go between the two insides. Only the booklet changes: smitten export <doc> --format pdf-booklet."

// Text returns the Typst of a snippet in All.
func Text(name string) string { return read(name + ".typ") }

// ExampleText returns the Typst of an example in Examples.
func ExampleText(name string) string { return read("smitten/" + name + ".typ") }

// Picture is the file name and the bytes of the picture the examples place.
func Picture() (name string, data []byte) { return "pot.png", []byte(read("smitten/pot.png")) }

// PictureEntry is the assets.smit.json that goes with Picture.
func PictureEntry() string {
	return Examples[slices.IndexFunc(Examples, func(x Example) bool { return x.SettingsFile == "assets.smit.json" })].Settings
}

func read(name string) string {
	b, err := files.ReadFile(name)
	if err != nil {
		panic(err) // a name in a table with no file; TestEveryEntryHasAFile
	}
	return string(b)
}
