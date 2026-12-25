= Fonts to Pick From
Here are 18 fonts, grouped by where they come from. All are free to use and share. Each has a number, so you can say "swap 4 for 16".

#let names(..rows) = grid(columns: (1.6em, 1fr), row-gutter: 8pt, ..rows.pos().map(((n, f)) => (text(size: 10pt)[#n], text(font: f, size: 13pt, f))).flatten())

#let source(title, get, body) = block(breakable: false, width: 100%, inset: (y: 10pt), stroke: (top: 0.5pt), grid(columns: (1fr, 1.9fr), column-gutter: 18pt, [*#title* \ #v(2pt) #text(size: 10pt, par(justify: false, get))], body))

#let sample(number, font, tag) = block(breakable: false, width: 100%, inset: (y: 9pt), stroke: (top: 0.5pt), [
  #text(size: 9pt)[*#number. #font* #h(1fr) #tag]
  #v(-2pt)
  #set text(font: font, size: 10.5pt)
  #text(size: 19pt, weight: "bold")[Start here] \
  Chili is forgiving: a pot of onion, spice, tomato and something hearty, cooked until the flavors join. *Dried beans need soaking and a hard boil first.* _Salt a little at the start and again at the end._ Taste before you serve, and fix the pot, not the bowl.
  #v(-3pt)
  #grid(columns: (1fr, 1fr), [Gel manicure, classic pedicure #h(6pt) \$65], align(right)[I l 1 #h(8pt) O 0 #h(8pt) 1234567890])
])

== Where they come from
#source([smitten's five], [One command downloads all five: \ `smitten install fonts`], names((1, "Inter"), (2, "Atkinson Hyperlegible"), (3, "Source Serif 4"), (4, "Montserrat"), (5, "JetBrains Mono")))
#source([Typst's three], [Nothing to install. They come with Typst.], names((6, "Libertinus Serif"), (7, "New Computer Modern"), (8, "DejaVu Sans Mono")))
#source([Ten extras], [One command downloads these and smitten's five: \ `smitten install fonts --extra`], grid(columns: (1fr, 1fr), column-gutter: 10pt,
  names((9, "Source Sans 3"), (10, "Open Sans"), (11, "Lato"), (12, "Roboto"), (13, "IBM Plex Sans")),
  names((14, "EB Garamond"), (15, "Crimson Pro"), (16, "Poppins"), (17, "Oswald"), (18, "IBM Plex Mono"))))
#source([Any other Google font], [Find one at #link("https://fonts.google.com")[fonts.google.com], then install it by its name.], [`smitten install fonts "Playfair Display"` \ #v(2pt) #text(size: 10pt, par(justify: false)[Put quotes around a name of more than one word. The font's license comes with it.])])

== Add, list and use a font
#table(columns: (1fr, 1.25fr),
  [*To*], [*Do this*],
  [get a font for one workspace only], [`smitten install fonts "Lato" --workspace <name>`],
  [add a font file you have], [Put it in the workspace's `fonts/` folder.],
  [list all 18, and see which you have], [`smitten themes fonts list`],
  [list your computer's fonts too], [`smitten themes fonts list --computer`],
  [use a font], [Put `"text": {"font": "Lato"}` in a settings file.],
)
A font from your computer works, but the document may look different on another one.

#pagebreak()
== smitten's five
Install all five with `smitten install fonts`. Each has a short name you can use in place of its real one.
#sample(1, "Inter", [most things #h(8pt) #raw("smit-modern")])
#sample(2, "Atkinson Hyperlegible", [cards, signs and handouts #h(8pt) #raw("smit-easy-read")])
#sample(3, "Source Serif 4", [books and long reading #h(8pt) #raw("smit-book")])
#sample(4, "Montserrat", [flyers, menus and covers #h(8pt) #raw("smit-headline")])
#sample(5, "JetBrains Mono", [code #h(8pt) #raw("smit-code")])

#pagebreak()
== Typst's three
Nothing to install. When you choose no font, smitten uses 6 for text and 8 for code.
#sample(6, "Libertinus Serif", [text])
#sample(7, "New Computer Modern", [text, with a math textbook look])
#sample(8, "DejaVu Sans Mono", [code])

#pagebreak()
== Ten extras: plain and clean
Install all ten with `smitten install fonts --extra`, or one by its name. Any of these five could take the place of Inter (1).
#sample(9, "Source Sans 3", [most things])
#sample(10, "Open Sans", [most things])
#sample(11, "Lato", [most things])
#sample(12, "Roboto", [most things])
#sample(13, "IBM Plex Sans", [most things])

#pagebreak()
== Ten extras: books, headlines and code
#sample(14, "EB Garamond", [books, in place of 3])
#sample(15, "Crimson Pro", [books, in place of 3])
#sample(16, "Poppins", [headlines, in place of 4])
#sample(17, "Oswald", [headlines, in place of 4; it has no italic])
#sample(18, "IBM Plex Mono", [code, in place of 5])
