// Business cards on letter paper: a page of fronts, then a page of backs.
// Print at 100%, two-sided, flip on the long edge, then cut on the dots.
// Your words are here. Your colors are in manuscript.smit.json, by name.

// The name, number and addresses are made up. Put yours in.
#let name = "Alex Sample"
#let initials = "AS"
#let details = ("555-555-0100", "alex@example.com", "Town, State")
#let site = "example.com"
#let code(size) = qr("https://example.com", size: size, margin: 0, caption: none) // what the QR code opens

// Three real cards, each standing up and lying down: a golden card (1.618 to 1), a bank card (ISO/IEC 7810 ID-1), and the
// US card. Width, height, how many across and down, the size of the small print, the QR code.
// Only the US card is on. The other sizes are kept on purpose, ready to use: take the // off a line to print that size too.
#let sizes = (
  // (label: "Portrait 1", kind: "golden card", w: 1.625in, h: 2.629in, across: 4, down: 4, small: 6pt, code: 0.85in),
  // (label: "Portrait 2", kind: "bank card", w: 2.125in, h: 3.375in, across: 3, down: 3, small: 7.5pt, code: 1.05in),
  // (label: "Portrait 3", kind: "US card", w: 2in, h: 3.5in, across: 3, down: 3, small: 7.5pt, code: 1.05in),
  // (label: "Landscape 1", kind: "golden card", w: 2.629in, h: 1.625in, across: 3, down: 6, small: 6pt, code: 0.75in),
  // (label: "Landscape 2", kind: "bank card", w: 3.375in, h: 2.125in, across: 2, down: 4, small: 7.5pt, code: 0.95in),
  (label: "Landscape 3", kind: "US card", w: 3.5in, h: 2in, across: 2, down: 5, small: 7.5pt, code: 0.95in),
)
#let bleed = 0.12in // color runs this far past the cut
#let safe = 0.16in  // words stay this far inside the cut

// ---- The cards ----

#let front(size) = {
  let tall = size.w < size.h
  let words = align(if tall { center } else { left }, {
    set par(leading: 0.5em)
    text(size: 13pt, weight: "bold", name)
    v(6pt, weak: true)
    text(size: size.small, [#details.join(linebreak()) \ #site])
  })
  // The code is on paper color, so a phone finds its edge on a dark card.
  let square = box(width: size.code + 0.1in, fill: swatch("paper"), inset: 0.05in, radius: 0.04in, code(size.code))
  box(width: size.w, height: size.h, inset: safe, align(center + horizon,
    if tall { stack(spacing: 0.14in, words, square) } else { grid(columns: (1fr, auto), align: (left + horizon, right + horizon), words, square) }))
}

#let back(color) = size => {
  let short = calc.min(size.w, size.h)
  box(width: size.w, height: size.h, align(center + horizon, stack(spacing: short * 0.09,
    text(size: short * 0.4, weight: "bold", top-edge: "cap-height", bottom-edge: "baseline", initials),
    line(length: short * 0.6, stroke: 1.5pt + color))))
}

// A round border inside the cut.
#let bordered(face) = size => {
  place(top + left, dx: 0.07in, dy: 0.07in, rect(width: size.w - 0.14in, height: size.h - 0.14in, stroke: 2pt + swatch("ink"), radius: 0.12in))
  face(size)
}

// One line for each look: its name, the color of the card (none is bare paper), the color of the words, the front and the back.
// For another look, add a line.
// Only the plain look is on. The dark one is kept on purpose: take the // off its line to print it too.
#let themes = (
  (name: "Plain", card: none, ink: swatch("ink"), front: bordered(front), back: bordered(back(swatch("ink")))),
  // (name: "Dark", card: swatch("card"), ink: swatch("paper"), front: front, back: back(swatch("line"))),
)

// ---- A sheet ----

#let inches(length) = str(calc.round(length / 1in, digits: 3))
#let by(size) = inches(size.w) + " by " + inches(size.h) + " in"
#let ratio(size) = str(calc.round(calc.max(size.w, size.h) / calc.min(size.w, size.h), digits: 3)) + " to 1"
#let one-card(look, face, size) = box(width: size.w, height: size.h, { set text(fill: look.ink); face(size) })

// Links on every page, by section: the one before, the top of this one, the one after, and the Table of Contents.
// The sections are the first page (0), the Table of Contents (1), and Theme n (n + 1).
#let section(k) = label("section-" + str(k))
#let mark-section(k) = place(top + left)[#metadata(none) #section(k)]
#let nav(k) = {
  let go-to(k, words) = link(section(k), underline(text(fill: swatch("ink"), words)))
  let all = ()
  if k > 0 { all.push(go-to(k - 1)[Previous]) }
  all.push(go-to(k)[Top])
  if k <= themes.len() { all.push(go-to(k + 1)[Next]) }
  all.push(go-to(1)[Table of Contents])
  all.join([ #sym.dot.c ])
}
#let foot(k) = place(bottom, dy: 0.4in, box(width: 100%, text(size: 9pt)[#nav(k) #h(1fr) #context counter(page).display()]))

// The cut shows as dots on the cards and as short marks in the margin.
#let cuts(size) = {
  let (all-w, all-h) = (size.w * size.across, size.h * size.down)
  let along(x, y, length, angle, stroke) = place(top + left, dx: x, dy: y, line(length: length, angle: angle, stroke: stroke))
  let dots = (paint: swatch("dots"), thickness: 0.5pt, dash: (0.5pt, 2pt))
  for i in range(size.across + 1) {
    along(size.w * i, -bleed, all-h + 2 * bleed, 90deg, dots)
    for y in (-bleed - 0.1in, all-h + bleed + 0.02in) { along(size.w * i, y, 0.08in, 90deg, 0.5pt) }
  }
  for i in range(size.down + 1) {
    along(-bleed, size.h * i, all-w + 2 * bleed, 0deg, dots)
    for x in (-bleed - 0.1in, all-w + bleed + 0.02in) { along(x, size.h * i, 0.08in, 0deg, 0.5pt) }
  }
}

// The labels go up the sides when the sides are wide, else over and under the cards.
#let sheet(k, title, size, look, face, entry) = page(margin: 0in, header: none, footer: none)[
  #entry
  #let (all-w, all-h) = (size.w * size.across, size.h * size.down)
  #let (side, over) = ((8.5in - all-w) / 2 - bleed - 0.1in, (11in - all-h) / 2 - bleed - 0.1in)
  #let head = text(size: 9pt)[*#title* #sym.dot.c #by(size), #size.kind, #ratio(size)]
  #let end = text(size: 9pt)[*Print at 100%, not fit to page.* #sym.dot.c #nav(k) #sym.dot.c #context counter(page).display()]
  #align(center + horizon, box(width: all-w, height: all-h, align(top + left)[
    #if look.card != none { place(top + left, dx: -bleed, dy: -bleed, rect(width: all-w + 2 * bleed, height: all-h + 2 * bleed, fill: look.card)) }
    #grid(columns: (size.w,) * size.across, rows: size.h, ..range(size.across * size.down).map(_ => one-card(look, face, size)))
    #cuts(size)
  ]))
  #if side > 0.6in {
    place(top + left, box(width: side, height: 100%, align(center + horizon, rotate(-90deg, reflow: true, head))))
    place(top + right, box(width: side, height: 100%, align(center + horizon, rotate(-90deg, reflow: true, end))))
  } else {
    place(top, box(width: 100%, height: over, align(center + horizon, head)))
    place(bottom, box(width: 100%, height: over, align(center + horizon, end)))
  }
]

// ---- The pages ----

// The first page shows a front and a back of each look, full size.
#page(margin: 0.65in, header: none, footer: none)[
  #mark-section(0)
  #text(size: 28pt, weight: "bold")[Business cards]

  #let size = sizes.at(calc.min(4, sizes.len() - 1))
  #for (at, look) in themes.enumerate() {
    block(above: 0.35in, below: 0.15in, text(size: 14pt, weight: "bold")[Theme #(at + 1), #look.name])
    grid(columns: 2, column-gutter: 0.15in, ..(look.front, look.back).map(face =>
      box(fill: look.card, stroke: 0.5pt + swatch("dots"), one-card(look, face, size))))
  }
  #foot(0)
]

#page(margin: 0.65in, header: none, footer: none)[
  #mark-section(1)
  #outline(title: [Table of Contents], depth: 2)

  Print at 100%, not fit to page. Two-sided, flip on the long edge.

  #todo[Alex Sample is made up. Put your name, number and addresses at the top of this file, then delete this line.]
  #foot(1)
]

#for (at, look) in themes.enumerate() {
  for (i, size) in sizes.enumerate() {
    let title = "Theme " + str(at + 1) + ", " + look.name + ", " + size.label
    // The Table of Contents reads these headings. They do not show on the sheet: the label says the same.
    let entry = [#if i == 0 { mark-section(at + 2) }] + place(hide[
      #if i == 0 { heading(level: 1, "Theme " + str(at + 1) + ", " + look.name) }
      #heading(level: 2, size.label + ", " + size.kind + ", " + by(size) + ", " + ratio(size) + ", " + str(size.across * size.down) + " cards")
    ])
    sheet(at + 2, title + ", front", size, look, look.front, entry)
    sheet(at + 2, title + ", back", size, look, look.back, none)
  }
}
