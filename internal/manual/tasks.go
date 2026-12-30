package manual

import "strings"

// Task is one line of the table start-here prints: what a person wants, and the command for it.
type Task struct {
	Want, Command string
}

// TaskList is the common tasks, in the order a doc meets them. A test in cmd/smitten checks that
// each command exists.
var TaskList = []Task{
	{"See what is here", "smitten docs list"},
	{"Find words in the docs", "smitten search <words>"},
	{"Start a doc", "smitten docs new <doc> --as v1"},
	{"Bring in an old file", "smitten skills show intake"},
	{"Change a doc", "smitten skills show iterate"},
	{"Check a doc for problems", "smitten vet <doc>"},
	{"Have readers look at it", "smitten skills show review"},
	{"See if a request was fixed", "smitten reviews show <doc> <version> <run>"},
	{"Look at the pages", "smitten export <doc> --preview"},
	{"Make the finished files", "smitten export <doc>"},
	{"Open a finished doc, or any file", "smitten open <doc>"},
	{"Change the look", "smitten themes man"},
	{"See where a setting comes from", "smitten config <doc>"},
	{"Change a setting", "smitten config list"},
	{"Start a new draft", "smitten docs new <doc> --as v2 --from v1"},
	{"Approve a version as final", "smitten skills show approve"},
}

// Tasks is TaskList as aligned text.
func Tasks() string {
	wide := 0
	for _, t := range TaskList {
		wide = max(wide, len(t.Want))
	}
	var b strings.Builder
	b.WriteString("Common tasks\n\n")
	for _, t := range TaskList {
		b.WriteString("  " + t.Want + strings.Repeat(" ", wide-len(t.Want)+2) + t.Command + "\n")
	}
	b.WriteString("\nPut every argument in double quotes, a path most of all: smitten open --file \"path/to/my file.pdf\"\n")
	b.WriteString("\nEvery command\n")
	return b.String()
}
