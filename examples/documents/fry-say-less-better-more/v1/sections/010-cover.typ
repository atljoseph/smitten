#page(margin: 0pt, fill: swatch("night"))[
  // the picture and its words are one block, so an e-book gets the whole cover as one picture
  #block(width: 5.5in, height: 8.5in, fill: swatch("night"))[
    #pic("clawd-ride-goat-star-says.svg", width: 100%, caption: none)
    // the opening quote starts under the F of Fry, and the three words line up after it
    #place(top + left, dx: 0.6in, dy: 0.6in, {
      set par(leading: 0.3em)
      text(size: 74pt, weight: "bold", fill: white)[#text(size: 34pt, weight: "regular")[Fry say]\ #h(-0.027em)“Less\ #h(0.473em)Better\ #h(0.473em)More”]
    })
    #place(bottom + left, dx: 0.6in, dy: -0.3in, text(size: 13pt, fill: white)[*Seven rules for your AI* \ by Joseph Gill \ with help from Strunk and #strike(stroke: 1.5pt)[White] Fry])
  ]
]
