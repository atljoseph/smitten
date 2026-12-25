// the header links talk like fry
#show link: it => {
  show "Previous": "old story"
  show "Next": "more story"
  show "Table of Contents": "TOC"
  it
}
#set text(size: 17pt)
#show heading.where(level: 1): set text(size: 30pt)
#show heading.where(level: 2): set text(size: 27pt)
#show heading.where(level: 3): set text(size: 21pt)
// The cover is one night picture to the edge of the page, so its words are white.
#let edge(dx, dy, body) = place(top + left, dx: dx - 1in, dy: dy - 1in, body)
#edge(0in, 0in, rect(width: 8.5in, height: 11in, fill: swatch("night")))
#edge(0in, 9.075in, rect(width: 8.5in, height: 1.925in, fill: swatch("grass")))
#edge(0in, 0.5in, block(width: 8.5in, align(center)[
  #set text(fill: white)
  #[
    #show heading: set text(size: 46pt)
    #heading(level: 1, outlined: false)[Clawd and Smol Fry]
  ]
  #v(-0.12in)
  #text(size: 22pt)[fry have help now.]
]))
#edge(0in, 1.85in, block(width: 8.5in, pic("cover.svg", width: 100%, caption: none)))
// the picture's corners are round; these square them off
#for x in (0in, 8.180in) {
  edge(x, 1.85in, square(size: 0.32in, fill: swatch("night")))
  edge(x, 10.030in, square(size: 0.32in, fill: swatch("grass")))
}
// the goat's speech bubble, drawn over the picture
#edge(1.6in, 3.68in, polygon(fill: swatch("bubble"), (0in, 0in), (0.26in, 0in), (0.7in, 0.34in)))
#edge(0.98in, 2.53in, block(width: 0.98in, height: 1.22in, inset: (bottom: 0.09in), radius: 0.12in, fill: swatch("bubble"), align(center + bottom)[
  #set par(spacing: 4.5pt)
  #text(size: 10pt, weight: "bold")[share friend.]

  #text(size: 4.2pt, "github.com/atljoseph/smitten")

  // the code's own white border is cropped, as the bubble is white
  #box(width: 0.80in, height: 0.80in, clip: true, qr("https://github.com/atljoseph/smitten", size: 1.021in, alt: "QR code that opens the smitten page on GitHub, where the book is", caption: none))
]))
#edge(0in, 10.02in, block(width: 8.5in, align(center)[
  #set text(fill: white)
  #set par(spacing: 0.5em)
  #text(size: 22pt, weight: "bold")[by smol fry]

  #text(size: 17pt)[goat fed by Joseph Gill.]
]))
#pagebreak()

#include "sections/005-copyright.typ"

#include "sections/010-contents.typ"

#pagebreak(weak: true)
#include "sections/020-whole-barn.typ"

#pagebreak(weak: true)
#include "sections/030-env-forget.typ"

#pagebreak(weak: true)
#include "sections/265-secrets-then-differ-later.typ"

#pagebreak(weak: true)
#include "sections/290-done-step-one.typ"

#pagebreak(weak: true)
#include "sections/300-goat-review.typ"
#include "sections/310-yes-to-wrong.typ"

#pagebreak(weak: true)

#pagebreak(weak: true)
#include "sections/360-clawd-writes.typ"

#pagebreak(weak: true)
#include "sections/370-the-total.typ"
