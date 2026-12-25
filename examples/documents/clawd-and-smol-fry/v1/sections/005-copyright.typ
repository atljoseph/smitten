#[
#set page(header: none, footer: none, margin: (top: 0.55in, bottom: 0.5in))
#set text(size: 12pt)
#set par(justify: false)
#set align(center)

#text(size: 24pt, weight: "bold")[this fry book]

#v(-0.05in)

*come sit by fire.* fry ask goat move over.

#box(width: 4.2in, pic("around-the-fire.svg", width: 100%, caption: none))

goat no move. fry get you log.

#v(0.1in)
#let who(name, drawing, words) = [
  // the empty lines keep the picture, the name and the words apart in the Markdown and web copies
  #box(width: 1.22in, drawing)

  #v(-0.05in)

  #text(size: 17pt, weight: "bold", name)

  #v(-0.08in)

  #words
]
#grid(
  columns: (1fr, 1fr, 1fr),
  column-gutter: 0.25in,
  who("smol fry.", pic("fry.svg", width: 100%, caption: none))[fry have cave. fry have tea. \ fry have mule. \ now fry have help.],
  who("clawd.", pic("clawd.svg", width: 100%, caption: none))[clawd is help. \ clawd is AI. \ clawd say book done.],
  who("goat.", pic("goat.svg", width: 100%, caption: none))[goat check all work. \ goat eat some. \ fry love goat.],
)

#v(0.1in)
#line(length: 40%, stroke: 0.75pt + swatch("stone-edge"))
#v(0.1in)

#block(width: 5.4in)[
*fry not first caveman to write book.* grug first. \
go read #link("https://grugbrain.dev")[The Grug Brained Developer] by Carson Gross. it good.
]

#grid(
  columns: (1.22in, auto),
  column-gutter: 0.22in,
  who("grug.", pic("grug.svg", width: 100%, caption: none))[],
  box[
    #block(fill: swatch("bubble"), stroke: 1.5pt + swatch("bubble-edge"), radius: 14pt, inset: (x: 14pt, y: 12pt))[
      #set align(left)
      #set text(size: 13pt)
      fry want one nail. fry get barn. \
      grug nearly cry. very good. \
      fry make ten rule. grug make forty. \
      nobody read. heck, grug not read too.
    ]
    // the tail: a patch that hides the edge of the bubble, then the two lines of the point
    #place(top + left, dx: -13pt, dy: 26pt, polygon(fill: swatch("bubble"), (15pt, 0pt), (0pt, 7pt), (15pt, 14pt)))
    #place(top + left, dx: -13pt, dy: 26pt, curve(
      stroke: (paint: swatch("bubble-edge"), thickness: 1.5pt, join: "round"),
      curve.move((13.4pt, 0pt)), curve.line((0pt, 7pt)), curve.line((13.4pt, 14pt)),
    ))
  ],
)

#v(1fr)
#text(size: 9.5pt)[Copyright © 2026 Joseph Gill. All rights reserved. \
no copy book. goat watching.]
]
#pagebreak(weak: true)
