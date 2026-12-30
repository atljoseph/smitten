// The slides theme: slides for a screen or a projector, exported as a pdf. Each page is one slide, 16:9
// (13.333in x 7.5in, the size PowerPoint uses), with type large enough to read from across a room: 30pt
// text and 54pt titles. The author writes one idea per slide, separated by #pagebreak() in
// manuscript.typ. The first slide sits in the middle of its height, as a title slide; every other starts at
// the top, so the title stays in one place from slide to slide.
//
// A slide that holds too much is an error that names it, never smaller type or a second page. Every slide
// but the first carries its number at the bottom right. The theme has no header, footer or contents, and
// takes no color except colors.accent for the bar at the top of
// each slide. Headings and body text stay the text color and color never carries meaning alone. The theme
// has a style.css and a reference.pptx, so it exports to html and pptx as well as pdf,
// png and svg. The reference.pptx is the same look for PowerPoint, on its 10in x 5.625in
// slide, so every size there is three quarters of the one here. It is a fixed file: its bar stays gray, and
// its font is Times New Roman, which Windows, macOS and Office have and which looks like the one here.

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

// The slides in order.
#let split-slides(body) = {
  let slides = cut(body)
  for (i, slide) in slides.enumerate() {
    if is-blank(slide) { panic("smitten: slide " + str(i + 1) + " is empty") }
  }
  slides
}

#let conf(s, body) = {
  let colors = s.at("colors", default: (:))
  let accent = colors.at("accent", default: none)
  let bar = if accent == none { luma(60) } else { rgb(accent) }

  set document(title: s.at("title", default: ""), author: s.at("authors", default: ()))
  set page(width: 13.333in, height: 7.5in, margin: 0pt)
  set text(font: ("Libertinus Serif", "DejaVu Sans Mono"), size: 30pt, lang: s.at("lang", default: "en"))
  set par(justify: false, leading: 0.6em, spacing: 0.9em)
  set list(spacing: 0.7em, indent: 0pt, body-indent: 0.5em)
  set enum(spacing: 0.7em, indent: 0pt, body-indent: 0.5em)
  set table(stroke: 1pt + luma(190), inset: 10pt)
  show heading.where(level: 1): set text(size: 54pt, weight: "bold")
  show heading.where(level: 1): set block(above: 0pt, below: 0.6em)
  show heading.where(level: 2): set text(size: 38pt, weight: "bold")
  show heading.where(level: 2): set block(above: 0.8em, below: 0.6em)
  show heading.where(level: 3): set text(size: 30pt, weight: "bold")
  show heading.where(level: 3): set block(above: 0.8em, below: 0.5em)

  for (i, slide) in split-slides(body).enumerate() {
    if i > 0 { pagebreak() }
    block(width: 100%, height: 100%, inset: (x: 1in, top: 1.1in, bottom: 0.7in), breakable: false, {
      place(top + left, dy: -0.6in, rect(width: 100%, height: 8pt, fill: bar, stroke: none))
      if i > 0 { place(bottom + right, dy: 0.35in, text(size: 18pt, str(i + 1))) }
      layout(size => context {
        let h = measure(width: size.width, slide).height
        assert(h <= size.height, message: "smitten: slide " + str(i + 1) + " is " + str(calc.round((h - size.height).pt(), digits: 1)) + "pt too tall; move part of it to a slide of its own")
        block(width: 100%, height: size.height, align(if i == 0 { horizon } else { top }, slide))
      })
    })
  }
}
