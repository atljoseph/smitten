# Changelog

What changed for people who use smitten, newest first. Until 0.0.8 it was called docsmith.

## 0.0.40 (2026-12-30)

- `smitten export <doc> --per-image 4` puts four pages on each picture, with their numbers, so you or your agent can look over a long doc fast. It takes 2 to 9, for `png`, `png-booklet` and `png-booklet-seq`. The pictures go in a folder of their own, `<doc>-<version>-png-4-per-image/`, and your other files stay as they are.
- The review skill and the smitten block in your agent file now tell your agent to use it on a long doc: a quarter as many pictures to open. Run `smitten install agent <system> <folder>` again to get the new block.
- A doc with only a title no longer looks finished. `smitten vet` and `smitten export` both say it holds no text, and where the text of an old file waits when you brought one in. The README says how to put it in by hand.
- `reviewerWeightDefault` is a new setting: how large a model reads, for each reviewer whose own file does not say. It goes where `reviewerDispositionDefault` goes, such as `smitten config set reviewerWeightDefault light`.
- `smitten vet` puts a star before a weight or a disposition that is a default, such as `*hard`, and says who set it: the version, the doc, the workspace or you. When no reviewers are listed it says why. In `--json` these are `weightFrom`, `dispositionFrom` and `noReviewers`.
- Every built-in reviewer sets its own weight and disposition. `hard`: the fact checker, the layout checker, the hungry reader, the skeptic, what-if and safe-to-send. `roast`: Fry and the goat. `fair`: the gates, the first-timer, the skimmer and Strunk and White. So `reviewerWeightDefault` and `reviewerDispositionDefault` are for the readers you make. `vet --disposition` still changes all of them for one run.
- `hard` also looks for what is not there: a thing named and never used, or a step nobody did. `roast` looks again before it says a page leaves something out. No eval has read the new words yet.
- An error from Pandoc names the section and the line you wrote, not a joined file you never see. When Typst cannot compile a doc, `vet` no longer adds a warning about smitten's own file.
- A new doc's `ABOUT.md` has a hint under each heading.
- The iterate skill gives a gate the folded booklet to look at, when the doc makes one.
- Advice for a booklet's page count: plan it in fours, and what to do with the white pages. It is in `smitten export man`, and the export skill has your agent ask you.
- The chili book is mended: a step breaks the turkey up, the pepper in two lists goes in, the times add up, the tip for a thinner pot no longer fights the step that thickens it, and it says to wash up after raw meat.
- In PowerPoint, the slide with four pictures in *Meet smitten* stays one slide.
- `guides/reference/reviewers.md` is a new page: who reads each example and guide, with the weight, the disposition, where the reviewer lives and what it starts from. It lists the built-in ones too.
- With no workspace, `smitten start-here` says its guide is for an agent, and gives the command to start by hand.
- *Clawd and Smol Fry* makes its own folded booklet now, `clawd-and-smol-fry-v1-booklet.pdf`, and the same pages in reading order, `-booklet-seq.pdf`. The separate example `clawd-booklet` is gone.
- `clawd-fry-nail-styles` is a new example: a picture book of 18 nail designs, one to a page, as a PDF and in Markdown.
- `clawd-fry-nail-salon-menu-2` is a new example: a picture of every nail style, with its price in nails. The first menu is named `clawd-fry-nail-salon-menu` now.
- A Typst or Pandoc that hangs is stopped after 10 minutes, with an error. smitten used to wait for it forever.
- `smitten compare` no longer counts a picture's description as lost words when the new file has it.
- `smitten docs list`, and every other list of versions, puts v2 before v10.
- `smitten config set install` stops when there is no smitten program in the folder.
- The `business-cards` template makes one card in one look, on 4 pages instead of 26. The other sizes and the dark look are still in it, switched off. The `brochure` and `program` templates say how many panels they need.

## 0.0.39 (2026-12-30)

- smitten no longer makes Word files. `docx` is not a format any more: `--format docx` and `"docx"` in `formats` stop with an error, and `smitten vet` says so. If a doc of yours lists it, take it out. A reviewer cannot read one either. Use the PDF.
- You can still bring a Word file in, with its words, headings, tables, links and pictures. Its look does not come in. The intake skill now tells your agent to say so, and how to keep the look: save the file as a PDF too, and rebuild the pages from it. The same goes for PowerPoint.
- PowerPoint slides from the `smit-slides` theme look more like the PDF. The bar is still gray, and there are no slide numbers. The font is Times New Roman, which Windows and macOS have. It was Cambria, which comes with Office, so without Office the text got wider and could run off the slide. The title and the text sit where the PDF has them, with more room under them. Export your slides again to get it.
- smitten works in a sandbox that blocks your cache folder. The first run after an update used to stop with "the themes folder was not found"; now smitten keeps its themes in the temp folder when it cannot write to the cache.

## 0.0.38 (2026-12-29)

- `smitten config set <setting> "<value>"` saves a setting, so you need not find the file. On its own it is your setting for every workspace on this computer; add `--workspace <name>`, `--doc <doc>` or `--doc <doc>/<version>` to save it there instead. `""` takes it out. It says which file it changed, and it changes nothing when that file does not take the setting or the value is wrong. `smitten config man` has the table.
- `smitten config list` says which settings `config set` saves and which settings files take each one, with the flag for each. Its `--json` has `configSet`, `levels` and `holds` beside `name` and `summary`. `smitten start-here` points to it.
- `smitten config set openCmdDefault "<command>"` replaces `smitten config --set-open-cmd`, which is gone.
- The setting `open` in `user.smit.json` is now `openCmdDefault`, because it is the command for every file that `preview` names none for. The old name still works, and `vet` says to change it.
- A new doc cannot be called `set`, because `smitten config set` reads it as a command.

## 0.0.37 (2026-12-29)

- The agent block tells a model to reach for smitten before Typst or Pandoc from memory, and to run `smitten version` to learn the Typst and Pandoc on the machine, so it writes for those versions and not for the ones it remembers.

## 0.0.36 (2026-12-29)

- Reviewer disposition: how gently or bluntly a reviewer reads. It is `easy`, `fair`, `hard` or `roast`. `easy` reports only what would stop, mislead or hurt the reader. `fair` is how they have always read, and what you get when nothing is set. `hard` expects something to be wrong and digs. `roast` is a friend back from the future who says the few big true things no one else would. Set it with `disposition` in a reviewer's own file, or for every reviewer with `reviewerDispositionDefault` in `manuscript.smit.json`, `doc.smit.json`, `work.smit.json` or your own `user.smit.json`. `smitten vet <doc> --disposition hard` sets it for one run. The gates take it only from their own file or the command. `smitten roles man` has the tables.
- PNG and SVG pages are the size of the PDF's. A doc with `papersize` set to `a5` under `pdf`, and `png` listed too, made an A5 PDF and letter PNGs. `png` and `svg` now start from all of the PDF's options (`papersize`, `lang` and `page`), and what you set under them still wins.
- `smitten vet` says when the PDF's `papersize` does nothing, because `#set page` in the doc or the theme sets the page: the new warning is `unused-papersize`. A `papersize` that the workspace sets for all its docs is not reported.
- `smitten vet` reports a `papersize` of the PDF that Typst does not know, such as `letter`. It passed vet, then the PDF stopped.
- `smitten export man` has a short "Which size do I set?", and `smitten export formats list` points to it.
- `smitten roles man` has three more tables: what a reviewer is made of, and who each built-in reviewer is and what it cares about, the gates first.
- `smitten man show role-fields` lists every export a reviewer can read. It left out `png` and `svg`.

## 0.0.35 (2026-12-29)

- The booklet formats have new names, with the kind of file first: `booklet` is `pdf-booklet` and `booklet-seq` is `pdf-booklet-seq`. The old names stop with an error, with `--format` and in `formats`. The files keep their names.
- Look at a booklet before you print it: `smitten export <doc> --format png-booklet` and `--format png-booklet-seq` make a picture of each side of each sheet, in `<doc>-<version>-png-booklet/` and `<doc>-<version>-png-booklet-seq/`. `--ppi` works on both.
- `smitten roles man` says how to replace a gate, the quick reader that looks after each change, with one of your own: "Replace a gate". It already worked, and nothing said so.

## 0.0.34 (2026-12-29)

- The templates `appreciated-letter` and `charged-ieee` are short blank forms with `#todo`, like the other eleven. A doc made from the old ones failed `smitten vet` and could not become a web page. They no longer set fonts, page numbers or a bibliography of their own.

## 0.0.33 (2026-12-29)

- `smitten vet` reports a picture no export can place: a file that is not a png, jpg, jpeg, gif, svg or webp, such as a `.tiff`, or one whose name starts with a dot. It passed vet, then the PDF stopped and a web page came out with the picture missing.
- `smitten syntax show pic` is a short list, one line for each option. It was one paragraph of 2,768 characters. It now says what `margin: 0` does.

## 0.0.32 (2026-12-29)

- `smitten reviews close` keeps the first day when a run is closed twice. It wrote the new day over it. `reviews close` and `reviews reopen` now stop when a run's `run.json` cannot be read, and `reviews list` and `reviews show` say so. Before, the run looked open and the file was written over.
- `smitten vet` reports a picture with `..`, `.` or `//` in its path, such as `#pic("local/../cat.png")`. It passed vet, then the PDF stopped and a web page came out with the picture missing. Write `#pic("local/cat.png")`.
- A reviewer's `references` can name only files inside the workspace. `vet` said so already, but still put the text of an outside file in the reviewer's prompt.
- The `systems` setting showed an example that gave an error. It has only `agent`, never `skills`: `{"systems": {"mytool": {"agent": "MYTOOL.md"}}}`.
- `smitten extract` no longer sets aside up to 1 GB of memory for a small PDF that says a picture in it is that big.

## 0.0.31 (2026-12-29)

- `smitten image convert "picture.svg" --out "picture.png" --width 1200` is new: it makes a PNG or a JPEG from an SVG, PNG, JPEG, GIF or WebP file. You name the file and the place. It needs no workspace, writes nothing else and never changes the original.
- A PNG or JPEG can stay in its own format and get smaller: `--width` sets the pixels, `--quality 1-100` how much a JPEG gives up to be a smaller file, and `--crop "0,0,100,50"` keeps only a part, in percent (this one is the top half).
- `smitten export <doc> --ppi 72` makes the PNG pages smaller, and `--ppi 300` larger. Without it they are 144 pixels to an inch, as before.
- The rules for an AI now name `image convert`. To put that in your own CLAUDE.md, run `smitten install agent claude <folder>` again.

## 0.0.30 (2026-12-28)

- An AI that runs smitten is told to run `smitten open` alone, once, and only when you ask. Joined to another command, such as `| tail`, its sandbox blocks it and nothing opens. When an open fails, the message now says so and what to run.
- An AI that runs smitten is told how to look at a page: export it as PNG and look at the pictures. One spent a whole session measuring a PDF it could have looked at. To put both rules in your own CLAUDE.md, run `smitten install agent claude <folder>` again.
- `smitten qr man`, `smitten syntax show qr` and the `qr.size` setting say what the size measures: the whole picture, with the white border a scanner needs. The code itself is about three quarters of it for a short link. The border is four squares on each side. `#qr(url, size: 1in, margin: 0)` leaves it out, so the code is exactly 1in; keep white space around it yourself. Without `margin`, a code looks as it did.
- `smitten docs new <doc> --as v1 --template business-cards` is new: two-sided business cards on letter paper, in two looks, plain and dark. Each comes in three real sizes, standing up and lying down: a golden card (1.618 to 1), a bank card and the US card. It has a made-up name, phone and address at the top: put yours in there once, and every card follows. The first page shows both looks, and every page has links to the look before, the next one and the Table of Contents. Small dots and marks show where to cut, and the color runs past the cut. The colors are named in `manuscript.smit.json`. There are two examples: [Smol Fry's](examples/exports/smol-fry-business-cards/smol-fry-business-cards-v1.pdf) and [Clawd Hopper's](examples/exports/clawd-hopper-business-cards/clawd-hopper-business-cards-v1.pdf).
- `smitten syntax show big-text` is new: big text with the gap you choose under it. A plain `#v()` only makes that gap bigger. `smitten syntax show helper` says to put an expression of more than one line inside `( )`.
- The layout gate, `smit-reviewer-gate-layout`, also looks for text that crowds one edge of its box, and for a block that sits off-center.
- A PDF can come out on another paper than the page it is laid out on. `"sheet": "us-letter"` in `formats.pdf` makes a half-letter page fill a letter sheet: the page grows to the shape of the sheet, and is then made larger. `smitten export <doc> --sheet us-digest` makes one more PDF on the paper you name. The file's name says the paper: `<doc>-<version>-us-letter.pdf`.
- The PDF of [Fry Say Less Better More](examples/exports/fry-say-less-better-more/fry-say-less-better-more-v1-us-letter.pdf) is letter size now, so it prints on plain paper, with its pictures out to the edges. It was half of that.
- That book has three new pages: Fry's prompt for a new door, filled in by Clawd, inside the front cover; a page to write your own ask on; and more story by Fry, judged by the goat, inside the back cover.
- `smitten export <doc> --format booklet` prints a doc as a small book on letter or A4 paper: half-size pages, two on each side of a sheet, in folding order. Print it two-sided, flip on the short edge, fold and staple. It is a file of its own, `<doc>-<version>-booklet.pdf`, so the PDF and the other formats stay in reading order.
- A doc that exports a PDF can be asked for it with no setting. It is made only when you ask; to make it at every export, add `"booklet": {}` to `formats`.
- `smitten export <doc> --format booklet-seq` shows that small book lying open: the back and front cover first, then pages 2 and 3, 4 and 5, to the end. Look at it to see which pages face each other and where the white ones are, before you print. It is `<doc>-<version>-booklet-seq.pdf`, and it is not for folding.
- A page can say it is a cover. `#cover("front")` and `#cover("back")` mark the outside of the booklet, and `#inner-cover("front")` and `#inner-cover("back")` the insides. `#inner-cover-opposite("back")` marks the page that faces the inside of the back cover, so white pages never come between the two. A marked page stays in its place when you add or cut pages. The other formats do not change. When the booklet needs white pages, the export says which ones they are. See both in `smitten syntax gallery`.
- `smitten extract` reads the text of a PDF whose pages were placed whole inside other pages, such as a booklet. It came out as garbage.
- In the `smit-default` theme, a `us-digest` or `a5` page has smaller margins: 0.7 inches at the sides, not 1. A doc that sets its own margins looks the same.

## 0.0.29 (2026-12-27)

- Thirteen AI readers are built in now; there was one. Each looks for one kind of failure, and says what is always a must-fix. `smitten roles man` and `guides/reference/roles.md` have them in a table: what each catches, when it runs, how heavy it is and where it came from.
- Three of them are gates: one quick, cheap read after each change, before you see it. `smit-reviewer-gate-skeptic` reads the words, `smit-reviewer-gate-layout` looks at the pages, and `smit-reviewer-gate-combined` does both. They work on any doc, and a manuscript does not have to name them.
- The others run when you or your manuscript name them, or when the change needs one: `smit-reviewer-first-timer`, `smit-reviewer-hungry-reader`, `smit-reviewer-layout-checker`, `smit-reviewer-strunk-and-white`, `smit-reviewer-skeptic`, `smit-reviewer-what-if`, `smit-reviewer-skimmer`, `smit-reviewer-safe-to-send`, `smit-reviewer-fry-goat`, and the `smit-reviewer-fact-checker` that was there before.
- After the gate, only the readers a change touches look at it. All of them read once before approval, or when you ask.
- An AI that edits is told to make the change the cause needs, even a big one, and to ask before it takes out something you wrote. It can turn a reader down, and says why. A must-fix it turns down is yours to decide.
- One request makes one round file, however many rounds it took. After a full read, only the readers who had a must-fix look again.
- Approving asks for one full read, and for someone to have read the text as it stands. It used to call a review out of date after any fix.
- A review of a doc that names no readers runs a default set: `smit-reviewer-fact-checker`, `smit-reviewer-first-timer` and `smit-reviewer-layout-checker`. Name any reader in `reviewers` and only yours run.
- A role can start from a built-in: `"extends": "smit-reviewer-what-if"`. Your checks are added to its checks, and your own `who`, `caresAbout`, `outOfScope`, `weight` and `reads` replace its own. `"replace": ["check"]` makes your list stand alone. The readers of the examples and guides that match a built-in work this way now.
- `smitten roles list` says which built-in a role inherits from. `smitten roles show` prints a role with `extends` or `members` filled in, as its reader gets it.
- `smitten roles man` shows how to write a reader that pushes back.
- A full page made of a picture with words on it keeps its words in Markdown, AsciiDoc, the web page, EPUB, Word and PowerPoint. It came out as the bare picture, with the words below it or gone.
- `smitten export --format png` gives the pages of the PDF in the PDF's own paper size, header and footer, also when the doc does not list PNG.
- An AI that runs smitten is told to put every argument in double quotes, so a path with a space in it works. `smitten start-here` says it too.
- A reader gets every page picture before it starts, and is told never to render or build anything to see the doc. One tried to write its own PDF viewer. A page that will not open is reported, not guessed at.
- The book [Fry Say Less Better More](examples/exports/fry-say-less-better-more/fry-say-less-better-more-v1-us-letter.pdf) has new pages and pictures: Fry writes the rules, what to do when a long chat wanders, and Fry reads by the fire.
- To put the new rules in your own CLAUDE.md, run `smitten install agent claude <folder>` again.

## 0.0.28 (2026-12-27)

- The book Fry Say Less Better More also comes as an [EPUB](examples/exports/fry-say-less-better-more/fry-say-less-better-more-v1.epub), [Markdown](examples/exports/fry-say-less-better-more/fry-say-less-better-more-v1.md) and [AsciiDoc](examples/exports/fry-say-less-better-more/fry-say-less-better-more-v1.adoc). The printed book is the same.
- The picture at the top of the README has the moon alone again, without Santa's sleigh.

## 0.0.27 (2026-12-26)

- An AI could start a doc out of sight, in a temporary folder. smitten now tells it to write in the workspace from the start, so you can watch it and stop it early. It can still start somewhere else when it has a reason, but it has to say so first. To put this in your own CLAUDE.md, run `smitten install agent claude <folder>` again.
- smitten now tells an AI to have one or two of the doc's readers look at a change before you see it, on a cheap model, without being asked. It used to tell it not to. The whole panel still runs only when you ask.
- It also tells an AI to find the cause of a problem, make the smallest change that fixes it, and say so when it sees it another way.
- `smitten reviews list` and `smitten iterations list` take `--doc <doc>/<version>`, as the other lists do. They said there was nothing, so an AI could think nobody had read the doc.
- smitten tells an AI to keep all your requests in one review, with the time of each, until the whole panel reads again, and to save small requests in a row as one round. Each one used to become its own file. In a public repo it writes them in plain words and leaves out anything private.
- New example: the book [Fry Say Less Better More](examples/exports/fry-say-less-better-more/fry-say-less-better-more-v1-us-letter.pdf), seven rules for your AI.
- The picture at the top of the README: Santa's sleigh, pulled by a goat, crosses the moon.

## 0.0.26 (2026-12-26)

- `smitten image remove` deletes only pictures, and only in the folder you name. A path with `..` could delete a file outside it, and a file that is not a picture could go too.
- `smitten image add` stops when it cannot read `assets.smit.json`. It wrote a new one, and the alt text of every other picture in the folder was lost.
- Pictures added, changed or removed at the same time each keep their alt text.
- An SVG picture from a website no longer keeps an address of another site in its colors, its styles or its animations.
- Words on a picture: one in a comment can no longer stop the export, a `\]` in the words no longer undoes the drawing, and a code sample that shows such a picture or `#outline()` stays as you wrote it.
- A narrow picture with words on it keeps its width in every format but PowerPoint. In the web page, EPUB and Word it also stays in the center or on the right. A theme of your own that has a `reference.docx` needs the styles `Centered Picture` and `Right Picture` for that in Word.
- When a doc gets shorter, export deletes the PNG and SVG pages it no longer has.
- In PowerPoint, a table with text under it now shows in every program. Both were in one place of the slide, and a program that shows one thing for each place left the table out.
- PowerPoint keeps every picture. One with words on it, one in `#align(center)`, a box, a frame or a list, and one beside text came out as only its alt text. A caption now shows under its picture where the alt text stood, the alt text is the picture's description, and a slide that carries on after a picture repeats the title.
- `smitten image show`, `update` and `remove` find the alt text of a picture in a folder inside the assets folder. They read the `assets.smit.json` of the folder above.
- A `#pic` in a comment or a code sample no longer counts as a use of the picture in `image remove` and `vet`, and one written over two lines now does.

## 0.0.25 (2026-12-25)

- The set-up guide (`smitten man show setup`) says to install smitten first, that an AI agent needs an account and may need a paid plan, that `npm` comes with Node.js, and which lines of the smitten block to copy into `AGENTS.md`.
- The word list (`smitten man show words`) says more exactly what a review run, a reviewer and an iterator are.
- `smitten gendocs` is gone. It only made the reference pages of smitten's own repo. `smitten man` shows what it always did.

## 0.0.24 (2026-12-25)

- Words placed on a picture now stay on it in the web page, EPUB, Markdown, AsciiDoc, Word and PowerPoint. smitten draws the two as one picture, as the PDF shows them, and puts the words in its description. Before, the picture stood empty with the words under it. When the words hold a link, they stay under the picture so the link works.
- In an EPUB, a picture with a fixed size, such as a QR code, now keeps it in readers that ignore styles. It could fill the page.

## 0.0.23 (2026-12-25)

- A heading written with `outlined: false` stays out of the contents in the web page, EPUB, Markdown and AsciiDoc too, as it always did in the PDF. In Word it is still listed, because Word makes its own list from every heading.

## 0.0.22 (2026-12-25)

- Each doc has its own folder in `exports/` again, with all its versions flat in it: `exports/menu/menu-v1.pdf` and `exports/menu/menu-v2.pdf`. 0.0.21 put the files of every doc right in `exports/`; those stay where they are.
- Its pictures and pages are beside it: `exports/menu/menu-v1-assets/`, `menu-v1-png/` and `menu-v1-svg/`.
- Two docs can no longer make a file with the same name, so export no longer stops for that.

## 0.0.21 (2026-12-25)

- Finished files go right in `exports/`, and the name says the version: `exports/menu-v1.pdf`, where it was `exports/menu/v1/menu.pdf`. What you exported before stays where it is.
- Markdown, AsciiDoc and a web page with `"folder": true` share one folder of pictures, `menu-v1-assets/`. The web page is `menu-v1.html` beside it, where it was `index.html` in a folder of its own.
- PNG and SVG pages go in a folder too: `menu-v1-png/` and `menu-v1-svg/`.
- When two docs would make a file with the same name, export stops and names them.

## 0.0.20 (2026-12-25)

- A workspace can keep its docs right in its own folder, beside `exports/`: set `"srcDir": "."` in `work.smit.json`. Export still refuses to write into a doc.
- DEVELOPING.md is the one page for people who work on smitten itself. It is no longer part of the guide.

## 0.0.19 (2026-12-25)

- The set-up guide (`smitten man show setup`) has a step for getting an AI agent: GitHub Copilot, Claude Code or another.
- The README, the set-up guide and a new page for developers, DEVELOPING.md, are now one smitten doc in `guide/`, with one PDF of it all.
- `smitten vet` no longer calls a picture of a page a QR code when the page only has one on it. A picture that is a QR code is still an error.

## 0.0.18 (2026-12-25)

- A web page can be exported as a folder: set `"formats": {"html": {"folder": true}}` and the export makes `<doc>-html/` with `index.html` and its pictures as files in `assets/`. The style sheet and fonts stay inside `index.html`.
- One file with the pictures inside is still what you get when nothing is set. `smitten preview` always shows one file.
- `smitten open` finds the page in its folder.

## 0.0.17 (2026-12-25)

- SVG pictures come in from a website or an HTML file: drawings written into the page, small icons, and pictures that link to a `.svg` file. Before, each left a To-do note. Two that are the same are saved once.
- An icon that draws a part kept elsewhere in the page takes that part along. Scripts and links to other sites are left out of the saved file.
- A drawing smitten cannot bring in whole still gets a To-do note, and `extract.json` says why.
- A picture held inside the page's own HTML (a `data:` address) comes in too.

## 0.0.16 (2026-12-25)

- `smitten open <doc>` opens the finished PDF, and `--print` only prints the command that would. `--format` picks another format, or `source` for the text.
- `smitten open --file <path>` does the same for any file, with no workspace needed.
- It uses VS Code, else LibreOffice or OpenOffice for office files, else the computer's own app. `smitten config --set-open-cmd "open -a Preview {file}"` sets which program opens your files, with `{file}` where the path goes. `smitten open list` shows commands to choose from for your computer, or for `mac`, `windows`, `linux` or `all`. `export --preview` uses it too. It changes only that one setting: your comments in `user.smit.json` stay.
- `preview`, which picks a program by format, now works only in your own `user.smit.json`. A workspace that still sets it gets a warning, `moved-setting`, and works as before otherwise, so a workspace from someone else cannot pick the programs that run on your computer.
- `smitten man show setup` is a short guide to setting up your computer for writing docs: Pandoc and Typst, VS Code and its extensions, and LibreOffice.
- `smitten image list` prints each picture once, also when several docs share its folder, and names the docs that can use it. The alt text is cut at 80 characters; `image show` has all of it. In `--json`, `docs` is a list that takes the place of `doc` and `version`.
- A new example, [Two Lists](examples/exports/clawd-fry-two-lists/v1/clawd-fry-two-lists.pdf): a sideways page with Clawd's plan beside Fry's list.
- The travel checklist example has a new layout, on a stone slab.
- `draft.typ`, the raw draft of an imported web page, no longer cuts off a heading that has a link anchor in it. The sections were already right.

## 0.0.15 (2026-12-25)

- Every list command prints a table: column headings, columns that line up, and long text cut to fit your terminal window. `--json` is the same as before, and so is the full text when the output goes to a file or an agent.
- `smitten docs list` prints one line per version instead of a tree, and starts it with the doc's name, the one other commands take. `--paths` prints the folders.
- `docs list`, `assets list`, `image list`, `qr list` and the lists with `--doc` say so when they find nothing.

## 0.0.14 (2026-12-25)

- `smitten search "kidney beans"` finds words in the text of your docs. It prints the file and line, the heading and some of the text around them.
  - It finds a phrase that has bold, a link or a line break in it, and leaves out the Typst around the words.
  - It looks in the current version of every doc in the workspace. `--doc` picks one doc or an older version, `--workspace` another workspace and `--all-workspaces` all of them.
  - `--in reviews`, `--in settings` or `--in notes` looks there instead of in the text.
  - It prints 20 places and says how many there are; `--limit` changes that. It also takes `--regex` and `--json`.

## 0.0.13 (2026-12-25)

- Text inside `#page(...)[ ]` now shows on the web page. It was missing, so the `certificate` template gave an empty page.
- The `smit-slides` theme makes PowerPoint: add `"pptx": {}` to `formats`. The text, lists and tables can be edited there. The bar at the top is gray, whatever `colors.accent` says.
- PowerPoint keeps the pictures of a grid. Before, only their alt text came through. A slide holds two of them side by side, each with its label under it; more go on a next slide with the same title.
- A PowerPoint file no longer starts with an extra title slide when the first slide already has the title.
- `syntax list` is a menu now, in two branches kept apart: `smitten` is what only works in smitten, and `typst` is 28 new snippets of plain Typst to copy, by type (tables, layout, forms, links, styling). `syntax list typst tables` prints one type and `syntax list all` everything. With `--json` it also gives the branch and the type.
  - `syntax find <words>` searches both, also by words the list does not show, such as `checkbox`.
  - `syntax show` says which branch an entry is from and gives an example of each thing smitten adds.
  - `syntax try <name>` renders one to a picture.
  - `syntax gallery` makes a PDF with the code at the left and the result at the right: `gallery typst`, `gallery smitten` or both. What smitten adds has its options under the code.
- More galleries, each a PDF to look through:
  - `themes gallery`: the same recipe in every theme.
  - `themes fonts gallery`: every font you have, each with its setting. `--download` gets the basic and extra fonts first.
  - `themes headers gallery` and `themes footers gallery`: each one on a page, and the words they can hold.
  - `syntax templates gallery`: every page of every template.
  - With `--workspace` the ones for themes, fonts, headers and footers show that workspace's own first.
- Two more built-in page templates: the header `smit-header-nav-alt` has the section at the left and the navigation links at the right, and the footer `smit-footer-nav-alt` has the title at the left. The first ones are now `smit-header-nav` and `smit-footer-nav`; the old name `smit-navigation` still works and prints a note.
- The QR code example opens smitten's page on GitHub.
- `smitten --help` and the command tree say what each group is for. `syntax`, `image` and `qr` are now under Library, `extract` and `compare` under Workbench. No command changed its name.
- The `checklist` template shows one box for each item. It showed a bullet and a box. Some items are ticked.
- Bringing in a website can start with a look: `extract <address> --look` opens one page, prints its links and stops. The agent then picks the pages with `--add`, can look at one of those for its links too, and only the picked pages come in. An `--add` address ending in `*` is every link that starts so.
- Without a look, a website brings in at most 50 pages, not 500. `--max <n>` changes that.
- Bringing in a file or a website is cleaner:
  - A heading with a link target inside it stays whole, and links to it work.
  - An icon that is only empty italic or bold leaves nothing behind.
  - From a website it also leaves out a menu above the title that the page does not mark as one, the "Skip to main content" link and the chat window.

## 0.0.12 (2026-12-25)

- Bringing in a Word, PowerPoint or HTML file now also cuts it into sections: `extracted/sections/` holds one Typst file per part, cut at the headings and numbered in reading order. The agent copies and fixes those files instead of typing the text again. PDFs work as before.
- Bring in a website: `docs new <doc> --as v1 --source https://...` follows the links under that address and makes one section of each page, with its pictures. Links between the pages become links inside the document.
  - It reads one page a second, at most 500 pages and 10 links deep, and leaves out menus, headers and footers.
  - `website.json` lists every page: brought in, failed, skipped or undecided, and why. It also lists links in the text to pages that were not brought in. A run that stops goes on where it left off.
  - `extract <address>` does the same without making a document. `--add` brings in more pages and `--skip` leaves some out.
- A new setting, `web`: smitten obeys a site's robots.txt unless you set `"web": {"robots": false}` in `user.smit.json` or `work.smit.json`.

## 0.0.11 (2026-12-25)

- A new setting, `text`, sets the font and the sizes of the body and the first three heading levels, for all your workspaces, one workspace or one document: `"text": {"font": "smit-modern", "size": "11pt", "h1": "24pt"}`. Every key is optional, and a size written in a section still wins.
- Five free fonts with easy names: `smit-modern` (Inter), `smit-easy-read` (Atkinson Hyperlegible), `smit-book` (Source Serif 4), `smit-headline` (Montserrat) and `smit-code` (JetBrains Mono).
- `install fonts` downloads those five once, for every workspace. `install fonts --extra` adds ten more, `install fonts "Lato"` downloads any other font from Google Fonts, and `--workspace` keeps it with that workspace. smitten downloads a font only when you ask.
- Your own font files work: put them in a `fonts` folder in the workspace, or beside your `user.smit.json` for every workspace. `workspaces new --from` copies the workspace's folder.
- The html and epub carry the font inside the file.
- A font that is not there never stops an export: `export` and `vet` say so and give the command that gets it. `vet` also prints a note about a font that only this computer has.
- `themes fonts list` shows every font a document can use and where it comes from. `--computer` adds the fonts installed on the computer.
- A table in a panel of the `smit-program` theme stays a table. It came out as plain text before.
- Five new page templates, for `docs new <doc> --as v1 --template <name>`:
  - `certificate`: one landscape page with a double border, a seal, and lines for the name, the date and a signature.
  - `brochure`: a tri-fold brochure on one letter sheet, printed on both sides.
  - `slides`: wide 16:9 slides for a PDF, one idea on each, numbered after the first.
  - `card-sheet`: eight cards on a letter page, with dashed lines to cut along. Two numbers at the top change how many.
  - `booklet`: letter paper folded in half. Long text runs on from page to page.
- A document made from `certificate`, `flyer`, `card-sheet` or `appreciated-letter` leaves out the header and footer the workspace prints on every page.
- A letter made from `appreciated-letter` has a page number on each page after the first.
- Three new built-in themes, `smit-brochure`, `smit-slides` and `smit-booklet`. You write in reading order, and the brochure and booklet themes put the pages where the folds need them. Print on both sides and flip on the short edge. They make every format but Word and PowerPoint.
- A brochure panel or a slide that holds too much stops the export with a message that names it. Nothing is cut off.

## 0.0.10 (2026-12-25)

- The built-in themes, roles and page template have shorter names that start with `smit-`: `smit-default`, `smit-program`, `smit-card`, `smit-navigation`, `smit-reviewer-fact-checker` and so on. The old names still work, and a note says the new one.
- `workspaces new` no longer makes a `feedback` folder.

## 0.0.9 (2026-12-24)

- `export` makes four more formats: epub, Markdown (`md`), AsciiDoc (`adoc`) and plain text (`txt`).
- A Markdown or AsciiDoc export gets a folder of its own, with its pictures in `assets/` beside the text.
- A settings file can turn off a format that a broader level turns on, with `"html": false`.
- The PNG and SVG pages of a long document stay in order past page 9.

## 0.0.8 (between 2026-12-18 and 2026-12-24)

The first version in git. The number was set by December 21; the exact day was not written down.

- The tool is now called smitten, and settings files end in `.smit.json`.
- Reviewers, proofreaders and iterators are all roles: one `roles/` folder, one `roles` command and a `type` in every file.
- The `iterator` setting names the voice that edits are made in. Two are built in: plain-spoken, and Strunk and White.
- The `reviews` and `iterations` commands save, list and show review runs and edit rounds, and check each file. `reviews show` ends with a checklist of what was asked and what is done.
- What a person asks for in their own words is saved as a review by `human`.
- `start-here` shows where to begin: the setup guide when there is no workspace, else the common tasks and the command tree.
- `man` prints the manual, by topic.
- `docs new` starts an `ABOUT.md`: who reads the document, how, and the author's choices.
- `install` writes only the block in an agent's file. The skills stay in the program, under `skills list` and `skills show`.
- The "publish" skill is now "approve".
- An export folder can no longer be a folder that holds source files.

## 0.0.7 (2026-12-18)

Some of these changes may have come with 0.0.8, as the records give only the day.

- `--json` on the commands that print data.
- `version` also shows when the program was built and for which system.
- QR codes and pictures have captions, with settings for their size, width and alignment.
- An author can turn a page sideways for a wide table or picture.
- A composite reviewer reads as several reviewers in one.
- More Typst templates to start a document from.
- `new` commands need a name and something to copy from; the blank starter is gone.
- Built-in names start with `smith-`.
- `install` asks before it overwrites a file.

## 0.0.2 (2026-12-17)

- `preview` makes the page once and ends. `preview --watch` keeps it up to date while you edit.
- `install deps` tells how to get Pandoc and Typst, and which versions suit each other.

## 0.0.1 (2026-12-16 to 2026-12-17)

The first numbered version.

- Documents are written in Typst: a manuscript, with one file for each section.
- `export` makes PDF, PNG, SVG, HTML, DOCX and PPTX.
- `extract` and `docs new --source` bring in an old document, with its pictures, colors, check boxes and QR codes. `compare` checks that no words were lost.
- `vet` checks a document, a workspace or every workspace.
- `preview` shows every page in the browser.
- Three themes: the default, a folded program and a study card. A workspace can have its own.
- The theme owns the colors. A document or a workspace can set its own.
- Named headers and footers, with links to the top, the contents and the sections before and after.
- QR codes are made from a link, with `#qr` or `#pic`, and `qr encode` and `qr decode` work on image files.
- Commands to list, show and make docs, roles, themes, assets, images and workspaces.
- Reviewers can be light, standard or heavy.
- The themes and skills are built into the program.
