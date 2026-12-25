// The card theme: a study card, front and back, 5in x 3in (an index card), packed with small
// type (5.8pt) in 3 columns. The author writes the front in one section and the back in another,
// separated by #pagebreak() in manuscript.typ. Headings: a level 1 is the card's title, a level 2 a
// small bold label with a thin rule; the run-in labels of the dense text are the author's own *Label.*
// in bold. The theme has no header, footer or contents, and takes no color except colors.accent for the
// thin rule under a label. Headings and body text stay the text color and color never carries meaning
// alone. The card is 2 pages: text that runs on to a third is an error, never a smaller
// type. The theme has a style.css but no reference.docx or reference.pptx, so it exports to html as
// well as pdf, png and svg, but not to docx or pptx.

#let conf(s, body) = {
  let colors = s.at("colors", default: (:))
  let accent = colors.at("accent", default: none)
  let rule = 0.4pt + if accent == none { luma(60) } else { rgb(accent) }

  set document(title: s.at("title", default: ""), author: s.at("authors", default: ()))
  set page(width: 5in, height: 3in, margin: (x: 0.13in, y: 0.11in), columns: 3)
  set columns(gutter: 0.1in)
  set text(font: ("Libertinus Serif", "DejaVu Sans Mono"), size: 5.8pt, lang: s.at("lang", default: "en"), hyphenate: true)
  set par(justify: false, leading: 0.4em, spacing: 0.4em)
  set list(spacing: 0.3em, indent: 0pt, body-indent: 0.35em, marker: [•])
  set enum(spacing: 0.3em, indent: 0pt, body-indent: 0.35em)
  set terms(tight: true, hanging-indent: 0.6em, separator: [ ])
  set table(stroke: 0.3pt + luma(170), inset: 1.4pt)
  show heading.where(level: 1): set text(size: 8.5pt, weight: "bold")
  show heading.where(level: 1): set block(above: 0pt, below: 0.35em)
  show heading.where(level: 2): set text(size: 6.3pt, weight: "bold")
  show heading.where(level: 2): it => block(above: 0.7733em, below: 0.3867em, breakable: false)[
    #it.body
    #v(-0.6076em)
    #line(length: 100%, stroke: rule)
  ]
  body
  context assert(counter(page).final().first() <= 2, message: "smitten: the card holds a front and a back; the text runs on to page " + str(counter(page).final().first()))
}
