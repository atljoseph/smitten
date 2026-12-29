// The default theme's layout, including the header and footer. smitten's export hands conf
// the settings it wrote to _smitten/settings.json: title, version, header, footer, skip,
// lang, paper, authors and date. {date} is already filled in the header and footer;
// the placeholders {title}, {version}, {section}, {page}, {pages}, {top}, {prev}, {next} and {toc} are swapped
// here in one pass, so a title or version that reads {page} is printed as typed. {section} is plain text;
// {top} is a "Top" link to the heading {section} names (nothing before
// the first one); {prev} and {next} are "Previous" and "Next" links to the level 2 heading
// before and after it (nothing on the first and the last); a " · "-separated piece that is empty once
// filled is left out with its separator; {toc} is
// a "Table of Contents" link to the document's outline, else to the element labeled <contents> (nothing when there is neither). colors (optional) holds
// header and footer are a string (left-aligned) or a list of 2 strings (left, right) or 3 (left, center, right),
// set on one line with the left part flush left and the right part flush right.
// accent, tableHeader, tableHeaderText, tableRule, note and codeFill as "#rrggbb"; a key left out changes
// nothing, except that a table's rule is 0.5pt in tableRule, and #e2e2e2 when unset (the value the
// guides use everywhere), and the note's bar is 3pt in note, #cccccc when unset (likewise). accent
// colors only the header and footer rule: headings keep the text color, because a reader with
// color blindness cannot rely on color. colors.named (name to "#rrggbb") is read by the lib's swatch(),
// not here. A section never writes a color literal: the theme draws tables, the To-do note
// (the lib's todo(), a block labeled <smitten-todo>) and code blocks.

#let conf(s, body) = {
  let page-header = s.at("header", default: none)
  let page-footer = s.at("footer", default: none)
  let page-title = s.at("title", default: "")
  let page-version = s.at("version", default: "")
  let page-skip = s.at("skip", default: ())
  let colors = s.at("colors", default: (:))
  let accent = colors.at("accent", default: none)
  let accent = if accent == none { none } else { rgb(accent) }
  let header-fill = colors.at("tableHeader", default: none)
  let header-fill = if header-fill == none { none } else { rgb(header-fill) }
  let header-text = colors.at("tableHeaderText", default: none)
  let header-text = if header-text == none { none } else { rgb(header-text) }
  let color-or(key, fallback) = {
    let v = colors.at(key, default: none)
    if v == none { fallback } else { rgb(v) }
  }
  let table-rule = color-or("tableRule", rgb("#e2e2e2"))
  let note-color = color-or("note", rgb("#cccccc"))
  let code-fill = color-or("codeFill", none)
  let rule-stroke = 0.4pt + if accent == none { luma(160) } else { accent }

  // The level-2 headings in order, and where the page is among them: the index of the last one on
  // or before the page (-1 before the first one).
  // These run inside fill's context, so each is plain content or none: fill can tell an empty piece.
  let sections() = {
    let here-page = here().page()
    let all = query(heading.where(level: 2))
    (all: all, at: all.filter(h => h.location().page() <= here-page).len() - 1)
  }
  let current-section() = {
    let s = sections()
    if s.at < 0 { none } else { s.all.at(s.at).body }
  }
  let top-link() = {
    let s = sections()
    if s.at < 0 { none } else { link(s.all.at(s.at).location())[Top] }
  }
  let prev-link() = {
    let s = sections()
    if s.at < 1 { none } else { link(s.all.at(s.at - 1).location())[Previous] }
  }
  let next-link() = {
    let s = sections()
    if s.at + 1 >= s.all.len() { none } else { link(s.all.at(s.at + 1).location())[Next] }
  }
  let toc-link() = {
    let o = query(outline)
    let c = query(<contents>)
    if o.len() > 0 { link(o.first().location())[Table of Contents] } else if c.len() > 0 { link(c.first().location())[Table of Contents] } else { none }
  }

  // Swap {title}, {version}, {section}, {page}, {pages}, {top}, {prev}, {next} and {toc} in a string; the rest
  // stays plain text. A " · "-separated piece that is empty once filled (a {prev} on the first section) is left out
  // with its separator, as the html does.
  let fill(t) = context {
    let pieces = ()
    for piece in t.split(" · ") {
      let out = ()
      let pos = 0
      for m in piece.matches(regex("\{(title|version|section|page|pages|top|prev|next|toc)\}")) {
        out.push(piece.slice(pos, m.start))
        if m.text == "{title}" {
          out.push(page-title)
        } else if m.text == "{version}" {
          out.push(page-version)
        } else if m.text == "{page}" {
          out.push(str(here().page()))
        } else if m.text == "{pages}" {
          out.push(str(counter(page).final().first()))
        } else if m.text == "{top}" {
          out.push(top-link())
        } else if m.text == "{prev}" {
          out.push(prev-link())
        } else if m.text == "{next}" {
          out.push(next-link())
        } else if m.text == "{toc}" {
          out.push(toc-link())
        } else {
          out.push(current-section())
        }
        pos = m.end
      }
      out.push(piece.slice(pos))
      if out.any(x => x != none and not (type(x) == str and x.trim() == "")) { pieces.push(out.join()) }
    }
    pieces.join(" · ")
  }

  // One header or footer line: a string as is, a list as left/right or left/center/right.
  let line-of(v) = if type(v) == array {
    grid(
      columns: if v.len() == 2 { (1fr, auto) } else { (1fr, auto, 1fr) },
      align: if v.len() == 2 { (left, right) } else { (left, center, right) },
      ..v.map(fill),
    )
  } else { fill(v) }

  // A page is bare when the author asked to skip it: page 1 for "first", the pages the
  // contents take for "toc".
  let bare-page() = {
    let pg = here().page()
    if page-skip.contains("first") and pg == 1 { return true }
    if page-skip.contains("toc") {
      let a = query(<smitten-toc-start>)
      let b = query(<smitten-toc-end>)
      if a.len() > 0 and b.len() > 0 {
        return pg >= a.first().location().page() and pg <= b.first().location().page()
      }
    }
    false
  }

  // A small book's page, half a sheet of paper, has less room to give to its margins.
  let paper = s.at("paper", default: "us-letter")
  let margin = if paper in ("us-digest", "a5") { (x: 0.7in, top: 0.75in, bottom: 0.8in) } else { (x: 1in, y: 1in) }

  // With a sheet of another shape, the page grows to that shape, so it fills the sheet: see Shape in Go.
  let size = if "width" in s { (width: s.width * 1pt, height: s.height * 1pt) } else { (paper: paper) }

  set document(title: page-title, author: s.at("authors", default: ()))
  set page(
    ..size,
    margin: margin,
    header: context {
      if page-header == none or bare-page() { none } else {
        set text(size: 9pt, fill: luma(90))
        line-of(page-header)
        v(-0.3em)
        line(length: 100%, stroke: rule-stroke)
      }
    },
    footer: context {
      if page-footer == none or bare-page() { none } else {
        set text(size: 9pt, fill: luma(90))
        line(length: 100%, stroke: rule-stroke)
        v(-0.3em)
        line-of(page-footer)
      }
    },
  )
  // The fonts Typst carries inside itself, in order: Libertinus Serif for the text, then
  // DejaVu Sans Mono for what it lacks (the check boxes and ticks of forms) so no symbol shows as a boxed "?".
  set text(font: ("Libertinus Serif", "DejaVu Sans Mono"), size: 11pt, lang: s.at("lang", default: "en"))
  set par(justify: true, leading: 0.65em)
  show heading: set block(above: 1.4em, below: 0.9em)
  set table(stroke: 0.5pt + table-rule)
  // The To-do note: the lib's todo() labels its block, and the bar on the left is drawn here.
  // Only a block is drawn: the Pandoc variant of todo() puts the label on an empty sequence, which stays as it is.
  show <smitten-todo>: it => if it.func() == block { block(width: 100%, inset: (left: 10pt, y: 4pt), stroke: (left: 3pt + note-color), it.body) } else { it }
  // A code block gets the codeFill background when one is set.
  show raw.where(block: true): it => if code-fill == none { it } else { block(width: 100%, fill: code-fill, inset: 10pt, radius: 3pt, it) }
  // A table with a header row gets the header fill (tableHeader) and text (tableHeaderText). A table
  // that sets its own fill function keeps it; the guard on it.fill also stops the rebuilt table from
  // being rebuilt again.
  show table: it => if header-fill != none and it.children.any(c => c.func() == table.header) and type(it.fill) != function {
    let f = it.fields()
    let rows = f.remove("children")
    let body-fill = f.at("fill", default: none)
    f.insert("fill", (x, y) => if y == 0 { header-fill } else { body-fill })
    show table.cell.where(y: 0): it => if header-text == none { it } else { set text(fill: header-text); it }
    table(..f, ..rows)
  } else { it }
  // A table longer than a page runs on to the next page; without this its rows are cut off.
  show figure: set block(breakable: true)
  show link: set text(fill: rgb("#1a4f8b"))

  // The author's #outline marks the pages it takes, so "toc" in skip can leave them bare. The
  // theme sets no outline style: the author's own set and show rules in the contents section win.
  set outline(title: [Table of Contents])
  show outline: it => {
    [#metadata(none) <smitten-toc-start>]
    it
    [#metadata(none) <smitten-toc-end>]
  }

  body
}
