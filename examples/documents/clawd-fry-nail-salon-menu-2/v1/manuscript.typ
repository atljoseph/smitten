// The slab and the pictures of fry, clawd and the goat are the menu's own, from the shared assets folder.
#set page(margin: (x: 1.05in, top: 0.68in, bottom: 0.7in), background: pic("nail-salon-slab.svg", width: 100%, caption: none))
#set text(size: 13pt)
#set par(spacing: 0.8em, justify: false)
// The headings stay words, not carved pictures, so the Markdown has real headings.
#show heading.where(level: 1): set text(size: 27pt)
#show heading.where(level: 1): it => align(center, it)
#show heading.where(level: 2): set text(size: 21pt)
#show heading.where(level: 2): it => block(width: 100%, above: 13pt, below: 7pt, sticky: true, grid(
  columns: (1fr, auto, 1fr), column-gutter: 12pt, align: horizon,
  line(length: 100%, stroke: 2.2pt + swatch("carve")), it, line(length: 100%, stroke: 2.2pt + swatch("carve")),
))

= Painted Nail Salon: every nail style

#include "sections/010-styles.typ"
#include "sections/020-end.typ"
