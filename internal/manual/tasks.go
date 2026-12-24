package manual

import "strings"

// Task is one line of the table start-here prints: what a person wants, and the command for it.
type Task struct {
	Want, Command string
}

// TaskList is the common tasks, in the order a doc meets them. A test in cmd/docsmith checks that
// each command exists.
var TaskList = []Task{
	{"See what is here", "docsmith docs list"},
	{"Start a doc", "docsmith docs new <doc> --as v1"},
	{"Bring in an old file", "docsmith skills show intake"},
	{"Change a doc", "docsmith skills show iterate"},
	{"Check a doc for problems", "docsmith vet <doc>"},
	{"Have readers look at it", "docsmith skills show review"},
	{"See if a request was fixed", "docsmith reviews show <doc> <version> <run>"},
	{"Look at the pages", "docsmith export <doc> --preview"},
	{"Make the finished files", "docsmith export <doc>"},
	{"Change the look", "docsmith themes man"},
	{"See where a setting comes from", "docsmith config <doc>"},
	{"Start a new draft", "docsmith docs new <doc> --as v2 --from v1"},
	{"Approve a version as final", "docsmith skills show approve"},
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
	b.WriteString("\nEvery command\n")
	return b.String()
}
