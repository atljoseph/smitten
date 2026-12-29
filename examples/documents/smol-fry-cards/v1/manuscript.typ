// Smol Fry's business cards, from the business-cards template, in color.
// The colors are in manuscript.smit.json, by name. Change one there and every page follows.
// The sizes every card shares, the five themes and the six sizes of card are each one list here.

#let code-size = 0.8in
#let little-code = 0.62in // on Landscape 1, which is too small for the other
#let code-border = 4pt
#let motto-size = 8pt
#let address-size = 7pt
#let label-size = 12pt
#let safe = 0.125in  // words stay this far inside the cut
#let bleed = 0.125in // color runs this far past the cut

// What is under a card. It is bigger than the card on every side, so a cut that is a little off leaves no white edge.
#let under(w, h, color, body) = box(width: w + 2 * bleed, height: h + 2 * bleed, fill: color, clip: true, body)

// A sky with rays from one point: x and y are parts of the card, from its top left.
#let rays(w, h, x, y) = {
  let from = (bleed + w * x, bleed + h * y)
  let far(turn) = (from.at(0) + 12in * calc.cos(turn), from.at(1) + 12in * calc.sin(turn))
  under(w, h, swatch("night"), for i in range(18) {
    place(top + left, polygon(fill: swatch("rays"), from, far((i * 4 - 1) * calc.pi / 36), far((i * 4 + 1) * calc.pi / 36)))
  })
}

#let filled(file, w, h) = pic(file, width: w, height: h, fit: "cover", caption: none)

// One picture that is the whole ground of a card, past the cut too.
#let whole(file, w, h) = under(w, h, none, filled(file, w + 2 * bleed, h + 2 * bleed))

// Three clawd faces, one on top of another. Every card has its own three.
#let totem(w, i) = {
  let hats = ("clawd-face-moose.svg", "clawd-face-angel.svg", "clawd-face-strong.svg")
  let pairs = (
    ("clawd-face-cool.svg", "clawd-face-love.svg"), ("clawd-face-wink.svg", "clawd-face-bliss.svg"), ("clawd-face-proud.svg", "clawd-face-wink.svg"),
    ("clawd-face-bliss.svg", "clawd-face-proud.svg"), ("clawd-face-cool.svg", "clawd-face-wink.svg"), ("clawd-face-love.svg", "clawd-face-bliss.svg"),
    ("clawd-face-proud.svg", "clawd-face-love.svg"), ("clawd-face-bliss.svg", "clawd-face-cool.svg"), ("clawd-face-wink.svg", "clawd-face-cool.svg"),
    ("clawd-face-love.svg", "clawd-face-wink.svg"), ("clawd-face-proud.svg", "clawd-face-cool.svg"), ("clawd-face-bliss.svg", "clawd-face-love.svg"),
  )
  // The top 30% of a face is room for a hat. Under another face it is not needed.
  stack(spacing: w * -0.27, ..(hats.at(calc.rem(i + calc.quo(i, 3), 3)), ..pairs.at(calc.rem(i, pairs.len()))).map(file => pic(file, width: w, caption: none)))
}

// The one bright star, the shape it has in the books. x and y are its middle.
#let star(x, y) = {
  let points(..all) = all.pos().map(((a, b)) => ((a + 26) * 0.14pt, (b + 34) * 0.14pt))
  place(top + left, dx: x - 26 * 0.14pt, dy: y - 34 * 0.14pt, polygon(fill: swatch("star"),
    ..points((0, -34), (4, -4), (26, 0), (4, 4), (0, 64), (-4, 4), (-26, 0), (-4, -4))))
}

// Less + Better = More in the sky, each word with its picture over it, the way it is in the book. Each picture says where its
// middle and its top are, as parts of w and h: the empty part of that sky. The golden cards take smaller words.
#let sums-words(size, ink: swatch("paper")) = {
  let icon(file) = pic(file, height: size * 1.4, caption: none)
  set text(size: size, weight: "bold", fill: ink)
  grid(columns: 5, column-gutter: 0.35em, row-gutter: 0.3em, align: center + bottom,
    icon("card-icon-less.svg"), none, icon("card-icon-better.svg"), none, icon("card-icon-more.svg"),
    [Less], [+], [Better], [=], [More])
}
#let sums(w, h, at) = place(top + left, dx: w * at.at(0) - 1in, dy: h * at.at(1),
  box(width: 2in, align(center, sums-words(if calc.min(w, h) < 1.6in { 5pt } else { 6.5pt }))))

// A picture of night, w by h, with grass at the bottom. shine is where the bright star is, none when the drawing has it.
// says is where the words go. The small stars keep clear of them.
#let night(w, h, shine: (0.92, 0.17), says: (0.5, 0.05), body) = {
  for (x, y) in ((0.05, 0.05), (0.04, 0.2), (0.12, 0.32), (0.95, 0.27), (0.94, 0.04)) + if w > h { ((0.24, 0.12), (0.75, 0.08), (0.72, 0.24), (0.46, 0.07)) } {
    if calc.abs(x - says.at(0)) > 0.25 or calc.abs(y - says.at(1) - 0.08) > 0.14 {
      place(top + left, dx: w * x, dy: h * y, circle(radius: 0.7pt, fill: swatch("paper")))
    }
  }
  place(bottom, rect(width: w, height: h * 0.15, fill: swatch("grass")))
  body
  if shine != none { star(w * shine.at(0), h * shine.at(1)) }
  sums(w, h, says)
}

// A drawing along the bottom of the night, size of the width, or some drawings side by side on the grass.
#let along(file, says, up: 0, size: 100%, shine: (0.92, 0.17)) = (w, h) => night(w, h, shine: shine, says: says,
  place(bottom + center, dy: -h * up, pic(file, width: w * (size / 100%), caption: none)))
#let side-by-side(says, ..files) = (w, h) => night(w, h, says: says, place(bottom + center, dy: -h * 0.05,
  grid(columns: files.pos().len(), column-gutter: 0.15in, align: bottom, ..files.pos().map(((file, tall)) => pic(file, height: h * tall, caption: none)))))

// Each place for the words is the middle of the most empty sky in that picture, measured, and the bright star is far from it.
// The small wide cards are 18 to a page, so they start over after ten.
#let scenes = (
  along("clawd-starts-fresh.svg", (0.56, 0.20), up: 0.04, size: 96%, shine: (0.08, 0.17)),
  along("card-clawd-bench.svg", (0.25, 0.18), up: 0.03, size: 92%, shine: (0.6, 0.16)),
  side-by-side((0.24, 0.15), ("goat-eat-clue.svg", 0.64),),
  along("clawd-wanders.svg", (0.74, 0.15), shine: none),
  along("card-paper-tower.svg", (0.23, 0.15), up: 0.03, size: 82%),
  along("card-goat-hill.svg", (0.21, 0.11)),
  along("card-bench-goat.svg", (0.51, 0.17), up: 0.03, size: 92%, shine: (0.08, 0.17)),
  along("small-door-star.svg", (0.73, 0.15), shine: none),
  along("card-goat-chase.svg", (0.26, 0.19), up: 0.03, size: 92%),
  side-by-side((0.29, 0.25), ("clawd-face-love.svg", 0.46), ("goat-eat-tie.svg", 0.62)),
)

// The goat on top of a tall rock. The drawing is the whole picture.
#let mountain(w, h) = {
  filled("card-mountain-goat.svg", w, h)
  sums(w, h, (0.6, 0.06))
}

// A picture in a frame of stone.
#let framed(w, h, body) = {
  let frame = 0.17in
  place(center + horizon, box(width: w - 2 * frame, height: h - 2 * frame, radius: 8pt, fill: swatch("night"), clip: true, body(w - 2 * frame, h - 2 * frame)))
}

// Three sizes of card, each standing up and lying down: a golden card (1.618 to 1), a bank card (ISO/IEC 7810 ID-1), and the
// card most people use in the US and Canada. Then width, height, how many across, how many down.
#let sizes = (
  ("Portrait 1", "golden card", 1.625in, 2.629in, 4, 4),
  ("Portrait 2", "bank card", 2.125in, 3.375in, 3, 3),
  ("Portrait 3", "US card", 2in, 3.5in, 3, 3),
  ("Landscape 1", "golden card", 2.629in, 1.625in, 3, 6),
  ("Landscape 2", "bank card", 3.375in, 2.125in, 2, 4),
  ("Landscape 3", "US card", 3.5in, 2in, 2, 5),
)

// The two golden cards are the small ones.
#let is-small(w, h) = calc.min(w, h) < 2in
#let code(size: code-size) = box(width: size + 2 * code-border, fill: swatch("paper"), inset: code-border, radius: 4pt,
  qr("https://github.com/atljoseph/smitten", size: size, margin: 0, caption: none, alt: "QR code that opens the smitten page on GitHub"))
#let code-for(w, h) = code(size: if w > h and is-small(w, h) { little-code } else { code-size })
#let motto-words = strong[fry have help now.]
#let motto = text(size: motto-size, motto-words)
#let address(size: address-size) = text(size: size, weight: "bold")[github.com/atljoseph/smitten]
#let address-for(w, h) = address(size: if w > h and is-small(w, h) { 6pt } else { address-size })

#let name(size) = block(text(size: size, weight: "black")[
  #set par(leading: 0.28em)
  SMOL \
  FRY
])

#let front(body) = box(width: 100%, height: 100%, inset: safe, align(center + horizon, body))

// The front of Theme 2: a face, a big name and the code.
#let big-name(w, h, face) = {
  let small = is-small(w, h)
  front(if w < h {
    stack(spacing: if small { 5pt } else { 8pt },
      face(if small { 0.5in } else { 0.85in }), name(if small { 20pt } else { 32pt }), motto, code-for(w, h), address-for(w, h))
  } else {
    let picture = if small { 0.62in } else { 0.95in }
    stack(spacing: if small { 5pt } else { 7pt },
      grid(columns: (picture, if small { 0.86in } else { 1.1in }, auto), column-gutter: if small { 0.05in } else { 0.07in }, align: center + horizon,
        face(picture),
        stack(spacing: if small { 5pt } else { 7pt }, name(if small { 19pt } else { 27pt }), if small { text(size: 6.5pt, motto-words) } else { motto }),
        code-for(w, h)),
      address-for(w, h))
  })
}

#let inches(length) = str(calc.round(length / 1in, digits: 3))
#let by(w, h) = inches(w) + " by " + inches(h) + " in"
#let ratio(w, h) = str(calc.round(calc.max(w, h) / calc.min(w, h), digits: 3)) + " to 1"

// The front of Theme 1: the words in the night sky. Under them Fry stands on the grass, and so does the goat.
#let in-sky(w, h) = {
  let small = is-small(w, h)
  let title(width) = pic("card-smol-fry-title-light.svg", width: width, caption: none, alt: "SMOL FRY")
  let friends(width) = pic("card-fry-goat.svg", width: width, caption: none)
  set text(fill: swatch("paper"))
  if w < h {
    place(top + center, dy: h * 0.075, stack(spacing: if small { 6pt } else { 10pt },
      title(if small { 1.12in } else { 1.45in }), motto, code-for(w, h), address-for(w, h)))
    place(bottom + center, dy: -h * 0.06, friends(w * 0.8))
  } else {
    let (left-w, right-w) = if small { (1.24in, 0.76in) } else { (1.66in, 0.94in) }
    let edge = (w - left-w - right-w) / 3
    place(top + left, dx: edge, dy: h * 0.13, box(width: left-w, align(center, stack(spacing: if small { 5.5pt } else { 8pt },
      title(if small { 1.12in } else { 1.5in }), if small { text(size: 7pt, motto-words) } else { motto }, address-for(w, h)))))
    place(bottom + left, dx: edge, dy: -h * 0.09, box(width: left-w, align(center, friends(left-w))))
    place(top + right, dx: -edge, box(width: right-w, height: h * 0.96, align(center + horizon, code-for(w, h))))
  }
}

// Its ground, past the cut too: the sky, the grass, the small stars in the empty places, and the bright one.
#let sky(w, h) = under(w, h, swatch("night"), {
  place(bottom, rect(width: 100%, height: h * 0.17 + bleed, fill: swatch("grass")))
  let at(x, y, body) = place(top + left, dx: bleed + w * x, dy: bleed + h * y, body)
  for (x, y) in if w < h { ((0.09, 0.17), (0.93, 0.3), (0.07, 0.45), (0.94, 0.56), (0.06, 0.66)) } else { ((0.04, 0.32), (0.3, 0.06), (0.62, 0.08), (0.965, 0.42), (0.03, 0.64)) } {
    at(x, y, circle(radius: 0.7pt, fill: swatch("paper")))
  }
  let (x, y) = if w < h { (0.9, 0.055) } else { (0.92, 0.13) }
  star(bleed + w * x, bleed + h * y)
})

// The front of Theme 3: words on a label, in the part of the card that is left between top and bottom.
#let words(w, h, title, top, bottom) = {
  let small = is-small(w, h)
  pad(top: h * top, bottom: h * bottom, align(center + horizon, if w < h {
    stack(spacing: if small { 6pt } else { 10pt }, title, motto, code-for(w, h), address-for(w, h))
  } else {
    grid(columns: (if small { 1.15in } else { 1.5in }, auto), column-gutter: if small { 0.08in } else { 0.18in }, align: center + horizon,
      stack(spacing: if small { 7pt } else { 9pt }, title, if small { text(size: 7pt, motto-words) } else { motto }, address-for(w, h)), code-for(w, h))
  }))
}

#let on-box(w, h) = words(w, h,
  text(size: if is-small(w, h) { 15pt } else { 20pt }, weight: "black")[SMOL FRY],
  if w < h { 0.325 } else { 0.35 }, if w < h { 0.05 } else { 0.07 })

// Themes 4 and 5 are cut to a shape: the drawing has a white edge and a thin gray line to cut on. It leaves an eighth of an inch of
// clear film inside a bank card, so the film holds. The front and the back have the same outline, turned over.
#let shaped(file, w, h, ..words) = box(width: w, height: h, {
  place(top + left, pic(file, width: w, height: h, caption: none))
  for (x, y, body) in words.pos() { place(top + left, dx: x - 1in, dy: y, box(width: 2in, align(center, body))) }
})
#let on-paper(body) = text(fill: swatch("paper"), body)
#let cut-fry-front(w, h) = shaped("card-cut-fry-front.svg", w, h,
  // The name is as wide as the address, so the two edges line up.
  (w / 2, 1.5in, pic("card-smol-fry-title-light.svg", width: 1.22in, caption: none, alt: "SMOL FRY")),
  (w / 2, 1.8in, on-paper(motto)), (w / 2, 1.97in, code(size: 0.7in)), (w / 2, 2.835in, on-paper(address(size: 6.5pt))))
#let cut-fry-back(w, h) = shaped("card-cut-fry-back.svg", w, h, (w / 2, 1.5in, sums-words(7pt)))
#let cut-clawd-front(w, h) = shaped("card-cut-clawd-front.svg", w, h,
  (w / 2, 1.03in, text(size: 21pt, weight: "black")[SMOL FRY]), (w / 2, 1.31in, motto))
// The words are one block, as wide on every line and as tall as the code beside it.
#let cut-clawd-back(w, h) = {
  let side = 0.8in + 2 * code-border
  let line(size, weight, body) = text(size: size, weight: weight, top-edge: "cap-height", bottom-edge: "baseline", body)
  shaped("card-cut-clawd-back.svg", w, h)
  place(top + left, dx: 0.655in, dy: 0.86in - side / 2, box(width: 1.07in, height: side, align(center, {
    line(16pt, "black")[SMOL FRY]
    v(1fr)
    line(9pt, "bold")[fry have help now.]
    v(1fr)
    line(5.6pt, "bold")[github.com/atljoseph/smitten]
    v(1fr)
    // On its own scrap of paper: the heart does not show on orange.
    box(width: 100%, fill: swatch("paper"), inset: (y: 4pt), radius: 2pt, sums-words(6.5pt, ink: black))
  })))
  place(top + left, dx: 1.81in, dy: 0.86in - side / 2, code())
}

// Each one has what its cover sheet says, then what is under the front, the front, what is under the back, and the back of card i.
#let themes = (
  (
    about: [Night, with the name in the sky. Fry holds out a page, and the goat eats one. Tall backs are three of clawd's moods, stacked up like a totem pole, and on some a mountain goat, with a long ladder that has broken rungs. Wide backs are ten small stories at night, with one bright star in each. Every back says Less + Better = More in the sky.],
    front-ground: sky,
    front: in-sky,
    ground: (w, h) => under(w, h, swatch("stone"), none),
    back: (w, h, i) => framed(w, h, if w < h {
      // The goat on its mountain is the last card of each row, on the golden card and the US card.
      if (w < 2in and calc.rem(i, 4) == 3) or (w == 2in and calc.rem(i, 3) == 2) { mountain } else {
        (a, b) => night(a, b, shine: (0.89, 0.24), place(bottom + center, dy: -0.1in, totem((b - 0.5in) / 2.46, i)))
      }
    } else { scenes.at(calc.rem(i, scenes.len())) }),
  ),
  (
    about: [Bright orange, with a big name and Fry's face in the moon. On the back Fry and clawd do it together: Fry lifts clawd up on the tall cards, and they high five on the wide ones while the goat eats a business card.],
    front-ground: (w, h) => under(w, h, swatch("clawd"), none),
    front: (w, h) => big-name(w, h, tall => pic("card-fry-face.svg", height: tall, caption: none)),
    ground: (w, h) => if w < h { rays(w, h, 0.5, 0.33) } else { rays(w, h, 0.51, 0.31) },
    back: (w, h, i) => filled(if w < h { "card-fry-lifts-clawd.svg" } else { "card-high-five.svg" }, w, h),
  ),
  (
    about: [The card is a box of fries, and the words are the label. On the back Fry and clawd stand beside the whole box: at night on the tall cards, in the sun on the wide ones. In the sun the goat helps itself.],
    front-ground: (w, h) => under(w, h, swatch(if w < h { "night" } else { "teal" }), filled(if w < h { "card-carton-tall.svg" } else { "card-carton-wide.svg" }, w + 2 * bleed, h + 2 * bleed)),
    front: on-box,
    ground: (w, h) => under(w, h, swatch(if w < h { "night" } else { "teal" }), none),
    back: (w, h, i) => if w < h { box(width: w, height: h, { filled("card-fry-box-tall.svg", w, h); star(w * 0.84, h * 0.1) }) } else { filled("card-fry-box-wide.svg", w, h) },
  ),
  (
    about: [Fry himself, cut out of paper. The words are on his beard. On his back the goat eats a page. Cut the paper to its shape, laminate it, then trim the clear film to the size of a bank card. The film keeps it stiff, and it fits in a wallet.],
    shape: ("Cut-out", "bank card", 2.125in, 3.375in, 3, 3),
    front: cut-fry-front, back: cut-fry-back,
  ),
  (
    about: [Clawd, cut out of paper. His face is the front, and the code is on his back. Cut, laminate and trim it the same way.],
    shape: ("Cut-out", "bank card", 3.375in, 2.125in, 2, 4),
    front: cut-clawd-front, back: cut-clawd-back,
  ),
)


// A cut mark in the margin. None of it is on a card.
#let mark-size = 0.08in
#let gap = h(0.3in)
#let small-gap = h(0.15in)
#let mark(x, y, angle) = place(top + left, dx: x, dy: y, line(length: mark-size, angle: angle, stroke: 0.5pt))

// The cut line on the color: very small dots with no ink, so the paper shows.
#let dots(x, y, length, angle) = place(top + left, dx: x, dy: y,
  line(length: length, angle: angle, stroke: (paint: swatch("paper"), thickness: 0.5pt, dash: (0.5pt, 2pt))))

#let label-text(body) = text(size: label-size, weight: "bold", body)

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
  text(size: 10pt, weight: "bold", all.join([ #sym.dot.c ]))
}
#show link: set text(fill: black)

// Themes 1 to 3 have a two-page cover sheet and six packs. A cut-out has a cover sheet and one pack.
#let long(look) = if "shape" in look { 4 } else { 2 + 2 * sizes.len() }
#let start(n) = 3 + themes.slice(0, n - 1).map(long).sum(default: 0) // the first page of theme n

// facts is the size in words. The tall cards fill the page from top to bottom, so their labels go up the sides.
// A sheet of shapes has no ground, and no lines but the ones round the shapes.
#let sheet(here, k, title, facts, w, h, across, down, ground, face, entry, shapes: false) = page(margin: 0in, header: none, footer: none)[
  #entry
  #let all-w = w * across
  #let all-h = h * down
  #let out = bleed + 0.02in + mark-size
  #let print-note = if shapes [Cut on the gray lines. Print at 100%, not fit to page.] else [Print at 100%, not fit to page.]
  #align(center + horizon, box(width: all-w, height: all-h, align(top + left)[
    #if not shapes { for row in range(down) {
      for column in range(across) {
        // Only an outside edge runs past the cut. An inside edge would run onto the next card.
        let west = if column == 0 { bleed } else { 0pt }
        let east = if column == across - 1 { bleed } else { 0pt }
        let above = if row == 0 { bleed } else { 0pt }
        let below = if row == down - 1 { bleed } else { 0pt }
        place(top + left, dx: w * column - west, dy: h * row - above,
          box(width: w + west + east, height: h + above + below, clip: true,
            place(top + left, dx: west - bleed, dy: above - bleed, ground)))
      }
    } }
    #grid(columns: (w,) * across, rows: h, ..range(across * down).map(i => box(width: w, height: h, clip: true, face(i))))
    #if not shapes { for i in range(across + 1) {
      mark(w * i, -out, 90deg)
      mark(w * i, all-h + bleed + 0.02in, 90deg)
      dots(w * i, -bleed, all-h + 2 * bleed, 90deg)
    }
    for i in range(down + 1) {
      mark(-out, h * i, 0deg)
      mark(all-w + bleed + 0.02in, h * i, 0deg)
      dots(-bleed, h * i, all-w + 2 * bleed, 0deg)
    } }
    #if w < h {
      place(horizon + left, dx: -out - 0.3in, rotate(-90deg, reflow: true, label-text[#title #gap #facts]))
      place(horizon + right, dx: out + 0.3in, rotate(-90deg, reflow: true, [#label-text(print-note) #gap #nav(k) #gap #label-text[#here]]))
    } else {
      // Clear of the marks when there is room. The US card has less, so its words go between two marks.
      let y = if across > 2 or all-h < 9in { out + 0.05in } else { bleed + 0.04in }
      let middle = across == 2 and not shapes // a mark in the middle, which the links must miss
      place(top + left, dx: 0.06in, dy: -y - 0.13in, label-text(title))
      place(top + right, dx: -0.06in, dy: -y - 0.13in, label-text(facts))
      place(bottom + left, dx: 0.06in, dy: y + 0.13in, if middle { label-text(print-note) } else [#label-text(print-note) #small-gap #nav(k)])
      if middle { place(bottom + left, dx: w + 0.08in, dy: y + 0.13in, nav(k)) } // past the middle mark
      place(bottom + right, dx: -0.06in, dy: y + 0.13in, label-text[#here])
    }
  ]))
]

// The cover sheet.
#page(margin: 0pt, header: none, footer: none, fill: swatch("clawd"), mark-section(0) + place(bottom + center, dy: -0.4in, nav(0)) + align(center, stack(
  v(0.9in),
  text(size: 104pt, weight: "black")[SMOL FRY],
  v(0.35in),
  text(size: 26pt, weight: "bold")[business cards],
  v(0.45in),
  box(width: 100%, height: 5.9in, clip: true)[
    #place(top + left, dx: -bleed, dy: -bleed, rays(8.5in, 5.9in, 0.51, 0.31))
    #pic("card-high-five.svg", width: 8.5in, height: 5.9in, fit: "cover", caption: none)
  ],
  v(0.35in),
  grid(columns: (auto, auto), column-gutter: 0.3in, align: left + horizon, code(), stack(spacing: 10pt,
    text(size: 15pt, weight: "bold")[Cover sheet. No cut this one.],
    label-text[github.com/atljoseph/smitten],
  )),
)))

#page(margin: 1in, header: none, footer: none)[
  #mark-section(1)
  #text(size: 14pt)[
    #outline(title: [Table of Contents], depth: 2)

    #v(1em)
    Print at 100%, not fit to page. \
    Two-sided, flip on the long edge.

    To laminate a golden card, trim the film to the size of a bank card. The clear edge is a quarter inch or more.
  ]
  #place(bottom, dy: 0.4in, box(width: 100%)[#nav(1) #h(1fr) #label-text[2]])
]

#let note(k, here) = [#label-text[Cover sheet. No cut this one.] #h(1fr) #nav(k) #h(1fr) #label-text[#here]]

// One card, the way it looks once it is cut.
#let card(w, h, ground, face) = box(width: w, height: h, clip: true, {
  place(top + left, dx: -bleed, dy: -bleed, ground)
  place(top + left, box(width: w, height: h, face))
})

// The two sides of a cover sheet: what the theme is, with a wide card, then its tall cards. All of them are bigger than they print.
#let intro(n, look, entry) = {
  let both(size, ..backs) = {
    let (_, _, w, h, ..rest) = size
    (card(w, h, (look.front-ground)(w, h), (look.front)(w, h)), ..backs.pos().map(i => card(w, h, (look.ground)(w, h), (look.back)(w, h, i))))
  }
  let big(times, columns, cards) = align(center, grid(columns: columns, gutter: 0.2in, ..cards.map(one => scale(times * 100%, reflow: true, one))))
  page(margin: 0.75in, header: none, footer: none)[
    #entry
    #text(size: 48pt, weight: "black")[Theme #n]

    #text(size: 14pt, look.about)
    #v(1fr)
    #big(1.45, 1, both(sizes.at(4), 0))
    #v(1fr)
    #note(n + 1, start(n))
  ]
  page(margin: 0.75in, header: none, footer: none)[
    #v(1fr)
    // Theme 1 has more than one tall back. The third is the mountain.
    #if n == 1 { big(1.22, 2, both(sizes.at(2), 0, 1, 2)) } else { big(1.7, 2, both(sizes.at(2), 0)) }
    #v(1fr)
    #note(n + 1, start(n) + 1)
  ]
}

// The cover sheet of a shape: both sides, then how to make it, with the film round it.
#let shape-intro(n, look, entry) = {
  let (_, _, w, h, ..rest) = look.shape
  let (times, across) = if w < h { (1.6, 2) } else { (1.75, 1) }
  page(margin: 0.75in, header: none, footer: none)[
    #entry
    #text(size: 48pt, weight: "black")[Theme #n]

    #text(size: 14pt, look.about)
    #v(1fr)
    #align(center, grid(columns: across, gutter: 0.1in, ..((look.front)(w, h), (look.back)(w, h)).map(one => scale(times * 100%, reflow: true, one))))
    #v(1fr)
    #note(n + 1, start(n))
  ]
  page(margin: 0.75in, header: none, footer: none)[
    #text(size: 28pt, weight: "black")[How to make it]

    #text(size: 14pt)[
      + Print two-sided, at 100%.
      + Cut the paper on the gray line.
      + Laminate the shapes. Leave half an inch between them.
      + Lay a bank card on the film, with the shape in the middle. Draw round the card, and cut the film there.
    ]
    #v(1fr)
    #align(center, scale(if w < h { 170% } else { 200% }, reflow: true,
      box(width: w, height: h, radius: 0.125in, fill: swatch("film"), stroke: (thickness: 0.7pt, dash: "dashed"), (look.front)(w, h))))
    #v(1fr)
    #align(center, text(size: 14pt)[The dashed line is the film, #by(w, h).])
    #v(1fr)
    #note(n + 1, start(n) + 1)
  ]
}

#for (at, look) in themes.enumerate() {
  let n = at + 1
  // The Table of Contents reads these headings. They do not show: the big print on the sheet says the same.
  let entry = place(hide(heading(level: 1, "Theme " + str(n)))) + mark-section(n + 1)
  let shapes = "shape" in look
  if shapes { shape-intro(n, look, entry) } else { intro(n, look, entry) }
  for (i, (name, kind, w, h, across, down)) in (if shapes { (look.shape,) } else { sizes }).enumerate() {
    let here = start(n) + 2 + 2 * i
    let title = "Theme " + str(n) + ", " + name
    let facts = by(w, h) + ", " + kind + ", " + ratio(w, h)
    let entry = place(hide(heading(level: 2, name + ", " + kind + ", " + by(w, h) + ", " + ratio(w, h) + ", " + str(across * down) + " cards")))
    if shapes {
      sheet(here, n + 1, title + " front", facts, w, h, across, down, none, _ => (look.front)(w, h), entry, shapes: true)
      sheet(here + 1, n + 1, title + " back", facts, w, h, across, down, none, _ => (look.back)(w, h), none, shapes: true)
    } else {
      sheet(here, n + 1, title + " front", facts, w, h, across, down, (look.front-ground)(w, h), _ => (look.front)(w, h), entry)
      sheet(here + 1, n + 1, title + " back", facts, w, h, across, down, (look.ground)(w, h), i => (look.back)(w, h, i), none)
    }
  }
}
