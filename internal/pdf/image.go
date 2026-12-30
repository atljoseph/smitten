package pdf

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"reflect"

	lp "github.com/ledongthuc/pdf"
)

// rawStream returns the stored (still encoded) bytes of a stream. The library applies the
// filters itself but panics on JPEG and on most predictors, so the offset of the stream is
// read by reflection (read only) and the bytes come from the file.
func (d *Doc) rawStream(v lp.Value) ([]byte, error) {
	if v.Kind() != lp.Stream {
		return nil, fmt.Errorf("not a stream")
	}
	rv := reflect.ValueOf(v).FieldByName("data")
	if !rv.IsValid() || rv.Kind() != reflect.Interface || rv.IsNil() {
		return nil, fmt.Errorf("stream not found")
	}
	off := rv.Elem().FieldByName("offset")
	if !off.IsValid() || off.Kind() != reflect.Int64 {
		return nil, fmt.Errorf("stream offset not found")
	}
	st, err := d.f.Stat()
	if err != nil {
		return nil, err
	}
	// the length is what the PDF claims: never make room for more than the file still holds
	n := min(v.Key("Length").Int64(), st.Size()-off.Int())
	if n <= 0 || n > 1<<30 {
		return nil, fmt.Errorf("stream length not usable")
	}
	buf := make([]byte, n)
	if _, err := d.f.ReadAt(buf, off.Int()); err != nil && err != io.EOF {
		return nil, err
	}
	return buf, nil
}

func filters(v lp.Value) []string {
	f := v.Key("Filter")
	switch f.Kind() {
	case lp.Name:
		return []string{f.Name()}
	case lp.Array:
		var out []string
		for i := 0; i < f.Len(); i++ {
			out = append(out, f.Index(i).Name())
		}
		return out
	}
	return nil
}

func fail(msg string) Image { return Image{Issue: msg} }

func pngBytes(img image.Image) Image {
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return fail("image could not be saved: " + err.Error())
	}
	r := img.Bounds()
	return Image{PNG: b.Bytes(), W: r.Dx(), H: r.Dy()}
}

// image decodes one image XObject and re-encodes it as PNG. Metadata of the original is
// dropped by the re-encode. An image it cannot decode gets an Issue and no bytes.
func (d *Doc) image(x lp.Value, o Options) (res Image) {
	defer func() {
		if r := recover(); r != nil {
			res = fail(fmt.Sprintf("image could not be read (%v)", r))
		}
	}()
	w, h := int(x.Key("Width").Int64()), int(x.Key("Height").Int64())
	if w <= 0 || h <= 0 {
		return fail("image has no size")
	}
	if o.MaxPixels > 0 && int64(w)*int64(h) > o.MaxPixels {
		return Image{Issue: fmt.Sprintf("image too large (%d x %d pixels)", w, h), W: w, H: h, TooLarge: true}
	}
	raw, err := d.rawStream(x)
	if err != nil {
		return fail("image could not be read: " + err.Error())
	}
	fl := filters(x)
	if len(fl) == 1 && fl[0] == "DCTDecode" {
		img, err := jpeg.Decode(bytes.NewReader(raw))
		if err != nil {
			return fail("JPEG image could not be read: " + err.Error())
		}
		return pngBytes(img)
	}
	if len(fl) != 1 || fl[0] != "FlateDecode" {
		return fail(fmt.Sprintf("image filter %v is not read", fl))
	}
	zr, err := zlib.NewReader(bytes.NewReader(raw))
	if err != nil {
		return fail("image could not be read: " + err.Error())
	}
	data, err := io.ReadAll(io.LimitReader(zr, int64(w)*int64(h)*8+1024))
	if err != nil && len(data) == 0 {
		return fail("image could not be read: " + err.Error())
	}
	bpc := int(x.Key("BitsPerComponent").Int64())
	if bpc == 0 {
		bpc = 8
	}
	cs, n, pal, ok := colorSpace(x.Key("ColorSpace"))
	if !ok || (bpc != 8 && pal == nil) || (pal != nil && bpc > 8) {
		return fail("image colour format is not read")
	}
	dp := x.Key("DecodeParms")
	if p := int(dp.Key("Predictor").Int64()); p >= 10 {
		cols := int(dp.Key("Columns").Int64())
		if cols == 0 {
			cols = w
		}
		colors := int(dp.Key("Colors").Int64())
		if colors == 0 {
			colors = n
		}
		data = unPNG(data, cols*colors*bpc/8+boolInt((cols*colors*bpc)%8 != 0), max(1, colors*bpc/8))
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	rowBytes := (w*n*bpc + 7) / 8
	if len(data) < rowBytes*h {
		return fail("image data is short")
	}
	for yy := 0; yy < h; yy++ {
		row := data[yy*rowBytes : (yy+1)*rowBytes]
		for xx := 0; xx < w; xx++ {
			var c color.NRGBA
			if pal != nil {
				idx := sample(row, xx, bpc)
				c = pal.at(idx)
			} else {
				switch cs {
				case "gray":
					g := row[xx]
					c = color.NRGBA{g, g, g, 255}
				case "rgb":
					c = color.NRGBA{row[xx*3], row[xx*3+1], row[xx*3+2], 255}
				case "cmyk":
					cc, m, yv, k := int(row[xx*4]), int(row[xx*4+1]), int(row[xx*4+2]), int(row[xx*4+3])
					c = color.NRGBA{uint8((255 - cc) * (255 - k) / 255), uint8((255 - m) * (255 - k) / 255), uint8((255 - yv) * (255 - k) / 255), 255}
				}
			}
			img.SetNRGBA(xx, yy, c)
		}
	}
	if sm := x.Key("SMask"); sm.Kind() == lp.Stream {
		applyMask(d, img, sm)
	}
	return pngBytes(img)
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

type palette struct {
	base string
	n    int
	tab  []byte
}

func (p *palette) at(i int) color.NRGBA {
	o := i * p.n
	if o+p.n > len(p.tab) {
		return color.NRGBA{0, 0, 0, 255}
	}
	switch p.base {
	case "gray":
		return color.NRGBA{p.tab[o], p.tab[o], p.tab[o], 255}
	default:
		return color.NRGBA{p.tab[o], p.tab[o+1], p.tab[o+2], 255}
	}
}

func sample(row []byte, x, bpc int) int {
	switch bpc {
	case 8:
		return int(row[x])
	case 1, 2, 4:
		per := 8 / bpc
		b := row[x/per]
		shift := uint(8 - bpc*(x%per+1))
		return int(b>>shift) & (1<<uint(bpc) - 1)
	}
	return 0
}

// colorSpace names a colour space as "gray", "rgb" or "cmyk" with its components; an Indexed
// space also returns its palette.
func colorSpace(v lp.Value) (cs string, n int, pal *palette, ok bool) {
	name := ""
	switch v.Kind() {
	case lp.Name:
		name = v.Name()
	case lp.Array:
		name = v.Index(0).Name()
	}
	switch name {
	case "DeviceGray", "CalGray", "G":
		return "gray", 1, nil, true
	case "DeviceRGB", "CalRGB", "RGB":
		return "rgb", 3, nil, true
	case "DeviceCMYK", "CMYK":
		return "cmyk", 4, nil, true
	case "ICCBased":
		switch int(v.Index(1).Key("N").Int64()) {
		case 1:
			return "gray", 1, nil, true
		case 3:
			return "rgb", 3, nil, true
		case 4:
			return "cmyk", 4, nil, true
		}
	case "Indexed", "I":
		base, bn, _, bok := colorSpace(v.Index(1))
		if !bok || base == "cmyk" {
			return "", 0, nil, false
		}
		var tab []byte
		lk := v.Index(3)
		if lk.Kind() == lp.String {
			tab = []byte(lk.RawString())
		} else if lk.Kind() == lp.Stream {
			tab, _ = io.ReadAll(lk.Reader())
		}
		return base, 1, &palette{base: base, n: bn, tab: tab}, true
	}
	return "", 0, nil, false
}

// unPNG undoes PNG row predictors (10 to 15), the way a PDF stores image rows.
func unPNG(data []byte, rowLen, bpp int) []byte {
	stride := rowLen + 1
	rows := len(data) / stride
	out := make([]byte, 0, rows*rowLen)
	prev := make([]byte, rowLen)
	for r := 0; r < rows; r++ {
		ft := data[r*stride]
		cur := append([]byte(nil), data[r*stride+1:(r+1)*stride]...)
		for i := range cur {
			var a, b, c byte
			if i >= bpp {
				a = cur[i-bpp]
				c = prev[i-bpp]
			}
			b = prev[i]
			switch ft {
			case 1:
				cur[i] += a
			case 2:
				cur[i] += b
			case 3:
				cur[i] += byte((int(a) + int(b)) / 2)
			case 4:
				cur[i] += paeth(a, b, c)
			}
		}
		out = append(out, cur...)
		prev = cur
	}
	return out
}

func paeth(a, b, c byte) byte {
	p := int(a) + int(b) - int(c)
	pa, pb, pc := abs(p-int(a)), abs(p-int(b)), abs(p-int(c))
	switch {
	case pa <= pb && pa <= pc:
		return a
	case pb <= pc:
		return b
	}
	return c
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// applyMask sets the alpha of img from a soft mask (8-bit gray, Flate) when it has the same
// size; any other mask is ignored.
func applyMask(d *Doc, img *image.NRGBA, sm lp.Value) {
	defer func() { _ = recover() }()
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if int(sm.Key("Width").Int64()) != w || int(sm.Key("Height").Int64()) != h {
		return
	}
	if f := filters(sm); len(f) != 1 || f[0] != "FlateDecode" {
		return
	}
	raw, err := d.rawStream(sm)
	if err != nil {
		return
	}
	zr, err := zlib.NewReader(bytes.NewReader(raw))
	if err != nil {
		return
	}
	data, _ := io.ReadAll(io.LimitReader(zr, int64(w)*int64(h)*2+1024))
	if p := int(sm.Key("DecodeParms").Key("Predictor").Int64()); p >= 10 {
		data = unPNG(data, w, 1)
	}
	if len(data) < w*h {
		return
	}
	for i := 0; i < w*h; i++ {
		img.Pix[i*4+3] = data[i]
	}
}
