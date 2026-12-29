package assemble

// LibFunc describes one function the author lib defines, for the generated reference page.
// TestLibDocsCoverTheLib reads the #let names out of Lib and fails when one has no row, or a
// row has no #let.
type LibFunc struct {
	Name      string
	Signature string
	Text      string
	Pdf       string // what it does in the pdf, booklet, booklet-seq, png and svg
	Other     string // what it does in every other format, and in vet
}

// LibFuncs is the author-facing table of lib functions. The names that start with smitten- are
// the lib's own and are not listed.
var LibFuncs = []LibFunc{
	{Name: "pic", Signature: `#pic(src, alt: auto, caption: auto, caption-size: auto, caption-wrap: true, caption-width: auto, caption-align: center, margin: auto, ..args)`,
		Text:  "Places an image. src is `alias/file` or a bare file name of an image in a declared assets folder, or `qr:` followed by a link, a URL or a name from links, for a QR code of that link. Any other argument goes to Typst's image(), so width: and height: work. A picture with neither takes the image.width setting when the manuscript sets one. alt and caption default to the alt and caption of the image's entry in assets.smit.json; an alt or caption passed in the call wins. A caption makes the picture a figure. A QR code takes the link as its alt text, and has a caption under it, centered and kept on the same page as the code: exactly what the call wrote after `qr:`, the name from links or the URL, never shortened. A caption: in the call still makes a figure, with that text inside it. A caption of none or \"\" shows nothing under a picture or a QR code (a QR code with no caption: keeps its link text; an image with no caption shows none). The code is as wide as the qr.size setting says, 2.5cm when none is set, when neither width nor height is given. The four caption options style the text under a QR code and the caption of an image figure. caption-size: is the font size, a Typst length such as 9pt; without it the qr.captionSize or image.captionSize setting applies, and without that a QR code's text follows the code (its rendered width divided by 9, about 8pt for a 2.5cm code and twice that for a 5cm one, whatever width: or height: the call gives) and an image keeps the caption's own size. caption-wrap: true (the default, or the captionWrap setting) wraps the caption inside the width of the code or picture, breaking a long link that has no spaces between its characters; caption-wrap: false keeps one line, centered under the picture, which may run past its width. caption-width: is a Typst length such as 6cm at which the caption wraps instead of the picture's width (or the captionWidth setting); it may be wider than the picture, and a caption wider than the room on the page wraps at the room. With caption-wrap: false the caption stays on one line and caption-width has no effect. caption-align: left starts the caption at the picture's left edge; center (the default, or the captionAlign setting) centers it on the picture, so a wider caption runs past both sides. An image figure with none of the options set keeps Typst's own caption. The picture itself never moves. A call beats the setting, and the setting beats the default. The settings are qr.captionSize and so on for a QR code, then image.captionSize and so on. The old names label-size:, label-wrap:, label-width: and label-align: and the settings qr.labelSize, qr.labelWrap, qr.labelWidth and qr.labelAlign still work with the same meaning; when both are given, the caption name wins.",
		Pdf:   "An unknown image, or a qr: link the program did not find in the document, stops the export with \"smitten: no image <src>\" or \"smitten: no qr <url>\".",
		Other: "The Pandoc read that the other formats and vet use skips an unknown source and gives nothing; the vet command reports the unknown source. Words placed on a picture, a #pic and then a #place in one box, block or rect, or on a #page that holds nothing else, become one picture with the words on it and in its alt text; with a link among the words, and in txt, they stay text under the picture. It cannot measure or lay out, so the caption text of a QR code there is a plain paragraph with the same text right after the code, at the document's own text size; caption-size:, caption-wrap:, caption-width: and caption-align: (and the old label- names) are accepted and have no effect."},
	{Name: "go", Signature: `#go(name)[text]`,
		Text:  "A link to the URL that links in manuscript.smit.json gives name, shown as text. With no text, #go(\"name\") shows the URL itself, as #link(url) does. name must be a plain string in the call. A name links does not define is unknown-link in vet and stops an export.",
		Pdf:   "A Typst link to the URL; an unknown name stops the export with \"smitten: no link <name>\".",
		Other: "A link; txt puts the URL after the text. The Pandoc read skips an unknown name and gives nothing; the vet command reports it."},
	{Name: "qr", Signature: `#qr(url, size: 2.5cm, margin: auto, ..args)`,
		Text:  "The QR code of a link: shorthand for #pic(\"qr:\" + url, width: size, ..args), so it takes alt:, caption:, caption-size:, caption-wrap:, caption-width:, caption-align: (the old label- names still work) and every other pic option, and has the same caption under it. size is the width of the whole picture, with the white border a scanner needs, so the code itself is smaller: about three quarters of it for a short link. The border is four squares of the code on each side, and margin: 0 leaves it out, so size is exactly the code; then keep white space around it yourself, or it may not scan. The other formats keep the border. It defaults to the qr.size setting (2.5cm when none is set). The link must be a plain string in the call: either a URL (it holds ://) or a name from links in manuscript.smit.json, and then the code encodes that name's URL.",
		Pdf:   "As pic.",
		Other: "As pic."},
	{Name: "todo", Signature: `#todo(body)`,
		Text:  "A To-do note: the text \"To do:\" in bold, then the body.",
		Pdf:   "A block the theme draws with a bar at the left, colored by colors.note.",
		Other: "html and epub give a div of class todo; md, adoc and txt give a quote."},
	{Name: "landscape", Signature: `#landscape(body)`,
		Text:  "Puts a wide table or image on landscape pages. You mark it; smitten never measures or guesses. A table longer than one page runs on across landscape pages and repeats its header row if it is built with table.header. The text before and after returns to the portrait page. Example: `#landscape[#table(columns: 3, table.header([Column A], [Column B], [Column C]), [Cell 1], [Cell 2], [Cell 3])]`.",
		Pdf:   "The body sits on its own landscape pages. Margins, header and footer stay as the theme sets them (they are not turned), and the text size does not change.",
		Other: "The other formats show the body as written, on the same page as the rest."},
	{Name: "cover", Signature: `#cover(side)`,
		Text:  "Marks a page as the front or back cover of the folded booklet: `#cover(\"front\")` or `#cover(\"back\")`. Write it first on its page, above the page's own #page or right after #pagebreak(). Nothing is counted or guessed: the mark moves with its page. In the booklet a marked cover is always on the outside, and its inside is the page #inner-cover marks, or white when no page is marked.",
		Pdf:   "The booklet starts a new page at the mark and puts that page on the cover. A folded book needs a multiple of 4 pages, so white ones are added to reach it, before the inside of the back cover when the back is marked and at the end when it is not. The export says which pages of the booklet are white. Two pages with the same mark, or one page with two, stop it. The pdf, png and svg show nothing and keep their order. A side that is not \"front\" or \"back\" stops the export.",
		Other: "Nothing."},
	{Name: "inner-cover", Signature: `#inner-cover(side)`,
		Text:  "Marks a page as the inside of a cover of the folded booklet: `#inner-cover(\"front\")` or `#inner-cover(\"back\")`. Write it as #cover. The cover of that side must be marked too.",
		Pdf:   "As cover: the booklet puts the page on the inside of that cover, however many pages the book has. Without its #cover the booklet stops.",
		Other: "Nothing."},
	{Name: "inner-cover-opposite", Signature: `#inner-cover-opposite(side)`,
		Text:  "Marks the page that faces the inside of a cover when the folded booklet lies open: `#inner-cover-opposite(\"front\")` or `#inner-cover-opposite(\"back\")`. Write it as #cover. The cover of that side must be marked too. At the front, the page after the inside of the cover faces it with no mark. At the back, white pages can come between the two, and this mark keeps them together.",
		Pdf:   "As cover: the booklet puts the page beside the inside of that cover, and at the back the white pages go before it. Without its #cover the booklet stops.",
		Other: "Nothing."},
	{Name: "swatch", Signature: `#swatch(name)`,
		Text:  "The color that colors.named gives name, for a fill or a stroke. An unknown name is unknown-swatch in vet.",
		Pdf:   "Reads the color from the settings; an unknown name stops the export with \"smitten: unknown swatch <name>\".",
		Other: "Gives black, since Pandoc cannot read the settings."},
}
