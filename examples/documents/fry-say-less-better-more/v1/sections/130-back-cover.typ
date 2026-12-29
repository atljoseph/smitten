#cover("back")
#page(margin: 0pt, footer: none, fill: swatch("night"))[
  #place(top + center, pic("goat-ride-clawd-card-barn.svg", width: 6.6in, caption: none))
  #place(top + center, block(width: 5.5in, height: 8.5in)[
  #set text(fill: white)
  #place(top + left, dx: 0.75in, dy: 0.62in, block(width: 4in, align(center, {
    set par(leading: 0.55em)
    text(size: 16pt)["For unto you is born this day in the city of David a Saviour, which is Christ the Lord."]
    parbreak()
    v(-0.02in)
    text(size: 11pt)[Luke 2:11, King James Version]
  })))
  // the card is part of the drawing, with a bite out of its corner; these are its words
  #set text(fill: black)
  #place(top + left, dx: 3.07in, dy: 6.085in, block(width: 2.02in, align(center, {
    set par(leading: 0.45em)
    text(size: 11.5pt, weight: "bold")[Do less with Clawd... \ But better.]
  })))
  #place(top + left, dx: 3.48in, dy: 6.555in, block(width: 1.2in, height: 1.2in, align(center + horizon,
    qr("https://github.com/atljoseph/smitten", size: 1.15in, alt: "QR code that opens the smitten page on GitHub, where the book is", caption: none))))
  #place(top + left, dx: 3.07in, dy: 7.855in, block(width: 2.02in, align(center, {
    set par(leading: 0.5em)
    text(size: 7.2pt)[https:\/\/github.com/atljoseph/smitten \ #text(size: 8.5pt)[Made with smitten]]
  })))
  ])
]
