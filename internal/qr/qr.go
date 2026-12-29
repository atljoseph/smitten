// Package qr decodes QR codes from images and draws them, in pure Go. Decoding reads pixels
// only: nothing it finds is opened or followed. Drawing never touches the network.
package qr

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"  // image formats the decoder reads
	_ "image/jpeg" // image formats the decoder reads
	"image/png"
	"math"

	"github.com/makiuchi-d/gozxing"
	zmulti "github.com/makiuchi-d/gozxing/multi/qrcode"
	zqr "github.com/makiuchi-d/gozxing/qrcode"
)

// ErrNotImage is returned when the bytes are not an image the decoder reads.
var ErrNotImage = fmt.Errorf("not an image smitten can read")

// Decode returns the text of the QR code in a PNG, JPEG or GIF image, or "" when the image
// holds none. It returns ErrNotImage for bytes that are not an image. An image over maxPixels
// (when above 0) is not decoded and gives "".
func Decode(data []byte, maxPixels int64) (string, error) {
	text, _, err := decode(data, maxPixels)
	return text, err
}

// DecodeWhole is Decode for a picture that is a QR code. A picture that only has one somewhere on it,
// such as the picture of a page, gives "". The corners of a code, which the reader finds, are half the
// picture apart or more in one that is nothing else, and a quarter allows for a label or a wide edge.
func DecodeWhole(data []byte, maxPixels int64) (string, error) {
	text, share, err := decode(data, maxPixels)
	if share < 0.25 {
		return "", err
	}
	return text, err
}

// decode gives the text and how far apart the corners of the code are, as a share of the picture's longer side.
func decode(data []byte, maxPixels int64) (string, float64, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", 0, ErrNotImage
	}
	if maxPixels > 0 && int64(cfg.Width)*int64(cfg.Height) > maxPixels {
		return "", 0, nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", 0, ErrNotImage
	}
	bmp, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		return "", 0, nil
	}
	hints := map[gozxing.DecodeHintType]interface{}{gozxing.DecodeHintType_TRY_HARDER: true}
	res, err := zqr.NewQRCodeReader().Decode(bmp, hints)
	if err != nil || res == nil {
		return "", 0, nil
	}
	low, high := math.Inf(1), math.Inf(-1)
	for _, p := range res.GetResultPoints() {
		low, high = math.Min(low, p.GetX()), math.Max(high, p.GetX())
	}
	return res.GetText(), math.Max(0, high-low) / float64(max(cfg.Width, cfg.Height)), nil
}

// DecodeAll returns the text of every QR code in a PNG, JPEG or GIF image, in the order the
// reader finds them, with no repeats. It is the page-sized sibling of Decode, which stops at one
// code. It returns nil when the image holds none and ErrNotImage for bytes that are not an image.
func DecodeAll(data []byte, maxPixels int64) ([]string, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, ErrNotImage
	}
	if maxPixels > 0 && int64(cfg.Width)*int64(cfg.Height) > maxPixels {
		return nil, nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrNotImage
	}
	bmp, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		return nil, nil
	}
	hints := map[gozxing.DecodeHintType]interface{}{gozxing.DecodeHintType_TRY_HARDER: true}
	results, err := zmulti.NewQRCodeMultiReader().DecodeMultiple(bmp, hints)
	if err != nil {
		return nil, nil
	}
	var out []string
	seen := map[string]bool{}
	for _, r := range results {
		if t := r.GetText(); !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	return out, nil
}

// modulePx is the side, in pixels, of one QR module in the PNG Encode draws.
const modulePx = 10

// Encode draws text as a QR code (error correction M, a four-module quiet zone) and returns it
// as a PNG, black on white. It returns an error when text is empty or too long for a QR code.
func Encode(text string) ([]byte, error) { return encode(text, 4) }

// EncodeBare is Encode with no quiet zone: the code runs to the edges of the picture.
func EncodeBare(text string) ([]byte, error) { return encode(text, 0) }

func encode(text string, margin int) ([]byte, error) {
	if text == "" {
		return nil, fmt.Errorf("qr: nothing to encode")
	}
	hints := map[gozxing.EncodeHintType]interface{}{gozxing.EncodeHintType_MARGIN: margin}
	m, err := zqr.NewQRCodeWriter().Encode(text, gozxing.BarcodeFormat_QR_CODE, 0, 0, hints)
	if err != nil {
		return nil, fmt.Errorf("qr: cannot encode %q: %w", text, err)
	}
	w, h := m.GetWidth(), m.GetHeight()
	img := image.NewGray(image.Rect(0, 0, w*modulePx, h*modulePx))
	for y := 0; y < h*modulePx; y++ {
		for x := 0; x < w*modulePx; x++ {
			c := color.Gray{Y: 255}
			if m.Get(x/modulePx, y/modulePx) {
				c = color.Gray{Y: 0}
			}
			img.SetGray(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
