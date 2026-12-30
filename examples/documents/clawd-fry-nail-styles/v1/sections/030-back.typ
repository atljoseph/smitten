// The scene is the page's background, so the Markdown ends with the words and the QR code alone.
#page(fill: swatch("night"), background: {
  place(top + left, pic("nail-back.svg", width: 5.5in, caption: none))
  place(top + left, dx: 0.42in, dy: 2.78in, pic("fry.svg", width: 1.95in, caption: none))
  place(top + left, dx: 3.2in, dy: 2.95in, pic("clawd.svg", width: 1.8in, caption: none))
}, foreground: place(top + left, dx: 2.98in, dy: 5.68in, pic("goat-eat-page.svg", width: 2.35in, caption: none)))[
  #place(top + center, dy: 0.55in, block(width: 4.8in)[
    #set align(center)
    #set text(fill: white)
    #set par(leading: 14pt)
    #text(size: 34pt, weight: "bold")[sit by fire.] \
    #text(size: 20pt)[nail still wet.]
  ])
  #place(top + left, dx: 0.45in, dy: 5.4in, block(width: 2.95in, fill: swatch("paper"), radius: 0.1in, inset: (x: 0.1in, top: 0.17in, bottom: 0.13in), align(center)[
    #set par(spacing: 4pt)
    #text(size: 15pt, weight: "bold")[point phone.] \
    #text(size: 12.5pt)[see where fry live.]

    #qr("https://github.com/atljoseph/smitten", size: 1.5in, alt: "QR code that opens the smitten page on GitHub, where the story of Clawd and Smol Fry is", caption-size: 10pt, caption-width: 2.75in)
  ]))
  // the goat has had the side of it already
  #for (x, y, r) in ((3.4in, 6.33in, 0.11in), (3.42in, 6.5in, 0.13in), (3.39in, 6.7in, 0.1in)) {
    place(top + left, dx: x - r, dy: y - r, circle(radius: r, fill: swatch("grass")))
  }
  #place(bottom + center, dy: -0.3in, text(size: 9.5pt, fill: white)[Copyright © 2026 Joseph Gill. All rights reserved.])
]
