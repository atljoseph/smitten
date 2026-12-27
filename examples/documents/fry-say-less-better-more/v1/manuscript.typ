// A small book: half a sheet of paper, one idea on each page.
#set page(margin: (x: 0.7in, top: 0.45in, bottom: 0.8in))
#set par(justify: false, leading: 0.68em, spacing: 1.1em)
#show heading.where(level: 1): set par(leading: 0.3em)
// A rule's number is as big as the title, because "Rule 3." is all a reader has to say.
#show heading.where(level: 2): it => {
  set par(leading: 0.42em)
  show regex("^\d\. "): n => [#text(size: 88pt, n.text.first()) \ ]
  block(above: 0pt, below: 0.85em, it.body)
}
// First try is small and boxed. The goat says "Bah!" with a piece of the problem in its mouth;
// the list says which piece, as in "Goat eats tie". The second try is large.
// A list with no goat in it is Rule 4, and each why sits deeper than the last.
#let goat-eats = (
  tie: pic("goat-eat-tie.svg", width: 1.35in, caption: none),
  page: pic("goat-eat-page.svg", width: 1.35in, caption: none),
  hinge: pic("goat-eat-hinge.svg", width: 1.35in, caption: none),
  brush: pic("goat-eat-brush.svg", width: 1.35in, caption: none),
  board: pic("goat-eat-board.svg", width: 1.35in, caption: none),
  ruler: pic("goat-eat-ruler.svg", width: 1.35in, caption: none),
  fries: pic("goat-eat-fries.svg", width: 1.35in, caption: none),
)
#show terms: it => {
  let eats = line => line.term.at("text", default: "").trim("Goat eats ", at: start)
  let goat = it.children.position(line => line.term.at("text", default: "").starts-with("Goat eats "))
  stack(spacing: 15pt, ..it.children.enumerate().map(((i, line)) => {
    if goat == none {
      pad(left: i * 0.3in)[*#line.term* \ #line.description]
    } else if i < goat {
      block(width: 100%, inset: 11pt, stroke: 0.75pt + swatch("edge"), text(size: 14pt)[*#line.term* \ #line.description])
    } else if i == goat {
      pad(left: 11pt, grid(columns: 2, gutter: 14pt, align: horizon, text(size: 34pt, weight: "bold")["#line.description"], goat-eats.at(eats(line))))
    } else {
      block(width: 100%, inset: (x: 11pt, y: 6pt), stroke: (left: 6pt + swatch("clay")), [#text(size: 12.5pt)[*#line.term*] \ #text(size: 23pt, weight: "bold", line.description)])
    }
  }))
}

#include "sections/010-cover.typ"

#include "sections/020-clawd-built-a-barn.typ"

#pagebreak(weak: true)
#include "sections/030-rule-1-speak-plainly.typ"

#pagebreak(weak: true)
#include "sections/040-rule-2-cut-needless-words.typ"

#pagebreak(weak: true)
#include "sections/050-rule-3-dont-confuse-me.typ"

#pagebreak(weak: true)
#include "sections/060-rule-4-keep-asking-why.typ"

#pagebreak(weak: true)
#include "sections/070-rule-5-look-it-up-before-you-ask.typ"

#pagebreak(weak: true)
#include "sections/080-rule-6-stay-on-mission.typ"

#pagebreak(weak: true)
#include "sections/090-rule-7-only-work-on-what-you-can-measure.typ"

#include "sections/100-one-for-you.typ"

#pagebreak(weak: true)
#include "sections/110-paste-this.typ"

#include "sections/120-read-to-clawd.typ"

#include "sections/127-christmas-rider.typ"

#include "sections/128-christmas-rider-prays.typ"

#include "sections/130-back-cover.typ"

