# Working on smitten

The rules for working on smitten itself are in [CLAUDE-DEV.md](CLAUDE-DEV.md).

The skills are in `skills/`, one flat file each (`skills/export.md`, `skills/review.md`). The binary embeds them; `smitten skills list` and `smitten skills show <name>` read them from there. Nothing is symlinked into `.claude/`.

The reference pages in `docs/` are generated from the code (`smitten gendocs`), so they are current whenever `gendocs --check` passes. The README does not repeat them.

This page, the README and the set-up guide are one smitten doc, [smitten-guide](guide/documents/smitten-guide), and [one PDF](guide/exports/smitten-guide/v1/smitten-guide.pdf). Change the text there, then run `python3 scripts/guide.py` to write the files again.

Without the programs, the tests that need them print a skip. `SMITTEN_REQUIRE_TOOLS=1` turns a skip into a failure. The full test run is `scripts/test-all.sh`.
