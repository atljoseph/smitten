#set page(flipped: true, margin: (x: 1.1in, y: 0.9in), background: {
  place(center + horizon, rect(width: 100% - 0.8in, height: 100% - 0.8in, stroke: 1.5pt))
  place(center + horizon, rect(width: 100% - 0.98in, height: 100% - 0.98in, stroke: 0.5pt))
})
#set text(size: 17pt)
#show heading.where(level: 1): set text(size: 46pt, weight: "regular", tracking: 1pt, features: ("smcp",))
#show heading.where(level: 1): it => align(center, it)
#let blank(label) = grid(columns: (auto, 1fr), column-gutter: 8pt, align: bottom, text(style: "italic", label), line(length: 100%, stroke: 0.6pt))
#align(center, pic("polish.svg", width: 4.3in, caption: none))
= Painted Nail Salon
#align(center, text(size: 26pt, style: "italic")[Gift certificate])
#v(1fr)
#grid(columns: (1fr, 1fr), column-gutter: 0.5in, row-gutter: 0.42in, blank[To], blank[From], blank[Good for], blank[Date])
#v(0.42in)
#blank[Signed]
#v(1fr)
#align(center, text(size: 9pt)[Sample certificate. Painted Nail Salon is a made-up business.])
