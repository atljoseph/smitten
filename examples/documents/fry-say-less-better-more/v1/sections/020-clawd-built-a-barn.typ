#page(footer: none)[
  // the width breaks the lines, so the title is one line in an e-book
  #block(width: 3in, below: 30.6pt)[
    #show heading: set text(size: 36pt)
    == Fry wanted a~door. Clawd built a~barn.
  ]
  Fry lives in a cave. A goat eats his fries. \
  Fry needs a door to keep the goat out. \
  So Clawd, his AI, builds the goat a barn. \
  The goat says "Bah!" That means "Less." \
  You have an AI too. How is your barn?

  // the cave, beside the words about the door; its hill runs off the page
  #place(top + right, dx: 0.7in, dy: 0.1in, pic("cave-open.svg", width: 1.82in, caption: none))

  // the barn runs to the edges of the page
  #place(bottom + center, dy: 0.8in, block(width: 6.6in, height: 3.96in, pic("barn-goat-star.svg", width: 100%, caption: none)))
]
