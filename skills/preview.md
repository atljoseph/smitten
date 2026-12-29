---
name: smitten-preview
description: Open a document so the person can look at it. Use when the person says "show me", "open it", "let me look at it" or "how does it look".
---

# smitten-preview

There are two ways: a live page that stays open while the person edits, or one PDF.

**Live page (best to look beside the code)**

1. Run `preview <doc> --watch` in the background, so the session stays free. It exports the doc as html to a temporary folder and keeps rebuilding it. Its first line is the file URL of the html file and its second is the file's path. It runs until Ctrl+C, and the folder stays. Without `--watch`, preview writes the html once and ends: use that for a single look. Do not leave it running forever: stop it once the person is done looking at this doc, moves on to other work, or the session ends.
2. Open the printed file URL in the person's own browser, the one they look at, at once: on a Mac `open -a "Google Chrome" "<file URL>"` (or `open "<file URL>"` for their default browser). A sandbox may block `open`; run it outside the sandbox. Do not use a test browser such as Playwright: it refuses `file:` URLs, and it is not the window the person is watching. Do not start a web server to get around that. If opening fails, give the person the URL to paste into their browser and say you did not open it.
3. Say what they will see: an ordinary web page of the doc, with working links. It does not refresh itself. After a save, the person presses reload. When a rebuild fails, the error prints in the background command's output and the last good page stays.
4. The html keeps text, headings, lists, tables, links, images and captions, and loses page layout. For the real pages, use the PDF below. A doc whose theme has no `style.css` cannot make html, so it cannot be previewed: preview exits 2 and names the formats the theme makes. Run `export <doc> --watch` and open the PDF instead. The built-in themes all have one.

**One PDF**

1. Run `export <doc> --preview`. It makes the PDF in a temporary folder, opens it, and prints the file's full path on stdout.
2. If the agent cannot open a file, say so in one sentence and give the full path. Say which folder it is in, and that double-clicking the file opens it. Never say you opened what you did not.

**A file already made, or any other file**

Run `open <doc>` for the finished PDF, or `open --file <path>` for any file. It opens in the program the person set. A sandbox may block it: run it outside the sandbox, alone, with nothing before or after it (no `| tail`, no `cd`, no `&&`). `--print` only prints the command, to change it when the person wants another program. `open list` shows commands to choose from and `config --set-open-cmd "<command>"` saves one for good.

**Either way**

- Say what you checked, such as the page count and anything off, like a cut-off table or a missing image. Do not say it looks right unless you viewed the pages.
- Say which document and draft this is, and whether it is approved. Offer one or two next steps, such as "make the PDF" or "have the readers look at it".
