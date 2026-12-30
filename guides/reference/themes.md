# Themes

smitten 0.0.37

A theme is how a document looks: the page, the fonts, the header and footer, the tables. It is not an agent: roles read a document (see `smitten man show roles`), a theme only lays it out.

## Which theme a version uses

The `theme` key of the version's `manuscript.smit.json`, else the doc, workspace or user level, else `smit-default`. A name is a folder in the workspace's `themes/` folder (`themesDir`), else a built-in theme of that name (`smit-default`, `smit-booklet`, `smit-brochure`, `smit-card`, `smit-program` or `smit-slides`), so a built-in needs no copy; a folder with a built-in's name replaces it for that workspace. A name that is neither is `unknown-theme`.

## Making your own theme

`smitten themes new --name <name> --from <donor>` copies a theme a manuscript or doc uses, one in the workspace, or a built-in one (`smit-default`, `smit-booklet`, `smit-brochure`, `smit-card`, `smit-program` or `smit-slides`) to `themes/<name>/`; both flags are required, and with no `--from` nothing is written and the valid donors are listed with their source type and source name; set `"theme": "<name>"` in the manuscript and edit the copy. `smitten themes list --workspace <name>` shows the built-ins and the workspace's own, each with its files, the formats it can make and the docs that use it. The fonts, colors, headers and footers the themes name or read have their own pages: `smitten themes fonts man`, `smitten themes colors man`, `smitten themes headers man` and `smitten themes footers man`. `smitten themes show <name>` prints one in full by tier (the built-in, then the workspace's own file of that name, marked when it replaces the built-in), then the versions that use it. `themes list --doc <doc>[/<version>]` lists only what that version uses (a doc alone means its current version), by tier (built-in, global, workspace, doc, manuscript), each item with the file it comes from and what it replaced; it needs a workspace and cannot be used with `--all-workspaces`. The same `--doc` is on `themes fonts list`, `themes colors list`, `themes headers list` and `themes footers list`.

### What a theme folder holds

A theme makes a format only when the folder holds that format's file (md, adoc and txt need none, so every theme makes them); a doc that exports a format the theme has no file for is `unknown-theme`. With no `--format`, export makes the formats the settings name (pdf and html unless a level sets others), so a theme needs the files for those: a theme with no `style.css` cannot make html, and `preview` (which makes html) refuses it. `smitten themes list` shows what each theme makes, and the built-in themes are listed below with the same rule.

| File | Makes | What it is |
| --- | --- | --- |
| `template.typ` | pdf, pdf-booklet, pdf-booklet-seq, png, png-booklet, png-booklet-seq, svg | The Typst template: the layout of pdf, png, svg and the booklets. It must define `conf(s, body)` (below). |
| `style.css` | html, epub | The style sheet of the html and epub exports. |
| `reference.docx` | docx | The Word document whose styles the docx export takes (Pandoc's reference document). |
| `reference.pptx` | pptx | The PowerPoint document whose layouts the pptx export takes (Pandoc's reference document). |

Other files in the folder are copied beside the template, so the template can use them.

### The `conf(s, body)` contract

`template.typ` must define one function, `#let conf(s, body) = { ... body }`. smitten's generated main file does `#import "/_theme/template.typ": conf` and `#show: conf.with(json("/_smitten/settings.json"))`, so `conf` is called once with the settings dictionary `s` and the whole document as `body`, and it must return `body` (set and show rules around it). Read a key with `s.at("key", default: ...)`: a key may be missing. Start from a copy of the default theme, which draws the header and footer, the contents page, tables, notes and code blocks.

The keys of `s`:

| Key | Holds |
| --- | --- |
| `title` | The version's title (text). |
| `version` | The version's label (text). |
| `date` | The release date, as written, or empty. |
| `lang` | The text language for hyphenation and quotes (default `en`). |
| `paper` | The Typst paper name (default `us-letter`). |
| `authors` | A list of the authors' names. |
| `skip` | A list holding `first` and/or `toc`: pages that print no header and footer. |
| `header` | Left out when the header is off; else a string (left-aligned) or a list of 2 (left, right) or 3 (left, center, right) strings. `{date}` is already filled; `{title}`, `{version}`, `{section}`, `{page}`, `{pages}`, `{top}`, `{prev}`, `{next}` and `{toc}` are left for the theme to fill. |
| `footer` | As `header`. |
| `colors` | Left out when none is set; else a dictionary of the optional keys `accent`, `tableHeader`, `tableHeaderText`, `tableRule`, `note` and `codeFill` (each `#rrggbb`) and `named` (a name-to-colour dictionary the author's `swatch()` reads). |
| `text` | Left out when none is set; else a dictionary of the optional keys `font`, `size`, `h1`, `h2` and `h3` (text). smitten applies them after `conf`, so a theme need not read them; give a heading its size with a set rule (`show heading.where(level: 2): set text(size: 16pt)`), so the setting can change it. |

### What a workspace theme may not do

The template is Typst you write, so vet and export hold it to the rules for author files: no call to `image`, `read`, `json`, `yaml`, `csv`, `toml`, `xml`, `cbor` or `plugin`, and no import, or the finding is `unsafe-code` and export stops. The built-in themes need none of these. Typst also runs with its root on the stage folder, so nothing outside it can be read. The style sheet and the reference documents are not read by vet.

## Built-in themes

Generated by `go generate` from the themes folder and the same text `smitten themes man` prints. Do not edit.

## smit-booklet

Makes: pdf, png, svg, html, epub, md, adoc and txt.

Files:

- `style.css`
- `template.typ`

## smit-brochure

Makes: pdf, png, svg, html, epub, md, adoc and txt.

Files:

- `style.css`
- `template.typ`

## smit-card

Makes: pdf, png, svg, html, epub, md, adoc and txt.

Files:

- `style.css`
- `template.typ`

## smit-default

Makes: pdf, png, svg, html, docx, pptx, epub, md, adoc and txt.

Files:

- `reference.docx`
- `reference.pptx`
- `style.css`
- `template.typ`

## smit-program

Makes: pdf, png, svg, html, epub, md, adoc and txt.

Files:

- `style.css`
- `template.typ`

## smit-slides

Makes: pdf, png, svg, html, pptx, epub, md, adoc and txt.

Files:

- `reference.pptx`
- `style.css`
- `template.typ`
