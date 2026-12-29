#inner-cover("front")
#page(margin: 0pt, footer: none)[
  // The form asks, Clawd answers as "I", and Fry is always "Fry" or "he".
  // The last answer is wrong. The goat eats the note with the true one: keep goat out.
  #let ask(face, question, answer) = block(above: 0pt, below: 0.115in, {
    text(size: 12pt, question)
    block(above: 0.07in, below: 0pt, width: 100%, inset: (bottom: 4.5pt), stroke: (bottom: 0.7pt + swatch("edge")), {
      text(size: 16pt, weight: "bold", style: "italic", answer)
      place(bottom + right, dy: 4.5pt, face)
    })
  })
  #place(top + center, block(width: 5.5in, height: 8.5in)[
    #place(top + left, dx: 0.6in, dy: 0.6in, text(size: 28pt, weight: "bold")[Fry Need Door.])

    #place(top + left, dx: 0.6in, dy: 1.09in, line(length: 4.3in, stroke: 1.5pt))

    #place(top + left, dx: 0.6in, dy: 1.21in, text(size: 12.5pt)[Clawd think hard for Fry.])

    #place(top + left, dx: 3.7in, dy: 0.215in, pic("clawd-think.svg", width: 1.6in, caption: none))
    #place(top + left, dx: 0.6in, dy: 1.67in, block(width: 4.3in, {
      ask(pic("clawd-face-angel.svg", width: 0.47in, caption: none))[What does Fry need?][One small door.]
      ask(pic("clawd-face-proud.svg", width: 0.47in, caption: none))[How small?][Only 40 feet.]
      ask(pic("clawd-face-strong.svg", width: 0.47in, caption: none))[How will it fit in the cave?][I will move the cave.]
      ask(pic("clawd-face-bliss.svg", width: 0.47in, caption: none))[Did you measure?][I felt good about it.]
      ask(pic("clawd-face-moose.svg", width: 0.47in, caption: none))[Anything else?][A moose. A second moose.]
      ask(pic("clawd-face-love.svg", width: 0.47in, caption: none))[What is the second moose for?][The first moose.]
      ask(pic("clawd-face-uhoh.svg", width: 0.47in, caption: none))[Does Fry know?][He needs barn for 2 moose.]
      ask(pic("clawd-face-cool.svg", width: 0.47in, caption: none))[Is it done?][Yes. No door yet.]
      ask(pic("clawd-face-wink.svg", width: 0.47in, caption: none))[Why does Fry need a door?][To let the goat in.]
    }))
    #place(top + left, dx: 1.4in, dy: 6.26in, pic("goat-eat-clue.svg", width: 2.7in, caption: none))
    #place(bottom + left, dx: 0.6in, dy: -0.32in, { set par(leading: 0.5em)
      text(size: 7.5pt)[Copyright © 2026 Joseph Gill. \ All rights reserved.] })
  ])
]
