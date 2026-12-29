// Clawd Hopper's business cards: ten themes. Each theme is six packs, and every pack is a page of fronts and a page of backs.
// Page 1 shows the themes and page 2 is the Table of Contents, so every front is on an odd page with its back behind it:
// print two-sided, flip on the long edge, then cut.
//
// The words are in "The words". The colors are in manuscript.smit.json, by name. The themes are one list, near the end.

// ---- The words ----

// All made up. A 555-01 number and a .example address belong to nobody.
#let first = "Clawd"
#let last = "Hopper"
#let initials = "CH"
#let phone = "555-555-0161"
#let email = "clawd@clawdhopper.example"
#let town = "The Second Barn"
#let web = "clawdhopper.example"
#let print-note = [Print at 100%, not fit to page.]

// ---- The sizes ----

// Three real cards, each standing up and lying down: golden, 1.618 to 1; the bank card, ISO/IEC 7810 ID-1; and the US card.
// type is the size of the small print. code is the width of the QR code.
#let packs = (
  (label: "Portrait 1",  kind: "golden",    w: 1.625in, h: 2.629in, across: 4, down: 4, type: 5.5pt, code: 0.85in),
  (label: "Portrait 2",  kind: "bank card", w: 2.125in, h: 3.375in, across: 3, down: 3, type: 7pt,   code: 1.05in),
  (label: "Portrait 3",  kind: "US card",   w: 2in,     h: 3.5in,   across: 3, down: 3, type: 7pt,   code: 1.05in),
  (label: "Landscape 1", kind: "golden",    w: 2.629in, h: 1.625in, across: 3, down: 6, type: 5.5pt, code: 0.74in),
  (label: "Landscape 2", kind: "bank card", w: 3.375in, h: 2.125in, across: 2, down: 4, type: 7pt,   code: 0.95in),
  (label: "Landscape 3", kind: "US card",   w: 3.5in,   h: 2in,     across: 2, down: 5, type: 7pt,   code: 0.95in),
)
#let golden = 1.618
#let bleed = 0.12in // how far the color runs past the cut
#let inches(x) = str(calc.round(x / 1in, digits: 3))
#let by(size) = inches(size.w) + " × " + inches(size.h) + " in"
#let ratio(size) = str(calc.round(calc.max(size.w, size.h) / calc.min(size.w, size.h), digits: 3)) + " : 1"
#let is-tall(size) = size.w < size.h
#let is-small(size) = calc.min(size.w, size.h) < 1.8in
// Words and drawings stay this far inside the cut.
#let inset(size) = if is-small(size) { 0.12in } else { 0.16in }

// ---- Parts of a front ----

#let name(size) = text(size: if is-small(size) { 12pt } else { 14pt }, weight: 800, first + " " + last)
#let lines(size, at: left) = align(at, { set par(leading: 0.55em); text(size: size.type, [#phone \ #email \ #town \ #web]) })
#let rule(width, color) = line(length: width, stroke: (paint: color, thickness: 1.5pt))

// The code on white, so a phone finds its edge on a dark card, with the address it opens under it.
// pad is the white round the code. On a white card it is 0, so the code lines up with the words.
#let coded(size, width: auto, pad: 0.06in) = {
  let width = if width == auto { size.code } else { width }
  box(align(center, stack(spacing: 4pt,
    box(width: width + 2 * pad, fill: swatch("paper"), inset: pad, radius: 0.04in, qr("contact", size: width, caption: none, margin: 0)),
    { set par(leading: 0.4em); text(size: size.type - 0.5pt, [github.com/ \ atljoseph/smitten]) })))
}

// Everything inside the safe edge.
#let safe(size, body) = place(top + left, dx: inset(size), dy: inset(size),
  box(width: size.w - 2 * inset(size), height: size.h - 2 * inset(size), body))

// ---- Fronts ----

// The card is cut in two at the golden ratio, by a line and not by a color.
#let split-front(ink, accent, divider: none) = size => {
  set text(fill: ink)
  let long = calc.max(size.w, size.h)
  let (big, rest) = (long / golden, long - long / golden)
  if is-tall(size) {
    place(top, box(width: size.w, height: rest, align(center + horizon, stack(spacing: 7pt, name(size), lines(size, at: center)))))
    place(top + left, dx: inset(size), dy: rest, if divider == none { rule(size.w - 2 * inset(size), accent) } else { divider(size.w - 2 * inset(size), 0deg) })
    place(bottom, box(width: size.w, height: big, align(center + horizon, coded(size))))
  } else {
    place(top + left, box(width: big, height: size.h, inset: (left: inset(size)), align(left + horizon, stack(spacing: 8pt, name(size), lines(size)))))
    place(top + left, dx: big, dy: inset(size), if divider == none { line(length: size.h - 2 * inset(size), angle: 90deg, stroke: (paint: accent, thickness: 1.5pt)) } else { divider(size.h - 2 * inset(size), 90deg) })
    place(top + right, box(width: rest, height: size.h, align(center + horizon, coded(size, width: size.code * 0.94))))
  }
}

// Seeds that grow by the golden ratio, in a row.
#let seeds-row(length, angle) = {
  let sizes = range(11).map(i => 0.125in * calc.pow(golden, (i - 10) / 3))
  let gap = (length - sizes.sum()) / 10
  let at = 0pt
  for one in sizes {
    let d = one
    let (x, y) = if angle == 0deg { (at, -d / 2) } else { (-d / 2, at) }
    place(top + left, dx: x, dy: y, circle(radius: d / 2, fill: swatch("gold")))
    at += d + gap
  }
}

// The name big, on two lines, and one line of color.
#let stacked-front(ink, accent) = size => safe(size, {
  set text(fill: ink)
  let names = { set par(leading: 0.3em); text(size: if is-small(size) { 17pt } else { 22pt }, weight: 800, [#first \ #last]) }
  if is-tall(size) {
    align(left + horizon, stack(spacing: if is-small(size) { 8pt } else { 13pt }, names, rule(0.4in, accent), lines(size), coded(size, width: size.code * 0.9)))
  } else {
    align(horizon, grid(columns: (1fr, auto), align: (left + horizon, right + horizon),
      stack(spacing: if is-small(size) { 8pt } else { 11pt }, names, rule(0.4in, accent), lines(size)), coded(size)))
  }
})

// All in the middle.
#let middle-front(ink, accent) = size => safe(size, {
  set text(fill: ink)
  if is-tall(size) {
    align(center + horizon, stack(spacing: if is-small(size) { 8pt } else { 13pt }, coded(size), rule(0.6in, accent), name(size), lines(size, at: center)))
  } else {
    align(center + horizon, stack(spacing: if is-small(size) { 7pt } else { 11pt }, name(size), rule(100%, accent),
      grid(columns: (1fr, auto), align: (left + horizon, right + horizon), lines(size), coded(size, width: size.code * 0.92))))
  }
})

// Words, and a band along the bottom. band(width) draws the band.
#let band-front(ink, band, pad: 0.06in) = size => safe(size, {
  set text(fill: ink)
  place(bottom + left, band(size.w - 2 * inset(size)))
  let clear = 0.24in
  box(height: size.h - 2 * inset(size) - clear, width: 100%, if is-tall(size) {
    align(left + horizon, stack(spacing: if is-small(size) { 8pt } else { 13pt }, name(size), lines(size), coded(size, pad: pad)))
  } else {
    align(horizon, grid(columns: (1fr, auto), align: (left + horizon, right + horizon), stack(spacing: 9pt, name(size), lines(size)), coded(size, width: size.code * 0.95, pad: pad)))
  })
})

// A thick round border, like a real card's edge.
#let edge(size, body) = {
  let gap = if is-small(size) { 0.0625in } else { 0.125in }
  place(top + left, dx: gap, dy: gap, rect(width: size.w - 2 * gap, height: size.h - 2 * gap, stroke: 2.5pt, radius: 0.125in))
  body
}
#let plain-front(size) = edge(size, if is-tall(size) {
  align(center + horizon, stack(spacing: if is-small(size) { 7pt } else { 11pt }, name(size), lines(size, at: center), coded(size)))
} else {
  align(center + horizon, grid(columns: 2, column-gutter: if is-small(size) { 0.1in } else { 0.22in }, align: horizon,
    stack(spacing: 9pt, name(size), lines(size)), coded(size)))
})

// ---- Backs ----

// Cut a square off a golden rectangle and a smaller golden rectangle is left, again and again. The squares come off the left,
// the top, the right and the bottom, in turn. Standing up, it is the same drawing turned over its corner.
#let squares(width, height, count) = {
  let tall = width < height
  let (x, y, w, h) = (0in, 0in, calc.max(width, height), calc.min(width, height))
  let all = ()
  for turn in range(count) {
    let side = calc.rem(turn, 4)
    let s = calc.min(w, h)
    let sx = if side == 2 { x + w - s } else { x }
    let sy = if side == 3 { y + h - s } else { y }
    all.push((x: if tall { sy } else { sx }, y: if tall { sx } else { sy }, s: s, side: side, tall: tall))
    if side == 0 { x += s; w -= s } else if side == 1 { y += s; h -= s } else if side == 2 { w -= s } else { h -= s }
  }
  all
}
// The biggest golden rectangle inside the safe edge, and its short side.
#let golden-box(size, draw) = {
  let (free-w, free-h) = (size.w - 2 * inset(size), size.h - 2 * inset(size))
  let short = calc.min(free-w, free-h, calc.max(free-w, free-h) / golden)
  let (w, h) = if is-tall(size) { (short, short * golden) } else { (short * golden, short) }
  place(center + horizon, box(width: w, height: h, align(top + left, draw(w, h, short))))
}
#let face(width, file: "card-clawd-face.svg") = pic(file, width: width, caption: none)

// A quarter circle in each square makes the spiral. mark(short) goes in the big square, inside the curve.
#let spiral-back(color, mark) = size => golden-box(size, (w, h, short) => {
  let k = 0.5523 // how far a curve's handles reach to make a quarter circle
  for one in squares(w, h, 9) {
    let corner(i) = {
      let (a, b) = ((0, 1), (0, 0), (1, 0), (1, 1)).at(calc.rem(i, 4))
      let (a, b) = if one.tall { (b, a) } else { (a, b) }
      (one.x + one.s * a, one.y + one.s * b)
    }
    let (from, bend, to) = (corner(one.side), corner(one.side + 1), corner(one.side + 2))
    let toward(a, b) = (a.at(0) + (b.at(0) - a.at(0)) * k, a.at(1) + (b.at(1) - a.at(1)) * k)
    place(top + left, dx: one.x, dy: one.y, rect(width: one.s, height: one.s, stroke: (paint: color, thickness: 0.35pt)))
    place(top + left, curve(stroke: (paint: color, thickness: 1.5pt),
      curve.move(from), curve.cubic(toward(from, bend), toward(to, bend), to)))
  }
  place(top + left, dx: short * 0.12, dy: short * 0.12, box(width: short * 0.88, height: short * 0.88, align(center + horizon, mark(short))))
})
#let letters(size, color) = text(size: size, weight: 800, fill: color, top-edge: "cap-height", bottom-edge: "baseline", initials)

#let letters-back(ink, accent) = size => {
  let short = calc.min(size.w, size.h)
  align(center + horizon, stack(spacing: short * 0.09, letters(short * 0.42, ink), rule(short / golden, accent)))
}

// A sunflower. Every seed turns 137.5 degrees from the last one, the golden angle, so no two line up. Clawd is in the middle.
#let sunflower-back(size) = {
  let reach = (calc.min(size.w, size.h) - 2 * inset(size)) / 2
  let (from, count) = (13, 144)
  for i in range(from, count) {
    let r = reach * 0.97 * calc.sqrt(i / count)
    let dot = reach * 0.044 * (0.55 + 0.75 * i / count)
    let turn = 2.39996 * i // the golden angle, in radians
    place(top + left, dx: size.w / 2 + r * calc.cos(turn) - dot, dy: size.h / 2 + r * calc.sin(turn) - dot, circle(radius: dot, fill: swatch("gold")))
  }
  place(center + horizon, face(reach * 0.44))
}

// Every hop is 1.618 times the last one. Clawd is at the top of the biggest.
#let hop-back(size) = {
  let (w, h) = (size.w - 2 * inset(size), size.h - 2 * inset(size))
  let clawd = calc.min(w * 0.42, h * 0.46)
  let hops = range(5).map(i => calc.pow(golden, i - 4))
  let ground = inset(size) + h * 0.9
  // The last hop is only half drawn: he is still in the air.
  let unit = (w - clawd / 2) / (hops.slice(0, 4).sum() + 0.5)
  let peak = h * 0.9 - clawd * 0.68
  let x = inset(size)
  place(top + left, dx: inset(size), dy: ground, line(length: w, stroke: (paint: swatch("paper"), thickness: 0.75pt)))
  for (i, hop) in hops.enumerate() {
    let (long, high) = (unit * hop, peak * hop)
    let dash = (paint: swatch("gold"), thickness: 2pt, dash: (0pt, 4pt), cap: "round")
    let half = long / 2
    place(top + left, curve(stroke: dash, curve.move((x, ground)),
      curve.quad((x + half / 2, ground - high), (x + half, ground - high)),
      ..if i < 4 { (curve.quad((x + half * 1.5, ground - high), (x + long, ground)),) }))
    if i == 4 { place(top + left, dx: x + half - clawd / 2, dy: ground - high - clawd * 0.64, pic("card-clawd-hop.svg", width: clawd, caption: none)) }
    x += long
  }
}

// Two eyes, and a smile when mouth names its color.
#let eyes(size, color, mouth: none) = {
  let short = calc.min(size.w, size.h)
  let (all-w, all-h) = (short * 0.64, if mouth == none { short * 0.25 } else { short * 0.52 })
  let eye = rect(width: short * 0.14, height: short * 0.25, fill: color)
  place(center + horizon, box(width: all-w, height: all-h, align(top + left, {
    place(top + left, eye)
    place(top + right, eye)
    if mouth != none {
      place(top + left, dx: short * 0.13, dy: short * 0.34, curve(fill: mouth, curve.move((0pt, 0pt)),
        curve.quad((short * 0.19, short * 0.36), (short * 0.38, 0pt)), curve.close(mode: "straight")))
    }
  })))
}

// The same squares as the spiral, with clawd in every one, smaller and smaller.
#let family-back(size) = golden-box(size, (w, h, short) => {
  let looks = (("ink", "clawd-face-cool.svg"), ("gold", "clawd-face-bliss.svg"), ("green", "clawd-face-love.svg"), ("cream", "clawd-face-wink.svg"),
    ("ink", "clawd-face-proud.svg"), ("gold", none), ("green", none), ("clawd", none))
  for (one, (color, file)) in squares(w, h, 8).zip(looks) {
    let gap = calc.min(1.2pt, one.s * 0.03)
    place(top + left, dx: one.x + gap, dy: one.y + gap, box(width: one.s - 2 * gap, height: one.s - 2 * gap, fill: swatch(color), radius: one.s * 0.04,
      if file != none { align(center + horizon, move(dy: -one.s * 0.07, face(one.s * 0.78, file: file))) }))
  }
})
// The first squares of the family, in a row.
#let family-band(width) = {
  let steps = (1, 1, 2, 3, 5)
  let unit = 0.17in / 5
  stack(dir: ltr, spacing: 2pt, ..steps.zip(("clawd", "ink", "green", "gold", "clawd")).map(((n, color)) =>
    align(bottom, box(height: 0.17in, align(bottom, rect(width: unit * n, height: unit * n, fill: swatch(color)))))))
}

// Bars as wide as the numbers: 1, 1, 2, 3, 5, 8, 13.
#let numbers = (1, 1, 2, 3, 5, 8, 13)
#let bars-back(size) = safe(size, {
  let (w, h) = (size.w - 2 * inset(size), size.h - 2 * inset(size))
  let long = calc.max(w, h)
  let unit = long / (numbers.sum() + numbers.len() - 1)
  let note = 0.16in
  let at = 0pt
  for n in numbers {
    let digits = text(size: if is-small(size) { 5.5pt } else { 7pt }, weight: 700, str(n))
    if is-tall(size) {
      place(top + left, dx: note, dy: at, rect(width: w - note, height: unit * n, fill: black))
      place(top + left, dy: at, box(width: note, height: unit * n, align(left + horizon, box(height: 0pt, align(horizon, digits)))))
    } else {
      place(top + left, dx: at, rect(width: unit * n, height: h - note, fill: black))
      place(top + left, dx: at - 0.1in, dy: h - note + 4pt, box(width: unit * n + 0.2in, align(center, digits)))
    }
    at += unit * (n + 1)
  }
})
#let bars-band(width) = {
  let unit = width / (numbers.sum() + numbers.len() - 1)
  stack(dir: ltr, spacing: unit, ..numbers.map(n => rect(width: unit * n, height: 0.15in, fill: black)))
}

// ---- The themes ----

// color is the color of the card, none for bare paper. A theme is a front, a back, and a line about it.
#let themes = (
  (name: "Gold spiral", about: [A gold line cuts the front at 1.618. The golden spiral is the back.], color: "black",
    front: split-front(swatch("paper"), swatch("gold")), back: spiral-back(swatch("gold"), short => letters(short * 0.3, swatch("paper")))),
  (name: "Night", about: [A big name, a big CH, and one gold line.], color: "ink",
    front: stacked-front(swatch("paper"), swatch("gold")), back: letters-back(swatch("paper"), swatch("gold"))),
  (name: "Sunflower", about: [Each seed turns 137.5 degrees from the last, the golden angle.], color: "black",
    front: split-front(swatch("paper"), swatch("gold"), divider: seeds-row), back: sunflower-back),
  (name: "Hop", about: [Each hop is 1.618 times the last one.], color: "ink",
    front: middle-front(swatch("paper"), swatch("gold")), back: hop-back),
  (name: "Lights out", about: [Who is there? Clawd is there.], color: "black",
    front: stacked-front(swatch("paper"), swatch("paper")), back: size => eyes(size, swatch("paper"))),
  (name: "Green spiral", about: [All green, with clawd in the big square.], color: "green",
    front: middle-front(swatch("cream"), swatch("cream")), back: spiral-back(swatch("cream"), short => face(short * 0.42))),
  (name: "Family", about: [The squares of the spiral, and a clawd in each.], color: "cream",
    front: band-front(swatch("ink"), family-band), back: family-back),
  (name: "Clawd", about: [The card is his face.], color: "clawd",
    front: split-front(black, black), back: size => eyes(size, black, mouth: swatch("mouth"))),
  (name: "Bars", about: [Seven bars, as wide as 1, 1, 2, 3, 5, 8 and 13.], color: none,
    front: band-front(black, bars-band, pad: 0in), back: bars-back),
  (name: "Plain", about: [A round border and two letters. It needs no color.], color: none,
    front: plain-front, back: size => edge(size, letters-back(black, black)(size))),
)

// ---- A sheet ----

// Links on every page, by section: the one before, the top of this one, the one after, and the Table of Contents.
// The sections are the cover (0), the Table of Contents (1), and Theme n (n + 1). Each one starts with a mark to link to.
#let section(k) = label("section-" + str(k))
#let mark-section(k) = place(top + left)[#metadata(none) #section(k)]
#let nav(k) = {
  let go-to(k, words) = link(section(k), underline(words))
  let all = ()
  if k > 0 { all.push(go-to(k - 1)[Previous]) }
  all.push(go-to(k)[Top])
  if k <= themes.len() { all.push(go-to(k + 1)[Next]) }
  all.push(go-to(1)[Table of Contents])
  all.join([ #sym.dot.c ])
}
#let front-page(n, i) = 3 + 2 * packs.len() * (n - 1) + 2 * i // the page of the fronts of pack i of theme n
#let pack-mark(n, i) = label("theme-" + str(n) + "-pack-" + str(i))

// The cut shows as small dots, with black marks in the margin.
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
#let one-card(size, body) = box(width: size.w, height: size.h, align(top + left, body(size)))

// The labels go up the sides when the sides are wide, else over and under the cards.
#let sheet(here, k, title, size, color, face, entry) = page(margin: 0in)[
  #entry
  #let (all-w, all-h) = (size.w * size.across, size.h * size.down)
  #let (side, over) = ((8.5in - all-w) / 2, (11in - all-h) / 2)
  #let head = [#text(weight: 900, title) #h(0.08in) #by(size) · #size.kind, #ratio(size) · #(size.across * size.down) to a page]
  #let foot = [#text(weight: 700, print-note) #h(0.2in) #nav(k) #h(0.2in) #here]
  #align(center + horizon, box(width: all-w, height: all-h, align(top + left)[
    #if color != none { place(top + left, dx: -bleed, dy: -bleed, rect(width: all-w + 2 * bleed, height: all-h + 2 * bleed, fill: swatch(color))) }
    #grid(columns: (size.w,) * size.across, rows: size.h, ..range(size.across * size.down).map(_ => one-card(size, face)))
    #cuts(size)
  ]))
  #set text(size: 9pt)
  #if side >= 0.9in {
    place(top + left, box(width: side - bleed - 0.1in, height: 100%, align(center + horizon, rotate(-90deg, reflow: true, head))))
    place(top + right, box(width: side - bleed - 0.1in, height: 100%, align(center + horizon, rotate(-90deg, reflow: true, foot))))
  } else {
    place(top, box(width: 100%, height: over - bleed - 0.1in, align(center + horizon, head)))
    place(bottom, box(width: 100%, height: over - bleed - 0.1in, align(center + horizon, foot)))
  }
]

// ---- The pages ----

#show link: set text(fill: black)

#let foot-line(k, here) = place(bottom, dy: 0.35in, box(width: 100%, text(size: 9pt)[#nav(k) #h(1fr) #here]))

#page(margin: (x: 0.7in, y: 0.6in))[
  #mark-section(0)
  #align(center)[
    #text(size: 24pt, weight: 800)[#first #last]

    #text(size: 10pt)[Ten themes. Six packs in each: three sizes, each standing up and lying down.]
  ]
  #v(1fr)
  // A front and a back of each theme, half size.
  #let size = packs.at(4)
  #let shown(look, face) = scale(48%, reflow: true, box(clip: true, fill: if look.color != none { swatch(look.color) }, stroke: if look.color == none { 0.7pt + swatch("dots") }, one-card(size, face)))
  #grid(columns: (1fr, 1fr), column-gutter: 0.25in, row-gutter: 0.24in,
    ..themes.enumerate().map(((at, look)) => (at + 1, look)).map(((n, look)) => block(breakable: false)[
      #set par(justify: false)
      #link(section(n + 1), text(size: 11pt, weight: 800)[#n · #look.name]) \
      #text(size: 7pt, look.about)
      #v(-4pt)
      #stack(dir: ltr, spacing: 0.08in, shown(look, look.front), shown(look, look.back))
    ]))
  #v(1fr)
  #foot-line(0, 1)
]

#page(margin: (x: 0.7in, y: 0.75in))[
  #mark-section(1)
  #set par(justify: false)
  #text(size: 20pt, weight: 800)[Table of Contents]
  #v(0.15in)
  #set text(size: 9pt)
  #table(columns: (1fr,) + (auto,) * 6, align: (left + horizon,) + (center + horizon,) * 6, inset: (x: 5pt, y: 8pt), stroke: (x: none, y: 0.5pt + swatch("dots")),
    table.header([*Theme*], ..packs.map(size => [*#size.label*])),
    ..themes.enumerate().map(((at, look)) => (at + 1, look)).map(((n, look)) => ([*#n · #look.name*],
      ..range(packs.len()).map(i => link(pack-mark(n, i), underline(str(front-page(n, i))))))).flatten())
  The number is the page of the fronts. The backs are on the next page.
  #v(0.2in)
  #table(columns: (auto, auto, auto, auto, auto), align: left, inset: (x: 8pt, y: 6pt), stroke: (x: none, y: 0.5pt + swatch("dots")),
    table.header([*Pack*], [*Size*], [*Card*], [*Ratio*], [*To a page*]),
    ..packs.map(size => (size.label, by(size), size.kind, ratio(size), str(size.across * size.down))).flatten())
  #v(0.2in)
  *#print-note* Two-sided, flip on the long edge.
  #foot-line(1, 2)
]

#for (at, look) in themes.enumerate() {
  let n = at + 1
  for (i, size) in packs.enumerate() {
    // The bookmarks of the PDF read these headings. They do not show on the sheet: the label says the same.
    let entry = [#if i == 0 { mark-section(n + 1) } #place(top + left)[#metadata(none) #pack-mark(n, i)]] + place(hide[
      #if i == 0 { heading(level: 1, "Theme " + str(n) + " · " + look.name) }
      #heading(level: 2, size.label + " · " + by(size))
    ])
    let title = "Theme " + str(n) + " · " + look.name + " · " + size.label
    let here = front-page(n, i)
    sheet(here, n + 1, title + " · Front", size, look.color, look.front, entry)
    sheet(here + 1, n + 1, title + " · Back", size, look.color, look.back, none)
  }
}
