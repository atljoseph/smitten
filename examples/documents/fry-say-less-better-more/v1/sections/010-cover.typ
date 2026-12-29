#cover("front")
#page(margin: 0pt, fill: swatch("night"))[
  // the picture is wider than a half-letter page: a letter sheet shows all of it, the small page its middle.
  // The words are placed on the middle 5.5 inches, so they stay with the picture on both.
  #place(top + center, pic("clawd-ride-goat-star-says.svg", width: 6.6in, caption: none))
  #place(top + center, block(width: 5.5in, height: 8.5in)[
    // the opening quote starts under the F of Fry, and the three words line up after it
    #place(top + left, dx: 0.6in, dy: 0.6in, {
      set par(leading: 0.3em)
      text(size: 74pt, weight: "bold", fill: white)[#text(size: 34pt, weight: "regular")[Fry say]\ #h(-0.027em)“Less\ #h(0.473em)Better\ #h(0.473em)More”]
    })
    #place(bottom + left, dx: 0.6in, dy: -0.3in, text(size: 13pt, fill: white)[*Seven rules for your AI* \ by Joseph Gill \ with help from Strunk and #strike(stroke: 1.5pt)[White] Fry])
  ])
]
