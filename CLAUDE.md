# Notes for Claude

smitten takes Typst as its source format. Typst makes the PDF, PNG and SVG. Pandoc reads old files in and makes the HTML, DOCX, PPTX, EPUB, Markdown, AsciiDoc and plain text.

This folder is the source of smitten itself.

- **Before you change or commit anything here, read `DEVELOPING.md`:** the layout, running Go, how a change is proven and the rules of this repo. It is not loaded for you.
- **Before you work on a document, read the smitten block in `examples/CLAUDE.md`,** and that whole file for one in `examples/`, or `guides/CLAUDE.md` for one in `guides/`.
- **Never commit or push unless asked.**
- **`workspaces/` is private.** Git ignores it on purpose. Never commit any of it, and never copy a file or any text from it into something git tracks.
- **Files that `go generate` writes are never edited by hand:** `README.md`, `internal/manual/setup.md`, `guides/reference/`, `examples/index.html` and `examples/covers/`.
