#set page(width: 21cm, height: 14cm)
= Vector page
A square pattern drawn as shapes, not as a picture.

#let cell(i, j) = calc.rem(i * 7 + j * 3 + i * j, 3) == 0
#grid(columns: 21 * (0.2cm,), rows: 21 * (0.2cm,),
  ..for i in range(21) { for j in range(21) { (box(width: 0.2cm, height: 0.2cm, fill: if cell(i, j) { black } else { white }),) } })
