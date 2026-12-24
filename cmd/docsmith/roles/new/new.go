// Package new is the roles new command.
package new

import (
	"docsmith/internal/catalog"
	"docsmith/internal/cli"
	"docsmith/starters"
)

// Flags is the flag table: the new-command flags plus --type.
var Flags = append(catalog.NewFlags("role", "a built-in one (smith-role-reviewer-fact-checker, smith-role-proofreader-intake, smith-role-proofreader-update, smith-role-proofreader-edit, smith-role-iterator-strunk-and-white or smith-role-iterator-plain-spoken)"),
	cli.Flag{Name: "doc", Type: "string", Default: "", Text: "write the role in this doc's own roles/ folder, so only that doc finds it; left off, it goes in the workspace's rolesDir for every doc"},
	cli.Flag{Name: "type", Type: "string", Default: "", Text: "the type of the role: reviewer, proofreader or iterator; optional, but when given the donor must be a role of that type and the donor list is held to that type"})

// Run writes roles/<name>.json in the workspace, or in a doc with --doc.
func Run(args []string, c cli.IO) int {
	return catalog.RunNew("roles new", starters.Roles, Flags, args, c)
}
