// Cards to cut out along the dashed lines. Change these two numbers for more or fewer cards on a page.
#let across = 2
#let down = 4

// A card with more text than its share of the page makes its row taller, and a row that no longer fits goes to the next page.
#let card(body) = block(breakable: false, grid(columns: (0pt, 1fr), box(height: 8.9in / down - 0.4in), body))
#let sheet(..cards) = grid(columns: (1fr,) * across, inset: 0.2in, stroke: (thickness: 0.5pt, dash: "dashed"), ..cards)

#sheet(
  card[
    == Card title
    #todo[Card text]
  ],
  card[
    == Card title
    #todo[Card text]
  ],
  card[
    == Card title
    #todo[Card text]
  ],
  card[
    == Card title
    #todo[Card text]
  ],
  card[
    == Card title
    #todo[Card text]
  ],
  card[
    == Card title
    #todo[Card text]
  ],
  card[
    == Card title
    #todo[Card text]
  ],
  card[
    == Card title
    #todo[Card text]
  ],
)
