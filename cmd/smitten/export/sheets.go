package export

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"smitten/internal/pdf"
	"smitten/internal/settings"
	"smitten/internal/tools"
)

//go:embed sheets.typ
var sheetsTyp []byte

// sheet is one side of paper and what goes on it. Every number is in points, from the top left.
type sheet struct {
	Width     float64    `json:"width"`
	Height    float64    `json:"height"`
	Pages     []placed   `json:"pages"`
	Bookmarks []bookmark `json:"bookmarks,omitempty"`
	Links     []sheetURL `json:"links,omitempty"`
}

type box struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// placed is a page of the finished PDF, counted from 1.
type placed struct {
	box
	Page int `json:"page"`
}

type bookmark struct {
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Level int     `json:"level"`
	Title string  `json:"title"`
}

// sheetURL is a link: to a web address, or to a spot in the document.
type sheetURL struct {
	box
	URL string `json:"url,omitempty"`
	To  *spot  `json:"to,omitempty"`
}

type spot struct {
	Page int     `json:"page"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
}

// layOut makes dest from the PDF file in the stage folder, with its pages placed on the sheets. The
// text stays text. For a format of settings.PageFiles it leaves a picture of each sheet in the stage folder, for
// makeTypst to move, and no dest.
func (j *job) layOut(stage, file, dest, format string, sheets []sheet) error {
	b, err := json.Marshal(map[string]any{"file": file, "sheets": sheets})
	if err != nil {
		return err
	}
	for name, data := range map[string][]byte{"_sheets.json": b, "_sheets.typ": sheetsTyp} {
		if err := os.WriteFile(filepath.Join(stage, name), data, 0o644); err != nil {
			return err
		}
	}
	args, pictures := []string{"compile", "--root", "."}, settings.PageFiles(format) != ""
	if pictures {
		args = append(append(args, pngArgs(float64(j.pagePixels()))...), "_sheets.typ", "out-{0p}.png")
	} else {
		args = append(args, "_sheets.typ", "sheets.pdf")
	}
	if _, stderr, err := tools.Run(j.typst, args, stage, j.s.c.Env, nil); err != nil {
		return fmt.Errorf("typst failed: %v\n%s", err, stderr)
	}
	if pictures {
		return nil
	}
	return moveFile(filepath.Join(stage, "sheets.pdf"), dest)
}

// sheet is the paper the pdf comes out on: --sheet, else the pdf's own setting. "" leaves the pages as
// they are.
func (j *job) sheet() string {
	if j.s.o.sheet != "" {
		return j.s.o.sheet
	}
	name, _ := j.res.Settings.OptionsFor("pdf")["sheet"].(string)
	return name
}

// finishPDF moves the PDF in the stage folder to dest, on the paper of sheet.
func (j *job) finishPDF(stage, file, dest string) error {
	from := filepath.Join(stage, file)
	paper, ok := settings.Sheets[j.sheet()]
	if !ok {
		return moveFile(from, dest)
	}
	d, err := pdf.Open(from)
	if err != nil {
		return err
	}
	sizes, marks, links := d.Sizes(), d.Bookmarks(), d.LinkBoxes()
	d.Close()
	sheets := fitSheets(paper, sizes, marks, links)
	if sheets == nil {
		return moveFile(from, dest)
	}
	return j.layOut(stage, file, dest, "pdf", sheets)
}

// fitSheets puts each page alone on a sheet of the paper, as large as fits and in the middle. Nothing is
// cut or stretched. A page the theme grew to the shape of the paper fills it (see settings.PageShape); one
// of other proportions leaves an even margin on two sides. The sheet turns
// for a wide page. It is nil when every page is the paper's size already.
func fitSheets(paper [2]float64, sizes [][2]float64, marks []pdf.Bookmark, links []pdf.LinkBox) []sheet {
	out := make([]sheet, len(sizes))
	scale := make([]float64, len(sizes))
	same := true
	for i, s := range sizes {
		w, h := paper[0], paper[1]
		if (s[0] > s[1]) != (w > h) {
			w, h = h, w
		}
		k := math.Min(w/s[0], h/s[1])
		same = same && math.Abs(w-s[0]) < 0.5 && math.Abs(h-s[1]) < 0.5
		scale[i] = k
		out[i] = sheet{Width: w, Height: h, Pages: []placed{{Page: i + 1, box: box{X: (w - k*s[0]) / 2, Y: (h - k*s[1]) / 2, Width: k * s[0], Height: k * s[1]}}}}
	}
	if same {
		return nil
	}
	// a spot on a page, on its sheet
	on := func(page int, x, y float64) (float64, float64) {
		p := out[page-1].Pages[0]
		return p.X + scale[page-1]*x, p.Y + scale[page-1]*y
	}
	for _, m := range marks {
		x, y := on(m.Page, m.X, m.Y)
		s := &out[m.Page-1]
		s.Bookmarks = append(s.Bookmarks, bookmark{X: x, Y: y, Level: m.Level, Title: m.Title})
	}
	for _, l := range links {
		x, y := on(l.Page, l.X, l.Y)
		k := scale[l.Page-1]
		u := sheetURL{box: box{X: x, Y: y, Width: k * l.Width, Height: k * l.Height}, URL: l.URL}
		if l.URL == "" {
			tx, ty := on(l.ToPage, l.ToX, l.ToY)
			u.To = &spot{Page: l.ToPage, X: tx, Y: ty}
		}
		out[l.Page-1].Links = append(out[l.Page-1].Links, u)
	}
	return out
}
