#set page(margin: (x: 1.5in, top: 0.68in, bottom: 0.72in), background: pic("slab.svg", width: 100%, caption: none))
#set text(size: 14pt)
#set table(inset: (x: 0pt, y: 3.5pt))
// Each heading is carved: the words stay in the source, the picture shows them.
#show heading.where(level: 1): it => align(center, block(above: 0pt, below: 8pt, pic("name.svg", width: 100%, caption: none)))
#let carve(picture) = block(width: 100%, above: 8pt, below: 2pt, picture)
#show heading.where(level: 2, body: [hand]): carve(pic("head-hand.svg", width: 100%, caption: none))
#show heading.where(level: 2, body: [foot]): carve(pic("head-foot.svg", width: 100%, caption: none))
#show heading.where(level: 2, body: [hand and foot]): carve(pic("head-hand-foot.svg", width: 100%, caption: none))
#show heading.where(level: 2, body: [long nail]): carve(pic("head-long.svg", width: 100%, caption: none))
#show heading.where(level: 2, body: [fix nail]): carve(pic("head-fix.svg", width: 100%, caption: none))
#show heading.where(level: 2, body: [more]): carve(pic("head-more.svg", width: 100%, caption: none))

= Painted Nail Salon

#align(center, text(size: 17pt, weight: "bold")[where fry get nails done])
#v(-4pt)
#align(center, pic("cave-wall.svg", width: 4.3in, caption: none))

#include "sections/010-menu.typ"
#include "sections/020-back.typ"
