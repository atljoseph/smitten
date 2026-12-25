#set page(flipped: true, margin: (x: 0.65in, y: 0.6in))
#set text(size: 12.5pt)
#set par(justify: false)
#show heading.where(level: 1): set text(size: 34pt)
#let rule(n, r, ex) = block(width: 100%, stroke: (top: 1.5pt), inset: (top: 8pt))[#text(size: 40pt, weight: "bold")[#n] \ #text(weight: "bold", r) \ #v(2pt) #emph(ex)]
= Elementary Rules of Usage
#text(size: 14pt)[William Strunk Jr., _The Elements of Style_]
#v(1fr)
#grid(columns: (1fr,) * 4, column-gutter: 0.3in, 
  rule(1)[Form the possessive singular of nouns by adding ’s.][Charles's friend],
  rule(2)[In a series of three or more terms with a single conjunction, use a comma after each term except the last.][red, white, and blue],
  rule(3)[Enclose parenthetic expressions between commas.][The best way to see a country, unless you are pressed for time, is to travel on foot.],
  rule(4)[Place a comma before a conjunction introducing a co-ordinate clause.][The situation is perilous, but there is still one chance of escape.],
)
#v(1fr)
#grid(columns: (1fr,) * 3, column-gutter: 0.3in,
  rule(5)[Do not join independent clauses by a comma.][It is nearly half past five; we cannot reach town before dark.],
  rule(6)[Do not break sentences in two.][I met them on a Cunard liner several years ago, coming home from Liverpool to New York.],
  rule(7)[A participial phrase at the beginning of a sentence must refer to the grammatical subject.][Walking slowly down the road, he saw a woman accompanied by two children.],
)
#v(1fr)
