// Puts pages of one doc on a picture, two by two with their numbers, to scan them fast. It is for the cold
// reads (eval-prompts/COLD-READ-FIDELITY-EXAMPLES-GUIDES.md) and is not part of smitten. doc is the full path of the
// folder an export wrote the pages in, or of a PDF; from and to are page numbers.
//
//   typst compile --root / cmd/smitten/export/look.typ out.png --input doc=/tmp/menu-v1-png --input from=1 --input to=4
#let doc = sys.inputs.doc
#let name = doc.split("/").last()
// the pages of menu-v1-png are menu-v1-1.png, and the sheets of menu-v1-png-booklet are menu-v1-booklet-1.png
#let base = name.replace(regex("-png(-booklet.*)?$"), m => if m.captures.first() == none { "" } else { m.captures.first() })
#let page-file(n) = if doc.ends-with(".pdf") { image(doc, page: n) } else {
  image(doc + "/" + base + "-" + str(n) + ".png", scaling: "smooth")
}
#set page(width: 10in, height: auto, margin: 0.2in, fill: gray)
#set text(size: 9pt)
#name
#grid(columns: 2, gutter: 0.15in, ..range(int(sys.inputs.from), int(sys.inputs.to) + 1).map(n => [
  #n
  #box(fill: white, page-file(n)) // a PDF page has no white of its own
]))
