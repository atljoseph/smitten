// A paper in two columns: the left one fills first. Delete the sections you do not need.
#align(center)[
  = Title

  #grid(columns: (1fr, 1fr),
    [Author \ Organization \ Email],
    [Author \ Organization \ Email])
]

#v(0.2in)

#columns(2, gutter: 0.3in)[
  == Abstract
  #todo[The paper in a few sentences]

  == Introduction
  #todo[The question, and why it matters]

  == Methods
  #todo[What you did]

  == Results
  #todo[What you found]

  #figure(caption: [Table title], table(columns: (1fr, 1fr),
    table.header([Item], [Value]),
    [Item], [0],
    [Item], [0]))

  == Conclusion
  #todo[What it means]

  == References
  + Author, title, year
  + Author, title, year
]
