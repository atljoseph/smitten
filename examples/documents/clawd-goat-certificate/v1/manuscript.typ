// Fry gives goat a certificate. Goat has started on the corner.
// The frame: a border whose corners curve in, inset from the page edge.
#let frame(inset, r, stroke) = place(top + left, layout(size => {
  let (w, h) = (size.width - 2 * inset, size.height - 2 * inset)
  let k = 0.5523 * r
  place(top + left, dx: inset, dy: inset, curve(stroke: stroke,
    curve.move((r, 0pt)), curve.line((w - r, 0pt)),
    curve.cubic((w - r, k), (w - k, r), (w, r)), curve.line((w, h - r)),
    curve.cubic((w - k, h - r), (w - r, h - k), (w - r, h)), curve.line((r, h)),
    curve.cubic((r, h - k), (k, h - r), (0pt, h - r)), curve.line((0pt, r)),
    curve.cubic((k, r), (r, k), (r, 0pt)), curve.close(mode: "straight")))
}))
// The seal: a toothed ring around two circles.
#let seal = box(width: 1.3in, height: 1.3in)[
  #place(center + horizon, circle(radius: 0.58in, stroke: (thickness: 7pt, dash: (3.5pt, 3.79pt))))
  #place(center + horizon, circle(radius: 0.5in, stroke: 1.5pt))
  #place(center + horizon, circle(radius: 0.45in, stroke: 0.5pt))
  #place(center + horizon, box(width: 0.88in, height: 0.88in, radius: 50%, clip: true, align(center + horizon, pic("book/goat.svg", width: 80%, caption: none))))
]
#let sign(label, words) = [#text(size: 20pt, style: "italic", words) #v(-12pt) #line(length: 100%, stroke: 0.6pt) #v(-6pt) #text(size: 12pt, style: "italic", label)]
// The bite: toothmarks along a quarter oval around the top right corner of the page, with the paper gone inside it. The QR code sits in the gap.
#let bite = {
  let (w, h, tooth) = (2.5in, 2.35in, 0.34in)
  let marks = ((2.50in, 0.00in), (2.43in, 0.54in), (2.24in, 1.05in), (1.93in, 1.49in), (1.53in, 1.86in), (1.06in, 2.13in), (0.54in, 2.29in), (0.00in, 2.35in))
  for (x, y) in marks { place(top + right, dx: tooth - x, dy: y - tooth, circle(radius: tooth, stroke: 1.2pt)) }
  for (x, y) in marks { place(top + right, dx: tooth - x, dy: y - tooth, circle(radius: tooth - 0.5pt, fill: white)) }
  place(top + right, dx: w, dy: -h, ellipse(width: 2 * w, height: 2 * h, fill: white))
}

#set page(flipped: true, margin: (x: 1.4in, top: 0.95in, bottom: 0.95in), background: {
  frame(0.45in, 0.5in, 3pt)
  frame(0.55in, 0.5in, 0.6pt)
  bite
})
#show heading.where(level: 1): set text(size: 56pt, weight: "regular", tracking: 2pt, features: ("smcp",))
#set align(center)

#place(top + right, dx: 1.05in, dy: -0.63in, box(width: 1.8in, qr("https://github.com/atljoseph/smitten", size: 1.15in, alt: "QR code that opens the smitten page on GitHub, where the book is", caption-size: 8pt, caption-width: 1.8in)))

= Certificate
#v(-0.22in)

#text(size: 19pt, style: "italic")[fry say]
#v(-0.1in)
#text(size: 38pt)[goat]
#v(-26pt)
#line(length: 6in, stroke: 0.6pt)
#text(size: 19pt)[check all work. goat eat some.]
#v(1fr)
#grid(columns: (1fr, 2.45in, 1fr), align: center + bottom,
  pic("book/clawd.svg", width: 1.5in, caption: none), pic("goat-eat.svg", width: 2.45in, caption: none), pic("book/fry.svg", width: 1.5in, caption: none))
#v(1fr)
#grid(columns: (1fr, auto, 1fr), column-gutter: 0.5in, align: center + bottom,
  sign[day][December 25, 2026], seal, sign[fry make mark][smol fry])
