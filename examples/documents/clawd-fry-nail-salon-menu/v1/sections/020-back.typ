#set page(margin: 0.5in, background: none)

#place(center + horizon, rotate(-90deg, reflow: true, block(width: 9.8in, align(center)[
  #set par(spacing: 0pt)
  #set block(spacing: 0pt)
  #pic("nail-salon-fry-nails.svg", width: 8.2in, caption: none)
  #v(-0.24in)
  #block(width: 9.8in)[
    #pic("nail-salon-sign.svg", width: 100%, caption: none)
    #place(top + center, dy: 0.62in, block(width: 7.7in)[
      #pic("nail-salon-name.svg", width: 100%, caption: none)
      #v(0.12in)
      #text(size: 28pt, weight: "bold")[where fry get nails done]
      #v(0.26in)
      #qr("https://github.com/atljoseph/smitten", size: 1in, alt: "QR code that opens the smitten page on GitHub, where the book is", caption-size: 9pt, caption-width: 4in)
      #v(0.12in)
      #text(size: 14pt, weight: "bold")[read whole story.]
    ])
  ]
])))
