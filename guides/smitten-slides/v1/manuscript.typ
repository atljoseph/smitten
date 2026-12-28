= Meet smitten

#text(size: 38pt)[*Make documents you’ll fall for.*]

Say what you want: a menu, a flyer, a picture book.

Or hand over that ugly old Word file.

#pagebreak()

= Start something new

Tell your AI agent what you want:

#text(size: 38pt)[*“Make me a flyer.”*]

smitten has layouts to start from: a flyer, a brochure, a booklet, a~certificate, a checklist, slides and more.

An AI agent, such as Claude Code, is an assistant that can work with the files on your computer.

#pagebreak()

= Or start with what you have

A Word file, a PowerPoint, a saved web page or a PDF. (An old .doc or .ppt? Save it as .docx or .pptx first.)

Tell your AI agent:

#text(size: 38pt)[*“Bring in this document.”*]

smitten pulls out the words and the pictures. The agent builds the new copy from them.

#pagebreak()

= It checks the words

When the agent brings a document in, smitten compares the new copy with your original, word~for~word.

If a word was dropped or changed, it shows you where.

It can’t check words inside a picture or a scan, and it skips page headers and footers. You read those.

#pagebreak()

= Up to ten kinds of file\*

#[
#set text(size: 26pt)
#table(
  columns: (1fr, 1.4fr),
  [*To…*], [*smitten makes*],
  [print it or email it], [PDF],
  [show a page as a picture], [PNG, SVG],
  [put it on the web], [HTML],
  [open it in Word or PowerPoint], [DOCX, PPTX],
  [read it on an e-reader], [EPUB],
  [keep it as simple text], [Markdown, AsciiDoc, plain text],
)
]

\* The next slide says which to pick.

#pagebreak()

= Pick the right kind

#[
#set text(size: 26pt)
#table(
  columns: (1fr, 1.7fr),
  [*You made…*], [*Send it as…*],
  [slides], [PowerPoint or PDF. The other kinds work too, except Word.],
  [a report or a guide], [PDF, Word, a web page or an e-book. Not PowerPoint: long text runs off the slide.],
  [a brochure, a booklet or a card], [PDF or a picture. Other kinds lose the layout, or can’t be made.],
)
]

Need another kind? Ask your agent for a second document, such as short slides made from the report.

#pagebreak()

= All made with smitten

#[
#set text(size: 24pt)
#grid(
  columns: (1fr, 1.5fr, 1fr),
  column-gutter: 0.5in,
  align: center + horizon,
  box(stroke: 0.5pt, pic("menu.png", height: 4.2in)),
  box(stroke: 0.5pt, inset: 6pt, pic("recipe-card.png", width: 100%)),
  box(stroke: 0.5pt, pic("book-cover.png", height: 4.2in)),
  grid.cell(inset: (top: 0.15in))[a menu],
  grid.cell(inset: (top: 0.15in))[a recipe card],
  grid.cell(inset: (top: 0.15in))[a picture book],
)
]

#pagebreak()

= Get a second opinion

Reviewers are AI readers. Thirteen are built in, such as a fact checker, a skeptic and a first-time reader. You can add your own, such as a heckler.

Tell your agent: *“review it.”* They say what they think. They change nothing in your document.

When the agent edits, a proofreader checks that no words were lost or changed by accident.

#pagebreak()

= Stop or change it any time

- Ask for a new version, and the old one stays in its own folder: v1, v2, v3.
- Each round of edits is written down in a file.
- Keep the folder in git, if you use it, to track every change.
- Change the fonts, the content or the wording, then make the files again.
- Come back later and say *“continue.”*

#pagebreak()

= If you write code

#[
#set text(size: 26pt)
#table(
  columns: (1fr, 1.7fr),
  [*On these slides*], [*On your computer*],
  [your folder], [a workspace: `smitten workspaces new`],
  [a document], [a folder of versions],
  [a version], [a folder of Typst text files, such as `v1`],
  [its settings], [`manuscript.smit.json`],
  [the word check], [`smitten compare`],
  [the finished files], [`smitten export`, using Typst and Pandoc],
)
]

#pagebreak()

= What you need

- An AI agent, such as Claude Code. It is not part of smitten and may cost money.
- *Go*, to build smitten.
- *Typst* and *Pandoc*, to run it.

smitten, Go, Typst and Pandoc are free.

#pagebreak()

= Set it up once

#grid(
  columns: (1fr, 4.4in),
  column-gutter: 0.4in,
  [
    + Install *Go*, *Typst* and *Pandoc*.
    + Get smitten from its GitHub page and build it.
    + Make a folder for your documents and add smitten’s rules for your agent.

    The GitHub page has each command. Your AI agent can walk you through them.
  ],
  qr("https://github.com/atljoseph/smitten", size: 2.5in, alt: "QR code that opens smitten's page on GitHub", caption-size: 20pt, caption-width: 4.4in),
)

#pagebreak()

= Then try it

+ Open your AI agent in the folder you made.
+ Say *“make me a flyer.”*
+ Or put an old document there and say *“bring in this document.”*
+ Look in the `exports` folder for the finished file.

smitten is free and open source, under the MIT license.
