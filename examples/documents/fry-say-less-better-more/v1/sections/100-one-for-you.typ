#page(footer: none)[
  == And one rule for you
  / Fry, on day one: Entrance bad. Clawd fix.
  / Goat eats fries: Bah! #pic("goat-eat-fries.svg", width: 1.35in, caption: none)
  / Fry, asking better: Put small door on cave. \ Goat eat fries. \ Goat stay out? Done.

  Say what, why, and how you'll know. \ Get a door the first time. Or the second.

  // the picture runs to the edges of the page; the four squares cover its round corners
  #place(bottom + left, dx: -0.7in, dy: 0.8in, block(width: 5.5in, height: 2.31in, {
    pic("small-door.svg", width: 100%, caption: none)
    for side in (left, right) {
      place(top + side, square(size: 0.18in, fill: swatch("night")))
      place(bottom + side, square(size: 0.18in, fill: swatch("grass")))
    }
  }))
]
