# The skills are part of docsmith, not development notes

The eight skill files in this folder are product. The binary embeds them (`//go:embed *.md` in `skills.go`), and `docsmith skills list` and `docsmith skills show <name>` print them from the binary. An agent working in someone's workspace meets them through that CLI, never through this folder — nothing here is copied into a workspace, and no install writes anything here.

`shared/rules.md` holds the rules every skill relies on and what "the old file" means. `docsmith skills show` prints it after the skill, so state a shared rule there once and not in each skill.

Editing a file in this folder changes what every install of docsmith tells its agent. That is product behavior, not documentation: review it like code. When a skill's description or its links into `docs/` change, regenerate the pages (`go run -tags dev . gendocs --out docs` in the repo root) and run the full suite.

Developing docsmith — the layout, running Go, the proof bar and the repo rules — is in `CLAUDE-DEV.md` at the repo root. The generated reference is `docs/`, built by `docsmith gendocs`; never edit it by hand.

This README is the one file in the folder that is not a skill: the embed carries it, but `skills.All()` skips it and no command prints it.