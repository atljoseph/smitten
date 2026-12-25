// Print on both sides of letter paper, flip on the short edge, and fold the stack in half: 3 sheets, 12 pages.
// The first part is the front cover and the last the back cover.
#set text(size: 13.5pt)
#show heading.where(level: 2): set text(size: 19pt)
#align(center)[
  #v(0.2in)
  = Clawd and Smol Fry
  #text(size: 15pt)[fry have help now.]
  #v(0.35in)
  #pic("book/cover.svg", width: 100%, caption: none)
  #v(0.35in)
  #text(size: 16pt, weight: "bold")[by smol fry]

  goat fed by Joseph Gill.
]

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
  #pic("book/around-the-fire.svg", width: 100%, caption: none)
  #v(0.05in)
  goat no move. fry get you log.
  #v(0.3in)
  #qr("https://github.com/atljoseph/smitten", size: 1.3in, alt: "QR code that opens the smitten page on GitHub, where the book is", caption-size: 9pt, caption-width: 4in)

  *show friend to book.*
  #v(0.5in)
  #text(size: 9pt)[Copyright © 2026 Joseph Gill. All rights reserved. \
  no copy book. goat watching.]
]
