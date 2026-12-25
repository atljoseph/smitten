#let pots = (
  ("Weeknight chili", "50 min"),
  ("Turkey chili", "55 min"),
  ("Black bean chili", "2 hr, plus soaking"),
)
#table(
  columns: (1fr, auto),
  table.header([*Chili*], [*Time*]),
  ..for (name, time) in pots { ([#name], [#time]) },
)
