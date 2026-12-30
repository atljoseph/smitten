package reference

// PerImageTimes is how long export --per-image takes beside the other ways to make the same pictures. It is
// measured by hand, not by a test: when you measure again, change the numbers, the date and the computer.
// The man text of export and commands.md both print it.
const PerImageTimes = "**How fast is `--per-image`?** Seconds to get pictures of four pages, starting from the doc:\n" + `
| With | 52 pages | smitten is | 6 pages | smitten is |
| --- | --- | --- | --- | --- |
| smitten, ` + "`--per-image 4`" + ` | 6.9 | | 1.7 | |
| Python, PyMuPDF | 6.3 | 10% slower | 2.2 | 23% faster |
| Python, Pillow | 11.8 | 42% faster | 2.2 | 23% faster |
| ` + "`typst compile`" + ` | 16.7 | 59% faster | 2.5 | 32% faster |

"Faster" is the share of the time it saves. PyMuPDF draws from the PDF smitten makes. Pillow and Typst put together the single pages smitten makes, Pillow four pictures at once. The times leave out installing a library and writing the script.

| Last tested | 2026-12-30, the middle of three runs, taking turns, with other programs running |
| --- | --- |
| Computer | a laptop, Intel Core i5-8210Y at 1.6 GHz, 2 cores, 8 GB of memory, macOS 14.8.9 |
| Programs | smitten 0.0.40, Typst 0.15.1, Python 3.9.6, PyMuPDF 1.26.5, Pillow 11.3.0 |
| Docs | ` + "`smol-fry-business-cards`, `strunk-elements-of-style`" + ` |
`
