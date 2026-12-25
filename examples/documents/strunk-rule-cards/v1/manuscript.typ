// Cards to cut out along the dashed lines. Change these two numbers for more or fewer cards on a page.
#let across = 2
#let down = 4

// A card with more text than its share of the page makes its row taller, and a row that no longer fits goes to the next page.
#let card(body) = block(breakable: false, grid(columns: (0pt, 1fr), box(height: 10.99in / down - 0.8in), body))
#let cut = (thickness: 0.5pt, dash: "dashed")
// The cards fill the paper to its edges, so the only cuts are between cards. The text stays 0.4in from every edge, where a printer can reach.
#let sheet(..cards) = page(margin: 0pt, header: none, footer: none,
  grid(columns: (1fr,) * across, inset: 0.4in, stroke: (x, y) => (left: if x > 0 { cut }, top: if y > 0 { cut }), ..cards))

#set text(size: 14pt)
#set par(justify: false)
#show heading.where(level: 2): set text(size: 15pt)
#show heading: set block(above: 0pt, below: 0.8em)

#sheet(
  card[
    #align(center + horizon)[
      = The Elements of Style
      by William Strunk, Jr.

      Elementary rules of usage: \ seven cards, one rule each
    ]
  ],
  card[
    == 1. Form the possessive singular of nouns by adding ’s.
    Charles's friend

    Burns's poems

    the witch's malice
  ],
  card[
    == 2. In a series of three or more terms with a single conjunction, use a comma after each term except the last.
    red, white, and blue

    gold, silver, or copper
  ],
  card[
    == 3. Enclose parenthetic expressions between commas.
    The best way to see a country, unless you are pressed for time, is to travel on foot.
  ],
  card[
    == 4. Place a comma before a conjunction introducing a co-ordinate clause.
    The situation is perilous, but there is still one chance of escape.
  ],
  card[
    == 5. Do not join independent clauses by a comma.
    It is nearly half past five; we cannot reach town before dark.
  ],
  card[
    == 6. Do not break sentences in two.
    In other words, do not use periods for commas.

    _Broken:_ I met them on a Cunard liner several years ago. Coming home from Liverpool to New York.
  ],
  card[
    == 7. A participial phrase at the beginning of a sentence must refer to the grammatical subject.
    Walking slowly down the road, he saw a woman accompanied by two children.
  ],
)
