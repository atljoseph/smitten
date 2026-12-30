package export

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"

	"golang.org/x/image/draw"

	"smitten/internal/tools"
)

//go:embed look.typ
var lookTyp []byte

const (
	lookWidth = 720 // points: the widest a picture gets, 10 inches
	lookGap   = 12  // points around each page; the page's number stands in the gap above it
)

// lookSheet is one picture of --per-image, in pixels: its size, the first page on it, counted from 0, and the
// place of each page.
type lookSheet struct {
	size  image.Point
	first int
	pages []image.Rectangle
}

// lookPixels is how many pixels an inch of a page gets on a picture of --per-image pages. The sizes of the
// pages are in points. Every page shrinks by the same amount, so a small page still looks small beside a large
// one, and none grows, which would blur it.
func (j *job) lookPixels(sizes [][2]float64) float64 {
	columns, widest := float64(lookColumns(j.s.o.perImage)), 1.0
	for _, s := range sizes {
		widest = math.Max(widest, s[0])
	}
	return float64(cmp.Or(j.s.o.ppi, pagePPI)) * math.Min(1, (lookWidth-lookGap*(columns+1))/columns/widest)
}

func lookColumns(n int) int { return int(math.Ceil(math.Sqrt(float64(n)))) }

// look puts the pictures of the pages, which are in the stage folder, on pictures of --per-image pages
// each, and returns those. Typst draws the sheets and the numbers, and Go puts the pages in, because Typst
// leaves out a row of pixels of a picture at some sizes, and then a line of text looks cut off. A page of png
// has its size already, which is fast; the sheet of a booklet is shrunk here.
func (j *job) look(stage string, pages []string, format string) ([]string, error) {
	sizes := make([]image.Point, len(pages))
	for i, p := range pages {
		f, err := os.Open(p)
		if err != nil {
			return nil, err
		}
		m, err := png.DecodeConfig(f)
		f.Close()
		if err != nil {
			return nil, err
		}
		sizes[i] = image.Pt(m.Width, m.Height)
	}
	if format != "png" {
		made, points := float64(j.pagePixels()), make([][2]float64, len(sizes))
		for i, s := range sizes {
			points[i] = [2]float64{float64(s.X) * 72 / made, float64(s.Y) * 72 / made}
		}
		k := j.lookPixels(points) / made
		for i, s := range sizes {
			sizes[i] = image.Pt(int(math.Round(k*float64(s.X))), int(math.Round(k*float64(s.Y))))
		}
	}
	ppi := float64(cmp.Or(j.s.o.ppi, pagePPI))
	sheets := lookSheets(sizes, j.s.o.perImage, int(math.Round(lookGap*ppi/72)))

	type number struct {
		X    float64 `json:"x"`
		Y    float64 `json:"y"`
		Page int     `json:"page"`
	}
	type drawn struct {
		Width   float64  `json:"width"`
		Height  float64  `json:"height"`
		Numbers []number `json:"numbers"`
	}
	list := make([]drawn, len(sheets))
	points := func(px int) float64 { return float64(px) * 72 / ppi }
	for i, s := range sheets {
		list[i] = drawn{Width: points(s.size.X), Height: points(s.size.Y)}
		for k, r := range s.pages {
			list[i].Numbers = append(list[i].Numbers, number{X: points(r.Min.X), Y: points(r.Min.Y), Page: s.first + k + 1})
		}
	}
	b, err := json.Marshal(list)
	if err != nil {
		return nil, err
	}
	for name, data := range map[string][]byte{"_look.json": b, "_look.typ": lookTyp} {
		if err := os.WriteFile(filepath.Join(stage, name), data, 0o644); err != nil {
			return nil, err
		}
	}
	args := append(append([]string{"compile", "--root", "."}, pngArgs(ppi)...), "_look.typ", "_look-{0p}.png")
	if _, stderr, err := tools.Run(j.typst, args, stage, j.s.c.Env, nil); err != nil {
		return nil, fmt.Errorf("typst failed: %v\n%s", err, stderr)
	}
	made, _ := filepath.Glob(filepath.Join(stage, "_look-*.png"))
	sort.Strings(made)
	if len(made) != len(sheets) {
		return nil, fmt.Errorf("typst made %d pictures, want %d", len(made), len(sheets))
	}
	errs := make([]error, len(sheets))
	slots := make(chan struct{}, min(4, runtime.NumCPU())) // few at a time, so a long doc does not fill the memory
	var wg sync.WaitGroup
	for i, s := range sheets {
		slots <- struct{}{}
		wg.Add(1)
		go func() {
			defer func() { <-slots; wg.Done() }()
			errs[i] = putPages(made[i], pages[s.first:s.first+len(s.pages)], s.pages)
		}()
	}
	wg.Wait()
	return made, errors.Join(errs...)
}

// putPages draws each page in its place on the picture in the file. A page with no color of its own is white.
func putPages(file string, pages []string, places []image.Rectangle) error {
	sheet, err := openPNG(file)
	if err != nil {
		return err
	}
	out := image.NewRGBA(sheet.Bounds())
	draw.Draw(out, out.Bounds(), sheet, sheet.Bounds().Min, draw.Src)
	for i, p := range pages {
		page, err := openPNG(p)
		if err != nil {
			return err
		}
		draw.Draw(out, places[i], image.White, image.Point{}, draw.Src)
		if places[i].Size() == page.Bounds().Size() {
			draw.Draw(out, places[i], page, page.Bounds().Min, draw.Over)
		} else {
			draw.CatmullRom.Scale(out, places[i], page, page.Bounds(), draw.Over, nil)
		}
	}
	f, err := os.Create(file)
	if err != nil {
		return err
	}
	err = (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(f, out)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

func openPNG(file string) (image.Image, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

// lookSheets puts n pages on each picture, in rows from the left, with the gap around each. All sizes are in
// pixels. The last picture ends after its last row.
func lookSheets(sizes []image.Point, n, gap int) []lookSheet {
	columns, column := lookColumns(n), 0
	for _, s := range sizes {
		column = max(column, s.X)
	}
	var out []lookSheet
	for first := 0; first < len(sizes); first += n {
		s := lookSheet{size: image.Pt(gap+columns*(column+gap), gap), first: first}
		row := 0 // the height of the tallest page in it
		for i := first; i < min(first+n, len(sizes)); i++ {
			at := (i - first) % columns
			if at == 0 && i > first {
				s.size.Y, row = s.size.Y+row+gap, 0
			}
			corner := image.Pt(gap+at*(column+gap), s.size.Y)
			s.pages = append(s.pages, image.Rectangle{Min: corner, Max: corner.Add(sizes[i])})
			row = max(row, sizes[i].Y)
		}
		s.size.Y += row + gap
		out = append(out, s)
	}
	return out
}
