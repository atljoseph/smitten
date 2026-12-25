---
name: smitten-intake-pdf
description: Bring an old PDF in. Use when the person says "bring in this PDF", "turn this PDF into something I can edit", "start from this old PDF" or hands over a .pdf. Runs the same steps as smitten-intake, with the PDF read inside smitten.
---

# smitten-intake-pdf

Read `smitten skills show intake` first and follow its steps. This is only what differs for a PDF.

**Step 1, bring it in**

- `extracted/` holds `chunk-NN.md` files of 10 pages each (a `<!-- page N -->` line starts each page), `images/page-<NN>-<n>.png` and `extract.json`. There is no `draft.typ`.
- The limits are 50 MB, 300 pages, 50 million pixels an image and 120 seconds.
- **Pages with no text.** A page flagged "no text found" is a scan: it has no words to check. Before the first round, name those pages and offer to go on or to bring in a Word copy. `proven.clean` stays false while any page has no text, and approval stops for that.

**Step 2, structure it**

- Take the words from the chunks. When you can read PDF pages yourself, open the ones each chunk covers from `sources/`, for headings, lists, tables and looks only. If you cannot, a table comes in as lines of text: name the pages with tables for a person to check.
- **Tables** that run over several pages are joined into one, without the header row the PDF repeats at each page top. Cells are left-aligned unless the source centers them.
- **Colors.** `extract.json` holds a `palette`: up to 8 colors the PDF paints, most used first, without black, white and grays. Set `colors` in `manuscript.smit.json` from it: `accent`, `tableHeader` and `tableHeaderText`, then `tableRule`, `note` and `codeFill` where the source shows them, and the rest under `named`. A pale table header is often missing from the palette: read it off the page. Leave a key out when the source has no such color, and name the colors you took in the summary.
- **Looks.** Rebuild what the page shows, not only its words: a cover with a banner, a big title or colored cards is made with `#block`, `#rect` and `#grid`, filled with `#swatch("name")`, never as a plain list. Every colored card keeps its text label. Text never shrinks to fit.
- **Links.** A chunk holds only the words of a link. Its address is in the `links` of `extract.json`, with its page: `from` is `link` for one a reader clicks, `text` for an address printed on the page, and `qr` or `qr-page` for a QR code. Open the page to see which words carry it and put the `#go` on those. Where you cannot tell, list the link for the person; never guess.
- **QR codes drawn as shapes.** A page flagged for shapes may hold one. Look, and ask the person for its link; never guess it.

**Step 4, the record**

- **Links, QR codes and personal details.** Record each section's pages, and every link and QR code (`smitten man show intake`). `extract.json` finds phone numbers and emails by pattern, but not faces or names: open each picture yourself, record those that show a face as `kind: face` with the file, and add the names you read in the text. Approval stops until a person checks each one.
- **Hidden text** has the kind `white-text`, `tiny-text` or `metadata`. If `flags` says "hidden text not checked" or "alt text not checked in PDF", say that in the summary.

**After step 5, look before the person does**

Render old and new pages side by side: a `.typ` file with `#grid(columns: 2, image("<old.pdf>", page: a), image("<new.pdf>", page: b))` for each pair, compiled with `typst compile --root / x.typ "x-{p}.png"`. Open the cover, the contents, every page with a table or picture and a sample of the rest. Fix each gap in looks, and list what the manuscript cannot fix (font, page size) for the person.

**Step 7, tell the person**

Say pages, not only sections: how many you read, which could not be read, and how many sections came from them. Name the pages to look at in the preview by number.
