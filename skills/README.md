# The skills are part of smitten, not development notes

The eight skill files in this folder are product. The binary embeds them (`//go:embed *.md` in `skills.go`), and `smitten skills list` and `smitten skills show <name>` print them from the binary. An agent working in someone's workspace meets them through that CLI, never through this folder — nothing here is copied into a workspace, and no install writes anything here.

`shared/rules.md` holds the rules every skill relies on and what "the old file" means. `smitten skills show` prints it after the skill, so state a shared rule there once and not in each skill.

Editing a file in this folder changes what every install of smitten tells its agent. That is product behavior, not documentation: review it like code. When a skill's description or its links into `docs/` change, regenerate the pages (`go run -tags dev . gendocs --out docs` in the repo root) and run the full suite.

Developing smitten — the layout, running Go, the proof bar and the repo rules — is in `CLAUDE-DEV.md` at the repo root. The generated reference is `docs/`, built by `smitten gendocs`; never edit it by hand.

This README is the one file in the folder that is not a skill: the embed carries it, but `skills.All()` skips it and no command prints it.