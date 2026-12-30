package settings

import (
	"slices"
	"strings"
)

// KeyDoc describes one setting for the generated reference page. Name is the key as it is
// written in a config file; Sub lists the keys inside an object. The table below sits beside
// allowed and the struct tags of Layer, Page, Colors, QR and Alias, and TestKeyDocsCoverTheCode
// fails when one of them has no row, or a row has no key.
type KeyDoc struct {
	Name  string
	Type  string
	Text  string
	Notes []string
	Sub   []KeyDoc
}

// OneValue says whether the setting holds one word or line, which config set can save. A list or a
// group of keys is written in the file.
func (k KeyDoc) OneValue() bool {
	return !strings.HasPrefix(k.Type, "object") && !strings.HasPrefix(k.Type, "list")
}

// LevelFiles names the file of each level, in cascade order from the least local.
var LevelFiles = map[Level]string{
	BuiltIn:    "built-in.smit.json, built into the program",
	User:       "user.smit.json in the user's config folder, or the file --config names",
	Workspace:  "work.smit.json in the workspace folder",
	Doc:        "doc.smit.json in the doc folder",
	Manuscript: "manuscript.smit.json in the version folder",
}

// Levels returns the five levels, least local first.
func Levels() []Level { return []Level{BuiltIn, User, Workspace, Doc, Manuscript} }

// AllowedKeys returns the top-level keys a level takes; any other key is unknown-field.
func AllowedKeys(l Level) []string { return append([]string(nil), allowed[l]...) }

// KeyLevels returns the levels that take a top-level key, least local first.
func KeyLevels(key string) []Level {
	var out []Level
	for _, l := range Levels() {
		for _, k := range allowed[l] {
			if k == key {
				out = append(out, l)
			}
		}
	}
	return out
}

// FormatList returns the format names the formats key accepts, in export order.
func FormatList() []string { return slices.Clone(FormatOrder) }

// KeyDocs is the table of every setting, top-level keys in alphabetical order.
var KeyDocs = []KeyDoc{
	{Name: "assets", Type: "list of {alias, path}",
		Text: "Image folders. An alias names a folder, and #pic(\"alias/file.png\") reads a file from it; a bare file name is searched through the aliases in order.",
		Notes: []string{
			"A relative path is read from the folder of the file that declares it; a leading ~ is the home folder.",
			"Unlike the other keys, assets are not merged. Every level's aliases are kept, listed from the most local level outward, and a bare name finds the first alias that holds it.",
			"The same alias at more than one level is fine only when each declaration is the same folder; otherwise vet reports alias-clash.",
			"The alias smitten is the built-in assets folder, added when the program finds one. The alias sections and every alias that starts with _ are reserved and refused.",
		},
		Sub: []KeyDoc{
			{Name: "alias", Type: "string", Text: "The name a #pic source starts with. Required."},
			{Name: "path", Type: "string", Text: "The folder. Required."},
		}},
	{Name: "authors", Type: "list of strings", Text: "The authors, written into the document properties of the pdf, png, svg and the booklets."},
	{Name: "colors", Type: "object",
		Text: "The colors a document carries over from its source, as \"#rrggbb\", set in a manuscript or shared by the whole workspace in work.smit.json. The theme draws them; a section never writes a color literal (vet reports color-literal).",
		Notes: []string{
			"Each key is replaced on its own, and named is merged name by name; a manuscript's own value wins over work.smit.json.",
			"A key left out changes nothing: the theme's own color stays.",
			"Headings and body text are never colored.",
		},
		Sub: []KeyDoc{
			{Name: "accent", Type: "#rrggbb", Text: "The rule above the footer and below the header. The smit-program, smit-brochure and smit-slides themes draw the bar at the top of each panel or slide with it, the smit-booklet theme the bar on the front cover, and the smit-card theme the thin rule under a label. A pptx takes no color from here."},
			{Name: "tableHeader", Type: "#rrggbb", Text: "The fill of a table's header row."},
			{Name: "tableHeaderText", Type: "#rrggbb", Text: "The text color of a table's header row."},
			{Name: "tableRule", Type: "#rrggbb", Text: "The table rule, 0.5pt wide. #e2e2e2 when unset."},
			{Name: "note", Type: "#rrggbb", Text: "The 3pt bar of the To-do note that #todo draws. #cccccc when unset."},
			{Name: "codeFill", Type: "#rrggbb", Text: "The background of a code block."},
			{Name: "named", Type: "object of name to #rrggbb", Text: "The swatches #swatch(\"name\") reads. A name is lowercase letters, digits and hyphens and starts with a letter."},
		}},
	{Name: "current", Type: "string", Text: "The version an export or a vet uses when none is named. Required; vet reports bad-option when it is missing or names a folder with no manuscript.smit.json."},
	{Name: "date", Type: "YYYY-MM-DD", Text: "The version's release date: {date} in the header and footer. When it is not set, {date} is the export date, or the date SOURCE_DATE_EPOCH gives. New versions start with the date they were made."},
	{Name: "default", Type: "string", Text: "The name in workspaces that smitten uses when it is not run inside a workspace and no --workspace is given."},
	{Name: "reviewerDispositionDefault", Type: `"easy", "fair", "hard" or "roast"`, Text: "The default reviewer disposition: how gently or bluntly the reviewers read. It is for each reviewer whose own file sets none. Every built-in reviewer sets its own, so this is for the readers you make, and not for one that extends a built-in. A disposition in the reviewer's file wins over it, and vet --disposition wins over both. The most local level that sets it wins. Unset, it is fair. Any other word is bad-option. What each one does: smitten roles man.",
		Notes: []string{"Set it in your own user.smit.json for every workspace on this computer, in work.smit.json for one workspace, in doc.smit.json for one doc or in manuscript.smit.json for one version.", "The gates do not take it, because one reads after every change. To change a gate, set disposition in a gate file of your own: Replace a gate in smitten roles man."}},
	{Name: "reviewerWeightDefault", Type: `"light", "standard" or "heavy"`, Text: "The default reviewer weight: how large a model reads. It is for each reviewer whose own file sets none. Every built-in reviewer sets its own, so this is for the readers you make, and not for one that extends a built-in. The most local level that sets it wins. Unset, it is standard. Any other word is bad-option. The model for each: smitten roles weights.",
		Notes: []string{"Set it in the same files as reviewerDispositionDefault. smitten vet <doc> puts a star before a weight or a disposition that is a default, and says which file set it.", "The gates do not take it."}},
	{Name: "formats", Type: "object of format to options or false",
		Text: "The formats an export makes. A format is listed to be made: " + FormatChoice() + "; any other name is bad-option. The built-in setting is {\"pdf\": {}, \"html\": {}}.",
		Notes: []string{
			"The levels add up: a doc makes the formats every level names. false in place of the options turns off one a less local level names, so {\"html\": false, \"epub\": {}} makes an epub and no html.",
			"A format's options are replaced whole by the most local level that names the format; options from less local levels are dropped.",
			"pdf-booklet prints the doc as a small book: half-size pages, two on each side of a sheet, in the order the folded stack needs. pdf-booklet-seq shows that book lying open: the same pages in reading order, with the options of pdf-booklet. png-booklet and png-booklet-seq are the sheets of each as pictures, with its options. pdf-booklet takes the options of pdf where it has none of its own, and a doc that lists pdf can be exported with --format png or any of the four booklets without listing it. #cover and #inner-cover in the text say which pages are its covers.",
			"png and svg start from the options of pdf, listed or not, and their own win: set papersize once, under pdf, and all three have the same page. When the pdf has a sheet, their page has its shape too, and only the pdf is made as large as the sheet.",
			"lang and papersize are read when the format goes through Typst, which is pdf, png, svg and the booklets. epub reads lang too, for the language the book is marked with. The code reads neither for the other formats. vet checks the pdf's papersize alone: it reports a name Typst does not know, and a size no page has. page is read for every format that has a header and footer.",
		},
		Sub: []KeyDoc{
			{Name: "page", Type: "object", Text: "A page object for this format alone, with the keys of the top-level page. It replaces the top-level page whole for this format. pdf, png, svg, the booklets and html take it; the other formats have no header or footer, so a page there is bad-option."},
			{Name: "lang", Type: "string", Text: "The text language Typst hyphenates and quotes by, and the language an epub is marked with. en when unset."},
			{Name: "folder", Type: "true or false", Text: "For html alone. false (the default) makes one <doc>-<version>.html with its pictures inside, easy to send. true keeps its pictures as files in the folder <doc>-<version>-assets/ beside it, for a website; md and adoc use the same folder. The style sheet and its fonts stay inside the page. smitten preview shows one file either way. In any other format it is bad-option."},
			{Name: "papersize", Type: "string", Text: "The paper size name Typst takes for the page. us-letter when unset. #set page in the doc wins over it, and so does a theme that sets its own page. For pdf-booklet it is the size of one page of the folded book, and two of them make the sheet: half of the pdf's paper when that is us-letter (us-digest) or a4 (a5), else the pdf's own. The other built-in themes (smit-booklet, smit-brochure, smit-card, smit-program and smit-slides) set their own page."},
			{Name: "sheet", Type: "string", Text: "For pdf alone. The paper the finished pdf comes out on: " + SheetChoice() + ". The file's name says it: <doc>-<version>-us-letter.pdf. The doc is laid out on papersize, grown in width or height to the shape of the sheet, and each page is then made as large as the sheet, so it fills it. For a small book to print on the paper you have: papersize us-digest, sheet us-letter. A picture that runs to the edges must be drawn as wide as the grown page (6.57 inches for that one) and placed in the middle; the small page then shows its middle. A theme that sets its own page does not grow it, and the page keeps an even margin on two sides. Links and bookmarks still work. When unset the pages stay their own size. smitten export --sheet makes one more pdf on another paper. In any other format it is bad-option."},
		}},
	{Name: "image", Type: "object",
		Text:  "The default width of a picture that #pic draws with no width or height, and how the caption of an image figure is set. A width, caption-size, caption-wrap, caption-width or caption-align on one call still wins; a QR code takes qr.size instead of width.",
		Notes: []string{"Taken at the manuscript level only. With no image.width a picture keeps its own size. With no caption key set, an image's caption stays Typst's own."},
		Sub: []KeyDoc{
			{Name: "width", Type: "length or percent", Text: "A number and pt, mm, cm, in, em or %, such as 12cm or 80%. Anything else is bad-option."},
			{Name: "captionSize", Type: "length", Text: "The font size of the caption of an image figure, such as 9pt. Unset, the caption keeps its own size. Anything else is bad-option."},
			{Name: "captionWrap", Type: "true or false", Text: "true (the default) wraps the caption inside the width of the picture (or captionWidth). false keeps it on one line, centered under the picture, and lets it run past the picture's width."},
			{Name: "captionWidth", Type: "length", Text: "The width the caption wraps at, such as 8cm. It may be wider than the picture; a caption wider than the room on the page wraps at the room. Anything else is bad-option."},
			{Name: "captionAlign", Type: "left or center", Text: "center (the default) centers the caption on the picture. left starts it at the picture's left edge. Anything else is bad-option."},
		}},
	{Name: "install", Type: "folder", Text: "The folder that holds the smitten program. The setup skill writes it when the program is not on PATH; no command reads it."},
	{Name: "iterator", Type: "name", Text: "The iterator iterate edits as, by name: a file in the doc's roles/, else in rolesDir, else a built-in iterator (smit-iterator-strunk-and-white or smit-iterator-plain-spoken). The most local level that sets it wins, and \"\" turns off one a less local level names. Unset, the edits have no persona. A name that is neither, or a role whose type is not iterator, is bad-option.",
		Notes: []string{"Set it in work.smit.json for the whole workspace, in doc.smit.json for one doc or in manuscript.smit.json for one version."}},
	{Name: "headers", Type: "object of name to text",
		Text:  "The workspace's own header templates, each a name and the text of page.header: a string, or a list of 2 or 3 strings. A page.header names one by its name. A template with a built-in's name (smit-header-nav, smit-header-nav-alt) replaces the built-in.",
		Notes: []string{"Taken in work.smit.json only; any other level rejects it as unknown-field. A template name is lowercase letters, digits and hyphens. smitten themes headers new writes one."}},
	{Name: "footers", Type: "object of name to text",
		Text:  "The workspace's own footer templates, as headers but for page.footer.",
		Notes: []string{"Taken in work.smit.json only. smitten themes footers new writes one."}},
	{Name: "links", Type: "object of name to URL",
		Text: "The web addresses the manuscript uses, each under a name that says in plain words what the page is. A section writes #go(\"name\")[text] for a link, or #qr(\"name\") or #pic(\"qr:name\") for a QR code of it, and the URL is written once, here.",
		Notes: []string{
			"Taken at the manuscript level only; any other level rejects it as unknown-field.",
			"A name is lower-case letters, digits and -, such as health-risk-factors or local-library-locator, never a cryptic one such as risk. A URL must hold ://. Anything else is bad-option.",
			"A #go or #qr name that links does not define is unknown-link in vet and stops an export. A name that no source uses is the warning unused-link. A string with :// in #qr or #pic(\"qr:...\") is still a literal URL.",
		}},
	{Name: "openCmdDefault", Type: "command",
		Text:  "The command smitten open and export --preview run for every file that preview names no command for. {file} in it is replaced by the path of the file, in quotes when it needs them; without {file} the path is added at the end. smitten config set openCmdDefault \"<command>\" saves it, and smitten open list shows some to choose from.",
		Notes: []string{"Taken in your own user.smit.json only. Unset, it is VS Code (code), else LibreOffice or OpenOffice (soffice) for an office file, else the computer's own app for the file, whichever is there.", "A format named in preview uses that command instead.", "It was called open until 0.0.38. The old name still works, with the warning moved-setting."}},
	{Name: "outDir", Type: "folder", Text: "The export folder, read from the workspace folder; it may also be an absolute path or start with ~. The built-in setting is exports.",
		Notes: []string{"Export refuses the workspace folder itself, and srcDir, rolesDir, themesDir, feedback/ and fonts/ and anything inside them, as bad-option. In a workspace file outDir is also checked against the other folder keys."}},
	{Name: "page", Type: "object",
		Text: "The header and footer printed on each page, and the pages left bare. A placeholder in the text is filled as the Placeholders section below says.",
		Notes: []string{
			"header, footer and skip are each replaced on their own by the most local level that sets them. A page object under formats replaces this one whole for its format.",
			"The pdf, png, svg and the booklets draw the header and footer from the theme. The html draws them as bars at the top and bottom of each level 2 section. The other formats have none. Of the built-in themes, only smit-default draws them.",
		},
		Sub: []KeyDoc{
			{Name: "header", Type: "string, list of 2 or 3 strings, or false", Text: "A string is left-aligned. A list of 2 is left and right; a list of 3 is left, center and right. false turns it off. A string of lowercase letters, digits and hyphens is the name of a header template (headers in work.smit.json, else a built-in such as smit-header-nav) and prints that template's text; a name that is nowhere is unknown-template. Any other string is the text itself."},
			{Name: "footer", Type: "string, list of 2 or 3 strings, or false", Text: "As header, with footers in work.smit.json."},
			{Name: "skip", Type: "list of first, toc", Text: "Pages left with no header and footer: first is page 1, toc is the pages the contents take (the pages of an #outline). Any other value is bad-option. The html honors first only."},
		}},
	{Name: "preview", Type: "object of format to command",
		Text:  "The command that smitten open and export --preview run for one format, instead of openCmdDefault: {\"pptx\": \"soffice {file}\"}. The name is a format, source or any file extension, such as csv.",
		Notes: []string{"Taken in your own user.smit.json only. A format it does not name uses openCmdDefault."}},
	{Name: "qr", Type: "object",
		Text:  "The default size of a QR code that #qr or #pic(\"qr:...\") draws, and how the caption under it is set. A size, caption-size, caption-wrap, caption-width or caption-align written on one call still wins.",
		Notes: []string{"Each key is replaced by the most local level that sets it; size is 2.5cm, captionSize is a ninth of the code's width, captionWrap is true, captionWidth is the code's width and captionAlign is center when none does. A QR code takes its caption keys from here, then from image.captionSize and so on. labelSize, labelWrap, labelWidth and labelAlign are the old names of the four caption keys and work as before; the caption key wins when both are set."},
		Sub: []KeyDoc{
			{Name: "size", Type: "length", Text: "The width of the whole picture, white border included; the code is about three quarters of that for a short link. A number and pt, mm, cm, in or em, such as 3cm or 1.25in. Anything else is bad-option."},
			{Name: "captionSize", Type: "length", Text: "The font size of the caption under a QR code, in the same units as size, such as 9pt. Unset, it is the code's rendered width divided by 9 (about 8pt for a 2.5cm code). Anything else is bad-option."},
			{Name: "captionWrap", Type: "true or false", Text: "true (the default) wraps the caption inside the width of the code, so a long link breaks over lines under it. false keeps the caption on one line, centered under the code, and lets it run past the code's width."},
			{Name: "captionWidth", Type: "length", Text: "The width the caption wraps at, in the same units as size, such as 6cm. It may be wider than the code, and it wins over the code's width when captionWrap is true. A caption wider than the room on the page wraps at the room. Unset, the caption wraps at the code's width. Anything else is bad-option."},
			{Name: "captionAlign", Type: "left or center", Text: "center (the default) centers the caption on the code, and a caption wider than the code runs past both sides. left starts the caption at the code's left edge. The code itself does not move. Anything else is bad-option."},
			{Name: "labelSize", Type: "length", Text: "The old name of captionSize."},
			{Name: "labelWrap", Type: "true or false", Text: "The old name of captionWrap."},
			{Name: "labelWidth", Type: "length", Text: "The old name of captionWidth."},
			{Name: "labelAlign", Type: "left or center", Text: "The old name of captionAlign."},
		}},
	{Name: "reviewers", Type: "list of names", Text: "The reviewers the review runs for this version, by name: a file in the doc's roles/, else in rolesDir, else a built-in reviewer. A name found nowhere is unknown-reviewer. A name may be a composite reviewer (a file with members): it is one reviewer wearing its members' hats. A role whose type is not reviewer, such as an iterator, is an error.",
		Notes: []string{"Taken at the manuscript level only. smitten roles list marks the roles the type fits."}},
	{Name: "proofreaders", Type: "object of kind to name", Text: "The proofreader iterate runs for each kind of round (intake, update or edit), by name: a file in the doc's roles/, else in rolesDir, else a built-in proofreader. A kind it does not name uses a file in one of those folders called after the kind, else the built-in smit-proofreader-<kind>. A named proofreader whose own kind differs is an error.",
		Notes: []string{"Taken at the manuscript level only. smitten vet <doc> --proofread <kind> prints the one chosen."}},
	{Name: "rolesDir", Type: "folder", Text: "The folder of the workspace's own role files, reviewers, proofreaders and iterators alike, one <name>.json file each. Default roles. A doc may hold roles of its own in a roles/ folder beside doc.smit.json, which this key does not rename."},
	{Name: "srcDir", Type: "folder", Text: "The folder that holds the docs. Default documents. \".\" is the workspace folder itself: each doc sits right beside exports/ and the other folders."},
	{Name: "systems", Type: "object of name to {agent}", Text: "Agent tools smitten install can write for, beyond the built-in claude: {\"mytool\": {\"agent\": \"MYTOOL.md\"}}. agent is the file name of its agent file. A name equal to a built-in system replaces it. smitten skills man lists them all."},
	{Name: "text", Type: "object",
		Text: "The font and the sizes of the text, over the theme's own. Every key is optional; one left out keeps what the theme does.",
		Notes: []string{
			"Each key is replaced on its own by the most local level that sets it, so a workspace can set the font for every doc and one doc its own sizes. smitten config shows each value and where it comes from.",
			"It is a starting point, not a lock: a #text(size: 18pt)[...] or a #set in a section still wins where it is written, and vet does not complain.",
			"It is used for pdf, png, svg, the booklets, html and epub. pptx takes its fonts and sizes from the theme's reference file; md, adoc and txt have none.",
			"A theme that writes a heading's size on the text itself, not with a set rule, keeps that size.",
		},
		Sub: []KeyDoc{
			{Name: "font", Type: "font name", Text: "The font of the text and the headings. An easy name of the basic set (smit-modern, smit-easy-read, smit-book, smit-headline or smit-code) or a font's own name, such as Inter. smitten install fonts downloads them, and smitten themes fonts list shows what is there. Put font files in the workspace's fonts/ folder to use your own, or name any font of the computer. A character the font lacks is drawn with the default font."},
			{Name: "size", Type: "length", Text: "The size of the body text, such as 11pt. A heading with no size of its own grows and shrinks with it. A number and pt, mm, cm or in; anything else is bad-option."},
			{Name: "h1", Type: "length", Text: "The size of a level 1 heading, as size."},
			{Name: "h2", Type: "length", Text: "The size of a level 2 heading."},
			{Name: "h3", Type: "length", Text: "The size of a level 3 heading."},
		}},
	{Name: "theme", Type: "string", Text: "The theme that lays the document out: a folder in the workspace's themesDir, else a built-in theme of that name (smit-default, smit-booklet, smit-brochure, smit-card, smit-program or smit-slides); a workspace theme with a built-in's name replaces it. The built-in setting is smit-default. A theme without the file a format needs is unknown-theme (template.typ for pdf, png and svg; style.css for html; reference.pptx for pptx)."},
	{Name: "themesDir", Type: "folder", Text: "The folder of the workspace's own themes, one folder each. Default themes."},
	{Name: "title", Type: "string", Text: "The title of the version, {title} in the header and footer. Required."},
	{Name: "web", Type: "object",
		Text: "How extract and docs new --source bring in a website.",
		Sub: []KeyDoc{
			{Name: "robots", Type: "true or false", Text: "true (the default) obeys the site's robots.txt, the file in which a site asks programs to stay out of some pages or to go slowly; a page it keeps out is on the list in website.json as skipped, with the reason. false does not read that file."},
		}},
	{Name: "workspaces", Type: "object of name to folder", Text: "The workspaces the user has registered; --workspace takes a name from it, and workspaces new adds one."},
}

// KeyDocFor returns the row of a top-level key.
func KeyDocFor(name string) (KeyDoc, bool) {
	for _, k := range KeyDocs {
		if k.Name == name {
			return k, true
		}
	}
	return KeyDoc{}, false
}
