#page(footer: none)[
  // the width breaks the lines, so the title is one line in an e-book
  #block(width: 3in, below: 30.6pt)[
    #show heading: set text(size: 36pt)
    == Fry wanted a~door. Clawd built a~barn.
  ]
  #v(0.12in)
  Fry lives in a cave. Clawd is his AI. \
  Yours builds barns too. \
  Fry's goat says "Bah!" Clawd tries again. \
  "Bah!" is goat for "less~better~more."

  // the cave, beside the words about the door; its hill runs off the page
  #place(top + right, dx: 0.7in, dy: 0.1in, pic("cave-open.svg", width: 1.92in, caption: none))

  // the barn runs to the edges of the page
  #place(bottom + left, dx: -0.7in, dy: 0.8in, block(width: 5.5in, height: 3.96in, pic("barn-goat-star.svg", width: 100%, caption: none)))
]
