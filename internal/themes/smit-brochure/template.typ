// The brochure theme: a tri-fold brochure. One US letter sheet, landscape, printed on both sides and
// folded twice like a letter, makes 6 panels, 8.5in tall. The author writes the panels in the order a
// reader meets them, separated by #pagebreak() in manuscript.typ: front cover, inside flap, inside left,
// inside middle, inside right, back. This theme puts them where the folds need them: printed page 1 is
// inside flap | back | front cover, page 2 is inside left | inside middle | inside right. Print
// two-sided, flip on the short edge.
//
// The panel that folds inside (the flap, with inside right behind it) is 3.625in wide and the other two
// 3.6875in, so it lies flat. To fold: page 2 up, fold the right panel in, then the left panel over it.
//
// A panel that does not fit is an error that names it, never clipped text. The theme has no header,
// footer or contents, and takes no color except colors.accent for the bar at the top of each panel.
// Headings and body text stay the text color and color never carries meaning alone. The theme has a
// style.css but no reference.docx or reference.pptx, so it exports to html as well as pdf, png and svg,
// but not to docx or pptx.

#let panel-names = ("front cover", "inside flap", "inside left", "inside middle", "inside right", "back")
#let flap = 3.625in
#let wide = 3.6875in
#let panel-widths = (wide, flap, wide, wide, flap, wide)

#let sequence = [a *b*].func()
#let styled = [#set text(size: 1em); a].func()

// c cut at each #pagebreak(), as contents in reading order. An include is a sequence inside a sequence, so
// sequences are opened up. A set or show rule wraps all that follows it, so its content is cut too and the
// rule put back around each part.
#let cut(c) = if c.func() == sequence {
  let parts = (([],),)
  for child in c.children {
    let (first, ..rest) = cut(child)
    parts.last().push(first)
    parts += rest.map(part => (part,))
  }
  parts.map(part => part.join())
} else if c.func() == styled {
  cut(c.child).map(part => styled(part, c.styles))
} else if c.func() == pagebreak { ([], []) } else { (c,) }

#let is-blank(c) = if c.func() == styled { is-blank(c.child) } else if c.func() == sequence { c.children.all(is-blank) } else {
  c.func() == parbreak or repr(c.func()) == "space"
}

// The six panels in reading order.
#let split-panels(body) = {
  let panels = cut(body)
  if panels.len() != 6 {
    panic("smitten: the brochure theme wants 6 panels (" + panel-names.join(", ") + ") separated by #pagebreak(); found " + str(panels.len()))
  }
  for (i, panel) in panels.enumerate() {
    if is-blank(panel) { panic("smitten: the brochure theme's " + panel-names.at(i) + " panel is empty") }
  }
  panels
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
  show heading.where(level: 1): set text(size: 21pt, weight: "bold")
  show heading.where(level: 1): set block(above: 0pt, below: 0.55em)
  show heading.where(level: 2): set text(size: 12.5pt, weight: "bold")
  show heading.where(level: 2): set block(above: 1.1em, below: 0.5em)
  show heading.where(level: 3): set text(size: 10.5pt, weight: "bold")
  show heading.where(level: 3): set block(above: 0.9em, below: 0.4em)

  let panels = split-panels(body)
  // One panel: a fixed cell whose content must fit inside the margins.
  let cell(n) = block(width: 100%, height: 100%, inset: (x: 0.375in, top: 0.6in, bottom: 0.5in), breakable: false, {
    place(top + left, dy: -0.3in, rect(width: 100%, height: 5pt, fill: bar, stroke: none))
    layout(size => context {
      let h = measure(width: size.width, panels.at(n)).height
      assert(h <= size.height, message: "smitten: the brochure's " + panel-names.at(n) + " panel is " + str(calc.round((h - size.height).pt(), digits: 1)) + "pt too tall for the page")
      panels.at(n)
    })
  })
  let side(..order) = grid(columns: order.pos().map(n => panel-widths.at(n)), rows: (1fr,), ..order.pos().map(cell))
  // page 1, the outside: inside flap | back | front cover; page 2, the inside: left | middle | right
  side(1, 5, 0)
  pagebreak()
  side(2, 3, 4)
}
