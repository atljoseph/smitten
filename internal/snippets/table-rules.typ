#table(
  columns: (1fr, auto),
  inset: (x: 5pt, y: 9pt),
  stroke: (x, y) => (bottom: if y == 0 { 1.5pt } else { 0.5pt }),
  table.header([*Pot*], [*Serves*]),
  [White bean chili], [6],
  [Vegetarian chili], [6 to 8],
  table.hline(stroke: 1.5pt),
  [*Slow beef and bean chili*], [*8*],
)
