# Examples

Finished documents for people to look at. They are public. This folder is a smitten workspace like any other: the part between the two smitten lines is what `smitten install agent claude <folder>` writes, and the rest is this workspace's own.

- The docs are in `documents/`, and `README.md` shows all of them.
- Make a new one only when the owner asks for it.
- Something made up goes here, on brand: Smol Fry and Clawd. Make it new; do not copy it from another example.
- Clawd drawings live in `assets/`, once each. Docs point there and never keep their own copies.
- Every Clawd or Smol Fry piece has a QR code to https://github.com/atljoseph/smitten, with the address printed under it.
- Nothing from a private workspace goes in here.
- Export a doc after you change it: its PDF in `exports/` ships, and page 1 of it is the picture in `README.md`.

<!-- smitten:begin (written by smitten install agent; edit outside these lines) -->
## smitten

```
smitten               every command takes --help · --config
j --json · w --workspace · a --all-workspaces · d --doc <doc>[/<version>]
name! required
│
├── Library            what your docs use
│   ├── docs           list{jw} · new{as! w}
│   ├── search{jwad}
│   ├── workspaces     list{j} · show{j} · new
│   ├── assets         list{jwad} · new{dw}
│   ├── image          list{jwad} · show{jwd} · add{alt! dw} · update{dw} · remove{dw} · convert{out!}
│   ├── qr             list{jwad} · encode{out!} · decode{j}
│   ├── themes         list{jwad} · show{jw} · gallery{w} · new{name! from! w j}
│   │   ├── fonts      list{jwad} · gallery{w}
│   │   ├── colors     list{jwad} · new{w}
│   │   ├── headers    list{jwad} · gallery{w} · new{w}
│   │   └── footers    list{jwad} · gallery{w} · new{w}
│   ├── roles          list{jwad} · show{jw} · new{name! from! w d j} · weights{j}
│   └── syntax         list{j} · show · find{j} · try · gallery
│       └── templates  list{j} · show · gallery
│
├── Workbench          working on a doc, in order
│   ├── extract
│   ├── config{jw}     set{dw}
│   ├── preview{w}
│   ├── open{w}        list{j}
│   ├── vet{jw}
│   │   └── rules      list{j} · show
│   ├── reviews        list{jwd} · show{jw} · save{reviewer! file! jw} · close{jw} · reopen{jw}
│   ├── iterations     list{jwd} · show{jw} · save{file! jw}
│   ├── compare
│   └── export{w}
│       └── formats    list{j}
│
└── Utilities          help and setup
    ├── start-here
    ├── man            list{j} · show
    ├── skills         list{j} · show
    ├── install        agent · fonts{w} · deps{j}
    ├── tidy{jw}
    ├── version{j}
    └── completion     bash · zsh · fish · powershell
```

- Run `smitten start-here` first for the command and `smitten skills list` for the skill; `smitten <thing> man` for detail.
- Reach for smitten before Typst or Pandoc from memory. `smitten version` says which are here; read `smitten <thing> man` before writing unchecked markup.
- Put every argument in double quotes: `smitten extract "path/to/old file.docx"`.
- Write a doc in its workspace from the start, so the person can watch and stop you early. A temporary folder is for a check. If a draft must start in one, say so first.
- Run `smitten vet <doc>` after every edit. To see pages, export `--format png`; never measure the PDF. Long doc: `--per-image 4`, a quarter as many pictures.
- Convert, resize or crop a picture: `smitten image convert "in.svg" --out "out.png" --width 1200`. Ask where, if unsaid.
- Run `smitten open` alone, once, only when asked: no pipe or `&&`.
- Before the person sees a change, have one cheap agent read it as a gate, unasked: `smit-reviewer-gate-skeptic` (words), `-layout` (look) or `-combined` (both). Then only the readers the change touches. Steps: "The gate" in `smitten skills show iterate`.
- When the person points at a problem, ask yourself why three or four times, then make the smallest change that fixes the cause, even when that is a big one. Asked for a door, do not build a barn. Do not just say yes, to the person or to a reader: when you see it another way, say so in a line. Take a minute for it, not a day.
- Never invent content. A fix never adds a fact the workspace did not supply (policy, time, number, price, date, contact, safety wording): leave a `TODO:` line and ask.
- With no `--out`, export writes to the workspace's `exports/` folder. `--out` names another, never the workspace folder or one of its source folders.
- Headings and body text are never colored, and a section never writes a color literal (`rgb(`, `luma(`, `cmyk(`): the theme and `colors` in manuscript.smit.json own them.
- Author files are Typst. They never read a file (`image(`, `read(`, `plugin(`) or `#import`. Pictures go through `#pic`, QR codes through `#qr(url)`.
- In Typst a `;` right after `#call(...)[...]` is lost: write `\;`.
<!-- smitten:end -->
