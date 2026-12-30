package rules

// The rules that join in step 2, when reviewers and the vet command exist.
var (
	UnknownReviewer   = register("unknown-reviewer", Error, "A manuscript names a reviewer that is neither in the reviewers folder nor built in")
	ReviewerCycle     = register("reviewer-cycle", Error, "A composite reviewer contains itself, directly or through other composites")
	MissingReference  = register("missing-reference", Error, "A reviewer's reference file is missing")
	DeadFile          = register("dead-file", Warning, "A file in sections/ that no include names")
	DeadImage         = register("dead-image", Warning, "An image in the version's assets/ that nothing uses")
	DuplicateAsset    = register("duplicate-asset", Warning, "Two or more byte-identical images in the version's assets/")
	QRAsPicture       = register("qr-as-picture", Error, "A #pic whose image file is a QR code, instead of #pic(\"qr:<link>\")")
	UnusedAlias       = register("unused-alias", Warning, "An alias this manuscript or its doc declares that nothing uses")
	MissingAssetEntry = register("missing-asset-entry", Warning, "An image with no assets.smit.json entry, or an entry with no image")
	EmptyDoc          = register("empty-doc", Warning, "A doc that holds only headings, so its export is a page with a title")
	OpenTodo          = register("open-todo", Warning, "A line that starts with TODO:")
	UnknownLink       = register("unknown-link", Error, "A #go or #qr call names a link that links in manuscript.smit.json does not define")
	MovedSetting      = register("moved-setting", Warning, "A setting that this file no longer sets, or that has a new name; the message says what to do")
	UnusedLink        = register("unused-link", Warning, "A name in links in manuscript.smit.json that no #go, #qr or #pic(\"qr:...\") uses")
	UnusedPapersize   = register("unused-papersize", Warning, "A papersize for the pdf that no page has, because #set page in the doc or the theme sets the page itself")
	UncheckedIntake   = register("unchecked-intake", Warning, "A link or personal detail from intake that a person has not checked")
)
