// Package convert is the image convert command: it makes a PNG or a JPEG from one picture file, at the
// width asked for, and cuts a part out of it. Typst draws the picture; Go writes the JPEG. It needs no
// workspace, and it writes one file, the one the caller names.
package convert

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif" // the formats whose size is read
	"image/jpeg"
	_ "image/png" // the formats whose size is read
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	_ "golang.org/x/image/webp" // the formats whose size is read

	"smitten/cmd/smitten/gallery"
	"smitten/internal/cli"
	"smitten/internal/fsutil"
	"smitten/internal/settings"
	"smitten/internal/tools"
)

// Flags is the flag table.
var Flags = []cli.Flag{
	{Name: "out", Type: "string", Default: "", Text: "the file to write, .png, .jpg or .jpeg; required, and the only place anything is written"},
	{Name: "width", Type: "string", Default: "", Text: "how many pixels wide the new picture is, 1 to 10000; the height follows. Required for an SVG; any other picture keeps its own pixels if omitted"},
	{Name: "crop", Type: "string", Default: "", Text: "the part to keep, \"<left>,<top>,<width>,<height>\", each in percent of the picture: \"0,0,100,50\" is the top half, \"25,25,50,50\" the middle. --width is the width of that part"},
	{Name: "quality", Type: "string", Default: "", Text: "for a jpg: 1 to 100, " + strconv.Itoa(jpegQuality) + " if omitted; lower is a smaller file that looks worse. A png loses nothing and takes no quality"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json; the fonts folder beside it is read, for the words in an SVG"},
}

const (
	jpegQuality = 90
	maxWidth    = 10000
	maxPixels   = 100_000_000 // a very tall picture is within maxWidth and would still fill the memory
	usage       = "use image convert <file> --out <file.png or .jpg> [--width <pixels>] [--crop <left,top,width,height>] [--quality <1-100>]"
)

// kinds are the pictures it reads, by the end of the file name.
var kinds = map[string]bool{".svg": true, ".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true}

// job is one picture to make.
type job struct {
	body    []byte
	kind    string     // the end of the file name, .svg
	width   int        // 0 keeps the picture's own pixels
	pixelW  int        // the picture's own pixels; 0 for an SVG, which has none
	pixelH  int        // as pixelW
	crop    [4]float64 // left, top, width and height, each a part of 1
	jpeg    bool       // else a PNG
	quality int
	config  string
}

// Run is image convert.
func Run(args []string, c cli.IO) int {
	stop := func(code int, format string, a ...any) int {
		c.Errf("image convert: "+format, a...)
		return code
	}
	fs := cli.NewFlagSet("image convert", Flags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		return stop(2, "%v", err)
	}
	str := func(n string) string { return fs.Lookup(n).Value.String() }
	if len(pos) != 1 {
		return stop(2, "give one picture file; %s", usage)
	}
	if str("out") == "" {
		return stop(2, "--out is required; %s", usage)
	}
	in := settings.AbsFrom(c.HomeDir, c.WorkDir, pos[0])
	out := settings.AbsFrom(c.HomeDir, c.WorkDir, str("out"))
	j := job{kind: strings.ToLower(filepath.Ext(in)), crop: [4]float64{0, 0, 1, 1}, quality: jpegQuality, config: str("config")}
	if !kinds[j.kind] {
		return stop(2, "%s is not a picture it reads (svg, png, jpg, jpeg, gif or webp)", in)
	}
	switch strings.ToLower(filepath.Ext(out)) {
	case ".png":
	case ".jpg", ".jpeg":
		j.jpeg = true
	default:
		return stop(2, "--out must end in .png, .jpg or .jpeg, not %q", filepath.Base(out))
	}
	if v := str("width"); v != "" {
		if j.width, err = strconv.Atoi(v); err != nil || j.width < 1 || j.width > maxWidth {
			return stop(2, "--width must be a whole number of pixels from 1 to %d, not %q", maxWidth, v)
		}
	} else if j.kind == ".svg" {
		return stop(2, "an SVG has no pixels of its own, so --width <pixels> is required; %s", usage)
	}
	if v := str("crop"); v != "" {
		if j.crop, err = parseCrop(v); err != nil {
			return stop(2, "%v", err)
		}
	}
	if v := str("quality"); v != "" {
		if !j.jpeg {
			return stop(2, "--quality is for a jpg; a png loses nothing, so make it smaller with --width")
		}
		if j.quality, err = strconv.Atoi(v); err != nil || j.quality < 1 || j.quality > 100 {
			return stop(2, "--quality must be a whole number from 1 to 100, not %q", v)
		}
	}
	if j.body, err = os.ReadFile(in); err != nil {
		return stop(2, "cannot read %s: %v", in, err)
	}
	if a, err := os.Stat(in); err == nil {
		if b, err := os.Stat(out); err == nil && os.SameFile(a, b) {
			return stop(2, "--out is the picture itself; name another file, so the original stays")
		}
	}
	if j.kind != ".svg" {
		size, _, err := image.DecodeConfig(bytes.NewReader(j.body))
		if err != nil {
			return stop(1, "%s: it cannot be read as a picture: %v", in, err)
		}
		if size.Width*size.Height > maxPixels {
			return stop(1, "%s has %d x %d pixels, more than it can take", in, size.Width, size.Height)
		}
		j.pixelW, j.pixelH = size.Width, size.Height
	}
	made, code, err := j.make(c)
	if err != nil {
		return stop(code, "%s: %v", in, err)
	}
	if err := fsutil.WriteAtomic(out, made); err != nil {
		return stop(1, "cannot write %s: %v", out, err)
	}
	c.Outf("%s", out)
	return 0
}

// parseCrop reads the four percents of --crop as parts of 1.
func parseCrop(v string) (part [4]float64, err error) {
	bad := fmt.Errorf("--crop must be \"<left>,<top>,<width>,<height>\" in percent, such as \"0,0,100,50\" for the top half, and stay inside the picture; not %q", v)
	fields := strings.Split(v, ",")
	if len(fields) != 4 {
		return part, bad
	}
	for i, f := range fields {
		n, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(f), "%"), 64)
		if err != nil || math.IsNaN(n) || n < 0 || n > 100 {
			return part, bad
		}
		part[i] = n / 100
	}
	const hair = 1e-9 // 33.3 + 66.7 is a hair over 100 in floating point
	if part[2] == 0 || part[3] == 0 || part[0]+part[2] > 1+hair || part[1]+part[3] > 1+hair {
		return part, bad
	}
	return part, nil
}

// source is the page Typst draws: as large as the new picture, one pixel to a point. The file goes in under
// a name of our own, so no letter of the caller's file name reaches this text. A photo that says it is turned
// (EXIF) is drawn upright, so its own width is then the height of the stored pixels.
//
// The picture must end on whole pixels, or its last row is half clear. With a width, the part kept is made
// whole and the picture is stretched to it, by less than a pixel. With none, the picture keeps its own pixels
// and the cuts move to the nearest one.
const source = `#let (file, width, pixels, crop, most) = json("job.json")
#set page(width: auto, height: auto, margin: 0pt, fill: none)
#context {
  let own = measure(image(file))
  let shape = own.height / own.width
  let (left, top, cw, ch) = crop
  let (full, x, y, w, h) = if width > 0 {
    let h = calc.max(1, calc.round(width / cw * shape * ch))
    let full = (width / cw, h / ch)
    (full, full.at(0) * left, full.at(1) * top, width, h)
  } else {
    let full = if (shape > 1) != (pixels.at(1) > pixels.at(0)) { pixels.rev() } else { pixels }
    let cut(size, from, part) = {
      let a = calc.min(calc.round(size * from), size - 1)
      (a, calc.max(1, calc.min(calc.round(size * (from + part)), size) - a))
    }
    let ((x, w), (y, h)) = (cut(full.at(0), left, cw), cut(full.at(1), top, ch))
    (full, x, y, w, h)
  }
  assert(w * h <= most and full.at(0) * full.at(1) <= 4 * most, message: "the new picture would be too large; ask for a smaller --width")
  box(width: w * 1pt, height: h * 1pt, clip: true, place(std.top + std.left, dx: -x * 1pt, dy: -y * 1pt, image(file, width: full.at(0) * 1pt, height: full.at(1) * 1pt, fit: "stretch")))
}
`

// make draws the picture and gives the bytes of the new file, or the exit code and what went wrong.
func (j job) make(c cli.IO) ([]byte, int, error) {
	cfg, err := settings.UserConfigPath(j.config, c.HomeDir, c.WorkDir, c.ConfigDir)
	if err != nil {
		return nil, 2, err
	}
	m, err := gallery.Open(c)
	if err != nil {
		return nil, 2, err
	}
	defer m.Close()
	data := fmt.Sprintf(`{"file":"in%s","width":%d,"pixels":[%d,%d],"crop":[%v,%v,%v,%v],"most":%d}`,
		j.kind, j.width, j.pixelW, j.pixelH, j.crop[0], j.crop[1], j.crop[2], j.crop[3], maxPixels)
	if err := gallery.Write(m.Dir, map[string][]byte{"in" + j.kind: j.body, "job.json": []byte(data), "main.typ": []byte(source)}); err != nil {
		return nil, 1, err
	}
	home := tools.Home{Env: c.Env, Executable: c.Executable, Temp: c.TempDir, Fonts: tools.UserFonts(cfg)}
	to := filepath.Join(m.Dir, "out.png")
	args := append([]string{"--format", "png", "--ppi", "72"}, tools.FontArgs(home.FontDirs(""))...)
	if err := m.Compile(filepath.Join(m.Dir, "main.typ"), to, args...); err != nil {
		return nil, 1, reason(err)
	}
	png, err := os.ReadFile(to)
	if err != nil || !j.jpeg {
		return png, 1, err
	}
	drawn, _, err := image.Decode(bytes.NewReader(png))
	if err != nil {
		return nil, 1, err
	}
	// a JPEG has no see-through: what was clear is white
	flat := image.NewRGBA(drawn.Bounds())
	draw.Draw(flat, flat.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(flat, flat.Bounds(), drawn, drawn.Bounds().Min, draw.Over)
	var b bytes.Buffer
	err = jpeg.Encode(&b, flat, &jpeg.Options{Quality: j.quality})
	return b.Bytes(), 1, err
}

// reason is the line of Typst's message that says what is wrong with the picture. The rest points into the
// source above, which the caller never sees.
func reason(err error) error {
	for _, l := range strings.Split(err.Error(), "\n") {
		if s, ok := strings.CutPrefix(strings.TrimSpace(l), "error: "); ok {
			return fmt.Errorf("%s", strings.TrimPrefix(s, "assertion failed: "))
		}
	}
	return err
}
