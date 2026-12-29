// A small book: half a sheet of paper, one idea on each page.
#set page(margin: (x: 0.7in, top: 0.45in, bottom: 0.8in))
#set par(justify: false, leading: 0.68em, spacing: 1.1em)
// A rule's number is as big as the title, because "Rule 3." is all a reader has to say.
#show heading.where(level: 2): set par(leading: 0.42em)
#show heading.where(level: 2): set block(above: 0pt, below: 0.85em)
#show heading.where(level: 2): it => {
  show regex("^\d\. "): n => [#text(size: 88pt, n.text.first()) \ ]
  it // the heading itself, so an e-book can list it as a chapter
}
// First try is small and boxed. The goat says "Bah!" with a piece of the problem in its mouth;
// the list says which piece, as in "Goat eats tie", and then shows it. The second try is large.
// A list with "Bah?" in it is Rule 4: each why sits deeper than the last, a fix (in bold) has the
// same bar as a second try, and the goat has the last word.
#show terms: it => {
  let goat = it.children.position(line => line.term.at("text", default: "").starts-with("Goat eats "))
  let whys = it.children.any(line => repr(line.term).contains("Bah?"))
  stack(spacing: if whys { 11pt } else { 15pt }, ..it.children.enumerate().map(((i, line)) => {
    if goat == none {
      [*#line.term* \ #line.description]
    } else if whys and i < goat {
      show linebreak: none
      show strong: fix => block(above: 7pt, inset: (left: 3pt), block(inset: (x: 8pt, y: 3pt), stroke: (left: 4pt + swatch("clay")), fix))
      block(width: 100%, inset: (left: i * 0.28in))[#text(weight: "bold", line.term) #line.description]
    } else if whys {
      let (bah, _, goat-pic, ..rest) = line.description.children
      grid(columns: (1fr, auto), align: horizon, [#text(size: 34pt, weight: "bold")["#bah"] \ #rest.join()], goat-pic)
    } else if i < goat {
      block(width: 100%, inset: 11pt, stroke: 0.75pt + swatch("edge"), text(size: 14pt)[*#line.term* \ #line.description])
    } else if i == goat {
      pad(left: 11pt, grid(columns: 2, gutter: 14pt, align: horizon, text(size: 34pt, weight: "bold")["#line.description.children.first()"], line.description.children.last()))
    } else {
      block(width: 100%, inset: (x: 11pt, y: 6pt), stroke: (left: 6pt + swatch("clay")), [#text(size: 12.5pt)[*#line.term*] \ #text(size: 23pt, weight: "bold", line.description)])
    }
  }))
}

#include "sections/010-cover.typ"

#include "sections/015-foreword.typ"

#include "sections/020-clawd-built-a-barn.typ"

#include "sections/025-fry-writes-rules.typ"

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

#include "sections/105-your-turn.typ"

#pagebreak(weak: true)
#include "sections/110-paste-this.typ"

#pagebreak(weak: true)
#include "sections/115-long-chats-wander.typ"

#include "sections/122-fry-reads-by-fire.typ"

#include "sections/127-christmas-rider.typ"

#include "sections/128-christmas-rider-prays.typ"

#include "sections/129-more-story.typ"

#include "sections/130-back-cover.typ"

