package docsmith

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	gendocs "docsmith/cmd/docsmith/gendocs"
	"docsmith/internal/cli"
	"docsmith/internal/names"
)

// exitError carries the exit code of a command that has already printed its own message.
type exitError struct{ code int }

func (e exitError) Error() string { return fmt.Sprintf("exit %d", e.code) }

const (
	startLine  = "Not sure where to start? Run docsmith start-here."
	helpLine   = "Every command takes --help."
	manFooter  = "Run docsmith man for the full manual, or docsmith <thing> man for one part."
	annUsage   = "usage" // the usage text of a command, as the tables hold it
	annGroup   = "group" // a command that only holds verbs
	annJSON    = "json"  // the shape of a command's --json output
	annFlat    = "flat"  // a command whose verbs are listed with their sub-verbs: export formats list
	completion = "completion"
)

func groupID(title string) string { return strings.ToLower(title) }

// newRoot builds the cobra tree from the tables: every heading is a cobra command group, every
// group, sub-list and verb a command. Each verb's flags come from its table, so cobra parses and
// documents them, and the command's own function runs with them.
func newRoot(c cli.IO) *cobra.Command {
	cobra.EnableCommandSorting = false
	root := &cobra.Command{Use: "docsmith", Short: "Turns documents written in Typst into finished files", SilenceErrors: true, SilenceUsage: true, DisableAutoGenTag: true}
	root.SetOut(c.Stdout)
	root.SetErr(c.Stderr)
	if c.Stdin != nil {
		root.SetIn(c.Stdin)
	}
	root.Flags().Bool("version", false, "print docsmith's version, build time and system, as docsmith version does")
	root.RunE = func(cmd *cobra.Command, args []string) error {
		if v, _ := cmd.Flags().GetBool("version"); v {
			return exitCode(runVersion(nil, c))
		}
		c.Errf("%s", rootHelp(root))
		return exitError{2}
	}
	root.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		return fmt.Errorf("%s: %w", cmd.CommandPath(), err)
	})
	help := &cobra.Command{Use: "help [command]", Hidden: true, DisableFlagParsing: true, Run: func(cmd *cobra.Command, args []string) { // docsmith help <command>
		target, _, err := root.Find(args)
		if err != nil || target == nil {
			target = root
		}
		_ = target.Help()
	}}
	root.SetHelpCommand(help)
	root.SetHelpFunc(func(cmd *cobra.Command, _ []string) {
		out := cmd.OutOrStdout()
		if cmd == root {
			fmt.Fprintln(out, rootHelp(root))
			return
		}
		fmt.Fprint(out, cmdHelp(cmd))
	})
	for _, h := range helpGroups {
		root.AddGroup(&cobra.Group{ID: groupID(h.Title), Title: h.Title})
	}
	root.SetCompletionCommandGroupID(groupID("Utilities"))
	for _, h := range helpGroups {
		for _, n := range h.Names {
			top := topCommand(n, c)
			top.GroupID = groupID(h.Title)
			root.AddCommand(top)
		}
	}
	root.InitDefaultCompletionCmd()
	for _, c := range root.Commands() {
		if c.Name() != completion {
			continue
		}
		c.Short = "Prints a script that lets your shell complete docsmith commands with Tab"
		for _, sh := range c.Commands() {
			sh.Short = "Prints the " + sh.Name() + " script that completes docsmith commands with Tab"
		}
	}
	return root
}

func exitCode(code int) error {
	if code == 0 {
		return nil
	}
	return exitError{code}
}

// leaf makes the cobra command of one table entry.
func leaf(use string, cm command, c cli.IO) *cobra.Command {
	cmd := &cobra.Command{Use: use, Short: cm.Summary, Long: cm.Detail, Args: cobra.ArbitraryArgs, Annotations: map[string]string{annUsage: cm.Usage, annJSON: cm.JSONShape}}
	cmd.Flags().SortFlags = false
	for _, f := range cm.Flags {
		if f.Type == "bool" {
			cmd.Flags().Bool(f.Name, f.Default == "true", f.Text)
		} else {
			cmd.Flags().String(f.Name, f.Default, f.Text)
		}
	}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		names.StartRun(c.Stderr)
		return exitCode(cm.Run(legacyArgs(cmd, args), c))
	}
	return cmd
}

// legacyArgs gives a command's function what cobra parsed as the arguments it reads: each flag
// that was set as --name=value, then the positional arguments.
func legacyArgs(cmd *cobra.Command, args []string) []string {
	var out []string
	cmd.Flags().Visit(func(f *pflag.Flag) {
		if f.Name != "help" {
			out = append(out, "--"+f.Name+"="+f.Value.String())
		}
	})
	if slices.ContainsFunc(args, func(a string) bool { return strings.HasPrefix(a, "-") }) {
		out = append(out, "--")
	}
	return append(out, args...)
}

// addVerbs makes the commands under a table entry named path, one level at a time: "fonts list"
// is a fonts command holding a list command.
func addVerbs(parent *cobra.Command, path string, verbs []string, c cli.IO) {
	for _, v := range verbs {
		words := strings.Fields(v)
		at := parent
		for i, w := range words {
			child := childNamed(at, w)
			if child == nil {
				if i == len(words)-1 {
					child = leaf(w, commands[path+" "+v], c)
				} else {
					child = holder(w, strings.TrimSpace(path+" "+strings.Join(words[:i+1], " ")), c)
				}
				at.AddCommand(child)
			}
			at = child
		}
	}
}

func childNamed(cmd *cobra.Command, name string) *cobra.Command {
	for _, ch := range cmd.Commands() {
		if ch.Name() == name {
			return ch
		}
	}
	return nil
}

// holder is a command that only holds verbs (docs, themes fonts): bare, or with an unknown word,
// it says what the verbs are and exits 2.
func holder(name, path string, c cli.IO) *cobra.Command {
	h := &cobra.Command{Use: name, Args: cobra.ArbitraryArgs, Annotations: map[string]string{annGroup: "1"}}
	h.FParseErrWhitelist.UnknownFlags = true // a flag on a bare group gets the usage, not a flag error
	h.RunE = func(cmd *cobra.Command, args []string) error {
		if len(args) > 0 {
			c.Errf("unknown verb %q for %s", args[0], strings.TrimPrefix(cmd.CommandPath(), "docsmith "))
		}
		c.Errf("%s", strings.TrimRight(usageBlock(cmd), "\n"))
		return exitError{2}
	}
	return h
}

// fixHolders sets the usage and the summary of cmd, if it holds verbs, and of each holder under it.
func fixHolders(cmd *cobra.Command) {
	for _, ch := range cmd.Commands() {
		fixHolders(ch)
	}
	for _, ch := range []*cobra.Command{cmd} {
		if ch.Annotations[annGroup] != "1" {
			continue
		}
		path := strings.TrimPrefix(ch.CommandPath(), "docsmith ")
		var names []string
		for _, g := range ch.Commands() {
			names = append(names, g.Name())
		}
		if len(names) == 1 {
			ch.Annotations[annUsage] = ch.Commands()[0].Annotations[annUsage]
		} else {
			ch.Annotations[annUsage] = path + " <" + strings.Join(names, "|") + ">"
		}
		if ch.Short == "" {
			ch.Short = "The " + ch.Name() + " verbs of " + strings.TrimPrefix(ch.Parent().CommandPath(), "docsmith ") + ": " + strings.Join(names, ", ") + "."
		}
	}
}

// topCommand makes one top-level command: a group of verbs, a command that takes a doc and also
// has verbs, or a plain command.
func topCommand(n string, c cli.IO) *cobra.Command {
	if g, ok := groups[n]; ok {
		h := holder(n, n, c)
		h.Short = g.Summary
		h.Long = groupDetail[n]
		addVerbs(h, n, g.Verbs, c)
		fixHolders(h)
		return h
	}
	cmd := leaf(n, commands[n], c)
	if s, ok := subs[n]; ok {
		cmd.Annotations[annFlat] = "1"
		addVerbs(cmd, n, s.Verbs, c)
		fixHolders(cmd)
	}
	return cmd
}

// usageBlock is the usage of a command and of every verb under it that runs.
func usageBlock(cmd *cobra.Command) string {
	var b strings.Builder
	fmt.Fprintf(&b, "usage: docsmith %s\n", usageOf(cmd))
	var walk func(*cobra.Command)
	walk = func(x *cobra.Command) {
		for _, ch := range x.Commands() {
			if ch.Hidden || ch.Name() == "help" {
				continue
			}
			if ch.Annotations[annGroup] != "1" && ch.Runnable() {
				fmt.Fprintf(&b, "  docsmith %s\n", usageOf(ch))
			}
			walk(ch)
		}
	}
	if len(cmd.Commands()) > 1 || cmd.Annotations[annGroup] != "1" {
		walk(cmd)
	}
	return b.String()
}

func usageOf(cmd *cobra.Command) string {
	if u := cmd.Annotations[annUsage]; u != "" {
		return u
	}
	return strings.TrimSuffix(strings.TrimPrefix(cmd.UseLine(), "docsmith "), " [flags]")
}

// cmdHelp is the help of one command: its summary, its usage, its verbs and its flags.
func cmdHelp(cmd *cobra.Command) string {
	var b strings.Builder
	if cmd.Short != "" {
		b.WriteString(cmd.Short + "\n\n")
	}
	if cmd.Long != "" {
		b.WriteString(cmd.Long + "\n\n")
	}
	b.WriteString(usageBlock(cmd))
	var fl strings.Builder
	cmd.LocalFlags().VisitAll(func(f *pflag.Flag) {
		name := "--" + f.Name
		switch {
		case f.Name == "help":
			name = "-h, --help"
		case f.Value.Type() != "bool":
			name += " <" + f.Value.Type() + ">"
		}
		def := ""
		if f.DefValue != "" && f.DefValue != "false" && f.Name != "help" {
			def = " (default " + f.DefValue + ")"
		}
		fmt.Fprintf(&fl, "  %s\n      %s%s\n", name, f.Usage, def)
	})
	if fl.Len() > 0 {
		b.WriteString("\nflags:\n" + fl.String())
	}
	return b.String()
}

// verbList is what the help shows in brackets after a command: its verbs, or for a command that
// takes a doc as well, its verbs with their sub-verbs.
func verbList(cmd *cobra.Command) string {
	var out []string
	for _, ch := range cmd.Commands() {
		if ch.Hidden {
			continue
		}
		if cmd.Annotations[annFlat] == "1" && len(ch.Commands()) > 0 {
			for _, g := range ch.Commands() {
				out = append(out, ch.Name()+" "+g.Name())
			}
			continue
		}
		out = append(out, ch.Name())
	}
	return strings.Join(out, ", ")
}

// rootHelp is docsmith --help: the pointers, then each heading with its commands.
func rootHelp(root *cobra.Command) string {
	var b strings.Builder
	b.WriteString("usage: docsmith <command> [arguments]\n\n" + startLine + "\n" + helpLine + "\n")
	for _, h := range helpGroups {
		fmt.Fprintf(&b, "\n%s\n", h.Title)
		for _, cmd := range topsOf(root, h) {
			line := fmt.Sprintf("  %-13s %s", cmd.Name(), cmd.Short)
			if v := verbList(cmd); v != "" {
				line += " (" + v + ")"
			}
			b.WriteString(line + "\n")
		}
	}
	b.WriteString("\n" + manFooter)
	return b.String()
}

// topsOf lists the commands of a heading: the table's names in order, then any command cobra
// added to the same group (completion).
func topsOf(root *cobra.Command, h heading) []*cobra.Command {
	var out []*cobra.Command
	for _, n := range h.Names {
		if cmd := childNamed(root, n); cmd != nil {
			out = append(out, cmd)
		}
	}
	for _, cmd := range root.Commands() {
		if cmd.GroupID == groupID(h.Title) && !cmd.Hidden && !slices.Contains(out, cmd) {
			out = append(out, cmd)
		}
	}
	return out
}

// entries walks the tree for gendocs: every command that runs, and cobra's own completion
// (it only holds shells, but no other word documents it), under its heading, in help order.
func entries(root *cobra.Command) []gendocs.Entry {
	titles := map[string]string{}
	for _, h := range helpGroups {
		titles[groupID(h.Title)] = h.Title
	}
	var es []gendocs.Entry
	var walk func(cmd *cobra.Command, heading string)
	walk = func(cmd *cobra.Command, heading string) {
		if cmd.Annotations[annGroup] != "1" && (cmd.Runnable() || cmd.Name() == completion) {
			var fl []cli.Flag
			cmd.LocalFlags().VisitAll(func(f *pflag.Flag) {
				if f.Name != "help" {
					fl = append(fl, cli.Flag{Name: f.Name, Type: f.Value.Type(), Default: f.DefValue, Text: f.Usage})
				}
			})
			es = append(es, gendocs.Entry{Heading: heading, Name: strings.TrimPrefix(cmd.CommandPath(), "docsmith "), Summary: cmd.Short, Detail: cmd.Long, Usage: usageOf(cmd), JSONShape: cmd.Annotations[annJSON], Flags: fl})
		}
		for _, ch := range cmd.Commands() {
			if !ch.Hidden && ch.Name() != "help" {
				walk(ch, heading)
			}
		}
	}
	for _, h := range helpGroups {
		for _, cmd := range topsOf(root, h) {
			walk(cmd, titles[cmd.GroupID])
		}
	}
	return es
}

// oldManWord is true when args name the verb or command that was called manpage: the word
// "manpage" right after nothing or after a topic, before any flag.
func oldManWord(args []string) bool {
	var words []string
	for _, a := range args {
		if strings.HasPrefix(a, "-") {
			break
		}
		words = append(words, a)
	}
	for i, w := range words {
		if w == "manpage" && i <= 2 && (i == 0 || slices.Contains(topics(), strings.Join(words[:i], " "))) {
			return true
		}
	}
	return false
}

// Run runs one command through cobra and returns the exit code: 0, 1 or 2. A usage error, an
// unknown command or verb and a bare group are 2, as they always were.
func Run(args []string, c cli.IO) int {
	if args == nil {
		args = []string{}
	}
	if oldManWord(args) {
		c.Errf("unknown word %q: use man (docsmith man, docsmith <thing> man)", "manpage")
		return 2
	}
	root := newRoot(c)
	root.SetArgs(args)
	err := root.Execute()
	var ee exitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &ee):
		return ee.code
	}
	c.Errf("%s", err)
	if strings.HasPrefix(err.Error(), "unknown command") {
		c.Errf("%s", rootHelp(root))
	}
	return 2
}

func init() {
	gendocs.RootFlags = func() []cli.Flag {
		var fl []cli.Flag
		newRoot(cli.IO{Stdout: io.Discard, Stderr: io.Discard}).Flags().VisitAll(func(f *pflag.Flag) {
			if f.Name != "help" {
				fl = append(fl, cli.Flag{Name: f.Name, Type: f.Value.Type(), Default: f.DefValue, Text: f.Usage})
			}
		})
		return fl
	}
	gendocs.Commands = func() []gendocs.Entry {
		return entries(newRoot(cli.IO{Stdout: io.Discard, Stderr: io.Discard}))
	}
}
