#set page(margin: (x: 1.6in, y: 0.95in), background: {
  place(center + horizon, rect(width: 100% - 0.8in, height: 100% - 0.8in, stroke: 1.5pt))
  place(center + horizon, rect(width: 100% - 0.98in, height: 100% - 0.98in, stroke: 0.5pt))
})
#set text(size: 13pt)
#set table(inset: (x: 0pt, y: 4.5pt))
#show heading.where(level: 1): set text(size: 38pt, weight: "regular", tracking: 1pt, features: ("smcp",))
#show heading.where(level: 1): set block(below: 14pt)
#show heading.where(level: 1): it => align(center, it)
#show heading.where(level: 2): set text(size: 16pt, style: "italic", weight: "regular")
#show heading.where(level: 2): it => block(width: 100%, above: 19pt, below: 7pt, grid(
  columns: (1fr, auto, 1fr), column-gutter: 12pt, align: horizon,
  line(length: 100%, stroke: 0.6pt), it, line(length: 100%, stroke: 0.6pt),
))

= Painted Nail Salon

#align(center, pic("polish.svg", width: 3.3in, caption: none))

#include "sections/010-menu.typ"
#include "sections/020-back.typ"
