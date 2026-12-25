// Fry has one thing on his list. Clawd keeps the plan for it, and the goat ate the part that mattered.
#set page(flipped: true, margin: 0pt, background: pic("two-lists.svg", width: 100%, height: 100%, caption: none))
#let mono = "DejaVu Sans Mono"
#show heading.where(level: 1): set text(font: mono, size: 23pt)
#show heading.where(level: 2): it => pic("two-lists-fry-list.svg", width: 2in, caption: none)
#let item(picture, size, words) = grid(columns: (size, auto), column-gutter: 9pt, align: horizon, picture, words)
#let done(words) = item(pic("travel-box-ticked.svg", width: 27pt, caption: none), 27pt, words)

#place(top + left, dx: 0.72in, dy: 1.0in, block(width: 4.9in)[
  #set text(font: mono, size: 17pt)
  #set block(spacing: 12.5pt)
  = clawd plan for fry
  #v(3pt)
  #done[read fry list]
  #done[make plan]
  #done[make plan bigger]
  #done[count door. one door!]
  #done[get bigger nail]
  #done[check door. door broke!]
  #done[tell fry bad news]
  #item(pic("travel-box.svg", width: 27pt, caption: none), 27pt)[most important! fix]
])

#place(top + left, dx: 7.35in, dy: 1.15in, block(width: 2.9in)[
  == fry list
  #v(0.25in)
  #set text(size: 24pt)
  #item(pic("travel-box.svg", width: 36pt, caption: none), 36pt)[fix *door*]
  #v(0.04in)
  #h(45pt)#text(size: 17pt)[for now goat is door.]
])

// the word the goat ate
#place(top + left, dx: 4.18in, dy: 6.2in, rotate(-14deg, text(font: mono, size: 14pt)[*door*]))

#let say(words) = text(size: 19pt, weight: "bold", fill: white, words)
#place(bottom + left, dx: 0.75in, dy: -0.3in, say[clawd say "no worry. make bigger plan."])
#place(bottom + left, dx: 7.3in, dy: -0.3in, say[fry say "door."])
#place(bottom + right, dx: -0.2in, dy: -0.32in, text(size: 9pt, fill: white, "github.com/atljoseph/smitten"))

// the QR code is nailed to the door that broke
#place(top + left, dx: 9.64in, dy: 6.17in, rotate(-4deg, block(width: 1in, height: 1in, qr("https://github.com/atljoseph/smitten", size: 1in, alt: "QR code that opens the smitten page on GitHub, where the book is", caption: none))))
