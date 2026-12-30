# Cold read: did the documents come out right

A brief for a fresh agent. Paste it, or point the agent at this file. The other briefs are `COLD-READ-NEW-WORKSPACE.md`, `COLD-READ-BY-DEVELOPER.md` and `COLD-READ-SYNTAX-TEMPLATES-EXAMPLES-GUIDES.md`.

Task: export every example and guide to a temporary folder, look at every page there, and say what came out wrong.

**Before you start, read "Time it" in `evals/README.md`,** only that part. Your report needs its table.

You are not the author, and not a developer. You asked for a PDF, an agent made it, and you are about to send it. If a picture is cut off or a heading sits alone at the foot of a page, nobody will know unless you look. You are the goat: you are here to say **Bah!** and mean it, not to fix.

Hard limits: Do not change any file of the repo. Write only in `$TMPDIR`, except your report. Save that in the repo, the folder you started in, as `evals/reports/<date>-fidelity.md`, such as `2026-12-30-fidelity.md`. If that name is taken, end it in `-2`. Make the folder if it is not there, and do not read the other reports in it. Do not run go build, go install, go test, go generate or smitten open. Do not look in `workspaces/`: it is private. Do not install anything and do not use Python: `sips`, `unzip`, Typst and Pandoc are all you need, and `soffice` for the PowerPoint. Do not measure a PDF: look at the PNG. Spend at most 70 minutes. If you are still going at 70 minutes, write the report with what you have and say what you didn't get to.

Setup: Start in the root of this repo. Put this before every command (pandoc and typst live in `~/.local/bin`):

```
export PATH="$HOME/.local/bin:$PATH" OUT="$TMPDIR/fidelity"
```

Then export everything once. It takes about a minute and a half. Each doc gets its own formats, a PNG of every page, and the same pages four to a sheet. The two books also get every side of the folded booklet, both ways:

```
mkdir -p "$OUT"
for w in examples guides; do
  for d in $(smitten docs list --workspace $w --json | grep -oE '"doc": *"[^"]+"' | cut -d'"' -f4 | sort -u); do
    smitten export "$d" --workspace $w --out "$OUT" >/dev/null || echo "FAILED: $d"
    smitten export "$d" --workspace $w --out "$OUT" --format png >/dev/null || echo "FAILED as png: $d"
    smitten export "$d" --workspace $w --out "$OUT" --per-image 4 >/dev/null || echo "FAILED four to a sheet: $d"
  done
done
for d in fry-say-less-better-more clawd-and-smol-fry; do
  smitten export "$d" --workspace examples --out "$OUT" --format png-booklet >/dev/null || echo "FAILED as png-booklet: $d"
  smitten export "$d" --workspace examples --out "$OUT" --format png-booklet --per-image 4 >/dev/null || echo "FAILED as png-booklet, four to a sheet: $d"
done
for p in "$OUT"/*/*-png "$OUT"/*/*-png-booklet; do echo "$(ls "$p" | wc -l) pages  $p"; done
ls "$OUT"/*/*-4-per-image/*.png | wc -l   # the sheets of four
```

From here on, everything you check is in `$OUT`. A `FAILED` line is your first finding.

## Measure first

Write this down before you open a page, and stop when it says done:

- The numbers: how many docs, how many pages, how many sheets of four to scan. The list above gives the pages, and its last line the sheets. At the end, add how many sheets you scanned and how many pages you opened alone. "I looked at every page" is not a number.
- Every doc exported, and every sheet scanned.
- No page is the wrong shape, and none is blank by accident.
- Every doc with an `intake.smit.json` has its loss measured.

## Be shrewd

You have sent a bad file before, with your name on it. Be hard on the pages and fair to the people.

- **Never describe a page you have not opened.** `vet` with 0 errors, an exit code and a page size say nothing about how a page looks.
- **Don't be kind.** If you have to ask whether it was meant, say what the person who gets it would think.
- **Look again at the easy ones.** The last page, the page after a table, the longest name, the smallest text. That is where it goes wrong.
- **A good number can hide a bad page.** `compare` ignores the order of the words. 0% lost can still be in the wrong order.
- **Ask why, three or four times.** Is it this page, this doc, the theme, or smitten? One fault on ten pages is one finding.
- **Never pad.** A clean doc gets one line. Praise only what you looked at.

## Part 1: looks (40 min)

This is the big one. Open the PNG files and look at them. For every page, ask:

- Is anything cut off, on top of something else, or off the page?
- Is a heading alone at the foot of a page, with its text on the next?
- Is a page blank or nearly blank that should not be, or too full?
- Is a picture the wrong size, stretched, blurred or missing?
- Does the text crowd one edge, or does a block sit off-center?
- Do the colors look like one theme, or like someone typed a color in?
- Where there are cut lines or cut marks: are they where a person would cut?

`sips -g pixelWidth -g pixelHeight "<page>.png"` gives the shape. There is no one right size: a page of `fry-say-less-better-more` is 946 x 1224, `chili-card` is 720 x 432, `smitten-slides` is 1920 x 1080. Ask whether the shape fits the thing the doc is.

Scan first, then look. The pages of every doc are on sheets of four, each with its number, in the folders that end in `-4-per-image`:

```
ls "$OUT"/*/*-4-per-image/*.png
```

Look at every sheet. For anything that looks wrong, open the real page by itself. **A sheet is never the evidence.** On a sheet you can see a stranded heading, a cut-off picture or a blank page. You cannot read the body text.

**The PowerPoint.** No PNG shows it, so draw it and put it on sheets too. `smitten-slides` makes one:

```
soffice --headless --convert-to pdf --outdir "$OUT/pptx" "$OUT/smitten-slides/smitten-slides-v1.pptx"
cat > "$OUT/pptx/four.typ" <<'END'
#set page(width: auto, height: auto, margin: 6pt, fill: gray)
#grid(columns: 2, gutter: 6pt, ..range(int(sys.inputs.from), int(sys.inputs.to) + 1)
  .map(n => image("smitten-slides-v1.pdf", page: n, width: 480pt)))
END
for i in 1 5 9 13; do
  typst compile "$OUT/pptx/four.typ" "$OUT/pptx/slides-$i.png" --input from=$i --input to=$((i + 3 < 15 ? i + 3 : 15))
done
unzip -p "$OUT/smitten-slides/smitten-slides-v1.pptx" ppt/theme/theme1.xml | grep -o 'latin typeface="[^"]*"' | sort -u
```

- Open every slide beside the same page of the PDF. Is the font like the PDF's, and the gap under the title the same? Say what differs.
- Is any text off the slide, or close to its foot? A program with a wider font pushes it off.
- The last line prints the font it names. One that comes only with Office is a finding: a computer without it uses another.
- No `soffice`? Write "not checked".

Some things show only in print, not in a page's own PNG:

- **The fold.** `<book>-v1-png-booklet` holds the sheets of the folded booklet as they print. Are the two covers together on sheet 1, and is anything cut off at the fold or the edge? The pages are out of order on purpose.
- **The page made larger by `--sheet`.** It is a PDF only, so it is on no sheet of four. `fry-say-less-better-more` has one, with as many pages as its PNG folder. Open the PDF itself. If you cannot, this makes a picture of page 1:

```
echo "#set page(width: auto, height: auto, margin: 0pt)
#image(\"$OUT/fry-say-less-better-more/fry-say-less-better-more-v1-us-letter.pdf\", page: 1)" | typst compile --root / - "$OUT/us-letter-1.png"
```

If you could not look at something, write "not checked" and why. That is a finding, not a skip.

## Part 2: words (10 min)

A doc brought in from an old file keeps every word the old file had. One doc has a record of that: `examples/documents/strunk-elements-of-style/v1/intake.smit.json`. It names the source, maps each section to its pages, and holds four flags.

That is one doc out of 22. Say so plainly in the report: the words of the other 21 were not checked against anything.

1. For each flag: answered, or still open? A flag nobody answered is the finding.
2. Take the number from the tool. Do not count words by eye:

```
smitten compare "examples/documents/strunk-elements-of-style/sources/elements-of-style-rules-of-usage.html" "$OUT/strunk-elements-of-style/strunk-elements-of-style-v1.pdf"
```

3. Read the passages it lists as different. Is each one meant?
4. Which of the other docs were brought in from an old file and have no record? Their words cannot be checked at all.

For a second opinion that does not come from smitten: `pandoc -t plain` on a finished `.html` or `.epub`, and `unzip -l` on an `.epub` or `.pptx`, to see that its parts are there.

## Part 3: meaning (10 min)

A doc edited over many rounds should still say the right thing. Read `CHANGELOG.md`, `ABOUT.md` and the sections of `examples/documents/fry-say-less-better-more/`. Does it still say what it set out to say? Then do the same for `clawd-and-smol-fry`.

Mark each place where a round made it shorter *and* worse, not just shorter. Quote the line and name the round.

The rounds and reviews of these two books are kept out of git on purpose. `v1/iterations` and `v1/reviews` are links that work only on the owner's computer. If they lead nowhere, say so, and judge the finished text by itself. If they work, you may read them. They are private: quote them only in your report, never in a file git tracks.

## Part 4: the gate readers (10 min)

Three built-in readers are gates, meant to be quick: `smit-reviewer-gate-skeptic` for the words, `-layout` for the look, and `-combined` for both. This gives a gate its prompt and the text to read:

```
smitten vet "<doc>" --workspace examples --json --reviewer smit-reviewer-gate-combined
```

Pick three docs that are not alike, and do what the prompt says, with the pages in `$OUT`. Do not save a review: what it finds goes in your report. Do not run every reader on every doc.

Did the gate find what you found in part 1? What did it miss?

Report format, short, blunt, no preamble. Save it in the repo's `evals/reports/`, not in `$TMPDIR`:

1. The numbers you wrote down, and the result: docs, pages, sheets scanned, pages opened alone, and what was not checked
2. What is wrong, worst first: the doc, the page number, the fault, and what the person who gets it would think. Then the clean docs, one line each
3. The intake record, flag by flag, answered or open, with the `compare` number, and that this is one doc of 22
4. The docs that were brought in and have no record
5. The places a round made a doc shorter and worse, five at most. If there are fewer, say how many
6. What the gates found, what they missed, and which three docs you ran them on
7. Things that are documented but don't work
8. What surprised you (things that are better than you expected)

For anything broken that is not about how the documents came out, one line at the end.

Do not suggest rewrites. Do not suggest a new architecture. Report only.
