#inner-cover("back")
#page(margin: 0pt, footer: none)[
  // the last page of an old series: the other titles, each with what the goat says of it.
  // The picture answers the last one, so nothing explains it.
  #place(top + center, pic("goat-eat-story.svg", width: 6.6in, caption: none))
  #place(top + center, block(width: 5.5in, height: 8.5in)[
    #place(top + center, dy: 0.58in, text(size: 28pt, weight: "bold")[More story by Fry])
    #place(top + center, dy: 1.07in, text(size: 13pt)[_Goat judge._])
    #place(top + center, dy: 1.65in, block(width: 4.5in, {
      set text(size: 15pt)
      set align(left)
      grid(columns: (auto, 1fr, auto), column-gutter: 0.1in, row-gutter: 0.24in,
        [1.], [*Fry Ask Fix*], [_"Not work."_],
        [2.], [*Clawd Short Answer*], [_Bring lunch._],
        [3.], [*Fry Nap Near Clawd*], [_Wake up upstairs._],
        [4.], [*Clawd Remember All*], [_Yes, Grug._],
        [5.], [*You Choose Ending*], [_Barn or barn._],
        [6.], [*Who Eat This Page?*], [_Not goat._],
      )
    }))
    // what the goat says, and the strip in its mouth
    #place(top + left, dx: 3.45in, dy: 5.72in, text(size: 34pt, weight: "bold", fill: white)["Bah!"])
    #place(top + left, dx: 2.2in, dy: 7.3in, rotate(-6deg, text(size: 11.5pt)[moreover]))
  ])
]
