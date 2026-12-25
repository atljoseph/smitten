# smitten syntax: two branches, with try, find and gallery

## Commands
- `syntax list`: the two branches and their counts: `smitten` (8) and `typst` (28)
- `syntax list smitten`: what only works in smitten
- `syntax list typst`: the types: tables 5, layout 10, forms 3, links 4, styling 6
- `syntax list typst <type>`: that type's snippets, in aligned columns
- `syntax list all` or `--all`: everything, under two headings
- `syntax show <name>...`: the code, saying which branch it is from
- `syntax try <name>`: render a PNG to a temp folder and print its path
- `syntax find <words>`: match names, summaries and hidden search words
- `syntax gallery typst`: a PDF of the plain Typst snippets, code left, result right
- `syntax gallery smitten`: the same for what smitten adds, with an example of each
- `syntax gallery` or `syntax gallery all`: one PDF with both, under two headings
- `syntax templates list` and `show` stay as they are

## Keeping the branches apart
- Every `typst` snippet must compile with plain Typst, smitten not loaded; a test enforces it
- Move `table-wide` under `show landscape` and `link-qr` under `show qr`, as their examples
- Rename the `checklist` snippet to `tick-list`, since a template is already `checklist`

## Finish what is half done
- Replace sample words I made up (math line, cooking steps) with words from your docs
- Read the HTML of each snippet and note what it loses
- Update the list tests, `syntax man`, help text, changelog, version and generated docs
- Run `scripts/test-all.sh`; you commit

## Two fixes found on the way
- `checklist` template: show one box per line, not a bullet and a box
- Default workspace `demo` points at `/tmp/ds-about`, which has no `work.smit.json`: remove that default from your `user.smit.json`

## Not in this plan
- `syntax add`, and a fonts gallery (`themes fonts gallery`)
