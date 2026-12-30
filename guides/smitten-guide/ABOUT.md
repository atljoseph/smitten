# About this document
The smitten guide: the README and the set-up guide, as one doc.

## Who reads it
People who find smitten on GitHub, then people who install it.

## Author's choices
- 2026-12-25: One manuscript. Each main section is written to its own Markdown file in the repo by `go generate`, and the whole is one PDF.

## Review reports
- 2026-12-25: five AI readers read v1 (`first-timer`, `developer`, `smit-reviewer-fact-checker`, `layout`, `code-checker`) and the text was fixed from what they found. Their findings were not saved as a run.
- 2026-12-28: seven AI readers, 58 findings, 7 of them serious. No answers were saved. Since fixed: the list of examples that are not under the MIT license, what plain text keeps of a picture, which program Copilot needs, and what to do when a checksum differs. Serious and still open: First steps opens an agent before the guide says how to get one, Typst and Pandoc are never explained, and the Copilot version names no source. The smaller ones were not checked again. The findings are in git, in commit a606136, under `v1/reviews/2026-12-28-042902/`.
- 2026-12-30: one gate, for the words, in `v1/reviews/`.
