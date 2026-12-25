// The booklet theme: US letter sheets, landscape, printed on both sides, stacked and folded in half,
// make a booklet of 5.5in x 8.5in pages. The author writes in reading order, in parts separated by
// #pagebreak() in manuscript.typ: the first part is the front cover, the last is the back cover, and
// what is between is the inside, in one part or many. Print two-sided, flip on the short edge, keep the
// sheets in the order they come out, and fold the stack with page 1 on the outside.
//
// This theme puts the pages where the folds need them. With N pages, sheet 1 is N | 1 on its front and
// 2 | N-1 on its back, sheet 2 is N-2 | 3 and 4 | N-3, and so on to the middle. N must be a multiple of
// 4, so up to 3 blank pages go in just before the back cover.
//
// Text inside that is longer than a page runs on to the next one: this theme measures it and breaks
// between paragraphs, list items or words. #pagebreak() starts a new page. What cannot be broken (a
// table, a picture, one list item) moves to the next page whole, and is an error when it is taller
// than a page. A cover that does not fit on its page is an error too, never clipped text.
//
// Not done here: a table of contents (#outline would list the headings in the order they are printed on
// the sheets), and footnotes (they would land at the foot of the sheet, not of the page).
//
// The theme has no header or footer; the inside pages carry their number. It takes no color except
// colors.accent for the bar at the top of the front cover. Headings and body text stay the text color
// and color never carries meaning alone. The theme has a style.css but no reference.docx or
// reference.pptx, so it exports to html as well as pdf, png and svg, but not to docx or pptx.

#let page-inset = (x: 0.6in, top: 0.65in, bottom: 0.8in)
#let text-width = 5.5in - 2 * page-inset.x
#let text-height = 8.5in - page-inset.top - page-inset.bottom

#let sequence = [a *b*].func()
#let styled = [#set text(size: 1em); a].func()

// The elements of c in order, each as (body, rules). An include is a sequence inside a sequence, so
// sequences are opened up. A set or show rule wraps all that follows it, so it is opened too; rules lists
// the ones around the element, outermost first, each with an id, as Typst cannot tell if two are the same.
#let flatten(c, path: "", rules: ()) = if c.func() == sequence {
  c.children.enumerate().map(((i, x)) => flatten(x, path: path + "." + str(i), rules: rules)).flatten()
} else if c.func() == styled {
  flatten(c.child, path: path + "s", rules: rules + ((id: path, styles: c.styles),))
} else { ((body: c, rules: rules),) }

// The elements as one content. Neighbors under the same rule share it, so a list keeps its numbers and
// bullets in the font and size of its text.
#let joined(elements, depth: 0) = {
  let out = ()
  let i = 0
  while i < elements.len() {
    let c = elements.at(i)
    if c.rules.len() == depth {
      out.push(c.body)
      i += 1
      continue
    }
    let rule = c.rules.at(depth)
    let end = i + 1
    while end < elements.len() and elements.at(end).rules.len() > depth and elements.at(end).rules.at(depth).id == rule.id { end += 1 }
    out.push(styled(joined(elements.slice(i, end), depth: depth + 1), rule.styles))
    i = end
  }
  if out.len() == 0 { [] } else { out.join() }
}

#let is-space(c) = repr(c.body.func()) == "space"
#let is-blank(c) = is-space(c) or c.body.func() == parbreak

// The body cut at each #pagebreak(), in reading order.
#let split-parts(body) = {
  let parts = ((),)
  for c in flatten(body) {
    if c.body.func() == pagebreak { parts.push(()) } else { parts.last().push(c) }
  }
  if parts.len() < 3 {
    panic("smitten: the booklet theme wants a front cover, at least one inside part and a back cover, separated by #pagebreak(); found " + str(parts.len()))
  }
  if parts.first().all(is-blank) { panic("smitten: the booklet's front cover is empty") }
  parts
}

// The elements with every run of text cut into words, and every automatic number of a list written out,
// so a list that runs on to a new page goes on counting.
#let pieces(part) = {
  let out = ()
  let number = 0
  for c in part {
    let e = c.body
    if e.func() == text and e.has("text") and e.text.contains(" ") {
      for (i, word) in e.text.split(" ").enumerate() {
        if i > 0 { out.push((..c, body: [ ])) }
        if word != "" { out.push((..c, body: text(word))) }
      }
    } else if e.func() == enum.item {
      let given = e.at("number", default: auto)
      number = if type(given) == int { given } else { number + 1 }
      out.push((..c, body: enum.item(number, e.body)))
      continue
    } else { out.push(c) }
    if not is-blank(c) { number = 0 }
  }
  out
}

// The places a page may end, as indexes into the pieces: after a space or a paragraph, and around a
// block. Never inside a pair of double quotes, whose closing mark would turn into an opening one.
#let stops(ps) = {
  let blocks = (heading, block, v, list.item, enum.item, terms.item)
  let out = ()
  let open = false
  for (i, c) in ps.enumerate() {
    let e = c.body
    if e.func() == smartquote and e.at("double", default: true) { open = not open }
    if e.func() == parbreak or e.func() in blocks { open = false }
    let next = if i + 1 < ps.len() { ps.at(i + 1).body.func() }
    if next == none or (not open and (is-blank(c) or e.func() in blocks or next in blocks)) { out.push(i + 1) }
  }
  out
}

// One inside part as pages: each takes as much as fits. Needs a context, because it measures.
#let paginate(part, first-page) = {
  let ps = pieces(part)
  let ends = stops(ps)
  let pages = ()
  let start = 0
  let fits(a, b) = measure(width: text-width, joined(ps.slice(a, b))).height <= text-height
  while true {
    while start < ps.len() and is-blank(ps.at(start)) { start += 1 }
    if start >= ps.len() { break }
    let ahead = ends.filter(e => e > start)
    // Double the reach until it is too much, then halve the gap: ahead.at(low - 1) fits, ahead.at(high - 1) does not.
    let low = 0
    let high = 1
    while high <= ahead.len() and fits(start, ahead.at(high - 1)) { (low, high) = (high, high * 2) }
    high = calc.min(high, ahead.len() + 1)
    while high - low > 1 {
      let mid = calc.quo(low + high, 2)
      if fits(start, ahead.at(mid - 1)) { low = mid } else { high = mid }
    }
    if low == 0 {
      panic("smitten: the booklet's page " + str(first-page + pages.len()) + " starts with something taller than a page, which cannot be broken; make it smaller or split it")
    }
    let end = ahead.at(low - 1)
    // A heading stays with the text under it.
    if end < ps.len() {
      let e = end
      while e > start and (is-blank(ps.at(e - 1)) or ps.at(e - 1).body.func() == heading) { e -= 1 }
      if e > start and ps.slice(e, end).any(c => c.body.func() == heading) { end = e }
    }
    pages.push(joined(ps.slice(start, end)))
    start = end
  }
  if pages.len() == 0 { ([],) } else { pages }
}

#let conf(s, body) = {
  let colors = s.at("colors", default: (:))
  let accent = colors.at("accent", default: none)
  let bar = if accent == none { luma(60) } else { rgb(accent) }

  set document(title: s.at("title", default: ""), author: s.at("authors", default: ()))
  set page(width: 11in, height: 8.5in, margin: 0pt)
  set text(font: ("Libertinus Serif", "DejaVu Sans Mono"), size: 11pt, lang: s.at("lang", default: "en"))
  set par(justify: false, leading: 0.65em, spacing: 0.9em)
  set list(spacing: 0.6em, indent: 0.3em, body-indent: 0.5em)
  set enum(spacing: 0.6em, indent: 0.3em, body-indent: 0.5em)
  set terms(tight: true, spacing: 0.4em, hanging-indent: 1em, separator: [: ])
  set table(stroke: 0.5pt + luma(190), inset: 4pt)
  show heading.where(level: 1): set text(size: 22pt, weight: "bold")
  show heading.where(level: 1): set block(above: 0pt, below: 0.7em)
  show heading.where(level: 2): set text(size: 14pt, weight: "bold")
  show heading.where(level: 2): set block(above: 1.2em, below: 0.6em)
  show heading.where(level: 3): set text(size: 11pt, weight: "bold")
  show heading.where(level: 3): set block(above: 1em, below: 0.5em)

  let parts = split-parts(body)
  context {
    let cover(part, name) = {
      let c = joined(part)
      let h = measure(width: text-width, c).height
      assert(h <= text-height, message: "smitten: the booklet's " + name + " is " + str(calc.round((h - text-height).pt(), digits: 1)) + "pt too tall for its page")
      c
    }
    let pages = (cover(parts.first(), "front cover"),)
    for part in parts.slice(1, -1) { pages += paginate(part, pages.len() + 1) }
    let written = pages.len()
    while calc.rem(pages.len() + 1, 4) != 0 { pages.push([]) }
    pages.push(cover(parts.last(), "back cover"))

    let cell(n) = block(width: 100%, height: 100%, inset: page-inset, breakable: false, {
      if n == 1 { place(top + left, dy: -0.3in, rect(width: 100%, height: 5pt, fill: bar, stroke: none)) }
      if n > 1 and n <= written { place(bottom + center, dy: 0.4in, text(size: 9pt, str(n))) }
      pages.at(n - 1)
    })
    let side(left, right) = grid(columns: (1fr, 1fr), rows: (1fr,), cell(left), cell(right))
    let total = pages.len()
    for k in range(calc.quo(total, 4)) {
      if k > 0 { pagebreak() }
      side(total - 2 * k, 1 + 2 * k)
      pagebreak()
      side(2 + 2 * k, total - 1 - 2 * k)
    }
  }
}
