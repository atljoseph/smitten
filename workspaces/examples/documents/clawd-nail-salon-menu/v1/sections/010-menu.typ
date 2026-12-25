#let say(words) = h(8pt) + text(size: 12pt, words)
#let rows(..items) = table(
  columns: (1fr, auto),
  align: (left, right),
  stroke: none,
  ..items,
)

== hand
#rows(
  [*plain* #say[clawd bring hammer. wrong nail.]], [5 nail],
  [*shiny*], [8 nail],
  [*dip*], [9 nail],
)

== foot
#rows(
  [*plain* #say[goat have four foot. goat pay double.]], [8 nail],
  [*shiny*], [10 nail],
)

== hand and foot
#rows(
  [*plain both*], [11 nail],
  [*shiny hand, plain foot*], [13 nail],
  [*shiny both* #say[fry no hand left. who hold tea?]], [15 nail],
)

== long nail
#rows(
  [*full set* #say[fry ask for one nail. get full set.]], [11 nail],
  [*fill gap*], [8 nail],
  [*shiny full set*], [14 nail],
)

== fix nail
#rows(
  [*broke nail* #say[clawd hit thumb. fry pay.]], [1 nail per nail],
  [*make round*], [2 nail],
)

== more
#rows(
  [*white tip*], [2 nail],
  [*picture on nail*], [1 nail per nail],
  [*extra long* #say[fry say small. clawd say barn.]], [2 nail],
  [*warm wax*], [2 nail],
  [*take paint off*], [2 nail],
)

#v(1fr)
#align(center, text(size: 9pt)[Copyright © 2026 Joseph Gill. All rights reserved. no copy menu. goat watching.])
