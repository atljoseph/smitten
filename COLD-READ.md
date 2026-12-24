# Cold-read test

A brief for a fresh agent that has never seen this repo. Paste it, or point the agent at this file.

Task: cold-read docsmith as a stranger would.

You are not the author. You have never seen this project. Your job is to report what confuses you, not to fix it.

Hard limits: Do not modify any file. Do not run go build, go install, go test, gendocs, or anything that writes. Read-only, plus running the already-built docsmith binary with read-only commands (--help, man, list, show, vet, config, docs list). Spend at most 20 minutes. If you are still going at 20 minutes, write the report with what you have and say what you didn't get to.

Setup: Start in the root of this repo. Run export PATH="$HOME/.local/bin:$PATH" first (pandoc and typst live there). Work in a workspace, not the repo root: --workspace workspaces/examples.

## Part 1: the cold open (7 min)

Read only README.md and CLAUDE.md. CLAUDE.md pulls in CLAUDE-DEV.md, the rules for working on docsmith itself: if it is already loaded, ignore it and answer from the other two. Then, without reading anything else, try to answer these in writing:
1. What is docsmith for, in your own words?
2. If someone hands you a Word file, what are the exact commands from start to a finished PDF?
3. What is the difference between a version, a round, and a run?
4. What is the difference between a reviewer and a proofreader?
5. What happens if you stop mid-way and come back tomorrow?

For each: write the answer you'd give, then mark it confident / guessed / couldn't tell. "Guessed" and "couldn't tell" are the data — don't fill gaps by reading on.

## Part 2: run it (7 min)

In workspaces/examples, run docsmith start-here, docsmith docs list, docsmith vet chili-book, docsmith config chili-book --json, docsmith man show export, and docsmith skills list. Note every point where the output told you something you couldn't act on, or where you had to run a second command to understand the first.

## Part 3: the loop (6 min)

Read only what `docsmith skills show iterate review` prints. Then answer:
6. Walk me through what happens when a person says "make the safety section shorter." Which skill runs, in what order, and where does review sit relative to iterate?
7. What is "the old file" at each step, and where does it live?
8. List every term you had to look up twice because two different files used it differently.

Report format — short, blunt, no preamble:
- The 7 answers with their confidence marks
- Top 5 confusions, ranked, each one sentence
- Terms that collide (pairs you mixed up)
- Things that are documented but don't exist, if you find any
- What you'd cut first if you had to make this fit in one page
- What surprised you (things that are better than you expected)

Do not suggest rewrites. Do not suggest a new architecture. Report only.
