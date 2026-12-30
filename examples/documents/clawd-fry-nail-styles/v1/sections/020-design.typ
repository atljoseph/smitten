// One page, one design. The art fills the page, and the words go on top of it.
// Each page is written out, not made by a function: that way smitten sees a picture with words on it,
// and the Markdown shows the whole page as one picture.
#let say(name, line, price, tally, side: center, wide: 5in) = block(width: wide, align(side)[
  #heading(level: 2, name)
  #set par(leading: 0.42em, spacing: 0pt)
  #text(size: 17pt, line)
  #v(8pt)
  #if tally == none { box(height: 0.27in, align(horizon, text(size: 17pt, weight: "bold", price))) } else {
    grid(columns: 2, column-gutter: 8pt, align: horizon, text(size: 17pt, weight: "bold", price), box(height: 0.27in, tally))
  }
])
#show heading.where(level: 2): set text(size: 50pt)
#show heading.where(level: 2): set block(above: 0pt, below: 17pt)

#page(fill: swatch("mustard"))[
  #place(top + left, dx: 0.1in, dy: 7.71in, pic("card-clawd-hop.svg", width: 1.25in, caption: none))
  #place(top + left, pic("nail-nail.svg", width: 5.5in, caption: none))
  #place(top + center, dy: 0.34in)[#say([nail on nail], ["paint nail on nail," fry say. clawd ask no question.], [10 nail], pic("price-10.svg", height: 0.27in, caption: none))]
]

#page(fill: swatch("meadow"))[
  #place(top + left, pic("nail-goat-hill.svg", width: 5.5in, caption: none))
  #place(top + left, dx: 2.98in, dy: 0.86in, pic("goat.svg", width: 3.3in, caption: none))
  #place(top + left, dx: 2.8in, dy: 1.85in, pic("nail-goat-chip.svg", width: 0.8in, caption: none))
  #place(top + left, pic("nail-goat.svg", width: 5.5in, caption: none))
  #place(top + left, dx: 0.45in, dy: 0.34in)[#say([goat], [real goat no like \ other goat.], [9 nail], pic("price-9.svg", height: 0.27in, caption: none), side: left, wide: 2.6in)]
]

#page(fill: swatch("night"))[
  #set text(fill: white)
  #place(top + left, pic("nail-fire.svg", width: 5.5in, caption: none))
  #place(top + center, dy: 0.34in)[#say([camp fire], [is only paint. fry smoke anyway.], [10 nail], pic("price-10.svg", height: 0.27in, caption: none))]
]

#page(fill: swatch("mint"))[
  #place(top + left, pic("nail-clawd.svg", width: 5.5in, caption: none))
  #place(top + center, dy: 0.34in)[#say([clawd], [five clawd. five idea. all barn.], [10 nail], pic("price-10.svg", height: 0.27in, caption: none))]
]

#page(fill: swatch("peach"))[
  #place(top + left, pic("nail-tea.svg", width: 5.5in, caption: none))
  #place(top + center, dy: 0.34in)[#say([tea], [by pinky, tea gone. so fry get real one.], [10 nail], pic("price-10.svg", height: 0.27in, caption: none))]
]

#page(fill: swatch("sky"))[
  #place(top + left, pic("nail-fries.svg", width: 5.5in, caption: none))
  #place(top + center, dy: 0.34in)[#say([fries], [five is finger. count before eat.], [10 nail], pic("price-10.svg", height: 0.27in, caption: none))]
]

#page(fill: swatch("morning"))[
  #place(top + left, pic("nail-hill.svg", width: 5.5in, caption: none))
  #place(top + center, dy: 0.34in)[#say([green hill], [hill stay on nail. goat no stay.], [10 nail], pic("price-10.svg", height: 0.27in, caption: none))]
]

#page(fill: swatch("dust"))[
  #place(top + left, pic("nail-door.svg", width: 5.5in, caption: none))
  #place(top + center, dy: 0.34in)[#say([small door], [fry open one. clawd live there now.], [10 nail], pic("price-10.svg", height: 0.27in, caption: none))]
]

#page(fill: swatch("wheat"))[
  #place(top + left, pic("nail-barn.svg", width: 5.5in, caption: none))
  #place(top + center, dy: 0.34in)[#say([barn], [fry no ask for barn. five times.], [10 nail], pic("price-10.svg", height: 0.27in, caption: none))]
]

#page(fill: swatch("sage"))[
  #place(top + left, pic("nail-hat.svg", width: 5.5in, caption: none))
  #place(top + center, dy: 6.86in)[#say([hat], [hat stay up. fry no ask how.], [10 nail], pic("price-10.svg", height: 0.27in, caption: none))]
]

#page(fill: swatch("clay"))[
  #place(top + left, pic("nail-stone.svg", width: 5.5in, caption: none))
  #place(top + center, dy: 0.34in)[#say([rule stone], [five rule. goat break one already.], [10 nail], pic("price-10.svg", height: 0.27in, caption: none))]
]

#page(fill: swatch("snow"))[
  #place(top + left, pic("nail-foot.svg", width: 5.5in, caption: none))
  #place(top + center, dy: 0.34in)[#say([big foot], [fry look at toe. toe look back.], [13 nail], pic("price-13.svg", height: 0.27in, caption: none))]
]

#page(fill: swatch("dark"))[
  #set text(fill: white)
  #place(top + left, pic("nail-sky.svg", width: 5.5in, caption: none))
  #place(top + center, dy: 0.34in)[#say([green sky], [fry say "sky green." this time, sky green.], [10 nail], pic("price-10.svg", height: 0.27in, caption: none))]
]

#page(fill: swatch("ochre"))[
  #place(top + left, pic("nail-wall.svg", width: 5.5in, caption: none))
  #place(top + center, dy: 0.34in)[#say([cave wall], [wall full. fry use hand.], [10 nail], pic("price-10.svg", height: 0.27in, caption: none))]
]

#page(fill: swatch("blue"))[
  #place(top + left, pic("nail-tick.svg", width: 5.5in, caption: none))
  #place(top + left, dx: 0.45in, dy: 0.34in)[#say([tick box], [clawd say "all done." \ fry count box.], [10 nail], pic("price-10.svg", height: 0.27in, caption: none), side: left, wide: 2.9in)]
]

#page(fill: swatch("deep"))[
  #set text(fill: white)
  #place(top + left, pic("nail-star.svg", width: 5.5in, caption: none))
  #place(top + center, dy: 0.34in)[#say([night star], [fry look up.], [10 nail], pic("price-10.svg", height: 0.27in, caption: none))]
]

#page(fill: swatch("rose"))[
  #place(top + left, pic("nail-horn.svg", width: 5.5in, caption: none))
  #place(top + center, dy: 0.34in)[#say([big horn], [goat say goat horn bigger.], [10 nail], pic("price-10.svg", height: 0.27in, caption: none))]
]

#page(fill: swatch("leaf"))[
  #place(top + left, pic("nail-bare.svg", width: 5.5in, caption: none))
  #place(top + center, dy: 0.34in)[#say([less], [no paint. fry like this one best.], [0 nail], none)]
]
