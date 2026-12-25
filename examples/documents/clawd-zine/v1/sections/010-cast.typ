#set par(justify: false)
#align(center)[
  == this fry book
  *come sit by fire.* fry ask goat move over. \ goat no move. fry get you log.
]

#let who(name, drawing, words) = align(center)[
  #set text(size: 11pt)
  #box(width: 1.17in, drawing)

  #text(size: 15pt, weight: "bold", name)

  #words
]
#v(0.15in)
#grid(
  columns: (1fr, 1fr, 1fr),
  column-gutter: 0.12in,
  who("smol fry.", pic("book/fry.svg", width: 100%, caption: none))[fry have cave. \ fry have tea. \ fry have mule. \ now fry have help.],
  who("clawd.", pic("book/clawd.svg", width: 100%, caption: none))[clawd is help. \ clawd is AI. \ clawd say book done.],
  who("goat.", pic("book/goat.svg", width: 100%, caption: none))[goat check all work. \ goat eat some. \ fry love goat.],
)

#v(1fr)
#align(center, line(length: 60%, stroke: 0.75pt + swatch("stone-edge")))
#v(1fr)

#align(center)[
*fry not first caveman to write book.* grug first. \
go read #link("https://grugbrain.dev")[The Grug Brained Developer] \
by Carson Gross. it good.
]

#v(0.05in)
#grid(
  columns: (1.17in, auto),
  column-gutter: 0.2in,
  who("grug.", pic("book/grug.svg", width: 100%, caption: none))[],
  box[
    #block(fill: swatch("bubble"), stroke: 1.5pt + swatch("bubble-edge"), radius: 14pt, inset: (x: 12pt, y: 11pt))[
      #set align(left)
      #set text(size: 11.5pt)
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
