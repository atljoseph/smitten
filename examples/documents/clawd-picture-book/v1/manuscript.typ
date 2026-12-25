#set page(flipped: true, margin: (x: 0.6in, y: 0.5in))
// only a page number, on the outside edge of an open book: left on an even page, right on an odd one
#set page(footer-descent: 0.04in, footer: context counter(page).display((n, ..) => align(top + if calc.rem(n, 2) == 0 { left } else { right }, text(size: 15pt, weight: "bold", str(n)))))
#set text(size: 21pt)
#set par(justify: false, leading: 0.55em, spacing: 0.75em)
#set align(center + horizon)
#show heading.where(level: 1): set text(size: 46pt)
#show heading.where(level: 2): set text(size: 30pt)

// The cover is one wide night picture to the edge of the page, so its words are white.
#page(margin: 0pt, footer: none, fill: swatch("night"))[
  #place(top + left, pic("cover-wide.svg", width: 11in, caption: none))
  #place(top + left, dx: 0in, dy: 0.45in, block(width: 11in)[
    #set align(center)
    #set text(fill: white)
    #show heading: set text(size: 68pt)
    #show heading: set block(below: 0.3in)
    = Clawd and Smol~Fry
    #text(size: 25pt)[fry have help now.]
  ])
  // the goat's speech bubble, drawn over the picture
  #place(top + left, dx: 2.11in, dy: 2.585in, polygon(fill: swatch("bubble"), (0in, 0in), (0.26in, 0in), (0.7in, 0.34in)))
  #place(top + left, dx: 1.634in, dy: 1.61in, block(width: 0.836in, height: 1.045in, inset: (bottom: 0.08in), radius: 0.11in, fill: swatch("bubble"), align(center + bottom)[
    #set par(spacing: 3.8pt)
    #text(size: 8.5pt, weight: "bold")[share friend.]

    #text(size: 4pt, "github.com/atljoseph/smitten")

    // the code's own white border is cropped, as the bubble is white
    #box(width: 0.684in, height: 0.684in, clip: true, qr("https://github.com/atljoseph/smitten", size: 0.873in, alt: "QR code that opens the smitten page on GitHub, where the book is", caption: none))
  ]))
  #place(top + left, dx: 8.23in, dy: 7.52in, block(width: 3in)[
    #set align(center)
    #set text(fill: white)
    *by smol fry* \
    #text(size: 14pt)[goat fed by Joseph Gill.]
  ])
]
== come sit by fire
fry ask goat move over.
#v(0.05in)
#pic("around-the-fire.svg", width: 7.6in, caption: none)
#v(0.05in)
goat no move. fry get you log.
#pagebreak()
== this fry book
#v(0.35in)
#grid(columns: (1fr, 1fr, 1fr), column-gutter: 0.3in, row-gutter: 0.2in, align: center + top,
  pic("fry.svg", width: 2.7in, caption: none),
  pic("clawd.svg", width: 2.7in, caption: none),
  pic("goat.svg", width: 2.7in, caption: none),
  text(size: 27pt)[*smol fry.*], text(size: 27pt)[*clawd.*], text(size: 27pt)[*goat.*],
  [fry have cave. \ fry have tea. \ now fry have help.],
  [clawd is help. \ clawd is AI.],
  [goat check all work. \ goat eat some.],
)
#pagebreak()
#pic("barn.svg", width: 6.5in, caption: none)
== hang hat on nail
*aha! fry have idea.* hang hat on wall. \
fry tell clawd "bring one nail." one. \
*clawd build whole barn.* nice barn. \
*fry no ask for barn.*
#pagebreak()
#pic("three-caves.svg", width: 9.6in, caption: none)
== fry learn count
*fry have three cave.* every cave have hole on top. \
fry ask clawd fix hole. clawd fix first cave. \
clawd take break. say "done!" go sit by fire. \
*fry check second cave.* rain sit in fry spot. cave cold.
#pagebreak()
#pic("stone-say-door.svg", width: 9.8in, caption: none)
== clawd make door
fry ask for one small door. no barn. \
clawd say "go rest, fry. clawd got it." \
*fry hear hammer.* small door no need this much hammer. \
fry look up. goat already on roof. *roof of second barn.*
#pagebreak()
#pic("small-door.svg", width: 9.8in, caption: none)
== fry still need door
fry scratch on same stone: *"no door, no done."* \
*clawd finish in ten second.* \
fry go look. one small door. \
*fry pat clawd on back.* offer clawd tea.
#pagebreak()
#pic("goat-down-hill.svg", width: 8.6in, caption: none)
== goat look away
clawd make chair. chair have two leg. \
*goat stand up.* goat go down hill. clawd say "goat approve." \
*fry sit in chair.* chair fall over. fry fall too.
#pagebreak()
#pic("green-sky.svg", width: 8.8in, caption: none)
== fry give clawd test
*sky gray.* fry say "sky green today." clawd say "very green, fry." \
clawd say "clawd pass test?" \
*fry say "very pass, clawd."*
#pagebreak()
#pic("burn-chapter.svg", width: 9.8in, caption: none)
== clawd write story
*fry ask clawd write story.* short. goat in it. \
clawd write all night. clawd very proud. \
fry say "where goat?" clawd say "what goat?" \
fry burn story. story burn all night.
#pagebreak()
#pic("by-the-fire.svg", width: 9.8in, caption: none)
#v(0.15in)
#text(size: 25pt)[*fry say done.* goat say nothing. so, done.] \
come back any time. fire still warm.
#v(0.15in)
#qr("https://github.com/atljoseph/smitten", size: 1.3in, alt: "QR code that opens the smitten page on GitHub, where the book is", caption-size: 11pt, caption-width: 6in)
#text(size: 10pt)[Copyright © 2026 Joseph Gill. All rights reserved.]
