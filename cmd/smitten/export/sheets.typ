// Puts the pages of a finished PDF on sheets of paper. Go works out every place and size, in points:
// see layOut. The bookmarks and links are put back, because a page placed as a picture has none.
#let s = json("_smitten/settings.json")
#let b = json("_sheets.json")
#set document(title: s.title, author: s.authors)
#set text(lang: s.lang)
#let at(it, body) = place(top + left, dx: it.x * 1pt, dy: it.y * 1pt, body)
#for sheet in b.sheets {
  page(width: sheet.width * 1pt, height: sheet.height * 1pt, margin: 0pt, {
    for p in sheet.pages { at(p, image(b.file, page: p.page, width: p.width * 1pt, height: p.height * 1pt)) }
    for m in sheet.at("bookmarks", default: ()) { at(m, hide(heading(level: m.level, outlined: false, bookmarked: true, m.title))) }
    for l in sheet.at("links", default: ()) {
      let to = if "url" in l { l.url } else { (page: l.to.page, x: l.to.x * 1pt, y: l.to.y * 1pt) }
      at(l, link(to, box(width: l.width * 1pt, height: l.height * 1pt)))
    }
  })
}
