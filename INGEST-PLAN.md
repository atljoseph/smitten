# Ingest: finish and decide (branch `ingest`, after usage resets)

## Before starting
- Work on `ingest` (commit `c78dd41`, version 0.0.12); `main` is untouched
- Leave the other session's files alone: `SYNTAX-PLAN.md`, `internal/snippets/`, `cmd/smitten/gendocs/reference.go`
- No git by Claude; no invented content; tests read only `testdata/`

## Steps
1. Fix cut-off headings: an HTML anchor inside a heading lands mid-line (Strunk rules 3-7). Move the label to the end of the heading line, keep links to it working, add a test that fails first
2. Strip web clutter during conversion: "Skip to main content", the menu above the page title, the chat widget and its icons, empty `#emph[]`
3. Intake skills: say to place pictures with `#pic` and to keep links on their words; for PDFs, say where link addresses come from
4. Decide with Joseph: section files as the default way, or only when asked (he wanted it added, not replacing)

## Check
- Re-import the Strunk HTML: every rule title whole, 0 vet errors
- Re-import scouting guide chapters: no menus or chat widget, no guide text lost
- Run `scripts/test-all.sh`; regenerate `docs/`; update `CHANGELOG.md`
- Raise the version if 0.0.12 has reached `origin/main`
- Keep AI use small: cheapest agent, one trial document

## Not in this plan
- SVG pictures from websites
- A way to set the 500-page limit
- Better page layout for web imports (needs a screenshot of the worst page)
