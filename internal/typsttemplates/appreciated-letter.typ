// Source: https://typst.app/universe/package/appreciated-letter
// Version: 0.2.0
// License: MIT-0
// Changed by smitten: the pages after the first carry their number.
//
// MIT No Attribution
//
// Permission is hereby granted, free of charge, to any person obtaining a copy of this
// software and associated documentation files (the "Software"), to deal in the Software
// without restriction, including without limitation the rights to use, copy, modify,
// merge, publish, distribute, sublicense, and/or sell copies of the Software, and to
// permit persons to whom the Software is furnished to do so.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED,
// INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A
// PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT
// HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION
// OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE
// SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.

// This function gets your whole document as its `body`
// and formats it as a simple letter.
#let letter(
  // The letter's sender, which is display at the top of the page.
  sender: none,

  // The letter's recipient, which is displayed close to the top.
  recipient: none,

  // The place, displayed to the right.
  place: none,

  // The date, displayed to the right.
  date: none,

  // The subject line.
  subject: none,

  // The name with which the letter closes.
  signatory: none,

  // The letter's content.
  body
) = {
  set document(title: subject) if subject != none
  set document(date: date) if type(date) == datetime
  set page(
    header-ascent: 8pt,
    header: context if here().page() == 1 { text(size: 9pt, sender) } else { align(right, text(size: 9pt)[Page #here().page()]) + v(0.4cm) },
  )
  set text(font: "PT Sans", size: 11pt)

  show title: set text(size: 11pt)
  show title: set block(below: auto, inset: (right: 10%))

  v(2cm)

  recipient

  v(0.5cm)

  let dateline = (
    place,
    if type(date) == datetime {
      date.display("[month repr:long] [day padding:none], [year]")
    } else {
      date
    },
  ).filter(part => part != none).join(", ")

  align(right, if dateline != none {
    dateline
  } else {
    // If there's no place or date, add some hidden text to keep the same spacing.
    hide(" ")
  })

  v(2cm)

  if subject != none {
    title()
  }

  body
  v(1.25cm)
  signatory
}

#show: letter.with(
  sender: [
    Jane Smith, Universal Exports, 1 Heavy Plaza, Morristown, NJ 07964
  ],
  recipient: [
    Mr. John Doe \
    GlorboCorp \
    123 Glenwood Ave \
    Quarto Creek, VA 22438
  ],
  place: [Morristown],
  date: datetime(year: 2026, month: 6, day: 9),
  subject: [Revision of our Procurement Contract],
  signatory: [Jane Smith \ Regional Director],
)

Dear Joe,

#lorem(99)

Best,
