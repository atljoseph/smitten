// Print on both sides of letter paper, flip on the short edge, and fold the stack in half: 3 sheets, 12 pages.
// The first part is the front cover and the last the back cover.
#set text(size: 13.5pt)
#show heading.where(level: 2): set text(size: 19pt)
// The cover is one night picture to the edge of the page, so its words are white.
#let edge(dx, dy, body) = place(top + left, dx: dx - 0.6in, dy: dy - 0.65in, body)
#edge(0in, 0in, rect(width: 5.5in, height: 8.5in, fill: swatch("night")))
#edge(0in, 6.675in, rect(width: 5.5in, height: 1.825in, fill: swatch("grass")))
#edge(0in, 0.62in, block(width: 5.5in, align(center)[
  #set text(fill: white)
  #show heading: set text(size: 30pt)
  = Clawd and Smol Fry
  #text(size: 17pt)[fry have help now.]
]))
#edge(0in, 2.0in, pic("cover.svg", width: 5.5in, caption: none))
// the picture's corners are round; these square them off
#for x in (0in, 5.290in) {
  edge(x, 2.0in, square(size: 0.21in, fill: swatch("night")))
  edge(x, 7.290in, square(size: 0.21in, fill: swatch("grass")))
}
// the goat's speech bubble, drawn over the picture
#edge(1.02in, 3.1in, polygon(fill: swatch("bubble"), (0in, 0in), (0.2in, 0in), (0.47in, 0.28in)))
#edge(0.5in, 2.13in, block(width: 0.84in, height: 1.05in, inset: (bottom: 0.07in), radius: 0.1in, fill: swatch("bubble"), align(center + bottom)[
  #set par(spacing: 3.8pt)
  #text(size: 8.5pt, weight: "bold")[share friend.]

  #text(size: 3.7pt, "github.com/atljoseph/smitten")

  // the code's own white border is cropped, as the bubble is white
  #box(width: 0.70in, height: 0.70in, clip: true, qr("https://github.com/atljoseph/smitten", size: 0.893in, alt: "QR code that opens the smitten page on GitHub, where the book is", caption: none))
]))
#edge(0in, 7.5in, block(width: 5.5in, align(center)[
  #set text(fill: white)
  #set par(spacing: 0.5em)
  #text(size: 17pt, weight: "bold")[by smol fry]

  #text(size: 14pt)[goat fed by Joseph Gill.]
]))

#pagebreak()
#include "sections/010-cast.typ"

#pagebreak()
#include "sections/020-whole-barn.typ"

#pagebreak()
#include "sections/030-env-forget.typ"

#pagebreak()
#include "sections/040-secrets-then-differ-later.typ"

#pagebreak()
#include "sections/050-done-step-one.typ"

#pagebreak()
#include "sections/060-goat-review.typ"

#pagebreak()
#include "sections/070-yes-to-wrong.typ"

#pagebreak()
#include "sections/080-clawd-writes.typ"

#pagebreak()
#include "sections/090-ten-rule.typ"

#pagebreak()
#include "sections/100-by-the-fire.typ"

#pagebreak()

#align(center)[
  #v(0.2in)
  *come sit by fire.* fry ask goat move over.
  #v(0.05in)
  #pic("around-the-fire.svg", width: 100%, caption: none)
  #v(0.05in)
  goat no move. fry get you log.
  #v(0.3in)
  #qr("https://github.com/atljoseph/smitten", size: 1.3in, alt: "QR code that opens the smitten page on GitHub, where the book is", caption-size: 9pt, caption-width: 4in)

  *show friend to book.*
  #v(0.5in)
  #text(size: 9pt)[Copyright © 2026 Joseph Gill. All rights reserved. \
  no copy book. goat watching.]
]
