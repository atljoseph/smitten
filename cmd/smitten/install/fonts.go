package install

import (
	"errors"
	"path/filepath"

	"smitten/internal/cli"
	"smitten/internal/fonts"
	"smitten/internal/session"
	"smitten/internal/settings"
	"smitten/internal/tools"
)

// FontsFlags is the flag table of install fonts.
var FontsFlags = []cli.Flag{
	{Name: "extra", Type: "bool", Default: "false", Text: "download the extra fonts too"},
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder: put the font in its fonts/ folder, so it goes where the workspace goes; without it the font goes in your own fonts folder, which every workspace shares"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
}

// RunFonts is install fonts: it downloads the fonts named, or the basic set when none is, with --extra the
// extra fonts too, and prints the folder of each one.
func RunFonts(args []string, c cli.IO) int {
	const cmd = "install fonts"
	fs := cli.NewFlagSet(cmd, FontsFlags)
	names, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	for _, n := range names {
		if !settings.ValidFontName(n) {
			c.Errf("%s: %q is not the name of a font, such as Inter", cmd, n)
			return 2
		}
	}
	if len(names) == 0 {
		for _, f := range fonts.Set {
			names = append(names, f.Name)
		}
	}
	if fs.Lookup("extra").Value.String() == "true" {
		for _, f := range fonts.Extra {
			names = append(names, f.Family)
		}
	}
	ws := fs.Lookup("workspace").Value.String()
	s, err := session.Open(c, session.Options{Workspace: ws, Config: fs.Lookup("config").Value.String(), NeedWorkspace: ws != ""})
	if err != nil {
		return session.Fail(c, err)
	}
	dir := s.Home.Fonts
	if ws != "" {
		dir = filepath.Join(s.Workspace, tools.WorkspaceFonts)
	}
	code := 0
	for _, n := range names {
		got, err := fonts.Get(n, dir)
		switch {
		case errors.Is(err, fonts.ErrUnknown):
			c.Errf("%s: Google Fonts has no font named %q. A name of more than one word needs quotes, and the names are at https://fonts.google.com. smitten's own are: %s", cmd, n, fonts.SetNames())
			code = 1
		case err != nil:
			c.Errf("%s: could not download %s, and nothing was written: %v", cmd, fonts.Family(n), err)
			code = 1
		case got.Have:
			c.Outf("%s was there already: %s", fonts.Family(n), filepath.ToSlash(got.Folder))
		default:
			c.Outf("%s is ready: %s", fonts.Family(n), filepath.ToSlash(got.Folder))
			if got.Newer {
				c.Errf("note: the version of %s that smitten knows is gone from Google Fonts, so this is today's version. A document may break its lines in other places.", fonts.Family(n))
			}
		}
	}
	return code
}
