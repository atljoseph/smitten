#let bar(prep, cook) = stack(dir: ltr,
  rect(width: prep * 0.02in, height: 0.25in, fill: black, stroke: 1pt),
  rect(width: cook * 0.02in, height: 0.25in, stroke: 1pt))

#grid(
  columns: (auto, 1fr),
  column-gutter: 1em,
  row-gutter: 0.6em,
  align: horizon,
  [Weeknight chili, 50 min], bar(10, 40),
  [Turkey chili, 55 min], bar(10, 45),
)
