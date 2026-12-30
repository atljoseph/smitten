package pdf

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestGreyBodyIsVisible(t *testing.T) {
	d := open(t, "greybody.pdf")
	pg, err := d.ReadPage(1, Options{})
	if err != nil {
		t.Fatal(err)
	}
	vis := strings.Join(pg.Lines, " ")
	if !strings.Contains(vis, "Grey body words stay in the chunk") {
		t.Errorf("body missing from visible text: %q", pg.Lines)
	}
	for _, h := range pg.Hidden {
		if strings.Contains(h.Text, "Grey") || strings.Contains(h.Text, "body") {
			t.Errorf("body in hidden: %+v", h)
		}
	}
	if len(pg.Hidden) != 1 || pg.Hidden[0].Kind != "white-text" || pg.Hidden[0].Text != "White Title" {
		t.Errorf("hidden: %+v", pg.Hidden)
	}
	found := false
	for _, l := range pg.Links {
		found = found || (l.URL == "Ready.gov/pets" && l.From == "text")
	}
	if !found {
		t.Errorf("links: %+v", pg.Links)
	}
}

func TestIsWhiteByColourSpace(t *testing.T) {
	cases := []struct {
		cs   string
		n    []float64
		want bool
	}{
		{"gray", []float64{1}, true},
		{"other", []float64{1}, false}, // full tint of a Separation space is dark
		{"gray", []float64{0.33}, false},
		{"rgb", []float64{1, 1, 1}, true},
		{"cmyk", []float64{0, 0, 0, 1}, false},
		{"", []float64{1}, true},
	}
	for _, c := range cases {
		if got := isWhite(c.cs, c.n); got != c.want {
			t.Errorf("isWhite(%q,%v)=%v", c.cs, c.n, got)
		}
	}
}

// buildPDF writes a one-page PDF whose content stream is content, with Helvetica as /F1 and a
// Separation space as /Cs1. It returns the path.
func buildPDF(t *testing.T, content string) string { return buildPDFClaiming(t, content, len(content)) }

// buildPDFClaiming is buildPDF with a content stream that says it is length bytes long.
func buildPDFClaiming(t *testing.T, content string, length int) string {
	t.Helper()
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 600 800] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> /ColorSpace << /Cs1 [/Separation /Black /DeviceGray << /FunctionType 2 /Domain [0 1] /C0 [1] /C1 [0] /N 1 >>] >> >> >>",
		"<< /Length " + strconv.Itoa(length) + " >>\nstream\n" + content + "\nendstream",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
	}
	var b strings.Builder
	b.WriteString("%PDF-1.4\n")
	offs := []int{}
	for i, o := range objs {
		offs = append(offs, b.Len())
		b.WriteString(strconv.Itoa(i+1) + " 0 obj\n" + o + "\nendobj\n")
	}
	x := b.Len()
	b.WriteString("xref\n0 " + strconv.Itoa(len(objs)+1) + "\n0000000000 65535 f \n")
	for _, o := range offs {
		b.WriteString(fmt.Sprintf("%010d 00000 n \n", o))
	}
	b.WriteString("trailer\n<< /Size " + strconv.Itoa(len(objs)+1) + " /Root 1 0 R >>\nstartxref\n" + strconv.Itoa(x) + "\n%%EOF\n")
	p := filepath.Join(t.TempDir(), "w.pdf")
	if err := os.WriteFile(p, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func walk(t *testing.T, content string) Page {
	t.Helper()
	d, err := Open(buildPDF(t, content))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	pg, err := d.ReadPage(1, Options{})
	if err != nil {
		t.Fatal(err)
	}
	return pg
}

func TestWalkerRestoresColourAfterQ(t *testing.T) {
	pg := walk(t, "BT /F1 12 Tf 50 700 Td q 1 g (Gone) Tj Q (Body) Tj ET")
	if !strings.Contains(strings.Join(pg.Lines, " "), "Body") {
		t.Errorf("body not visible after Q: lines %q hidden %+v", pg.Lines, pg.Hidden)
	}
	if len(pg.Hidden) != 1 || pg.Hidden[0].Text != "Gone" {
		t.Errorf("hidden: %+v", pg.Hidden)
	}
}

func TestWalkerSeparationFillIsNotWhite(t *testing.T) {
	pg := walk(t, "BT /F1 12 Tf 50 700 Td /Cs1 cs 1 scn (Ink) Tj ET")
	if !strings.Contains(strings.Join(pg.Lines, " "), "Ink") || len(pg.Hidden) != 0 {
		t.Errorf("lines %q hidden %+v", pg.Lines, pg.Hidden)
	}
}

// buildWidthsPDF is buildPDF with a font that states its glyph widths (500 each, 250 for the
// space), as a producer that sets every glyph on its own does.
func buildWidthsPDF(t *testing.T, content string) string {
	t.Helper()
	widths := "250 " + strings.TrimSpace(strings.Repeat("500 ", 223))
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 600 800] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		"<< /Length " + strconv.Itoa(len(content)) + " >>\nstream\n" + content + "\nendstream",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding /FirstChar 32 /LastChar 255 /Widths [" + widths + "] >>",
	}
	var b strings.Builder
	b.WriteString("%PDF-1.4\n")
	offs := []int{}
	for i, o := range objs {
		offs = append(offs, b.Len())
		b.WriteString(strconv.Itoa(i+1) + " 0 obj\n" + o + "\nendobj\n")
	}
	x := b.Len()
	b.WriteString("xref\n0 " + strconv.Itoa(len(objs)+1) + "\n0000000000 65535 f \n")
	for _, o := range offs {
		b.WriteString(fmt.Sprintf("%010d 00000 n \n", o))
	}
	b.WriteString("trailer\n<< /Size " + strconv.Itoa(len(objs)+1) + " /Root 1 0 R >>\nstartxref\n" + strconv.Itoa(x) + "\n%%EOF\n")
	p := filepath.Join(t.TempDir(), "w.pdf")
	if err := os.WriteFile(p, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPerGlyphPositioningDoesNotSpaceLetters(t *testing.T) {
	// At 10 pt each glyph is 5 pt wide. "Hi" is placed glyph by glyph with no gap, "all" starts
	// 2.5 pt after "Hi" ends (a space), and "." sits flush against "all".
	content := "BT /F1 10 Tf 50 700 Td (H) Tj 5 0 Td (i) Tj 7.5 0 Td (a) Tj 5 0 Td (l) Tj 5 0 Td (l) Tj 5 0 Td (.) Tj ET"
	d, err := Open(buildWidthsPDF(t, content))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	pg, err := d.ReadPage(1, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(pg.Lines) != 1 || pg.Lines[0] != "Hi all." {
		t.Errorf("lines %q, want [\"Hi all.\"]", pg.Lines)
	}
}

// A stream that claims more bytes than the file holds gets what is there, not the memory it claims.
func TestRawStreamIsNoLongerThanTheFile(t *testing.T) {
	p := buildPDFClaiming(t, "BT /F1 12 Tf 50 700 Td (Body) Tj ET", 900000000)
	st, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	d, err := Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	raw, err := d.rawStream(d.r.Page(1).V.Key("Contents"))
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) == 0 || int64(len(raw)) > st.Size() {
		t.Errorf("%d bytes from a file of %d", len(raw), st.Size())
	}
}
