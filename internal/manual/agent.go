package manual

import "strings"

// AgentBegin and AgentEnd are the two lines that fence the block smitten install agent owns in
// an agent file (CLAUDE.md). Everything outside them belongs to the user.
const (
	AgentBegin = "<!-- smitten:begin (written by smitten install agent; edit outside these lines) -->"
	AgentEnd   = "<!-- smitten:end -->"
)

var agentRules = []string{
	"Run `smitten start-here` first for the command and `smitten skills list` for the skill; `smitten <thing> man` for detail.",
	"Put every argument in double quotes: `smitten extract \"path/to/old file.docx\"`.",
	"Write a doc in its workspace from the start, so the person can watch it and stop you early. A temporary folder is for a check. When a draft has to start in one, say so first.",
	"Run `smitten vet <doc>` after every edit.",
	"Before the person sees a change, have one cheap agent read it as a gate, unasked: `smit-reviewer-gate-skeptic` (words), `-layout` (look) or `-combined` (both). Then only the readers the change touches. Steps: \"The gate\" in `smitten skills show iterate`.",
	"When the person points at a problem, ask yourself why three or four times, then make the smallest change that fixes the cause, even when that is a big one. Asked for a door, do not build a barn. Do not just say yes, to the person or to a reader: when you see it another way, say so in a line. Take a minute for it, not a day.",
	"Never invent content. A fix never adds a fact the workspace did not supply (policy, a time, a number, a price, a date, a contact, safety wording): leave a `TODO:` line and ask.",
	"With no `--out`, export writes to the workspace's `exports/` folder. `--out` can name any other folder, never the workspace folder or one of its source folders.",
	"Headings and body text are never colored, and a section never writes a color literal (`rgb(`, `luma(`, `cmyk(`): the theme and `colors` in manuscript.smit.json own the colors.",
	"Author files are Typst. They never call `image(`, `read(`, `json(`, `yaml(`, `csv(`, `toml(`, `xml(`, `cbor(` or `plugin(`, and never `#import`. Pictures go through `#pic`, and a QR code is `#pic(\"qr:URL\")` or `#qr(url)`. vet reports a breach as `unsafe-code`.",
	"In Typst a `;` right after `#call(...)[...]` is swallowed. Write `\\;`.",
}

// AgentBlock is the text install agent keeps in an agent file: the fence lines, the command tree
// as the first thing an agent reads, and the rules between them, ending in a newline.
func AgentBlock() string {
	var b strings.Builder
	b.WriteString(AgentBegin + "\n## smitten\n\n```\n" + CommandTree() + "```\n\n")
	for _, r := range agentRules {
		b.WriteString("- " + r + "\n")
	}
	b.WriteString(AgentEnd + "\n")
	return b.String()
}
