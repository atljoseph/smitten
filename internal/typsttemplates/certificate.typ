// A certificate on one landscape page. Change the wording to suit an award, a finished class or a gift.
// The frame: a border whose corners curve in, inset from the page edge.
#let frame(inset, r, stroke) = place(top + left, layout(size => {
  let (w, h) = (size.width - 2 * inset, size.height - 2 * inset)
  let k = 0.5523 * r // makes a corner a true quarter circle: leave it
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
  #place(center + horizon, text(size: 13pt, style: "italic")[Seal])
]
#let sign(label) = [#line(length: 100%, stroke: 0.6pt) #v(-6pt) #text(size: 12pt, style: "italic", label)]
#let borders = [#frame(0.45in, 0.5in, 3pt) #frame(0.55in, 0.5in, 0.6pt)]

#page(flipped: true, margin: (x: 1.4in, top: 1.15in, bottom: 0.95in), background: borders)[
  #align(center)[
    = #text(size: 56pt, weight: "regular", tracking: 2pt, features: ("smcp",))[Certificate]

    #text(size: 19pt, style: "italic")[This certifies that]
    #v(0.15in)
    #text(size: 38pt)[Name]
    #v(-26pt)
    #line(length: 6in, stroke: 0.6pt)
    #v(0.15in)
    #box(width: 6in)[#text(size: 19pt)[#todo[What the certificate is for]]]
    #v(1fr)
    #grid(columns: (1fr, auto, 1fr), column-gutter: 0.5in, align: center + bottom,
      sign[Date], seal, sign[Signature])
  ]
]
