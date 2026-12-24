package gendocs

import (
	"strings"

	"docsmith/internal/settings"
)

// AssetsMan is the man text of assets: the assets setting, the assets.smith.json file, and the
// commands that list and make both and the pictures and QR codes in them.
func AssetsMan() string {
	var b strings.Builder
	b.WriteString("# Assets\n\nAn assets folder holds the pictures a doc draws with `#pic(\"alias/file.png\")`. A folder is named by an alias, declared in the `assets` setting.\n")
	b.WriteString("\n`docsmith assets list [--workspace <name> | --all-workspaces] [--doc <doc>[/<version>]]` prints the folders by tier (global `user.smith.json`, workspace `work.smith.json`, doc `doc.smith.json`, manuscript `manuscript.smith.json`; a tier only when it holds something), each with its alias, folder, how many images and how many entries of `assets.smith.json` it holds. `docsmith assets new <alias> <folder> [--doc <doc>[/<version>]]` makes the folder when it is missing, with an empty `assets.smith.json` (an existing one is kept), and adds the alias to `work.smith.json`, or with `--doc` to `doc.smith.json` or `manuscript.smith.json`, the path relative to that file. A reserved alias or one the file already declares exits 1 and nothing is written.\n")
	b.WriteString("\n## The assets setting\n\n")
	if kd, ok := settings.KeyDocFor("assets"); ok {
		b.WriteString("Type: " + kd.Type + ".\n\n" + kd.Text + "\n")
		for _, n := range kd.Notes {
			b.WriteString("\n- " + n)
		}
		b.WriteString("\n")
		for _, s := range kd.Sub {
			b.WriteString("\n#### " + s.Name + "\n\nType: " + s.Type + ".\n\n" + s.Text + "\n")
		}
	}
	b.WriteString("\n" + strings.Replace(assetsFileSection(), "## assets.smith.json", "## The assets.smith.json file", 1))
	b.WriteString("\n## Pictures and QR codes\n\nThe pictures in these folders are listed, shown, added, updated and removed with `docsmith image` (`docsmith image man`); the QR codes in the manuscripts are listed with `docsmith qr list` (`docsmith qr man`).\n")
	return b.String()
}
