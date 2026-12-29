== Your turn
// a line to write on, after its label, and one more under it; the words read alone where there are no lines
#let rule = line(length: 100%, stroke: 0.75pt + swatch("edge"))
#let write(label) = {
  grid(columns: (auto, 1fr), gutter: 9pt, align: bottom, text(size: 19pt, weight: "bold", label), rule)
  v(0.27in)
  rule
}
#block(width: 100%, inset: 11pt, stroke: 0.75pt + swatch("edge"), text(size: 14pt)[*You, last time* #v(0.36in) #rule #v(0.02in)])

#pad(left: 11pt, y: 4pt, text(size: 34pt, weight: "bold")["Bah!"])

#block(width: 100%, inset: (x: 11pt, y: 6pt), stroke: (left: 6pt + swatch("clay")))[
  #text(size: 12.5pt)[*You, asking better*]
  #v(0.12in)
  #write[What]
  #v(0.15in)
  #write[Why]
  #v(0.15in)
  #write[Done when]
]

#place(bottom, grid(columns: (1fr, auto, auto), column-gutter: 8pt, align: bottom,
  [Not enough room? \ Cut words. \ Fry get you eraser.],
  pic("pencil-eraser-bite.svg", width: 0.62in, caption: none),
  pad(left: -0.12in)[Goat eat.],
))
