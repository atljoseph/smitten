// Package qr is the qr group: encode writes a link as a QR code PNG and decode reads one back to
// its link. A doc draws one with the #qr() call, made at export by internal/assemble.
package qr

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"

	"docsmith/internal/cli"
	"docsmith/internal/extract"
	"docsmith/internal/fsutil"
	iqr "docsmith/internal/qr"
	"docsmith/internal/settings"
)

// Flags is the flag table of qr decode.
var Flags = []cli.Flag{
	{Name: "json", Type: "bool", Default: "false", Text: "print one compact JSON object {link}"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smith.json (not read; every command takes it)"},
}

// EncodeFlags is the flag table of qr encode.
var EncodeFlags = []cli.Flag{
	{Name: "out", Type: "string", Default: "", Text: "the PNG file to write; required, and the only place anything is written"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smith.json (not read; every command takes it)"},
}

// RunEncode writes the text as a QR code PNG to --out.
func RunEncode(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("qr encode", EncodeFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("qr encode: %v", err)
		return 2
	}
	out := fs.Lookup("out").Value.String()
	if out == "" {
		c.Errf("qr encode: --out <file.png> is required: use qr encode <text> --out <file.png>")
		return 2
	}
	if len(pos) != 1 {
		c.Errf("qr encode: use qr encode <text> --out <file.png>")
		return 2
	}
	png, err := iqr.Encode(pos[0])
	if err != nil {
		c.Errf("qr encode: %v", err)
		return 2
	}
	out = settings.AbsFrom(c.HomeDir, c.WorkDir, out)
	if err := fsutil.WriteAtomic(out, png); err != nil {
		c.Errf("qr encode: cannot write %s: %v", out, err)
		return 1
	}
	c.Outf("%s", out)
	return 0
}

// RunDecode decodes.
func RunDecode(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("qr decode", Flags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("qr decode: %v", err)
		return 2
	}
	if len(pos) != 1 {
		c.Errf("qr decode: use qr decode <image>")
		return 2
	}
	data, err := os.ReadFile(pos[0])
	if err != nil {
		c.Errf("qr decode: cannot open %s: %v", pos[0], err)
		return 2
	}
	u, err := iqr.Decode(data, extract.Defaults.Limits.MaxPixels)
	if errors.Is(err, iqr.ErrNotImage) {
		c.Errf("qr decode: %s is not an image docsmith can read (PNG, JPEG or GIF)", pos[0])
		return 1
	}
	if u == "" {
		c.Errf("qr decode: no QR code found in %s", pos[0])
		return 1
	}
	if fs.Lookup("json").Value.String() == "true" {
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(struct {
			Link string `json:"link"`
		}{u}); err != nil {
			c.Errf("qr decode: %v", err)
			return 2
		}
		c.Stdout.Write(b.Bytes())
		return 0
	}
	c.Outf("%s", u)
	return 0
}
