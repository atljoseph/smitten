// Package smitten wires the subcommands into one binary. Only Main calls os.Exit; the root main.go calls it.
package smitten

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	listassets "smitten/cmd/smitten/assets/list"
	newasset "smitten/cmd/smitten/assets/new"
	"smitten/cmd/smitten/compare"
	"smitten/cmd/smitten/config"
	listdocs "smitten/cmd/smitten/docs/list"
	newdoc "smitten/cmd/smitten/docs/new"
	"smitten/cmd/smitten/export"
	"smitten/cmd/smitten/extract"
	addimage "smitten/cmd/smitten/image/add"
	convertimage "smitten/cmd/smitten/image/convert"
	listimages "smitten/cmd/smitten/image/list"
	removeimage "smitten/cmd/smitten/image/remove"
	showimage "smitten/cmd/smitten/image/show"
	updateimage "smitten/cmd/smitten/image/update"
	"smitten/cmd/smitten/install"
	"smitten/cmd/smitten/iterations"
	"smitten/cmd/smitten/qr"
	listqr "smitten/cmd/smitten/qr/list"
	"smitten/cmd/smitten/reviews"
	roleslist "smitten/cmd/smitten/roles/list"
	rolesnew "smitten/cmd/smitten/roles/new"
	rolleshow "smitten/cmd/smitten/roles/show"
	roleweights "smitten/cmd/smitten/roles/weights"
	"smitten/cmd/smitten/search"
	skillscmd "smitten/cmd/smitten/skills"
	syntaxcmd "smitten/cmd/smitten/syntax"
	syntaxtemplates "smitten/cmd/smitten/syntax/templates"
	newcolor "smitten/cmd/smitten/themes/colors/new"
	fontscmd "smitten/cmd/smitten/themes/fonts"
	newfooter "smitten/cmd/smitten/themes/footers/new"
	themesgallery "smitten/cmd/smitten/themes/gallery"
	newheader "smitten/cmd/smitten/themes/headers/new"
	listthemes "smitten/cmd/smitten/themes/list"
	newtheme "smitten/cmd/smitten/themes/new"
	pagetextcmd "smitten/cmd/smitten/themes/pagetext"
	showthemes "smitten/cmd/smitten/themes/show"
	"smitten/cmd/smitten/tidy"
	"smitten/cmd/smitten/vet"
	listworkspaces "smitten/cmd/smitten/workspaces/list"
	newworkspace "smitten/cmd/smitten/workspaces/new"
	showworkspace "smitten/cmd/smitten/workspaces/show"
	"smitten/internal/catalog"
	"smitten/internal/cli"
	"smitten/internal/manual"
	"smitten/internal/reference"
	"smitten/internal/session"
	"smitten/internal/settings"
	"smitten/internal/tools"
	"smitten/internal/version"
)

// command is one entry of the registry: the table that maps a name to its package.
type command struct {
	Summary string // one short line: what smitten help and the tables list
	Detail  string // the rest: shown under the summary in --help, in commands.md and as Cobra's Long
	Usage   string
	// JSONShape is the top-level shape of the command's --json output, written "{key, key}" or
	// "array of {key, key}"; a nested object is "key {key, key}". Empty when it has no --json.
	JSONShape string
	Flags     []cli.Flag // name, type, default and text of each flag
	Run       func(args []string, io cli.IO) int
}

var commands = map[string]command{
	"export": {
		Summary: "Exports every doc, one doc, or one version, in all formats or one, to the folder given with --out",
		Detail:  "With no --out the folder is the workspace's outDir folder (exports/ when unset). The files are <doc>/<doc>-<version>.<format>.",
		Usage:   "export [<doc> [<version>]] [--format pdf] [--ppi <n>] [--per-image <n>] [--out <folder>] [--preview] [--watch] [--all-versions] [--workspace <name or folder>] [--config <path>]",
		Flags:   export.Flags,
		Run:     export.Run,
	},
	"preview": {
		Summary: "Exports a doc to html in a stable temp folder (smitten-preview/ of the temp folder) and with --watch keeps it current",
		Detail:  "It is export <doc> with --format html (and --watch when given), so it works when the doc lists only pdf. Prints the file URL of the html file as its first line and its path as its second; open the URL in a browser. Without --watch it writes the html once and ends; with --watch it rebuilds on each change until Ctrl+C, and the person presses reload after a save (the page does not refresh itself). The folder stays in place. A theme with no " + settings.ThemeFile("html") + " cannot make html and exits 2: use export <doc> --watch for the formats it makes (smitten themes list shows them).",
		Usage:   "preview <doc> [<version>] [--watch] [--workspace <name or folder>] [--config <path>]",
		Flags:   export.PreviewFlags,
		Run:     export.RunPreview,
	},
	"open": {
		Summary: "Opens a doc's finished file, or any file, or prints the command that would",
		Detail:  "It makes nothing. --print only prints the command, such as code /path/to/doc.pdf, to run or change yourself. For a doc it opens the PDF, or the first other format there is, of the current version or the one named; --format picks one. With no finished file it exits 1 and prints the export command. --file opens any other file and needs no workspace. The command is for VS Code (code), else LibreOffice or OpenOffice (soffice) for Word, PowerPoint and Excel files, else the computer's own app, whichever is there. To choose your own, use smitten config set openCmdDefault \"open -a Preview {file}\", which saves it in your own user.smit.json. preview there picks one by format and wins over it. A workspace's settings are not used. smitten open list shows commands to choose from.",
		Usage:   "open <doc> [<version>] [--format <format>|source] [--print] [--workspace <name or folder>] [--config <path>] | open --file <path> [--print] [--config <path>]",
		Flags:   export.OpenFlags,
		Run:     export.RunOpen,
	},
	"open list": {
		Summary:   "Lists commands to choose from for the open setting, for this computer or another system",
		Detail:    "With no system it lists the ones for this computer. {file} stands for the path of the file. It opens nothing. All of them:\n\n" + export.OpenExamplesText(),
		Usage:     "open list [mac|windows|linux|all] [--json] [--config <path>]",
		JSONShape: "array of {system, command, opens}",
		Flags:     export.OpenListFlags,
		Run:       export.RunOpenList,
	},
	"vet": {
		Summary:   "Runs rule checks, confirms Pandoc can read the manuscript, finds dead files and lists matching feedback entries",
		Detail:    "It also lists the configured reviewers (the manuscript's reviewers) with their composed prompts, for the review skill. A review runs those by default, or only the ones the person names; with none configured it runs a default set (roles man). --no-feedback leaves feedback out.",
		Usage:     "vet [<doc> [<version>]] [--json] [--no-feedback] [--reviewer <name>] [--disposition <easy|fair|hard|roast>] [--workspace <name or folder>] [--config <path>]",
		JSONShape: "{doc, version, contextHash, context, ok, errors, warnings, feedback, reviewers: array of {name, from, reads, description, weight, weightFrom, disposition, dispositionFrom, composite, members, prompt, skipped}, noReviewers}",
		Flags:     vet.Flags,
		Run:       vet.Run,
	},
	"reviews list": {
		Summary:   "Lists the review runs of a version (one folder per run): whether each is closed, and the findings files it holds",
		Detail:    "A run is <version>/reviews/<run>/: one findings file per reviewer and a run.json saying whether the run is closed. A run folder with no run.json is open. --open lists only the runs still to answer, which is how review loads its memory before a round; --closed lists only the ones it closed. A run.json that cannot be read or does not fit the schema is listed as open and reported. With --json the report goes to stderr, since stdout holds the one JSON document.",
		Usage:     "reviews list [--doc <doc>] [--version <version>] [--open | --closed] [--json] [--workspace <name or folder>] [--config <path>]",
		JSONShape: "array of {doc, version, run, closed, findings}",
		Flags:     reviews.ListFlags,
		Run:       reviews.RunList,
	},
	"reviews show": {
		Summary:   "Prints one review run in full: its status and every findings file it holds, each checked against the findings schema",
		Detail:    "It exits 1 and lists every schema problem when a file does not fit, so a run is checked before a round acts on it. The check-off at the end says of each finding whether it is done, failed, rejected, later or open, and names the round files whose fixes quote it. With --json each findings file is the file's own keys.",
		Usage:     "reviews show <doc> <version> <run> [--json] [--workspace <name or folder>] [--config <path>]",
		JSONShape: "{doc, version, run, closed, closedOn, reviewers: array of {file, findings}, checkoff: array of {reviewer, issue, state, rounds}, errors}",
		Flags:     reviews.ShowFlags,
		Run:       reviews.RunShow,
	},
	"reviews save": {
		Summary:   "Writes one reviewer's findings file into a review run after checking it against the findings schema; --run names the run",
		Detail:    "Without --run the run is named with the current day and time to the second, so a run is never named by hand. config <doc> <version> --json prints nextRun, the name a run saved at that moment would take: a second may pass before the save, so take the run name from what the save prints, not from the preview. The file keeps its own bytes, and its reviewer key must be the --reviewer name. A file that does not fit the schema is refused and nothing is written.",
		Usage:     "reviews save <doc> <version> --reviewer <name> --file <path> [--run <run>] [--json] [--workspace <name or folder>] [--config <path>]",
		JSONShape: "{reviewer, run, file, path}",
		Flags:     reviews.SaveFlags,
		Run:       reviews.RunSave,
	},
	"reviews close": {
		Summary:   "Closes a review run: writes run.json with closed and the day it was closed, so reviews list --open leaves it out",
		Detail:    "The run is over: its findings are answered or set aside. A run already closed keeps its first day. A run.json that cannot be read exits 2 and is left alone. reviews reopen puts it back in the open list.",
		Usage:     "reviews close <doc> <version> <run> [--json] [--workspace <name or folder>] [--config <path>]",
		JSONShape: "{doc, version, run, closed, closedOn, path}",
		Flags:     reviews.CloseFlags,
		Run:       reviews.RunClose,
	},
	"reviews reopen": {
		Summary:   "Opens a closed review run again: run.json says closed false, so reviews list --open lists it once more",
		Detail:    "The day it was closed on goes with the close, not the reopen; run.json keeps only \"closed\": false.",
		Usage:     "reviews reopen <doc> <version> <run> [--json] [--workspace <name or folder>] [--config <path>]",
		JSONShape: "{doc, version, run, closed, closedOn, path}",
		Flags:     reviews.ReopenFlags,
		Run:       reviews.RunReopen,
	},
	"iterations list": {
		Summary:   "Lists the iteration rounds of a version (one file per round of iterate): the round number and whether the round was clean",
		Detail:    "A round is <version>/iterations/<run>.json. Listed oldest first, which is the order a round answers the one before it. A round file that does not fit the schema is listed with what it holds and reported. With --json the report goes to stderr, since stdout holds the one JSON document.",
		Usage:     "iterations list [--doc <doc>] [--version <version>] [--json] [--workspace <name or folder>] [--config <path>]",
		JSONShape: "array of {doc, version, file, round, clean}",
		Flags:     iterations.ListFlags,
		Run:       iterations.RunList,
	},
	"iterations show": {
		Summary:   "Prints one iteration round in full, checked against the round schema: what it was for, what changed and whether vet was clean",
		Detail:    "It exits 1 and lists every schema problem when the file does not fit. With --json the round is the file's own keys.",
		Usage:     "iterations show <doc> <version> <file> [--json] [--workspace <name or folder>] [--config <path>]",
		JSONShape: "{doc, version, file, round, errors}",
		Flags:     iterations.ShowFlags,
		Run:       iterations.RunShow,
	},
	"iterations save": {
		Summary:   "Writes one iteration round file after checking it against the round schema; --run names the file, or it is named with the time",
		Detail:    "Without --run the file is named with the current day and time to the second. config <doc> <version> --json prints nextRun, the name a round saved at that moment would take: a second may pass before the save, so take the name from what the save prints, not from the preview. A file that does not fit the schema is refused and nothing is written, and so is a name another round of the version already has: a round is never replaced.",
		Usage:     "iterations save <doc> <version> --file <path> [--run <run>] [--json] [--workspace <name or folder>] [--config <path>]",
		JSONShape: "{file, path}",
		Flags:     iterations.SaveFlags,
		Run:       iterations.RunSave,
	},
	"workspaces new": {
		Summary: "Creates a workspace in the folder given, or turns an existing folder into one, and registers it under --name; skips files already there",
		Detail:  "A workspace is work.smit.json, documents/ for the docs, and empty roles/ and themes/ folders. The built-in roles are used without a copy, and roles new copies one to change. The folder names are settings in work.smit.json. --install-agent writes what smitten install agent claude writes, so the folder carries its own rules file instead of a ~ install.",
		Usage:   "workspaces new <folder> [--name <name>] [--from <workspace>] [--config <path>] [--install-agent]",
		Flags:   newworkspace.Flags,
		Run:     newworkspace.Run,
	},
	"docs new": {
		Summary: "Starts a new doc in the workspace's srcDir folder (documents/ when unset), or copies a version into a new draft",
		Detail:  "With --source it starts the doc from a file or a website: it keeps the original, writes extracted/ and copies the images. For a website, --source is its address; smitten extract man says which pages come in. Use extract first to see the list and to add or skip pages: docs new then takes the pages extract saved and reads only what is missing.",
		Usage:   "docs new <doc> --as <label> [--from <version> | --template <name>] [--title <text>] [--source <file or address>] [--workspace <name or folder>] [--config <path>]",
		Flags:   newdoc.Flags,
		Run:     newdoc.Run,
	},
	"roles new": {
		Summary:   "Writes <name>.json in the workspace's rolesDir folder, or in a doc's own roles/ with --doc, copied from the role --from names",
		Detail:    "A role is a template for an agent: a reviewer, a proofreader or an iterator, every file saying its type (roles man says what each is). This makes a full copy; to inherit from a built-in instead and write only what is different, make the file with extends (roles man, \"Start from a built-in\"). --name and --from are both required. --from is looked up in the --doc doc, the workspace, then the built-ins (roles list names them, such as smit-reviewer-what-if), then the other docs; <doc>/<name> names one doc's own role; with --type <type> the donor must be that type and the donor list is held to it. " + newStopDetail,
		Usage:     catalog.NewUsage("roles new"),
		JSONShape: newJSONShape,
		Flags:     rolesnew.Flags,
		Run:       rolesnew.Run,
	},
	"themes new": {
		Summary:   "Writes --name <name> as the theme folder themes/<name>/ (themesDir) in the workspace, copied from the theme --from names",
		Detail:    "A theme is how a document looks, not an agent. Set \"theme\": \"<name>\" in the manuscript to use it. vet and export hold its template.typ to the unsafe-code rules. --name and --from are both required. --from is looked up as a manuscript or doc's, the global, the workspace's, then a built-in (smit-default, smit-booklet, smit-brochure, smit-card, smit-program, smit-slides). " + newStopDetail,
		Usage:     catalog.NewUsage("themes new"),
		JSONShape: newJSONShape,
		Flags:     newtheme.Flags,
		Run:       newtheme.Run,
	},
	"themes list": {
		Summary:   "Lists themes (how a document looks; not an agent): the built-ins, each with its formats and files; --json is the form to parse",
		Detail:    "Each built-in shows the formats it can make and its files. " + scopeDetail("themes", markedFolder),
		Usage:     "themes list [--workspace <name or folder> | --all-workspaces] [--doc <doc>[/<version>]] [--json] [--config <path>]",
		JSONShape: "{builtIn, workspaces}",
		Flags:     listthemes.Flags,
		Run:       listthemes.Run,
	},
	"extract": {
		Summary: "Reads a source (PDF, DOCX, PPTX, HTML or a website) into text chunks, images and extract.json in a temp folder or --out",
		Detail: "It reads a PDF in Go and a DOCX, PPTX or HTML through Pandoc, and writes extract.json, the chunk-NN.md files and images/ into the folder; for all but a PDF also draft.typ, the whole source as Typst, and sections/, the same cut at the headings into one file per part; the folder is the one line it prints. With no --out it is smitten-extract/<name> in the temp folder. A --out folder that exists and is not empty is exit 1 and nothing is written: extract never wipes a folder it did not make. A type it does not read, or a file it cannot open, is exit 2 and names the types it reads. " +
			"A source that starts with http:// or https:// is a website. It follows the links from that page to every page under the same address (at most 50 pages, or --max; 10 links deep, one a second), keeps the main content of each without menus, header and footer, and makes one part of each page. It never logs in. With --look it opens only the start page, or the pages in --add, prints their links in the order of the page, nested lists indented, each with its words, its address and whether it is in, and stops; a site begun that way brings in only the pages named with --add, also with docs new --source. The pages are kept in the temp folder smitten-website, one folder per address, with website.json: every page seen and whether it is in, failed, skipped or undecided, with the reason, and the gaps, links in the text to pages that are not in. Run it again to go on after a stop, to try the failed pages again, or with --add and --skip to settle the undecided ones; pages already in are not read again. To read a site from the start, run tidy first. A page that needs a login, or that a script draws, is saved from the browser and brought in as an HTML file. It obeys robots.txt unless the web.robots setting is false. A site with no page that can be brought in is exit 1.",
		Usage: "extract <file or address> [--out <folder>] [--look] [--add <addresses>] [--skip <addresses>] [--max <n>] [--config <path>]",
		Flags: extract.Flags,
		Run:   extract.Run,
	},
	"compare": {
		Summary: "Compares the words of two files and prints one JSON object with the word counts, the loss and the passages that differ",
		Detail:  "It reads both files as extract reads them, cleans them the same way, and counts as lost the words of the first that the second lacks, order aside. flag is true when the loss is over 5% or more than 2 words. Lines it drops before the count are listed and not counted as loss: furniture, a line on at least half the pages of one side and on at least three of them, and repeatedHeaders, a run of lines a page repeats word for word from the page before and a single line near the top of a page that repeats a line of an earlier page. It reads pdf, docx, pptx, html, md and txt; a type it does not read is exit 2 and names them. It exits 0 whatever it finds: the loss is data, not an error.",
		Usage:   "compare <file-a> <file-b> [--config <path>]",
		Flags:   compare.Flags,
		Run:     compare.Run,
	},
	"qr encode": {
		Summary: "Writes a link or any text as a QR code PNG (black on white, error correction M) to the file given with --out",
		Detail:  "It is the same picture an export draws; it prints the path. Empty or too long text, or no --out, exits 2 and writes nothing.",
		Usage:   "qr encode <text> --out <file.png> [--config <path>]",
		Flags:   qr.EncodeFlags,
		Run:     qr.RunEncode,
	},
	"qr decode": {
		Summary:   "Decodes a QR code from an image (PNG, JPEG or GIF) to its link, printed on one line",
		Usage:     "qr decode <image> [--json] [--config <path>]",
		JSONShape: "{link}",
		Flags:     qr.Flags,
		Run:       qr.RunDecode,
	},
	"tidy": {
		Summary:   "Removes each version's extracted/ folder, preview and extract leftovers, and any .smit-tmp-* or .smit-old-* a crash left",
		Detail:    "It never removes sources/, manuscripts, finished edition files, feedback, reviews or iterations. --dry-run lists what it would remove.",
		Usage:     "tidy [--dry-run] [--json] [--workspace <name or folder>] [--config <path>]",
		JSONShape: "{dryRun, paths}",
		Flags:     tidy.Flags,
		Run:       tidy.Run,
	},
	"search": {
		Summary:   "Finds words in the text of your docs and prints the file, line, heading and some of the text",
		Detail:    "It reads the text as a reader sees it, so it finds a phrase that has bold, a link or a line break in it, and leaves out the Typst around the words; strings, captions and comments are text too. Any case matches, and more than one word is one phrase. It looks in the current version of each doc and prints one place per paragraph, list item or table cell, at most 20 (--limit), then how many there are and in which docs the rest are. --in looks in the reviews, the settings or the notes instead. A doc or workspace it cannot read gets a note on stderr. It exits 0 when it finds something and 1 when it does not; --json exits 0 both ways. It takes no files and no piped text: for those, use grep.",
		Usage:     "search <words> [--in sections|reviews|settings|notes] [--doc <doc>[/<version>]] [--workspace <name or folder> | --all-workspaces] [--regex] [--limit <n>] [--json] [--config <path>]",
		JSONShape: "{total, hits: array of {workspace, doc, version, file, line, heading, text}}",
		Flags:     search.Flags,
		Run:       search.Run,
	},
	"docs list": {
		Summary:   "Prints the workspace and its folder, then a table of its docs, one line per version; --json is the form to parse",
		Detail:    "Each line is the doc's name (what other commands take), the version (* marks the current one of a doc with several), its date as written (or -), the formats export makes for it with no --format, and its title. --paths prints its folder and its export folder (or (not exported)) instead. Filtered by words that must all be in the doc name or title; no match prints a note on stderr and exits 0. smitten search looks in the text of the docs.",
		Usage:     "docs list [<words>...] [--paths] [--json] [--workspace <name or folder>] [--config <path>]",
		JSONShape: "array of {doc, version, current, title, formats, date, exports}",
		Flags:     listdocs.Flags,
		Run:       listdocs.Run,
	},
	"roles list": {
		Summary:   "Lists the roles — the agent templates: reviewers, proofreaders and iterators: the built-ins with their types and descriptions; --json is the form to parse",
		Detail:    "Each line says the role's type; a proofreader says the iterate run its kind is for. A composite reviewer (one agent wearing several members' hats) is marked (composite), and one that inherits from a built-in is marked (extends <built-in>). --type reviewer, proofreader or iterator lists only that type. " + scopeDetail("roles", markedFile),
		Usage:     "roles list [--type <type>] [--workspace <name or folder> | --all-workspaces] [--doc <doc>[/<version>]] [--json] [--config <path>]",
		JSONShape: "{builtIn: array of {name, type, source, description, kind, composite, extends, replacesBuiltIn, usedBy}, workspaces}",
		Flags:     roleslist.Flags,
		Run:       roleslist.Run,
	},
	"workspaces list": {
		Summary:   "Prints the workspaces the user's user.smit.json registers, in name order, each with its folder, and marks the default; --json is the form to parse",
		Usage:     "workspaces list [--json] [--config <path>]",
		JSONShape: "{default, workspaces}",
		Flags:     listworkspaces.Flags,
		Run:       listworkspaces.Run,
	},
	"workspaces show": {
		Summary:   "Prints a workspace as a tree of its docs and their version folders in version order (v1, v1.1, v2, v10)",
		Detail:    "Each doc is in its documents folder, and the doc's current version is marked current. --current prints only each doc's current version.",
		Usage:     "workspaces show <name or folder> [--current] [--json] [--config <path>]",
		JSONShape: "{workspace, docs: array of {doc, current, versions}}",
		Flags:     showworkspace.Flags,
		Run:       showworkspace.Run,
	},
	"config": {
		Summary:   "Prints the settings the cascade gives for a doc or version, which file set each, and the docs of the workspace",
		Detail:    "It names the settings files it read, least local first, then each value with the level that set it and the levels it won over: (from doc, over workspace, built-in). With a doc, --json also has doc and version, which say whose settings these are, and with a version it has nextRun. smitten config set changes one.",
		Usage:     "config [<doc> [<version>]] [--json] [--workspace <name or folder>] [--config <path>]",
		JSONShape: "{workspace, userConfig, levels, settings, outDir, srcDir, feedback, rolesDir, themesDir, docs}",
		Flags:     config.Flags,
		Run:       config.Run,
	},
	"config set": {
		Summary: "Saves one setting: your own for every workspace on this computer, or a workspace's, a doc's or a version's",
		Detail:  "smitten config list shows each setting, whether config set saves it, and where it goes. What you name picks the file. With no --workspace and no --doc it is your own user.smit.json, even inside a workspace. --workspace <name or folder> is that workspace's work.smit.json. --doc <doc> is the doc's doc.smit.json and --doc <doc>/<version> is the version's manuscript.smit.json, in the workspace you are in or the one --workspace names. It takes a setting that is one word or one line, such as reviewerDispositionDefault, openCmdDefault or theme; one that holds a list or a group, such as formats or page, you write in the file (smitten config show <setting> has the shape). \"\" takes the setting out of that file. A setting that file does not take, or a value smitten can tell is wrong, changes nothing. The rest of the file stays as it is, comments too. For openCmdDefault, put the whole command in quotes with {file} where the path goes; without {file} the path goes at the end.",
		Usage:   "config set <setting> \"<value>\" [--workspace <name or folder>] [--doc <doc>[/<version>]] [--config <path>]",
		Flags:   config.SetFlags,
		Run:     config.RunSet,
	},
	"version": {
		Summary:   "Prints smitten's version, when the binary was built (UTC) and for which system and processor",
		Detail:    "Then it prints pandoc and typst each with its version and full path, or that it is not found or too old. Always exits 0 (--version does the same).",
		Usage:     "version [--json]",
		JSONShape: "{smitten, buildTime, os, arch, pandoc: {version, path, lowest, status}, typst: {version, path, lowest, status}}",
		Flags:     versionFlags,
		Run:       runVersion,
	},
	"start-here": {
		Summary: "Prints the command for each common task and the tree of every command, or the set-up guide when no workspace is found",
		Detail:  "The starting point for a session: with a workspace it prints a short table of common tasks, each with its command or skill, then the tree of where every command lives, the same tree the agent block carries. With none — no --workspace, none up the current folder and none in the user's user.smit.json — it prints the first-run and set-up guide instead, which walks a new person through finding smitten, checking Pandoc and Typst, making a workspace and showing a real PDF. smitten install deps closes with the same guide.",
		Usage:   "start-here [--workspace <name or folder>] [--config <path>]",
		Flags:   startHereFlags,
		Run:     startHereRun,
	},
}

// heading is one block of the help: its title, what is in it, and the top-level names under it, in order.
type heading struct {
	Title string
	Text  string
	Names []string
}

// helpGroups is the order of smitten --help and of commands.md. Every command sits under one heading.
var helpGroups = []heading{
	{"Library", "what your docs use", []string{"docs", "search", "workspaces", "assets", "image", "qr", "themes", "roles", "syntax"}},
	{"Workbench", "working on a doc, in order", []string{"extract", "config", "preview", "open", "vet", "reviews", "iterations", "compare", "export"}},
	{"Utilities", "help and setup", []string{"start-here", "man", "skills", "install", "tidy", "version"}},
}

// group is a command with verbs (docs list, docs new, docs man): its summary, its verbs in help
// order and, when it has a man verb, the text that verb prints.
type group struct {
	Summary string
	Verbs   []string
	Man     func(c cli.IO, config string) string
}

var groups = map[string]group{
	"install":    {"Put a few agent rules into a folder for an agent tool, download fonts, or report the tool deps: install agent, install fonts, install deps.", []string{"agent", "fonts", "deps", "man"}, nil},
	"docs":       {"Find docs and versions, start a doc or a new draft.", []string{"list", "new", "man"}, static(manual.Docs)},
	"assets":     {"The folders of pictures a doc draws from: list them, declare one, with the alias a doc writes in #pic.", []string{"list", "new", "man"}, static(reference.AssetsMan)},
	"image":      {"The pictures in the assets folders: list, show, add, update, remove. And convert, resize or crop any picture file.", []string{"list", "show", "add", "update", "remove", "convert", "man"}, nil},
	"roles":      {"The agent roles — reviewers, proofreaders and iterators: list them, show one, make your own, list the weights.", []string{"list", "show", "new", "weights", "man"}, static(manual.Roles)},
	"reviews":    {"The review runs of a version: what each reviewer found, and whether the run is closed.", []string{"list", "show", "save", "close", "reopen", "man"}, nil},
	"iterations": {"The rounds iterate ran on a version: what each was for, what changed and whether it was clean.", []string{"list", "show", "save", "man"}, nil},
	"themes":     {"How a document looks: list, show or make one, see them all in a PDF, and the fonts, colors, headers and footers they use.", []string{"list", "show", "gallery", "new", "fonts list", "fonts gallery", "fonts man", "colors list", "colors new", "colors man", "headers list", "headers gallery", "headers new", "headers man", "footers list", "footers gallery", "footers new", "footers man", "man"}, static(manual.Themes)},
	"workspaces": {"The folders that hold your docs: list them, show the docs and versions of one, make one.", []string{"list", "show", "new", "man"}, static(manual.Workspaces)},
	"syntax":     {"What you can write in a section: what smitten adds to Typst, and snippets of plain Typst. List them, find one, see it.", []string{"list", "show", "find", "try", "gallery", "templates list", "templates show", "templates gallery", "man"}, static(reference.SyntaxMan)},
	"qr":         {"List the QR codes of the manuscripts, encode a link into a QR image, or decode one back to its link.", []string{"list", "encode", "decode", "man"}, nil},
	"skills":     {"The instructions Claude follows to run smitten: list them, show one; install explains how to put them in a folder.", []string{"list", "show", "man"}, skillscmd.Man},
}

// groupDetail is what a group says beyond its summary: shown in its --help, as its Long in Cobra and
// in its man. The summary stays one line.
var groupDetail = map[string]string{
	"install": "install deps shows how to get Pandoc and Typst and closes with the first-run guide.",
	"assets":  "smitten image list, show, add, update and remove work on the pictures in them.",
	"qr":      "A doc draws one with #qr(\"https://...\", size: 3cm) or #pic(\"qr:https://...\"): every export encodes it from the text. The size is the width of the whole picture, with the white border a scanner needs, so the code itself is smaller: about three quarters of it for a short link. The border is four squares of the code on each side, and margin: 0 leaves it out, so the size is exactly the code; then keep white space around it yourself, or it may not scan.",
}

// markedFile and markedFolder end the workspace block of a list: the tier's own entry that has a
// built-in's name replaces it.
const (
	markedFile   = ", a file with a built-in's name marked (replaces the built-in)"
	markedFolder = ", a folder with a built-in's name marked (replaces the built-in)"
)

// scopeDetail is the text the lists of roles and themes share about --workspace and
// --all-workspaces.
// newStopDetail and newJSONShape are the text of the new commands that need a donor.
const (
	newStopDetail = "With no --name the usage is shown (exit 2). With no --from nothing is written: the valid donors are listed on stderr, one per line as name, source type (built-in, global, workspace, doc or manuscript) and source name (the workspace, the doc or doc/version, or built-in), a name two sources hold once, with the nearest (exit 2); with --json that stop is one JSON object on stdout instead. A copy that works prints the path as text. A name that exists is exit 1 and nothing changes."
	newJSONShape  = "{error, donors: array of {name, type, source}}"
)

func scopeDetail(nouns, marked string) string {
	return "With --workspace a blank line, ---, a blank line and that workspace's own " + nouns + " follow, each with the docs that use it" + marked +
		". With --all-workspaces every registered workspace in name order, each under == workspace <name>. With neither flag the built-ins only (the current folder is not read)."
}

// showDetail is the text the show commands of roles and themes share.
func showDetail(shown string) string {
	return "The tiers are the built-in, then the workspace's own file of that name marked (replaces the built-in). Each shows " + shown +
		", then the versions that use it. A name that is neither exits 2 and prints nothing."
}

// templateListDetail is the text the headers list and the footers list share.
func templateListDetail(one, many string) string {
	return "A manuscript, doc or work.smit.json picks one with \"" + one + "\": \"<name>\". The list is the built-ins. With --workspace a blank line, ---, a blank line and the " + many +
		" of that workspace's work.smit.json follow, each with the docs that use it, a template with a built-in's name marked (replaces the built-in). " +
		"With --all-workspaces every registered workspace in name order, each under == workspace <name>. With --doc <doc>[/<version>] only what that version uses, by tier. " +
		"With none of these the built-ins only (the current folder is not read). --json is the form to parse."
}

// templateNewDetail is the text the headers new and the footers new share.
func templateNewDetail(one, many string) string {
	return "With --from <doc>[/<version>] it copies from that version's own page." + one + " instead. Set \"" + one + "\": \"<name>\" in the page of a manuscript, doc or work.smit.json to use it. " +
		"The rest of the file is kept as written, and a name already in " + many + " is left as it is (exit 1)."
}

// static adapts a manual text that does not depend on the machine.
// subs are commands that take a doc and also have verbs: vet rules list, export formats list,
// config list. The doc names list, show, set, man, rules and formats are reserved for them.
var subs = map[string]group{
	"export": {"", []string{"formats list", "man"}, static(reference.ExportMan)},
	"vet":    {"", []string{"rules list", "rules show", "man"}, static(reference.VetMan)},
	"config": {"", []string{"set", "list", "show", "man"}, static(reference.ConfigMan)},
	// preview, open, extract, compare and tidy are single commands with no group; their man is the text
	// the command table already holds, so --help, commands.md and the man are one text.
	"preview": {"", []string{"man"}, commandMan("preview")},
	"open":    {"", []string{"list", "man"}, commandMan("open")},
	"extract": {"", []string{"man"}, commandMan("extract")},
	"compare": {"", []string{"man"}, commandMan("compare")},
	"tidy":    {"", []string{"man"}, commandMan("tidy")},
	// man runs bare (the whole manual) and has list and show; it has no man of its own.
	"man": {"", []string{"list", "show"}, nil},
}

// subNouns are the nouns under themes that have a man verb: their summary, in man list,
// and the text of their man, in the order the manual holds them (after themes).
var subNouns = map[string]group{
	"themes fonts":   {"The fonts a document can use: list them, see them all in one PDF, and download more.", nil, static(manual.Fonts)},
	"themes colors":  {"The colors the themes read: list them, with each default and whether a manuscript can change it; name your own.", nil, static(manual.Colors)},
	"themes headers": {"The header templates, the text of page.header named once and used by many docs: list them, see them in a PDF, make your own.", nil, static(manual.Headers)},
	"themes footers": {"The footer templates, the text of page.footer named once and used by many docs: list them, see them in a PDF, make your own.", nil, static(manual.Footers)},
}

var subNounOrder = []string{"themes fonts", "themes colors", "themes headers", "themes footers"}

// manOnly are the topics that have a man and are no command. settings is the reference of the
// settings keys; the command that prints the settings a doc resolves to is config, and there is no
// `smitten settings`. So it holds no verbs and no entry of the command table: man list names it and
// `smitten man show settings` reads it.
var manOnly = map[string]group{
	"settings": {"The settings smitten reads: the file of each level, the order they cascade and one line per key; config show prints a key in full.", nil, static(reference.SettingsMan)},
	// intake is the record the intake skill writes into a version brought in from an old file. The
	// skill writes it and vet reads it back, so there is no `smitten intake` either.
	"intake":      {"The record intake.smit.json holds: what came in from the old file, what could not be read, and what a person has still to check.", nil, static(reference.IntakeMan)},
	"folders":     {"The folders and files smitten names in a workspace, a doc and a version, and what each settings file holds.", nil, static(reference.FoldersMan)},
	"role-fields": {"What a reviewer, a proofreader and an iterator file may hold, field by field, with an example of each.", nil, static(manual.RoleFields)},
	"words":       {"The words smitten uses in its own sense, such as round and review run, and what each means.", nil, static(manual.WordsMan)},
	"setup":       {"Setting up your computer to write docs: Pandoc and Typst, VS Code with its extensions, and LibreOffice.", nil, func(cli.IO, string) string { return manual.Setup }},
	"logs":        {"Where smitten logs the commands it ran, one file per day, and how to turn that off.", nil, logsMan},
}

// manOnlyOrder is where man list puts them, after the topics of the command tree.
var manOnlyOrder = []string{"settings", "folders", "role-fields", "intake", "words", "setup", "logs"}

// verbed is the group of a name that has verbs, whether it is a group or a command with verbs.
func verbed(name string) (group, bool) {
	if g, ok := groups[name]; ok {
		return g, true
	}
	g, ok := subs[name]
	return g, ok
}

// topicGroup is the group of a man topic: a group, a command with verbs, a subtopic of themes, or a
// topic that has a man and is no command.
func topicGroup(t string) (group, bool) {
	if g, ok := verbed(t); ok {
		return g, true
	}
	if g, ok := subNouns[t]; ok {
		return g, true
	}
	g, ok := manOnly[t]
	return g, ok
}

func static(f func() string) func(cli.IO, string) string {
	return func(cli.IO, string) string { return f() }
}

// commandMan is the man of one command that has no group of its own. verbMan reads groups; this
// reads the command table, so the man of preview, open, extract, compare and tidy is the summary, the
// usage and the detail --help and commands.md already print, and the three cannot drift apart.
func commandMan(name string) func(cli.IO, string) string {
	return func(c cli.IO, config string) string {
		cmd := commands[name]
		title := strings.ToUpper(name[:1]) + name[1:]
		var b strings.Builder
		fmt.Fprintf(&b, "# %s\n\n%s\n\n```\nsmitten %s\n```\n", title, cmd.Summary, cmd.Usage)
		if cmd.Detail != "" {
			fmt.Fprintf(&b, "\n%s\n", cmd.Detail)
		}
		return b.String()
	}
}

var manFlags = []cli.Flag{{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json (only skills man reads it, for skillSystems)"}}

// verbMan is the man of a group with no manual of its own: its summary, then each verb's
// usage and summary, as the commands table has them, then tail when there is one.
func verbMan(noun string, tail func(c cli.IO, config string) string) func(cli.IO, string) string {
	return func(c cli.IO, config string) string {
		g := groups[noun]
		var b strings.Builder
		fmt.Fprintf(&b, "# %s\n\n%s\n", strings.ToUpper(noun[:1])+noun[1:], strings.TrimSpace(g.Summary+" "+groupDetail[noun]))
		for _, v := range g.Verbs {
			if cmd, ok := commands[noun+" "+v]; ok && v != "man" {
				fmt.Fprintf(&b, "\n## smitten %s %s\n\n`smitten %s`\n\n%s.\n", noun, v, cmd.Usage, cmd.Summary)
				if cmd.Detail != "" {
					fmt.Fprintf(&b, "\n%s\n", cmd.Detail)
				}
			}
		}
		if tail != nil {
			b.WriteString(tail(c, config))
		}
		return b.String()
	}
}

// fileTail is the "a whole file" section of the man of the two commands that save a file of their
// own shape: the man shows one whole file that fits the schema, so a shape is read rather than
// guessed from what the save refuses.
var fileTail = map[string]func(cli.IO, string) string{
	"reviews":    static(reference.FindingsExample),
	"iterations": static(reference.RoundExample),
}

func init() {
	for _, n := range []string{"install", "image", "qr", "reviews", "iterations"} {
		g := groups[n]
		g.Man = verbMan(n, fileTail[n])
		if n == "install" {
			g.Man = verbMan(n, func(c cli.IO, config string) string {
				return "\n## Systems\n\nA system is a name for a tool and the file name of its agent file. Add your own with `systems` in user.smit.json; a custom system with a built-in's name replaces it. On this machine:\n\n```\n" + install.Table(c, config) + "```\n"
			})
		}
		groups[n] = g
	}
}

func init() {
	all := map[string]group{}
	for n, g := range groups {
		all[n] = g
	}
	for n, g := range subs {
		all[n] = g
	}
	for n, g := range subNouns {
		all[n] = g
	}
	for n, g := range all {
		if g.Man == nil {
			continue
		}
		g := g
		commands[n+" man"] = command{
			Summary: "Prints the manual for " + n + ", in the terminal",
			Usage:   n + " man [--config <path>]",
			Flags:   manFlags,
			Run: func(args []string, c cli.IO) int {
				fs := cli.NewFlagSet(n+" man", manFlags)
				pos, err := cli.Parse(fs, args)
				if err != nil || len(pos) > 0 {
					c.Errf("%s man: takes only --config", n)
					return 2
				}
				c.Outf("%s", strings.TrimRight(manual.Stamp(g.Man(c, fs.Lookup("config").Value.String())), "\n"))
				return 0
			},
		}
	}
	for _, k := range reference.Kinds() {
		k := k
		commands[k.Cmd+" list"] = command{
			Summary:   "Lists the " + k.Name + ", one line per entry: its name and a short summary; --json is the form to parse",
			Usage:     k.Cmd + " list [--json]",
			JSONShape: "array of {name, summary}",
			Flags:     skillscmd.ListFlags,
			Run:       func(args []string, c cli.IO) int { return reference.RunList(k, skillscmd.ListFlags, args, c) },
		}
		commands[k.Cmd+" show"] = command{
			Summary: "Prints the full text of each entry named, the same text the page holds (spaces or commas between names)",
			Detail:  "A name that is not listed prints nothing and exits 2.",
			Usage:   k.Cmd + " show <name>...",
			Run:     func(args []string, c cli.IO) int { return reference.RunShow(k, args, c) },
		}
	}
	commands["config list"] = command{
		Summary:   "Lists every setting: what it holds, which settings files take it, and whether config set saves it",
		Detail:    "CONFIG SET is yes for a setting that smitten config set saves, and no for one you write in the file. GOES IN names the levels that take it: user is your own user.smit.json, for every workspace on this computer. The last lines say which flag of config set picks each level.",
		Usage:     "config list [--json]",
		JSONShape: "array of {name, configSet, levels, holds, summary}",
		Flags:     skillscmd.ListFlags,
		Run:       func(args []string, c cli.IO) int { return reference.RunSettingsList(skillscmd.ListFlags, args, c) },
	}
	commands["syntax list"] = command{
		Summary:   "Lists what you can write in a section, in two branches: what only works in smitten, and snippets of plain Typst",
		Detail:    "Alone it prints the branches, list typst prints the types, and list typst <type>, list smitten and list all print the entries. With --json it is always the entries: all of them, or those of the branch and type named.",
		Usage:     "syntax list [smitten | typst [<type>] | all] [--all] [--json]",
		JSONShape: "array of {branch, type, name, summary}",
		Flags:     syntaxcmd.ListFlags,
		Run:       syntaxcmd.RunList,
	}
	commands["syntax find"] = command{
		Summary:   "Searches both branches for entries that hold every word given, also by words the list does not show, such as checkbox or merge",
		Detail:    "It exits 1 when nothing matches; with --json that is an empty array and exit 0.",
		Usage:     "syntax find <words> [--json]",
		JSONShape: "array of {branch, type, name, summary}",
		Flags:     syntaxcmd.FindFlags,
		Run:       syntaxcmd.RunFind,
	}
	commands["syntax try"] = command{
		Summary: "Renders one entry to PNG, one file per page, in smitten-gallery/ of the temp folder, and prints the paths",
		Detail:  "An entry of the typst branch is made by Typst alone, with nothing of smitten; one of the smitten branch by smitten export. smitten tidy removes the folder.",
		Usage:   "syntax try <name>",
		Run:     syntaxcmd.RunTry,
	}
	commands["syntax gallery"] = command{
		Summary: "Makes a PDF of one branch or both, with the code at the left and the result at the right, and prints its path",
		Usage:   "syntax gallery [typst|smitten|all] [--out <file.pdf>]",
		Flags:   syntaxcmd.GalleryFlags,
		Run:     syntaxcmd.RunGallery,
	}
	commands["syntax templates list"] = command{
		Summary:   "Lists the Typst templates smitten carries, one line each: name, kind, lines and source; --json is the form to parse",
		Usage:     "syntax templates list [--json]",
		JSONShape: "array of {name, kind, version, license, source, lines, theme, bare, colors}",
		Flags:     syntaxtemplates.ListFlags,
		Run:       syntaxtemplates.RunList,
	}
	commands["syntax templates show"] = command{
		Summary: "Prints the template named in full, the whole .typ file; with --out writes it to that file instead",
		Detail:  "A file that exists is left alone and the command exits 1. An unknown name exits 2 and names the templates.",
		Usage:   "syntax templates show <name> [--out <file.typ>]",
		Flags:   syntaxtemplates.ShowFlags,
		Run:     syntaxtemplates.RunShow,
	}
	commands["syntax templates gallery"] = command{
		Summary: "Makes a PDF with every page of every template, each with the command that starts a doc from it, and prints its path",
		Detail:  "The pages are the templates as they are, before anyone fills them in. smitten tidy removes the temp folder.",
		Usage:   "syntax templates gallery [--out <file.pdf>]",
		Flags:   syntaxtemplates.GalleryFlags,
		Run:     syntaxtemplates.RunGallery,
	}
	commands["skills list"] = command{
		Summary:   "Lists the skills smitten carries, each with its name and description; --json is the form to parse",
		Usage:     "skills list [--json]",
		JSONShape: "array of {name, description}",
		Flags:     skillscmd.ListFlags,
		Run:       skillscmd.RunList,
	}
	commands["skills show"] = command{
		Summary: "Prints the text of each skill named (export or smitten-export; spaces or commas between names), in the order given",
		Detail:  "They are split by a blank line, --- and a blank line. An unknown name prints nothing and exits 2.",
		Usage:   "skills show <name>...",
		Run:     skillscmd.RunShow,
	}
	commands["roles weights"] = command{
		Summary:   "Prints the weights of a reviewer (light, standard, heavy), one line each: what it means and the model it maps to",
		Detail:    "The models are Claude's: Haiku, Sonnet, Opus. After the weights it says where weight is set. --json prints an array of {weight, means, models}.",
		Usage:     "roles weights [--json]",
		JSONShape: "array of {weight, means, models}",
		Flags:     roleweights.Flags,
		Run:       roleweights.Run,
	}
	commands["roles show"] = command{
		Summary:   "Prints each role named (spaces or commas between names) in full, by tier; --json prints one object per name",
		Detail:    showDetail("every field as the file holds it") + " A reviewer with extends (it inherits from a built-in) or members is then printed filled in: the whole role as its reader gets it. For a composite reviewer (a file with members) a generated tree follows: each member with its weight, its share of its parent and its effective share of the whole, as percentages in text and as numbers from 0 to 1 with --json.",
		Usage:     "roles show <name>... [--workspace <name or folder>] [--json] [--config <path>]",
		JSONShape: "{name, tiers, tree: array of {reviewer, weight, share, effective, members}, usedBy}",
		Flags:     rolleshow.Flags,
		Run:       rolleshow.Run,
	}
	commands["themes show"] = command{
		Summary:   "Prints each theme named (spaces or commas between names) in full, by tier; --json prints one object per name",
		Detail:    showDetail("its folder, its files, the formats it makes, and its fonts and colors"),
		Usage:     "themes show <name>... [--workspace <name or folder>] [--json] [--config <path>]",
		JSONShape: "{name, tiers, usedBy}",
		Flags:     showthemes.Flags,
		Run:       showthemes.Run,
	}
	commands["themes gallery"] = command{
		Summary: "Makes a PDF that shows the same short text in every theme, each with its setting, and prints its path",
		Detail:  "The text is a recipe. With --workspace the workspace's own themes come first, with its fonts; one that does not work shows its error and the rest are still made. Your own settings do not change the samples. smitten tidy removes the temp folder.",
		Usage:   "themes gallery [--workspace <name or folder>] [--out <file.pdf>] [--config <path>]",
		Flags:   themesgallery.Flags,
		Run:     themesgallery.Run,
	}
	commands["themes headers gallery"] = command{
		Summary: "Makes a PDF that shows every header template on a page, with its setting and text, and prints its path",
		Detail:  "Each is shown on a middle page of a sample in the smit-default theme, so every placeholder has something to become; the placeholders are listed at the end. With --workspace the ones in its work.smit.json come first. smitten tidy removes the temp folder.",
		Usage:   "themes headers gallery [--workspace <name or folder>] [--out <file.pdf>] [--config <path>]",
		Flags:   pagetextcmd.Flags,
		Run:     func(args []string, c cli.IO) int { return pagetextcmd.Run("headers", args, c) },
	}
	commands["themes footers gallery"] = command{
		Summary: "Makes a PDF that shows every footer template on a page, with its setting and text, and prints its path",
		Detail:  "Each is shown on a middle page of a sample in the smit-default theme, so every placeholder has something to become; the placeholders are listed at the end. With --workspace the ones in its work.smit.json come first. smitten tidy removes the temp folder.",
		Usage:   "themes footers gallery [--workspace <name or folder>] [--out <file.pdf>] [--config <path>]",
		Flags:   pagetextcmd.Flags,
		Run:     func(args []string, c cli.IO) int { return pagetextcmd.Run("footers", args, c) },
	}
	commands["themes fonts list"] = command{
		Summary:   "Lists the fonts a document can use, one line per font: the themes that name it and where it comes from",
		Detail:    "Where a font comes from is the workspace's fonts folder, your smitten fonts folder, built into Typst, this computer, or not found. After the built-in themes come the five fonts of the basic set, each with its easy name, what it is good for and whether it is downloaded, then the extra fonts the same way. Built-in themes come first, with --workspace a blank line, ---, a blank line and the workspace's own themes, with --all-workspaces every registered workspace. --computer adds the fonts installed on this computer. --json is the form to parse.",
		Usage:     "themes fonts list [--workspace <name or folder> | --all-workspaces] [--doc <doc>[/<version>]] [--computer] [--json] [--config <path>]",
		JSONShape: "{builtIn, basic, extra, workspaces, computer}",
		Flags:     catalog.FontFlags,
		Run:       func(args []string, c cli.IO) int { return catalog.RunDetail("themes fonts list", "fonts", args, c) },
	}
	commands["themes fonts gallery"] = command{
		Summary: "Makes a PDF that shows every font you have for a document, each with its setting, and prints its path; --download gets smitten's fifteen first",
		Detail:  "It shows the basic set, the extra fonts, others you downloaded and those inside Typst, each only when it is there; with --workspace the fonts of its fonts/ folder come first. A note names the fonts of the two lists that are not downloaded. --download gets those first, into your own fonts folder, as smitten install fonts does; if one does not come, the PDF shows the others and the command exits 1. The fonts of this computer are not shown. smitten tidy removes the temp folder.",
		Usage:   "themes fonts gallery [--download] [--workspace <name or folder>] [--out <file.pdf>] [--config <path>]",
		Flags:   fontscmd.GalleryFlags,
		Run:     fontscmd.RunGallery,
	}
	commands["themes colors list"] = command{
		Summary:   "Lists the colors the themes read from the settings' colors, one line per color name; same --workspace, --all-workspaces and --json as the other lists",
		Detail:    "Each line has its default when the settings do not set it, the themes that use it, and whether a manuscript can change it with colors in manuscript.smit.json. A workspace block also shows the colors its work.smit.json sets, each with its value and, for a named color, the docs that use it (a doc version whose included sections call swatch(\"<name>\") and whose own manuscript does not define the name).",
		Usage:     "themes colors list [--workspace <name or folder> | --all-workspaces] [--doc <doc>[/<version>]] [--json] [--config <path>]",
		JSONShape: "{builtIn, workspaces}",
		Flags:     catalog.Flags,
		Run:       func(args []string, c cli.IO) int { return catalog.RunDetail("themes colors list", "colors", args, c) },
	}
	commands["assets list"] = command{
		Summary:   "Lists the assets folders a doc can draw pictures from, by tier; --json is the form to parse",
		Detail:    "The tiers are global (user.smit.json), workspace (work.smit.json), doc (doc.smit.json) and manuscript (manuscript.smit.json), a tier only when it holds something. Each line is the alias, the doc or version that declares it, the settings file that does, how many images and how many entries of assets.smit.json the folder holds, and the folder (from the workspace). Without --doc every doc and version is read.",
		Usage:     "assets list [--workspace <name or folder> | --all-workspaces] [--doc <doc>[/<version>]] [--json] [--config <path>]",
		JSONShape: "array of {alias, folder, tier, images, entries}",
		Flags:     listassets.Flags,
		Run:       listassets.Run,
	}
	commands["assets new"] = command{
		Summary: "Declares an assets folder: makes <folder> when it is missing and adds {alias, path} to the assets of work.smit.json",
		Detail:  "The new folder gets an empty assets.smit.json (an existing one is kept). With --doc <doc> the entry goes to the assets of doc.smit.json, or with --doc <doc>/<version> to that manuscript.smit.json, the path relative to that file. A reserved alias (smitten, sections, _...) or one that file already declares exits 1 and nothing is written.",
		Usage:   "assets new <alias> <folder> [--doc <doc>[/<version>]] [--workspace <name or folder>] [--config <path>]",
		Flags:   newasset.Flags,
		Run:     newasset.Run,
	}
	commands["image list"] = command{
		Summary:   "Lists the pictures in the assets folders the docs use, one line each: doc/version, alias/file and the start of the alt text",
		Detail:    "Words (all must be in the file name, alt, caption, captionLong, source or license, any case) narrow it; no words lists all. A picture in a folder several versions share is listed once: the line names the first version and how many more, and a line under the table names them all. The alt text is cut at 80 characters; image show and --json have all of it. A picture with no entry in assets.smit.json says so. --json is the form to parse.",
		Usage:     "image list [<words>...] [--workspace <name or folder> | --all-workspaces] [--doc <doc>[/<version>]] [--json] [--config <path>]",
		JSONShape: "array of {alias, file, docs: array of doc/version, alt, caption, source, entry}",
		Flags:     listimages.Flags,
		Run:       listimages.Run,
	}
	commands["image show"] = command{
		Summary:   "Prints what is known of one picture: its entry in the folder's assets.smit.json and the file's info",
		Detail:    "The entry shows alt, caption, captionLong, source, license, comment, each only when set. The file's info is path, bytes, size in pixels (png, jpeg and gif) and format. A picture with no entry still shows the file; a file that is not in the folder exits 1. --json is the form to parse.",
		Usage:     "image show <alias>/<file> [--json] [--doc <doc>[/<version>]] [--workspace <name or folder>] [--config <path>]",
		JSONShape: "{alias, file, path, bytes, format, width, height, entry}",
		Flags:     showimage.Flags,
		Run:       showimage.Run,
	}
	commands["image add"] = command{
		Summary: "Copies a picture file into the folder of an alias and writes its entry in assets.smit.json in one step",
		Detail:  "The entry takes --alt (required; --alt \"\" is allowed) and optionally --caption, --caption-long, --source, --license, --comment. A file name already in the folder, or an entry already there, exits 1 and nothing is written. --doc <doc>[/<version>] makes the aliases of that doc or version known.",
		Usage:   "image add <file> <alias> --alt <text> [--caption <text>] [--caption-long <text>] [--source <text>] [--license <text>] [--comment <text>] [--doc <doc>[/<version>]] [--workspace <name or folder>] [--config <path>]",
		Flags:   addimage.Flags,
		Run:     addimage.Run,
	}
	commands["image update"] = command{
		Summary: "Changes only the entry fields given of one picture (--alt, --caption, --caption-long, --source, --license, --comment)",
		Detail:  "An empty value clears an optional field, --alt \"\" stays allowed. No field given exits 2, a picture with no entry exits 1. The rest of assets.smit.json is kept as it is.",
		Usage:   "image update <alias>/<file> [--alt <text>] [--caption <text>] [--caption-long <text>] [--source <text>] [--license <text>] [--comment <text>] [--doc <doc>[/<version>]] [--workspace <name or folder>] [--config <path>]",
		Flags:   updateimage.Flags,
		Run:     updateimage.Run,
	}
	commands["image remove"] = command{
		Summary: "Deletes a picture file and its entry; refuses while any manuscript of the workspace draws it with #pic",
		Detail:  "It refuses with exit 1, names each file:line and changes nothing. It deletes only a picture (png, jpg, jpeg, gif, svg or webp) in the folder of the alias or a folder inside it: any other file, or a path with . or .. in it, exits 2.",
		Usage:   "image remove <alias>/<file> [--doc <doc>[/<version>]] [--workspace <name or folder>] [--config <path>]",
		Flags:   removeimage.Flags,
		Run:     removeimage.Run,
	}
	commands["image convert"] = command{
		Summary: "Makes a PNG or a JPEG from one picture file (SVG, PNG, JPEG, GIF or WebP): another format, another width, or a part cut out",
		Detail:  "It needs no workspace: <file> is the path of any picture, not <alias>/<file>. It writes only the file given with --out, prints its path, and never changes the original; with no --out it exits 2. A file already at --out is replaced. The end of --out says the format, and it can be the one the picture has: a jpg to a smaller jpg. With no --width a photo keeps its pixels. For print, the width is inches times dots per inch: 3.5 inches at 300 is --width 1050. An SVG is sharp at any width; a photo made wider than it is gets no sharper. A see-through background stays so in a png and is white in a jpg. Of a moving GIF it takes the first picture.",
		Usage:   "image convert <file> --out <file.png or .jpg> [--width <pixels>] [--crop <left,top,width,height>] [--quality <1-100>] [--config <path>]",
		Flags:   convertimage.Flags,
		Run:     convertimage.Run,
	}
	commands["qr list"] = command{
		Summary:   "Lists every QR code in the manuscripts, one line each: doc/version, file:line of the call, the link name and the URL",
		Detail:    "The link name is shown when the call writes one; a name is resolved through the manuscript's links, a URL written in the call is shown as it is. Words (all must be in the name or the URL) narrow it. Without --doc every doc and version is read. --json is the form to parse.",
		Usage:     "qr list [<words>...] [--workspace <name or folder> | --all-workspaces] [--doc <doc>[/<version>]] [--json] [--config <path>]",
		JSONShape: "array of {doc, version, name, url, file, line}",
		Flags:     listqr.Flags,
		Run:       listqr.Run,
	}
	commands["export formats list"] = command{
		Summary:   "Lists the formats export makes, one line per format in export order: the program that makes it (Typst or Pandoc)",
		Detail:    "Each line also gives the theme file it needs (none for md, adoc and txt, which any theme makes) and the built-in themes that hold that file. --json is the form to parse.",
		Usage:     "export formats list [--json]",
		JSONShape: "array of {format, program, themeFile, themes}",
		Flags:     export.FormatsFlags,
		Run:       export.RunFormats,
	}
	commands["themes headers list"] = command{
		Summary:   "Lists the header templates (the text of page.header, named once and used by many docs), each in full on one line with its source",
		Detail:    templateListDetail("header", "headers"),
		Usage:     "themes headers list [--workspace <name or folder> | --all-workspaces] [--doc <doc>[/<version>]] [--json] [--config <path>]",
		JSONShape: "{builtIn, workspaces}",
		Flags:     catalog.Flags,
		Run:       func(args []string, c cli.IO) int { return catalog.RunDetail("themes headers list", "headers", args, c) },
	}
	commands["themes headers new"] = command{
		Summary: "Writes headers.<name> into the workspace's work.smit.json, copied from a header template (one in the workspace first, else a built-in; default --from smit-header-nav)",
		Detail:  templateNewDetail("header", "headers"),
		Usage:   "themes headers new <name> [--from <header> | --from <doc>[/<version>]] [--from-workspace <name or folder>] [--workspace <name or folder>] [--config <path>]",
		Flags:   newheader.Flags,
		Run:     newheader.Run,
	}
	commands["themes footers list"] = command{
		Summary:   "Lists the footer templates (the text of page.footer, named once and used by many docs), each in full on one line with its source",
		Detail:    templateListDetail("footer", "footers"),
		Usage:     "themes footers list [--workspace <name or folder> | --all-workspaces] [--doc <doc>[/<version>]] [--json] [--config <path>]",
		JSONShape: "{builtIn, workspaces}",
		Flags:     catalog.Flags,
		Run:       func(args []string, c cli.IO) int { return catalog.RunDetail("themes footers list", "footers", args, c) },
	}
	commands["themes footers new"] = command{
		Summary: "Writes footers.<name> into the workspace's work.smit.json, copied from a footer template (one in the workspace first, else a built-in; default --from smit-footer-nav)",
		Detail:  templateNewDetail("footer", "footers"),
		Usage:   "themes footers new <name> [--from <footer> | --from <doc>[/<version>]] [--from-workspace <name or folder>] [--workspace <name or folder>] [--config <path>]",
		Flags:   newfooter.Flags,
		Run:     newfooter.Run,
	}
	commands["themes colors new"] = command{
		Summary: "Writes colors.named.<name> into the workspace's work.smit.json, so every doc of the workspace can call #swatch(\"<name>\")",
		Detail:  "A manuscript's own colors.named wins. The rest of the file is kept, comments are not. With --from <doc>[/<version>] it copies that manuscript's colors.named instead: the names given, or all of them. A name already in work.smit.json exits 1 and nothing is written; a bad name or value exits 2.",
		Usage:   "themes colors new (<name> <#rrggbb> | --from <doc>[/<version>] [<name>...]) [--workspace <name or folder>] [--config <path>]",
		Flags:   newcolor.Flags,
		Run:     newcolor.Run,
	}
	commands["install agent"] = command{
		Summary: "Writes the smitten block (a few rules for an agent) into the system's agent file in the folder (for claude: <folder>/CLAUDE.md)",
		Detail:  "It creates the file, replaces only the block between the two smitten marker lines, or appends the block; every line outside the markers stays. When the file already has the block it asks Overwrite? [y/N] on standard input first: only y or yes writes, anything else writes nothing and exits 1; --yes skips the question. With no system it lists the systems and exits 2.",
		Usage:   "install agent <system> <folder> [--yes] [--config <path>]",
		Flags:   install.Flags,
		Run:     install.RunAgent,
	}
	commands["install fonts"] = command{
		Summary: "Downloads fonts from Google Fonts: the ones named, or the basic set of five when none is; --extra adds the ten extra fonts",
		Detail:  "A name is an easy name of the basic set (smit-modern, smit-easy-read, smit-book, smit-headline, smit-code) or any font on fonts.google.com; a name of more than one word needs quotes. smitten themes fonts list shows both lists. Each font comes with its license. The basic set is always the same files, checked by their SHA-256 (if Google ever drops one, its version of that day is taken and a note says so); another font is the version Google has that day. The fonts go in your own fonts folder, beside user.smit.json, and every workspace can use them; --workspace puts them in that workspace's fonts/ folder instead, so they go where it goes. A font that is there already is not downloaded again. Only this command and themes fonts gallery --download get fonts from the network. A name Google does not have, or a download that fails, exits 1 and that font is not written.",
		Usage:   "install fonts [<font>...] [--extra] [--workspace <name or folder>] [--config <path>]",
		Flags:   install.FontsFlags,
		Run:     install.RunFonts,
	}
	commands["install deps"] = command{
		Summary:   "Prints, for Pandoc and Typst, the version found and its path, the lowest version smitten accepts and whether it passes, then the first-run guide",
		Detail:    "Then it prints the official install page and releases URL, search terms, the install commands for Mac, Windows, Linux and any system with the pages' caveats, then the Pandoc and Typst version pairs, then the first-run guide: the once-over for a new person, find smitten, check Pandoc and Typst, make a workspace, show a real PDF. --json prints the tools and pairs as JSON and no guide. Copied from the official pages, so check them for newer. Always exits 0.",
		Usage:     "install deps [--json]",
		JSONShape: "{tools, pairs}",
		Flags:     install.DepsFlags,
		Run:       install.RunDeps,
	}
	commands["man"] = command{
		Summary: "Prints the whole manual: an overview and then the text of every topic, each as man show prints it",
		Detail:  "man list names the topics, man show prints one or more.",
		Usage:   "man [--config <path>]",
		Flags:   manFlags,
		Run:     runMan,
	}
	commands["man list"] = command{
		Summary:   "Lists the man topics, one line each: its name and what it is; --json prints them as an array of {topic, summary}",
		Usage:     "man list [--json]",
		JSONShape: "array of {topic, summary}",
		Flags:     []cli.Flag{{Name: "json", Type: "bool", Default: "false", Text: "print a compact JSON array of {topic, summary}"}},
		Run:       runManList,
	}
	commands["man show"] = command{
		Summary: "Prints the man of each topic named (separated by spaces or commas), the same text as <topic> man",
		Detail:  "A topic can be two words, as themes fonts. An unknown topic exits 2 and names the known ones.",
		Usage:   "man show <topic>... [--config <path>]",
		Flags:   manFlags,
		Run:     runManShow,
	}
}

// verbWords is the first word of each verb of a group, once each, in order.
func verbWords(g group) []string {
	var out []string
	for _, v := range g.Verbs {
		w, _, _ := strings.Cut(v, " ")
		if !slices.Contains(out, w) {
			out = append(out, w)
		}
	}
	return out
}

// topics are the groups that have a man verb, in help order, then the topics that have a man and no
// command.
func topics() []string {
	var ts []string
	for _, h := range helpGroups {
		for _, n := range h.Names {
			if _, ok := commands[n+" man"]; ok {
				ts = append(ts, n)
				for _, sn := range subNounOrder {
					if strings.HasPrefix(sn, n+" ") {
						ts = append(ts, sn)
					}
				}
			}
		}
	}
	return append(ts, manOnlyOrder...)
}

func overview() string {
	var b strings.Builder
	b.WriteString("# smitten manual\n\nsmitten turns Typst documents into PDF, PNG, SVG, HTML, PPTX, EPUB, Markdown, AsciiDoc and plain text, checks them, and keeps your docs, roles and themes in a workspace folder. The words it uses in its own sense are in `smitten man show words`. The commands are in three groups:\n")
	for _, h := range helpGroups {
		fmt.Fprintf(&b, "\n%s, %s: %s.\n", h.Title, h.Text, strings.Join(h.Names, ", "))
	}
	b.WriteString("\nThe sections below are the text of each topic's man, each read with `smitten <thing> man` or `smitten man show <topic>`.\n")
	return b.String()
}

// topicSummary is the one line man list gives for a topic: the group's summary, else the
// first sentence of the command's.
func topicSummary(t string) string {
	if g, ok := topicGroup(t); ok && g.Summary != "" {
		return g.Summary
	}
	sum := commands[t].Summary
	for _, sep := range []string{"; ", ": ", ". "} {
		if i := strings.Index(sum, sep); i > 0 {
			sum = sum[:i]
		}
	}
	return strings.TrimSuffix(sum, ".") + "."
}

// topicMan is the text of a topic's man.
func topicMan(t string, c cli.IO, config string) string {
	g, _ := topicGroup(t)
	return g.Man(c, config)
}

// runMan prints the whole manual: the overview, then the text of every topic.
func runMan(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("man", manFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("man: %v", err)
		return 2
	}
	if len(pos) > 0 {
		c.Errf("man: unknown word %q; use smitten man show <topic> for one topic, smitten man list for the topics", pos[0])
		return 2
	}
	config := fs.Lookup("config").Value.String()
	parts := []string{strings.TrimRight(overview(), "\n")}
	for _, t := range topics() {
		parts = append(parts, strings.TrimRight(manual.Stamp(topicMan(t, c, config)), "\n"))
	}
	c.Outf("%s", strings.Join(parts, "\n\n---\n\n"))
	return 0
}

// runManList prints each topic and what it is.
func runManList(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("man list", commands["man list"].Flags)
	pos, err := cli.Parse(fs, args)
	if err != nil || len(pos) > 0 {
		c.Errf("man list: takes only --json")
		return 2
	}
	ts := topics()
	if fs.Lookup("json").Value.String() == "true" {
		type row struct {
			Topic   string `json:"topic"`
			Summary string `json:"summary"`
		}
		rows := make([]row, 0, len(ts))
		for _, t := range ts {
			rows = append(rows, row{t, topicSummary(t)})
		}
		b, _ := json.Marshal(rows)
		c.Outf("%s", b)
		return 0
	}
	tab := cli.Table{Head: []string{"TOPIC", "WHAT IT IS"}, Cut: true}
	for _, t := range ts {
		tab.Rows = append(tab.Rows, []string{t, topicSummary(t)})
	}
	c.Table(tab)
	c.Outf("")
	c.Outf("Run smitten man show <topic> for one in full.")
	return 0
}

// manTopics reads the topics named in args: words separated by spaces or commas, a topic of two
// words (themes fonts) matched as written. It returns the topics and the words that are none.
func manTopics(args []string) (want, bad []string) {
	all := topics()
	var words []string
	for _, a := range args {
		words = append(words, strings.Fields(strings.ReplaceAll(a, ",", " , "))...)
	}
	for i := 0; i < len(words); i++ {
		if words[i] == "," {
			continue
		}
		if i+1 < len(words) && slices.Contains(all, words[i]+" "+words[i+1]) {
			want = append(want, words[i]+" "+words[i+1])
			i++
		} else if slices.Contains(all, words[i]) {
			want = append(want, words[i])
		} else {
			bad = append(bad, words[i])
		}
	}
	return want, bad
}

// runManShow prints the man of each topic named.
func runManShow(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("man show", manFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("man show: %v", err)
		return 2
	}
	want, bad := manTopics(pos)
	if len(pos) == 0 {
		c.Errf("man show: name a topic; the topics are %s", strings.Join(topics(), ", "))
		return 2
	}
	if len(bad) > 0 {
		c.Errf("man show: unknown topic %s; the topics are %s", strings.Join(bad, ", "), strings.Join(topics(), ", "))
		return 2
	}
	config := fs.Lookup("config").Value.String()
	var parts []string
	for _, t := range want {
		parts = append(parts, strings.TrimRight(manual.Stamp(topicMan(t, c, config)), "\n"))
	}
	c.Outf("%s", strings.Join(parts, "\n\n---\n\n"))
	return 0
}

// Main runs the command line: it builds the process IO, runs the command, logs it and exits with its code.
func Main() {
	c := cli.IO{Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr, Env: os.Environ(), TempDir: os.TempDir(), Width: cli.TerminalWidth(os.Stdout)}
	c.WorkDir, _ = os.Getwd()
	c.HomeDir, _ = os.UserHomeDir()
	c.ConfigDir, _ = os.UserConfigDir()
	c.Executable, _ = os.Executable()
	start := time.Now()
	code := Run(os.Args[1:], c)
	logCommand(os.Args[1:], code, start, time.Since(start), c)
	os.Exit(code)
}

// absPath makes a program path absolute, so a relative SMITTEN_HOME or PATH entry still gives
// the full path the plan fixes for the version line.
func absPath(p string) string {
	if abs, err := filepath.Abs(p); err == nil {
		return abs
	}
	return p
}

// versionFlags is the flag table of version.
var versionFlags = []cli.Flag{{Name: "json", Type: "bool", Default: "false", Text: "print one compact JSON object {smitten, buildTime, os, arch, pandoc, typst}; pandoc and typst are {version, path, lowest, status}, status is ok, missing, version not readable or too old; buildTime is empty when the binary's time cannot be read"}}

// runVersion is the version command: it takes only --json.
func runVersion(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("version", versionFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil || len(pos) > 0 {
		c.Errf("version takes only --json\nusage: smitten version [--json]")
		return 2
	}
	if fs.Lookup("json").Value.String() == "true" {
		return printVersionJSON(c)
	}
	printVersion(c)
	return 0
}

// startHereFlags is the flag table of start-here: it reads the workspace like config does, to
// know which of its two texts to print.
var startHereFlags = []cli.Flag{
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
}

// startHereRun is start-here, which branches on the workspace. With one it is the session
// starting point and prints the common tasks and the command tree. With none there is nothing to map yet, so it
// prints the first-run and set-up guide instead: a person who never runs install deps meets the
// steps at the one command they were pointed at.
func startHereRun(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("start-here", startHereFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil || len(pos) > 0 {
		c.Errf("start-here: takes no arguments\nusage: smitten start-here [--workspace <name or folder>] [--config <path>]")
		return 2
	}
	str := func(n string) string { return fs.Lookup(n).Value.String() }
	// Lenient: a user.smit.json that does not fit is no reason to withhold the guide, and the
	// walk up from the current folder still finds a workspace.
	s, err := session.Open(c, session.Options{Workspace: str("workspace"), Config: str("config"), Lenient: true})
	if err != nil {
		return session.Fail(c, err)
	}
	if s.Workspace == "" {
		c.Outf("No workspace found, so here is the set-up guide instead of the command tree. It is written for an AI agent.\nTo start without one: smitten workspaces new \"my documents\"\n\n%s\n", manual.FirstRun())
		return 0
	}
	c.Outf("%s\n```\n%s```\n", manual.Tasks(), manual.CommandTree())
	return 0
}

// printVersionJSON prints what printVersion prints, as one JSON object. It reports and never fails.
func printVersionJSON(c cli.IO) int {
	type program struct {
		Version string `json:"version"`
		Path    string `json:"path"`
		Lowest  string `json:"lowest"`
		Status  string `json:"status"`
	}
	out := struct {
		Smitten   string  `json:"smitten"`
		BuildTime string  `json:"buildTime"`
		OS        string  `json:"os"`
		Arch      string  `json:"arch"`
		Pandoc    program `json:"pandoc"`
		Typst     program `json:"typst"`
	}{Smitten: version.String(), OS: runtime.GOOS, Arch: runtime.GOARCH}
	if t, ok := version.BuildTime(c.Executable); ok {
		out.BuildTime = t.UTC().Format("2006-01-02T15:04:05Z")
	}
	h := tools.Home{Env: c.Env, Executable: c.Executable, Temp: c.TempDir}
	for name, p := range map[string]*program{"pandoc": &out.Pandoc, "typst": &out.Typst} {
		i := tools.Inspect(h, name)
		*p = program{Version: i.Version, Lowest: i.Lowest, Status: "ok"}
		switch {
		case i.Path == "":
			p.Status = "missing"
		case i.Old() && i.Version == "":
			p.Status = "version not readable"
		case i.Old():
			p.Status = "too old"
		}
		if i.Path != "" {
			p.Path = absPath(i.Path)
		}
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(out); err != nil {
		c.Errf("version: %v", err)
		return 2
	}
	c.Stdout.Write(b.Bytes())
	return 0
}

// printVersion prints three lines and always exits 0: smitten's version, the binary's build
// time (when it can be read) and GOOS/GOARCH, then pandoc and
// typst each as "<name> <version> <full path>", "<name> not found" or "<name> <version> is
// older than <lowest>". It reports and never fails.
func printVersion(c cli.IO) {
	line := "smitten " + version.String()
	if t, ok := version.BuildTime(c.Executable); ok {
		line += " built " + t.Format("2006-01-02 15:04") + " UTC"
	}
	c.Outf("%s %s/%s", line, runtime.GOOS, runtime.GOARCH)
	h := tools.Home{Env: c.Env, Executable: c.Executable, Temp: c.TempDir}
	for _, name := range []string{"pandoc", "typst"} {
		i := tools.Inspect(h, name)
		switch {
		case i.Path == "":
			c.Outf("%s not found", name)
		case i.Version == "":
			c.Outf("%s version not readable %s", name, absPath(i.Path))
		case i.Old():
			c.Outf("%s %s is older than %s", name, i.Version, i.Lowest)
		default:
			c.Outf("%s %s %s", name, i.Version, absPath(i.Path))
		}
	}
}
