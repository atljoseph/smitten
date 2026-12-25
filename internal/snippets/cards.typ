#let cut = (thickness: 0.5pt, dash: "dashed")
#grid(
  columns: (1fr, 1fr),
  inset: 0.3in,
  stroke: cut,
  block(breakable: false)[== Rule 1
    Charles's friend],
  block(breakable: false)[== Rule 2
    red, white, and blue],
)
