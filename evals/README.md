# Evals

Checks on smitten that Go cannot do, because a model has to do the reading and reasoning. They are for people who work on smitten, and smitten never runs them.

**To run one:** start a fresh agent in the root of the repo and give it the file. Use a new agent each time. One that has read the repo is no longer a stranger to it.

**To run them all,** go in this order, and fix what each one finds before the next. It goes from the inside out: a bug in the code spoils every check after it.

| | File | The question | It takes |
|---|---|---|---|
| 1 | `COLD-READ-BY-DEVELOPER.md` | Does the Go code hold up? | 60 minutes at most |
| 2 | `COLD-READ-SYNTAX-TEMPLATES-EXAMPLES-GUIDES.md` | Are the templates and samples good to copy? | 60 minutes at most |
| 3 | `COLD-READ-NEW-WORKSPACE.md` | Can a stranger get from an old file to a PDF? | 25 minutes at most |
| 4 | `COLD-READ-FIDELITY-EXAMPLES-GUIDES.md` | Did every page come out right? | 70 minutes at most |
| 5 | `EVAL-REVIEWER-DISPOSITION.md` | Do `easy`, `fair`, `hard` and `roast` read the way they say? | 15 reads or more, about 55,000 tokens each |

Number 5 costs the most. Skip it unless the words of a disposition or of the skeptic changed, and get a yes before you start.

## What each one does

1. **By a developer.** Reads the code as a newcomer and runs the tests. It backs every claim with a line in a file.
2. **Syntax and templates.** Makes a doc from every template and runs every sample. It says which to cut down, and what has no example.
3. **New workspace.** Knows nothing, reads no code, and does only what the help says. It reports where it got stuck.
4. **Fidelity.** Exports every example and guide to a temporary folder and looks at each page. It says what is cut off, lost or ugly.
5. **Reviewer disposition.** Plants mistakes in a copy of a doc, then counts what each level finds. It has an answer key.

The four cold reads only report. They change nothing in the repo.
