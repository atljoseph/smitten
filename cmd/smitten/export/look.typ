// The gray pictures of export --per-image, with the number of each page and room under it. Go puts the
// pages in and works out every place and size, in points: see look.
#for sheet in json("_look.json") {
  page(width: sheet.width * 1pt, height: sheet.height * 1pt, margin: 0pt, fill: gray, for n in sheet.numbers {
    place(top + left, dx: n.x * 1pt, dy: n.y * 1pt - 3pt, place(bottom + left, text(size: 9pt, str(n.page))))
  })
}
