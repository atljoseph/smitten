package pdf

import (
	"reflect"
	"strings"

	lp "github.com/ledongthuc/pdf"
)

// Bookmark is an entry of the PDF's outline and the spot it opens. X and Y are in points from the top
// left of the page, and Level counts from 1.
type Bookmark struct {
	Title string
	Level int
	Page  int
	X, Y  float64
}

// LinkBox is a link and the box it covers, in points from the top left of the page. It goes to URL, or
// with no URL to a spot in the file.
type LinkBox struct {
	Page                int
	X, Y, Width, Height float64
	URL                 string
	ToPage              int
	ToX, ToY            float64
}

// Bookmarks is the outline in reading order. An entry that opens no spot in the file is left out.
func (d *Doc) Bookmarks() (out []Bookmark) {
	defer func() { _ = recover() }()
	var walk func(v lp.Value, level int)
	walk = func(v lp.Value, level int) {
		for ; !v.IsNull() && len(out) < 10000; v = v.Key("Next") {
			if page, x, y, ok := d.spot(target(v)); ok {
				out = append(out, Bookmark{Title: v.Key("Title").Text(), Level: level, Page: page, X: x, Y: y})
			}
			walk(v.Key("First"), level+1)
		}
	}
	walk(d.r.Trailer().Key("Root").Key("Outlines").Key("First"), 1)
	return out
}

// LinkBoxes is every link of every page that goes to a web address or to a spot in the file.
func (d *Doc) LinkBoxes() (out []LinkBox) {
	defer func() { _ = recover() }()
	sizes := d.Sizes()
	for n := 1; n <= len(sizes); n++ {
		a := d.r.Page(n).V.Key("Annots")
		for i := 0; i < a.Len(); i++ {
			v := a.Index(i)
			if v.Key("Subtype").Name() != "Link" {
				continue
			}
			r := v.Key("Rect")
			l := LinkBox{Page: n, X: r.Index(0).Float64(), Y: sizes[n-1][1] - r.Index(3).Float64(),
				Width: r.Index(2).Float64() - r.Index(0).Float64(), Height: r.Index(3).Float64() - r.Index(1).Float64(),
				URL: strings.TrimSpace(v.Key("A").Key("URI").Text())}
			if l.URL == "" {
				var ok bool
				if l.ToPage, l.ToX, l.ToY, ok = d.spot(target(v)); !ok {
					continue
				}
			}
			out = append(out, l)
		}
	}
	return out
}

// target is where an outline entry or a link goes: its Dest, or the one of its GoTo action.
func target(v lp.Value) lp.Value {
	if t := v.Key("Dest"); !t.IsNull() {
		return t
	}
	return v.Key("A").Key("D")
}

// spot reads a destination: a page and a place on it, or the name of one.
func (d *Doc) spot(v lp.Value) (page int, x, y float64, ok bool) {
	if v.Kind() == lp.String || v.Kind() == lp.Name {
		v = d.named(v)
	}
	if v.Kind() == lp.Dict {
		v = v.Key("D")
	}
	if v.Kind() != lp.Array {
		return 0, 0, 0, false
	}
	sizes := d.Sizes()
	for n := 1; n <= len(sizes); n++ {
		if !reflect.DeepEqual(d.r.Page(n).V, v.Index(0)) {
			continue
		}
		if v.Index(1).Name() == "XYZ" {
			x, y = v.Index(2).Float64(), sizes[n-1][1]-v.Index(3).Float64()
		}
		return n, x, y, true
	}
	return 0, 0, 0, false
}

// named looks a destination's name up in the file's tree of names, or in its older table.
func (d *Doc) named(name lp.Value) lp.Value {
	root := d.r.Trailer().Key("Root")
	if name.Kind() == lp.Name {
		return root.Key("Dests").Key(name.Name())
	}
	var found lp.Value
	var walk func(v lp.Value, depth int)
	walk = func(v lp.Value, depth int) {
		names := v.Key("Names")
		for i := 0; i+1 < names.Len(); i += 2 {
			if names.Index(i).RawString() == name.RawString() {
				found = names.Index(i + 1)
				return
			}
		}
		for i := 0; i < v.Key("Kids").Len() && depth < 20 && found.IsNull(); i++ {
			walk(v.Key("Kids").Index(i), depth+1)
		}
	}
	walk(root.Key("Names").Key("Dests"), 0)
	return found
}
