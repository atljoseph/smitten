#inner-cover-opposite("back")
// a speech bubble: x is its middle and y its top; the tail leaves it at start, bends a little and ends at tip
#let say(x, y, start, tip, bend: 0.04, words) = {
  let (ax, ay) = start
  let (bx, by) = tip
  let far = calc.sqrt(calc.pow(bx - ax, 2) + calc.pow(by - ay, 2))
  let (nx, ny) = ((ay - by) / far, (bx - ax) / far)
  let at(along, side) = ((ax + (bx - ax) * along + nx * side) * 1in, (ay + (by - ay) * along + ny * side) * 1in)
  place(top + left, curve(
    fill: white,
    stroke: (paint: white, thickness: 1.6pt, join: "round"),
    curve.move(at(0, -0.1)),
    curve.quad(at(0.55, bend - 0.035), at(1, 0)),
    curve.quad(at(0.55, bend + 0.035), at(0, 0.1)),
    curve.close(),
  ))
  place(top + center, dx: x * 1in - 2.75in, dy: y * 1in, block(fill: white, radius: 11pt, inset: (x: 8pt, y: 7pt), align(center, text(fill: black, size: 11.5pt, words))))
}
#page(margin: 0pt, footer: none, fill: swatch("grass"))[
  #place(top + center, pic("christmas-fire-rider-prays.svg", width: 6.6in, caption: none))
  // the words and bubbles sit half an inch down, with the scene in the drawing
  #place(top + center, dy: 0.5in, block(width: 5.5in, height: 8in)[
  #set text(size: 13pt)
  #set par(leading: 0.5em)
  #say(0.79, 2.7, (1.25, 2.86), (1.61, 2.6), bend: 0.04)[Mind if I pray \ for you all?]
  #say(0.7, 0.72, (0.8, 0.96), (0.86, 1.27))[Fry like that.]
  #set text(fill: white)
  #set par(spacing: 0.75em, leading: 0.6em)
  #place(top + left, dx: 0.35in, dy: 5.13in, block(width: 4.95in)[
    Father, thank you for this night, \
    for the fire, and for every face around it. \
    Thank you for everyone who hears these words. \
    You knew each name long before tonight. \
    Let them know they are loved \
    before they have fixed a single thing. \
    When love knocks, give them courage to open the door. \
    Teach them to listen first, to speak the truth in love, \
    and to forgive quickly. \
    Let there be peace on earth. \
    Amen.
  ])
  ])
]
