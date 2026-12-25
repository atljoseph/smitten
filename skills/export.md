---
name: smitten-export
description: Make the finished files. Use when the person says "make the PDF", "export it", "give me a copy" or asks for a Word, slide, web, image, e-book, Markdown, AsciiDoc or plain text copy.
---

# smitten-export

1. Run `export <doc> [<version>]`. Add `--format pdf` (or png, svg, html, docx, pptx, epub, md, adoc, txt) if the person named one. Without `--out`, the files go to the finished-files folder (`outDir`, `exports/` when unset) as `<doc>/<version>/`. To name that folder, run `config <doc> --json` first.
2. If the person asks for a format the workspace or document has not turned on, such as Word, say in one sentence why it is off. A Word, slide or web copy cannot yet carry the "not an official publication" line. Do not change the setting. Offer the PDF.
3. If export stops on an error, say in one plain sentence what failed and what you need. Show the tool's own error only if asked.
4. Tell the person which folder holds the finished files and what each is called. Give the full path only if asked, or if you cannot open the folder. Open the folder if you can. If you cannot, say so. Never say you opened what you did not.
5. Say how long the export took, such as "Made in 1.6 seconds." Time the command itself (run it under `time`); never guess. With `--all-versions`, `time` gives the total only, so give the total.
6. Say that nothing was sent to anyone and that making the files does not approve the draft.

A Word, slide or web copy keeps the text, headings, lists, tables, links, images, alt text and captions. It loses or flattens the page layout and the header and footer. An e-book (`epub`), Markdown (`md`), AsciiDoc (`adoc`) or plain text (`txt`) copy keeps the same without page breaks or page layout; plain text also drops the pictures and keeps their alt text. A Markdown or AsciiDoc copy gets a folder of its own, `<doc>-md/` or `<doc>-adoc/`, which holds the file and its pictures in `assets/`, so send the whole folder. A PNG or SVG copy is one file per page. With no `--format`, export makes pdf and html unless a setting names others, and a theme can make only the formats it has files for: `smith-card` makes pdf, png, svg, html, epub, md, adoc and txt; `smith-default` makes pdf, png, svg, html, docx, pptx, epub, md, adoc and txt; `smith-program` makes pdf, png, svg, html, epub, md, adoc and txt. `smitten themes list --workspace <workspace>` shows each theme's formats, including the workspace's own.
7. To keep the files current while the person edits, run `export <doc> --watch` in the background. It exports once, then rebuilds each time a file of the doc changes and prints one line per rebuild. A failed rebuild prints its error and the last good files stay. It runs until Ctrl+C, and it leaves its files in place. Do not leave it running forever: stop it once the person is done editing this doc, moves on to other work, or the session ends.
8. If the person wants every draft, not only the current one, run `export <doc> --all-versions` (or with no doc, every version of every doc). Each version goes to its own `<doc>/<version>/` folder. A version that fails does not stop the rest, and the command exits 1 at the end. It cannot be combined with a version, `--watch` or `--preview`.
