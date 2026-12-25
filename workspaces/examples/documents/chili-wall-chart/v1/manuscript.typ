#set page(flipped: true, margin: (x: 0.6in, y: 0.55in))
#set text(size: 13pt)
#set par(justify: false)
#show heading.where(level: 1): set text(size: 36pt)
#let bar(prep, cook, total) = box(baseline: 0pt, stack(dir: ltr, spacing: 0pt,
  rect(width: prep * 0.0165in, height: 0.32in, fill: black, stroke: 1pt),
  rect(width: cook * 0.0165in, height: 0.32in, fill: silver, stroke: 1pt),
  h(6pt), align(horizon, box(height: 0.32in, align(horizon, text(size: 11pt, weight: "bold", total))))))

= Which chili tonight?
#v(-4pt)
#text(size: 13pt)[Seven pots, shortest first. #h(1em) #box(rect(width: 0.2in, height: 9pt, fill: black, stroke: 1pt)) prep #h(0.8em) #box(rect(width: 0.2in, height: 9pt, fill: silver, stroke: 1pt)) cook]
#v(2pt)
#table(columns: (2.75in, 1fr, 1.75in, 0.65in), inset: (x: 5pt, y: 13pt), align: (left + horizon, left + horizon, left + horizon, center + horizon),
  stroke: (x, y) => (bottom: 0.6pt),
  table.header([], [*Time on the clock*], [*In the pot*], [*Serves*]),
  [#text(size: 16pt, weight: "bold")[Weeknight chili] \ #text(size: 11pt)[A fast, plain chili for a busy evening.]], bar(10, 40, [50 min]), [Ground beef \ Kidney beans], [#text(size: 15pt)[6]],
  [#text(size: 16pt, weight: "bold")[Turkey chili] \ #text(size: 11pt)[A lean chili with smoked paprika.]], bar(10, 45, [55 min]), [Ground turkey \ Pinto beans], [#text(size: 15pt)[6]],
  [#text(size: 16pt, weight: "bold")[White bean chili] \ #text(size: 11pt)[The mildest chili in the book.]], bar(15, 40, [55 min]), [Chicken thighs \ White beans], [#text(size: 15pt)[6]],
  [#text(size: 16pt, weight: "bold")[Sweet potato chili] \ #text(size: 11pt)[Gentle sweetness, no meat.]], bar(20, 40, [1 hr]), [No meat \ Black beans], [#text(size: 15pt)[6]],
  [#text(size: 16pt, weight: "bold")[Vegetarian chili] \ #text(size: 11pt)[Three beans and corn.]], bar(20, 50, [1 hr 10 min]), [No meat \ Kidney, black and pinto beans], [#text(size: 15pt)[6 to 8]],
  [#text(size: 16pt, weight: "bold")[Black bean chili] \ #text(size: 11pt)[Soak the beans the night before.]], bar(15, 105, [2 hr, plus soaking]), [No meat \ Dried black beans], [#text(size: 15pt)[6]],
  [#text(size: 16pt, weight: "bold")[Slow beef and bean chili] \ #text(size: 11pt)[For a free Sunday. Freezes well.]], bar(25, 180, [3 hr 25 min]), [Beef chuck \ Kidney beans], [#text(size: 15pt)[8]],
)
