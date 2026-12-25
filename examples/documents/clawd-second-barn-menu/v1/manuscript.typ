// Print on both sides of letter paper, flip on the short edge. Page 2 up, fold the right panel in, then the left over it.
#set text(size: 14pt)
#set par(spacing: 1em)
#show heading.where(level: 1): set text(size: 28pt)
#let dish(name, price, words) = block(above: 1.4em, breakable: false)[
  #grid(columns: (1fr, auto), column-gutter: 8pt, text(size: 16.5pt, weight: "bold", name), text(size: 14pt, price))
  #v(-0.35em)
  #words
]

// The cover is one night picture to the edge of the page, so its words are white.
#let edge(dx, dy, body) = place(top + left, dx: dx - 0.375in, dy: dy - 0.6in, body)
#edge(0in, 0in, rect(width: 3.6875in, height: 8.5in, fill: swatch("night")))
#edge(0in, 6.323in, rect(width: 3.6875in, height: 2.177in, fill: swatch("grass")))
#edge(0in, 0in, block(width: 3.6875in, height: 8.5in, pic("barn-cover.svg", width: 3.6875in, caption: none)))
#edge(0in, 1.0in, block(width: 3.6875in, align(center)[
  #set text(fill: white)
  #set par(spacing: 16pt)
  #text(size: 40pt, weight: "bold")[Second Barn]

  #text(size: 18pt)[fry fav place to eat.]
]))
#edge(0in, 7.2in, block(width: 3.6875in, align(center)[
  #set text(fill: white)
  #text(size: 19pt, weight: "bold")[clawd cook. goat taste.]

  open when fire warm.
]))

#pagebreak()

= why barn

fry ask clawd for one small door. clawd build second barn.

*fry no ask for barn.*

barn empty. fry bring table. clawd bring pot. goat already there.

*now fry eat here every night.*

#v(1fr)
#pic("stone-say-door.svg", width: 100%, caption: none)
#v(1fr)

#rotate(-1.5deg, box(width: 100%)[
  #pic("special-page.svg", width: 100%, caption: none)
  #place(top + left, dx: 0.24in, dy: 0.38in, block(width: 2.5in)[
    #set align(left)
    #set text(font: "DejaVu Sans Mono", size: 12pt, fill: swatch("clawd-ink"))
    #set par(justify: false, spacing: 0.8em)
    *today special:*

    same as yesterday. clawd forget yesterday.

    no take this nail.
  ])
])

#pagebreak()

= small food

#dish[stick][1 nail][clawd measure it. take thirty minute.]
#dish[nail soup][1 nail][fry ask for one nail. fry count. many nail.]
#dish[cave broth][no charge][come through hole in cave. cold.]
#dish[one page][1 nail][goat eat whole page. so, good.]

#v(1fr)
#pic("three-caves.svg", width: 100%, caption: none)
#v(1fr)

#pagebreak()

= big food

#dish[whole barn][many nail][fry ask for small plate. nice barn.]
#dish[green salad][2 nail][it gray. clawd say "very green, fry."]
#dish[burn story][3 nail][burn all night. that only page one.]
#dish[nice mule][3 nail][it goat cheese. clawd say "best mule, fry."]
#dish[wet hat][2 nail][it mushroom. still wet.]

#v(1fr)
#pic("green-sky.svg", width: 100%, caption: none)
#v(1fr)

#pagebreak()

= sweet and tea

#dish[three cave cake][3 nail][every cake have hole on top.]
#dish[tea, one cup][1 nail][warm. good for sad fry.]
#dish[tea, two cup][2 nail][one for clawd. goat drink both.]

#v(0.3in)
#box(width: 100%)[
  #pic("barn-rule-stone.svg", width: 100%, caption: none)
  #place(top + left, dx: 0.2in, dy: 0.82in, block(width: 2.4in)[
    #set align(left)
    #set text(size: 14pt)
    #set par(justify: false, spacing: 0.6em)
    #align(center, text(size: 18pt, weight: "bold")[barn rule])

    + say how many. no say, get barn.
    + clawd say "food done!" look at plate anyway.
    + goat chew not mean good.
    + chair have two leg. sit on log.
    + pay in nail. clawd want third barn.
  ])
]

#pagebreak()

= who like barn

*fry say* "good soup. many nail."

*clawd say* "best food, fry! goat love food!"

*goat* look away. goat go down hill.

#v(1fr)
#pic("goat-down-hill.svg", width: 100%, caption: none)
#v(1fr)

*where barn?* up hill. goat on roof.

*want food in cave?* tell clawd one plate. one.

#v(1fr)
#align(center)[
  #qr("https://github.com/atljoseph/smitten", size: 1.15in, alt: "QR code that opens the smitten page on GitHub, where the book is", caption-size: 8pt, caption-width: 3in)

  *read whole story.*
]
#v(1fr)
#text(size: 9pt)[Copyright © 2026 Joseph Gill. All rights reserved. \
no copy menu. goat watching.]
