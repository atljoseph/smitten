package manual

import "strings"

// AgentBegin and AgentEnd are the two lines that fence the block docsmith install agent owns in
// an agent file (CLAUDE.md). Everything outside them belongs to the user.
const (
	AgentBegin = "<!-- docsmith:begin (written by docsmith install agent; edit outside these lines) -->"
	AgentEnd   = "<!-- docsmith:end -->"
)

var agentRules = []string{
	"Run `docsmith start-here` first to find the command for a task and `docsmith skills list` for the skill that runs it; `docsmith <thing> man` for detail.",
	"Run `docsmith vet <doc>` after every edit.",
	"Never invent content. A fix never adds a fact the workspace did not supply (policy, a time, a number, a price, a date, a contact, safety wording): leave a `TODO:` line and ask.",
	"With no `--out`, export writes to the workspace's `exports/` folder. `--out` can name any other folder, such as a temporary one for a check, but never the workspace folder or one of its source folders.",
	"Headings and body text are never colored, and a section never writes a color literal (`rgb(`, `luma(`, `cmyk(`): the theme and `colors` in manuscript.smith.json own the colors.",
	"Author files are Typst. They never call `image(`, `read(`, `json(`, `yaml(`, `csv(`, `toml(`, `xml(`, `cbor(` or `plugin(`, and never `#import`. Pictures go through `#pic`, and a QR code is `#pic(\"qr:URL\")` or `#qr(url)`. vet reports a breach as `unsafe-code`.",
	"In Typst markup a `;` right after `#call(...)[...]` is swallowed. Write `\\;`.",
}

// AgentBlock is the text install agent keeps in an agent file: the fence lines, the command tree
// as the first thing an agent reads, and the rules between them, ending in a newline.
func AgentBlock() string {
	var b strings.Builder
	b.WriteString(AgentBegin + "\n## docsmith\n\n```\n" + CommandTree() + "```\n\n")
	for _, r := range agentRules {
		b.WriteString("- " + r + "\n")
	}
	b.WriteString(AgentEnd + "\n")
	return b.String()
}
