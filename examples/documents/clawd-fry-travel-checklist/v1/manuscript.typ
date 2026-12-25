// Fry wants one quiet night on the next hill. Clawd has the chalk, so the ticks are clawd's.
// ☑ is ticked, ☐ is not. Clawd's notes are in his own writing, and fry's are small.
#let clawd(words) = [#h(6pt)#text(font: "DejaVu Sans Mono", size: 9pt, fill: swatch("clawd-ink"), words)]
#let fry(words) = [#h(6pt)#text(size: 10.5pt, style: "italic", words)]
#set page(margin: (x: 0.9in, top: 0.7in, bottom: 0.6in))
#set text(size: 13pt)
#set list(marker: [], indent: 0pt, spacing: 0.72em)
#show heading.where(level: 1): set text(size: 27pt)
#show heading.where(level: 2): set text(size: 15pt)
#show heading.where(level: 2): set block(above: 1.25em, below: 0.7em)

= Clawd Fry Travel Checklist

fry go next hill. one night. fry want quiet. \
fry write list. clawd have chalk.

== before go
#list(
  [☑ tell clawd stay home #clawd["clawd tell him! he still come!"]],
  [☑ goat kiss fry goodbye #fry[some beard gone.]],
  [☑ put fire out #clawd["out by door!"]],
  [☐ put door out],
)

== pack
#list(
  [☑ tea],
  [☑ rock #clawd["in case hill no have rock!"] #fry[hill is rock.]],
  [☑ snack, in goat],
  [☑ map, in goat],
  [☐ goat],
  [☑ fry bed, fry still in it],
)

== trip
#list([☐ leave cave], [☑ have nice time], [☑ come home])

== why fry go
#list([☐ quiet])

#v(1fr)
#grid(columns: (1fr, 1.45in), column-gutter: 0.25in, align: (left + bottom, center + bottom),
  pic("wrong-way.svg", width: 100%, caption: none),
  qr("https://github.com/atljoseph/smitten", size: 1.05in, alt: "QR code that opens the smitten page on GitHub, where the book is", caption-size: 6.5pt, caption-width: 1.45in))
#v(0.1in)
#align(center, text(size: 14pt, weight: "bold")[goat on hill since morning. very quiet there.])
