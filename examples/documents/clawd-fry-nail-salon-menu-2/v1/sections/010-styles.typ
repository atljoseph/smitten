#let wide = 1.12in
#let styles(..rows) = table(
  columns: (wide + 13pt, 1.4in, 1fr, auto),
  inset: (x, y) => (left: 0pt, right: (13pt, 7pt, 10pt, 0pt).at(x), y: 4pt),
  align: (center + horizon, left + horizon, left + horizon, right + horizon),
  stroke: (x, y) => if y > 0 { (top: 0.8pt + swatch("crack")) },
  table.header([*picture*], [*style*], [*what you get*], [*price*]),
  ..rows,
)

#align(center, text(size: 15pt)[*where fry get nails done*])

#align(center, pic("nail-salon-fry-nails.svg", width: 5in, caption: none))

#align(center)[look picture. point at one. pay in nail: metal kind, not finger kind.]
#v(1fr)

== hand
#styles(
  pic("hand-plain.svg", width: wide, caption: none), [*plain*], [regular nail polish on finger nails.], [5 nail],
  pic("hand-shiny.svg", width: wide, caption: none), [*shiny*], [gel polish on finger nails. very glossy. _fry see own face. fry wave._], [8 nail],
  pic("hand-dip.svg", width: wide, caption: none), [*dip*], [dip powder on finger nails. color is powder, not polish.], [9 nail],
)
#v(1fr)

== foot
#styles(
  pic("foot-plain.svg", width: wide, caption: none), [*plain*], [regular nail polish on toe nails. _first, find toes under beard._], [8 nail],
  pic("foot-shiny.svg", width: wide, caption: none), [*shiny*], [gel polish on toe nails. very glossy.], [10 nail],
)
#v(1fr)

#pagebreak(weak: true)

== hand and foot
#styles(
  pic("both-plain.svg", width: wide, caption: none), [*plain both*], [regular nail polish on fingers and toes.], [11 nail],
  pic("both-shiny-hand.svg", width: wide, caption: none), [*shiny hand, plain foot*], [gel polish on fingers, regular polish on toes. _foot live in grass. foot no mind._], [13 nail],
  pic("both-shiny.svg", width: wide, caption: none), [*shiny both*], [gel polish on fingers and toes.], [15 nail],
)

== long nail
#styles(
  pic("long-full-set.svg", width: wide, caption: none), [*full set*], [acrylic nails: long false nail on every finger. _fry scratch own back. no bend arm._], [11 nail],
  pic("long-fill.svg", width: wide, caption: none), [*fill gap*], [acrylic fill. real nail grow, gap show by skin. new acrylic go in gap.], [8 nail],
  pic("long-shiny.svg", width: wide, caption: none), [*shiny full set*], [gel extensions: long false nail made of gel on every finger.], [14 nail],
)

== fix nail
#styles(
  pic("fix-broke.svg", width: wide, caption: none), [*broke nail*], [repair for broken nail. pay for each nail fixed. _fry say rock did it. rock say nothing._], [1 nail per nail],
  pic("fix-round.svg", width: wide, caption: none), [*make round*], [shaping. rough nail get smooth round end.], [2 nail],
)

#pagebreak(weak: true)

== more
#styles(
  pic("more-white-tip.svg", width: wide, caption: none), [*white tip*], [French tips: white end on nail.], [2 nail],
  pic("more-picture.svg", width: wide, caption: none), [*picture on nail*], [nail art: small picture on nail. pay for each nail. _goat ask for goat._], [1 nail per nail],
  pic("more-extra-long.svg", width: wide, caption: none), [*extra long*], [extra length: nail go even longer. _fry poke moon. moon say ow._], [2 nail],
  pic("more-warm-wax.svg", width: wide, caption: none), [*warm wax*], [paraffin dip: skin go in melted wax. _fry is candle now. no light fry._], [2 nail],
  pic("more-paint-off.svg", width: wide, caption: none), [*take paint off*], [old gel, dip or acrylic come off. nail is bare again.], [2 nail],
)
