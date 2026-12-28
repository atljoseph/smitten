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
#page(margin: 0pt, footer: none, fill: swatch("night"))[
  #set text(size: 13pt)
  #set par(leading: 0.5em)
  // a picture and its words in one block: an e-book gets them as one picture
  #block(width: 5.5in, height: 8.5in, fill: swatch("night"))[
    #pic("christmas-fire-rider-arrives-small-star.svg", width: 100%, caption: none)
    #place(top + left, dx: 0.45in, dy: 0.6in, text(fill: white, size: 29pt, weight: "bold")[#set par(leading: 0.45em); An old outlaw \ pulled up to the fire.])
    #say(0.64, 3.5, (0.76, 3.76), (0.86, 4.13))[Good fire.]
    #say(1.83, 3.46, (1.76, 3.86), (1.75, 4.29), bend: -0.04)[I can build \ a bigger one!]
    #say(2.68, 2.48, (2.68, 2.88), (2.72, 3.3))[No pictures, \ please.]
    #say(3.74, 3.02, (3.74, 3.42), (3.78, 3.8))[Grug make \ fire first.]
    #say(4.83, 3.37, (4.86, 3.86), (4.84, 4.14), bend: -0.03)[Nice sleigh! #v(-0.09in) #pic("motorcycle-icon.svg", width: 0.31in, caption: none)]
    #say(3.27, 5.1, (3.3, 5.36), (3.42, 5.62))[Bah!]
    #say(1.07, 5.95, (1.5, 6.42), (1.89, 6.76), bend: -0.05)[Sure is a \ clear night. \ Fine fire, too.]
  ]
]
