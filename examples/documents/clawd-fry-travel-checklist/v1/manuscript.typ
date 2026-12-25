// Clawd is loud, so fry wants one quiet night on the next hill. Clawd has the chalk: the ticks are his.
#set page(margin: (x: 1.3in, top: 0.62in, bottom: 0.62in), background: pic("nail-salon-slab.svg", width: 100%, caption: none))
#set text(size: 15pt)
#set par(spacing: 0.5em)
#set block(spacing: 0.5em)
// Each heading is carved: the words stay in the source, the picture shows them.
#show heading.where(level: 1): it => align(center, block(above: 0pt, below: 4pt, pic("clawd-and-smol-fry-title.svg", width: 100%, caption: none)))
#let carve(picture) = block(width: 100%, above: 9pt, below: 6pt, picture)
#show heading.where(level: 2, body: [travel checklist]): carve(pic("travel-sub.svg", width: 100%, caption: none))
#show heading.where(level: 2, body: [before go]): carve(pic("travel-head-before-go.svg", width: 100%, caption: none))
#show heading.where(level: 2, body: [pack]): carve(pic("travel-head-pack.svg", width: 100%, caption: none))
#show heading.where(level: 2, body: [trip]): carve(pic("travel-head-trip.svg", width: 100%, caption: none))
#let item(picture, words) = grid(columns: (25pt, 1fr), column-gutter: 5pt, align: horizon, picture, words)
#let done(words) = item(pic("travel-box-ticked.svg", width: 25pt, caption: none), words)
#let open(words) = item(pic("travel-box.svg", width: 25pt, caption: none), words)
#let note(words) = text(size: 12pt, words)
// Clawd says it: his face, and a bubble that points to him.
#let say(words) = block(inset: (left: 30pt), grid(columns: (28pt, auto), column-gutter: 9pt, align: horizon,
  pic("clawd.svg", width: 28pt, caption: none),
  block(fill: swatch("bubble"), stroke: 1.2pt + swatch("bubble-edge"), radius: 8pt, inset: (x: 8pt, y: 5pt))[
    #place(left + horizon, dx: -14pt, polygon(fill: swatch("bubble"), stroke: 1.2pt + swatch("bubble-edge"), (7pt, 0pt), (0pt, 4pt), (7pt, 8pt)))
    #place(left + horizon, dx: -7.6pt, rect(width: 2.4pt, height: 6.4pt, fill: swatch("bubble")))
    #text(size: 11.5pt, weight: "bold", words)]))

= Clawd and Smol Fry
== travel checklist

#align(center)[clawd loud. fry go next hill. one night. \ fry write list. clawd have chalk.]

#grid(columns: (1fr, 1fr), column-gutter: 0.35in)[
  == before go
  #done[tell clawd stay home]
  #say[clawd tell him! \ he still come!]
  #done[goat kiss fry goodbye \ #note[some beard gone.]]
  #done[put fire out]
  #say[out by door!]
  #open[put door out]
][
  == pack
  #done[tea]
  #done[rock]
  #say[in case hill \ no have rock!]
  #done[snack, in goat]
  #done[map, in goat]
  #open[goat]
  #done[fry bed, fry still in it]
]

== trip
#grid(columns: (1fr, 1.15fr, 1fr), open[leave cave], done[have nice time], done[come home])

#v(1fr)
#pic("travel-cave.svg", width: 100%, caption: none)
#v(1fr)
#grid(columns: (1fr, 1.3in), align: (left + horizon, center + horizon),
  text(size: 17pt, weight: "bold")[goat on hill since morning. \ no clawd there. very quiet.],
  qr("https://github.com/atljoseph/smitten", size: 0.65in, alt: "QR code that opens the smitten page on GitHub, where the book is", caption-size: 5.5pt, caption-width: 1.3in))
