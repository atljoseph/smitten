#page(fill: swatch("night"))[
  #place(top + left, pic("nail-cover.svg", width: 5.5in, caption: none))
  #place(top + center, dy: 0.68in, block(width: 5.2in)[
    #set align(center)
    #set text(fill: white)
    #show heading: set text(size: 39pt)
    #show heading: set block(above: 0pt, below: 13pt)
    = Painted Nail Salon
    #text(size: 20pt)[book of nail design]
  ])
  // fry gets his nails done, from the salon's own picture
  #place(top + center, dy: 6.52in, pic("nail-salon-fry-nails.svg", width: 5.2in, caption: none))
]
