#[
#set page(header: none, footer: none, margin: (top: 1in, bottom: 0.8in))
#set text(size: 12pt)
#set par(justify: false)
#set align(center)

#v(0.6fr)
#text(size: 24pt, weight: "bold")[this fry book]
#v(-0.05in)
*come sit by fire.* fry ask goat move over. goat no move. fry get you log.

#v(0.4in)
#let who(name, drawing, words) = [
  #box(width: 0.95in, drawing)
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

#v(0.4in)
#block(width: 5.4in, fill: swatch("paper"), stroke: (left: 2.5pt + swatch("stone-edge")), inset: (x: 16pt, y: 13pt))[
#set align(left)
#set text(size: 11pt)
*fry not first caveman to write book.* grug first. grug is caveman in other book.
go read #link("https://grugbrain.dev")[The Grug Brained Developer] by Carson Gross. it good.

*grug say:* fry want one nail. it go bad. grug nearly cry. goat quit job. why? grug no tell. fry take blame too. very good. fry make ten rule. grug make list once, forty rule. nobody read. heck, grug not read too.
]

#v(0.25in)
#grid(
  columns: (3.6in, 1.3in),
  column-gutter: 0.35in,
  align: center + horizon,
  pic("around-the-fire.svg", width: 100%, caption: none),
  [
    #qr("https://github.com/atljoseph/docsmith/blob/main/workspaces/examples/exports/clawd-and-smol-fry/v1/clawd-and-smol-fry.pdf", size: 1.2in, alt: "QR code that opens this book as a PDF on GitHub", caption: none)
    #v(-0.08in)
    *show friend.*
  ],
)

#v(1fr)
#text(size: 9.5pt)[Copyright © 2026 Joseph Gill. All rights reserved. \
no copy book. goat watching.]
]
#pagebreak(weak: true)
