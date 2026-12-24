// The program theme: a single-fold program. One US letter sheet, landscape, printed on both sides
// and folded in half, makes 4 panels of 5.5in x 8.5in. The author writes the panels in reading
// order, one section file each, separated by #pagebreak() in manuscript.typ: front cover, inside
// left, inside right, back. This theme imposes them: printed page 1 is back | front, page 2 is
// inside left | inside right. Print two-sided, flip on the short edge.
//
// A panel section holds no set or show rule (one would wrap the #pagebreak() that follows it and hide
// it from the split); text styling comes from this theme. A panel that does not fit its 5.5in x 8.5in
// is an error that names it, never clipped text. The theme has no header, footer or contents, and
// takes no color except colors.accent for the bar at the top of each panel. Headings and body text stay
// the text color and color never carries meaning alone. The theme has a style.css but no
// reference.docx or reference.pptx, so it exports to html as well as pdf, png and svg, but not to docx
// or pptx.

#let panel-names = ("front cover", "inside left", "inside right", "back")

// The elements of c, with every sequence opened up (an include is a sequence inside a sequence).
#let flatten(c) = if c.has("children") { c.children.map(flatten).flatten() } else { (c,) }

#let is-blank(c) = c.func() == parbreak or repr(c.func()) == "space"

// The body cut at each #pagebreak(), as four contents in reading order.
#let split-panels(body) = {
  let chunks = ((),)
  for c in flatten(body) {
    if c.func() == pagebreak { chunks.push(()) } else { chunks.last().push(c) }
  }
  if chunks.len() != 4 {
    panic("docsmith: the program theme wants 4 panels (front cover, inside left, inside right, back) separated by #pagebreak(); found " + str(chunks.len()))
  }
  for (i, ch) in chunks.enumerate() {
    if ch.all(is-blank) { panic("docsmith: the program theme's " + panel-names.at(i) + " panel is empty") }
  }
  chunks.map(ch => ch.join())
}

#let conf(s, body) = {
  let colors = s.at("colors", default: (:))
  let accent = colors.at("accent", default: none)
  let bar = if accent == none { luma(60) } else { rgb(accent) }

  set document(title: s.at("title", default: ""), author: s.at("authors", default: ()))
  set page(width: 11in, height: 8.5in, margin: 0pt)
  set text(font: ("Libertinus Serif", "DejaVu Sans Mono"), size: 10.5pt, lang: s.at("lang", default: "en"))
  set par(justify: false, leading: 0.6em, spacing: 0.75em)
  set list(spacing: 0.55em, indent: 0.3em, body-indent: 0.5em)
  set enum(spacing: 0.55em, indent: 0.3em, body-indent: 0.5em)
  set terms(tight: true, spacing: 0.4em, hanging-indent: 1em, separator: [: ])
  set table(stroke: 0.5pt + luma(190), inset: 4pt)
  show heading.where(level: 1): set text(size: 26pt, weight: "bold")
  show heading.where(level: 1): set block(above: 0pt, below: 0.5em)
  show heading.where(level: 2): it => block(above: 1.15em, below: 0.5em, breakable: false)[
    #text(size: 12.5pt, weight: "bold", it.body)
    #v(-0.45em)
    #line(length: 100%, stroke: 0.6pt + luma(120))
  ]
  show heading.where(level: 3): set text(size: 10pt, weight: "bold")
  show heading.where(level: 3): set block(above: 0.9em, below: 0.35em)

  let panels = split-panels(body)
  // One panel: a fixed 5.5in x 8.5in cell whose content must fit inside the margins.
  let cell(n) = block(width: 100%, height: 100%, inset: (x: 0.5in, top: 0.6in, bottom: 0.5in), breakable: false, {
    place(top + left, dy: -0.3in, rect(width: 100%, height: 5pt, fill: bar, stroke: none))
    layout(size => context {
      let h = measure(width: size.width, panels.at(n)).height
      assert(h <= size.height, message: "docsmith: the program's " + panel-names.at(n) + " panel is " + str(calc.round((h - size.height).pt(), digits: 1)) + "pt too tall for its 5.5in x 8.5in")
      panels.at(n)
    })
  })
  let sheet(left, right) = grid(columns: (1fr, 1fr), rows: (1fr,), cell(left), cell(right))
  // page 1: back | front; page 2: inside left | inside right
  sheet(3, 0)
  pagebreak()
  sheet(1, 2)
}
