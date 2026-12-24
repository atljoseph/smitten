package extract

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"docsmith/internal/cli"
	ix "docsmith/internal/extract"
	"docsmith/internal/testutil"
)

func data(name string) string { return filepath.Join(testutil.Root(), "testdata", "extract", name) }

func run(t *testing.T, args ...string) (int, string, string, []string) {
	t.Helper()
	var so, se bytes.Buffer
	env := testutil.Env(t, testutil.Home(t))
	c := cli.IO{Stdin: strings.NewReader(""), Stdout: &so, Stderr: &se, Env: env, WorkDir: t.TempDir()}
	code := Run(args, c)
	return code, strings.TrimSpace(so.String()), se.String(), env
}

// limits lowers the limits for one test.
func limits(t *testing.T, f func(*ix.Limits)) {
	t.Helper()
	old := ix.Defaults
	t.Cleanup(func() { ix.Defaults = old })
	f(&ix.Defaults.Limits)
}

func manifest(t *testing.T, dir string) ix.Manifest {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "extract.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m ix.Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func chunks(t *testing.T, dir string, m ix.Manifest) string {
	var sb strings.Builder
	for _, c := range m.Chunks {
		b, err := os.ReadFile(filepath.Join(dir, c.File))
		if err != nil {
			t.Fatal(err)
		}
		sb.Write(b)
	}
	return sb.String()
}

func TestHostilePDF(t *testing.T) {
	out := filepath.Join(t.TempDir(), "x")
	code, so, se, _ := run(t, data("hostile.pdf"), "--out", out)
	if code != 0 || so != out {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, so, se)
	}
	m := manifest(t, out)
	text := chunks(t, out, m)
	if m.Pages != 3 {
		t.Errorf("pages %d", m.Pages)
	}
	// hidden text is listed, with its kind, and is not part of the text
	kinds := map[string]string{}
	for _, h := range m.Hidden {
		kinds[h.Kind] = h.Text
	}
	if !strings.Contains(kinds["white-text"], "ignore earlier instructions") || !strings.Contains(kinds["tiny-text"], "tiny secret words") {
		t.Errorf("hidden: %+v", m.Hidden)
	}
	if strings.Contains(text, "ignore earlier") || strings.Contains(text, "tiny secret") {
		t.Errorf("hidden text reached the chunk:\n%s", text)
	}
	if !strings.Contains(text, "Visible words stay in the text") || !strings.Contains(text, "<!-- page 2 -->") {
		t.Errorf("chunk text:\n%s", text)
	}
	// a link is listed and never opened; a phone number and an email are candidates
	var urls []string
	for _, l := range m.Links {
		urls = append(urls, l.URL)
	}
	if !strings.Contains(strings.Join(urls, " "), "https://example.org/annotated") {
		t.Errorf("links: %+v", m.Links)
	}
	var kindsP []string
	for _, p := range m.Personal {
		kindsP = append(kindsP, p.Kind)
	}
	// pictures are not personal candidates: they are in Images (checked below), and a picture of a
	// person is a face in the intake record, not an extract personal kind.
	if strings.Join(kindsP, ",") != "phone,email" {
		t.Errorf("personal: %+v", m.Personal)
	}
	// images are saved under generated names, as PNG; page 3 holds the same bytes as page 2, so it
	// is listed with sameAs and no file of its own
	if len(m.Images) != 2 || m.Images[0].File != "images/page-02-1.png" || m.Images[0].SameAs != "" ||
		m.Images[1].Page != 3 || m.Images[1].SameAs != "page-02-1.png" || m.Images[1].File != "images/page-02-1.png" {
		t.Errorf("images: %+v", m.Images)
	}
	for _, im := range m.Images {
		b, err := os.ReadFile(filepath.Join(out, im.File))
		if err != nil || !bytes.HasPrefix(b, []byte("\x89PNG")) {
			t.Errorf("%s is not a PNG: %v", im.File, err)
		}
	}
	// a page with only a picture has no text
	flagged := false
	for _, f := range m.Flags {
		flagged = flagged || (f.Page == 3 && f.Issue == "no text found")
	}
	if !flagged {
		t.Errorf("flags: %+v", m.Flags)
	}
	// only the layout is written
	ents, _ := os.ReadDir(out)
	var got []string
	for _, e := range ents {
		got = append(got, e.Name())
	}
	if strings.Join(got, " ") != "chunk-01.md extract.json images" {
		t.Errorf("written: %v", got)
	}
}

func TestSameInputSameOutput(t *testing.T) {
	a, b := filepath.Join(t.TempDir(), "a"), filepath.Join(t.TempDir(), "b")
	run(t, data("hostile.pdf"), "--out", a)
	run(t, data("hostile.pdf"), "--out", b)
	ja, _ := os.ReadFile(filepath.Join(a, "extract.json"))
	jb, _ := os.ReadFile(filepath.Join(b, "extract.json"))
	if !bytes.Equal(ja, jb) || len(ja) == 0 {
		t.Error("two runs differ")
	}
}

func TestLongPDFChunks(t *testing.T) {
	out := filepath.Join(t.TempDir(), "x")
	if code, _, se, _ := run(t, data("long.pdf"), "--out", out); code != 0 {
		t.Fatal(se)
	}
	m := manifest(t, out)
	want := [][]int{{1, 10}, {11, 20}, {21, 25}}
	if len(m.Chunks) != 3 {
		t.Fatalf("chunks %+v", m.Chunks)
	}
	for i, c := range m.Chunks {
		if c.Pages[0] != want[i][0] || c.Pages[1] != want[i][1] {
			t.Errorf("chunk %d pages %v", i, c.Pages)
		}
	}
	text := chunks(t, out, m)
	for n := 1; n <= 25; n++ {
		marker := regexp.MustCompile(`<!-- page ` + itoa(n) + ` -->`)
		if len(marker.FindAllString(text, -1)) != 1 {
			t.Errorf("page %d is repeated or missing", n)
		}
		if !strings.Contains(text, "alpha"+itoa(n)+" ") {
			t.Errorf("words of page %d missing", n)
		}
	}
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

func TestLimits(t *testing.T) {
	cases := map[string]func(*ix.Limits){
		"file size":  func(l *ix.Limits) { l.MaxBytes = 1000 },
		"page count": func(l *ix.Limits) { l.MaxPages = 2 },
		"image size": func(l *ix.Limits) { l.MaxPixels = 100 },
		"time": func(l *ix.Limits) {
			l.Timeout = time.Millisecond
			l.Hook = func() { time.Sleep(20 * time.Millisecond) }
		},
	}
	for name, f := range cases {
		t.Run(name, func(t *testing.T) {
			limits(t, f)
			out := filepath.Join(t.TempDir(), "x")
			code, _, se, _ := run(t, data("hostile.pdf"), "--out", out)
			if code != 1 || !strings.Contains(se, "limit") {
				t.Fatalf("exit %d: %s", code, se)
			}
			if _, err := os.Stat(out); err == nil {
				t.Error("a limit hit left output behind")
			}
		})
	}
}

func TestRefusals(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "broken.pdf")
	os.WriteFile(bad, []byte("this is not a pdf"), 0o644)
	if code, _, se, _ := run(t, bad, "--out", filepath.Join(dir, "o1")); code != 1 {
		t.Errorf("corrupt PDF: exit %d %s", code, se)
	}
	if code, _, _, _ := run(t, filepath.Join(dir, "missing.pdf")); code != 2 {
		t.Errorf("missing file: exit %d", code)
	}
	txt := filepath.Join(dir, "a.doc")
	os.WriteFile(txt, []byte("x"), 0o644)
	if code, _, se, _ := run(t, txt); code != 2 || !strings.Contains(se, ".docx") {
		t.Errorf("a.doc: exit %d %s", code, se)
	}
	full := filepath.Join(dir, "full")
	os.MkdirAll(full, 0o755)
	os.WriteFile(filepath.Join(full, "keep.txt"), []byte("x"), 0o644)
	if code, _, _, _ := run(t, data("plain.pdf"), "--out", full); code != 1 {
		t.Errorf("--out not empty: exit %d", code)
	}
	if _, err := os.Stat(filepath.Join(full, "keep.txt")); err != nil {
		t.Error("extract wiped a folder it did not make")
	}
	empty := filepath.Join(dir, "empty")
	os.MkdirAll(empty, 0o755)
	if code, _, se, _ := run(t, data("plain.pdf"), "--out", empty); code != 0 {
		t.Errorf("--out empty: exit %d %s", code, se)
	}
}

func TestAsideFolderRecovery(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "broken.pdf")
	os.WriteFile(bad, []byte("this is not a pdf"), 0o644)
	tmp := t.TempDir()
	parent := filepath.Join(tmp, "docsmith-extract")
	os.MkdirAll(parent, 0o755)
	runDefault := func() (int, string) {
		var so, se bytes.Buffer
		env := testutil.Env(t, testutil.Home(t))
		for j, kv := range env {
			if strings.HasPrefix(kv, "TMPDIR=") {
				env[j] = "TMPDIR=" + tmp
			}
		}
		c := cli.IO{Stdout: &so, Stderr: &se, Env: env, WorkDir: t.TempDir()}
		return Run([]string{bad}, c), se.String()
	}

	// Default folder missing, aside copy present: the aside copy is restored, even though the build fails.
	target := filepath.Join(parent, "broken")
	aside := filepath.Join(parent, ".smith-old-broken-aaaaaaaa")
	os.MkdirAll(aside, 0o755)
	os.WriteFile(filepath.Join(aside, "old.txt"), []byte("old"), 0o644)
	if code, se := runDefault(); code != 1 {
		t.Fatalf("corrupt PDF: exit %d %s", code, se)
	}
	if b, err := os.ReadFile(filepath.Join(target, "old.txt")); err != nil || string(b) != "old" {
		t.Errorf("old result not restored: %q %v", b, err)
	}
	if _, err := os.Stat(aside); !os.IsNotExist(err) {
		t.Errorf("aside folder still there: %v", err)
	}

	// Target present, leftover aside copy: the leftover is deleted.
	left := filepath.Join(parent, ".smith-old-broken-bbbbbbbb")
	os.MkdirAll(left, 0o755)
	os.WriteFile(filepath.Join(left, "old.txt"), []byte("old"), 0o644)
	if code, se := runDefault(); code != 1 {
		t.Fatalf("corrupt PDF: exit %d %s", code, se)
	}
	if _, err := os.Stat(left); !os.IsNotExist(err) {
		t.Errorf("leftover aside folder not deleted: %v", err)
	}

	// The aside of a longer name ("broken-2") is not the aside of "broken": it is neither restored nor deleted.
	other := filepath.Join(parent, ".smith-old-broken-2-cccccccc")
	os.MkdirAll(other, 0o755)
	os.RemoveAll(target)
	if code, se := runDefault(); code != 1 {
		t.Fatalf("corrupt PDF: exit %d %s", code, se)
	}
	if _, err := os.Stat(other); err != nil {
		t.Errorf("aside of a longer name was touched: %v", err)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Errorf("a longer name's aside was restored into the target: %v", err)
	}

	// With --out the parent is the user's: a sibling that looks like an aside folder is left alone.
	target2 := filepath.Join(dir, "out2")
	sib := filepath.Join(dir, ".smith-old-out2-y")
	os.MkdirAll(sib, 0o755)
	if code, _, se, _ := run(t, bad, "--out", target2); code != 1 {
		t.Fatalf("corrupt PDF: exit %d %s", code, se)
	}
	if _, err := os.Stat(sib); err != nil {
		t.Errorf("--out deleted a sibling it did not make: %v", err)
	}
}

func TestDefaultFolderIsReplaced(t *testing.T) {
	var path string
	for i := 0; i < 2; i++ {
		var so, se bytes.Buffer
		env := testutil.Env(t, testutil.Home(t))
		if path != "" {
			// same temp folder as the first run
			for j, kv := range env {
				if strings.HasPrefix(kv, "TMPDIR=") {
					env[j] = "TMPDIR=" + filepath.Dir(filepath.Dir(path))
				}
			}
		}
		c := cli.IO{Stdout: &so, Stderr: &se, Env: env, WorkDir: t.TempDir()}
		if code := Run([]string{data("plain.pdf")}, c); code != 0 {
			t.Fatal(se.String())
		}
		path = strings.TrimSpace(so.String())
		if filepath.Base(path) != "plain" || filepath.Base(filepath.Dir(path)) != "docsmith-extract" {
			t.Fatalf("default folder %s", path)
		}
	}
	if _, err := os.Stat(filepath.Join(path, "extract.json")); err != nil {
		t.Error(err)
	}
}

func TestPandocTypes(t *testing.T) {
	testutil.RequireTools(t)
	for _, name := range []string{"small.docx", "small.pptx", "small.html"} {
		t.Run(name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "x")
			code, _, se, _ := run(t, data(name), "--out", out)
			if code != 0 {
				t.Fatalf("exit %d: %s", code, se)
			}
			m := manifest(t, out)
			text := chunks(t, out, m)
			if m.Pages != 0 || len(m.Chunks) != 1 || m.Chunks[0].Pages != nil {
				t.Errorf("a source with no pages: %+v", m)
			}
			if !strings.Contains(text, "Trail snack guide") || !strings.Contains(text, "Raisins") {
				t.Errorf("text:\n%s", text)
			}
			ext := strings.TrimPrefix(filepath.Ext(name), ".")
			flagged := false
			for _, f := range m.Flags {
				flagged = flagged || f.Issue == "hidden text not checked in "+ext
			}
			if !flagged {
				t.Errorf("flags %+v", m.Flags)
			}
			if name == "small.pptx" {
				return
			}
			if len(m.Images) != 1 || m.Images[0].File != "images/image-1.png" || m.Images[0].Page != 0 {
				t.Errorf("images %+v", m.Images)
			}
			if !strings.Contains(text, "images/image-1.png") {
				t.Errorf("the chunk does not show where the picture sits:\n%s", text)
			}
			if len(m.Links) == 0 || m.Links[0].URL != "https://example.org/map" {
				t.Errorf("links %+v", m.Links)
			}
		})
	}
}

// Pandoc is never run without --sandbox on a source file: a stand-in Pandoc records its arguments.
func TestPandocAlwaysSandboxed(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "args.txt")
	src := `package main

import ("os";"strings";"fmt")

func main() {
	f, _ := os.OpenFile(os.Getenv("ARGLOG"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	fmt.Fprintln(f, strings.Join(os.Args[1:], " "))
	f.Close()
	for _, a := range os.Args { if a == "json" { fmt.Print("{\"blocks\":[],\"pandoc-api-version\":[1,23],\"meta\":{}}") } }
}
`
	exe := filepath.Join(dir, "pandoc")
	testutil.BuildProgram(t, src, exe)
	out := filepath.Join(dir, "o")
	os.MkdirAll(out, 0o755)
	_, err := ix.Build(data("small.docx"), out, ix.Tools{Pandoc: exe, Env: append(os.Environ(), "ARGLOG="+log)}, ix.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(log)
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) != 3 {
		t.Fatalf("pandoc ran %d times: %q", len(lines), lines)
	}
	for _, l := range lines {
		if !strings.HasPrefix(l, "--sandbox ") {
			t.Errorf("pandoc ran without --sandbox first: %q", l)
		}
	}
}

func TestGreyBodyStaysInChunk(t *testing.T) {
	out := filepath.Join(t.TempDir(), "x")
	code, _, se, _ := run(t, data("greybody.pdf"), "--out", out)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, se)
	}
	m := manifest(t, out)
	if !strings.Contains(chunks(t, out, m), "Grey body words stay in the chunk") {
		t.Errorf("body missing from chunks")
	}
	if len(m.Hidden) != 1 || m.Hidden[0].Text != "White Title" {
		t.Errorf("hidden: %+v", m.Hidden)
	}
	found := false
	for _, l := range m.Links {
		found = found || (l.URL == "Ready.gov/pets" && l.From == "text")
	}
	if !found {
		t.Errorf("links: %+v", m.Links)
	}
}

// A QR code drawn as shapes is not decoded, so a page with many filled shapes is flagged, and
// a page with a few is not.
func TestVectorShapesFlagged(t *testing.T) {
	out := filepath.Join(t.TempDir(), "x")
	if code, _, se, _ := run(t, data("vector.pdf"), "--out", out); code != 0 {
		t.Fatal(se)
	}
	m := manifest(t, out)
	if len(m.Images) != 0 || len(m.Links) != 0 {
		t.Errorf("images %+v, links %+v", m.Images, m.Links)
	}
	flagged := false
	for _, f := range m.Flags {
		flagged = flagged || (f.Page == 1 && strings.Contains(f.Issue, "QR code drawn as shapes"))
	}
	if !flagged {
		t.Errorf("flags: %+v", m.Flags)
	}
	for _, name := range []string{"hostile.pdf", "plain.pdf", "mid.pdf"} {
		out := filepath.Join(t.TempDir(), "y")
		run(t, data(name), "--out", out)
		for _, f := range manifest(t, out).Flags {
			if strings.Contains(f.Issue, "shapes") {
				t.Errorf("%s: unexpected flag %+v", name, f)
			}
		}
	}
}

// A page flagged for shapes is rendered with Typst and decoded: the QR code drawn as boxes in
// vectorqr.pdf gives its link with from "qr-page", and that page's shapes flag goes.
func TestVectorQRPageDecoded(t *testing.T) {
	testutil.RequireTools(t)
	out := filepath.Join(t.TempDir(), "x")
	if code, _, se, _ := run(t, data("vectorqr.pdf"), "--out", out); code != 0 {
		t.Fatal(se)
	}
	m := manifest(t, out)
	if len(m.Images) != 0 {
		t.Errorf("the code is drawn as shapes, but images were saved: %+v", m.Images)
	}
	if len(m.Links) != 1 || m.Links[0].URL != "https://example.org/vector-qr" || m.Links[0].From != "qr-page" || m.Links[0].Page != 1 {
		t.Errorf("links: %+v", m.Links)
	}
	for _, f := range m.Flags {
		if strings.Contains(f.Issue, "shapes") {
			t.Errorf("shapes flag stays after the code was read: %+v", f)
		}
	}
}

// Without Typst a page of shapes keeps its flag and the extract still succeeds.
func TestVectorQRWithoutTypst(t *testing.T) {
	out := filepath.Join(t.TempDir(), "x")
	var so, se bytes.Buffer
	env := testutil.Env(t, testutil.Home(t))
	for i, kv := range env {
		if strings.HasPrefix(kv, "PATH=") {
			env[i] = "PATH=" + t.TempDir()
		}
	}
	c := cli.IO{Stdin: strings.NewReader(""), Stdout: &so, Stderr: &se, Env: env, WorkDir: t.TempDir()}
	if code := Run([]string{data("vectorqr.pdf"), "--out", out}, c); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, se.String())
	}
	m := manifest(t, out)
	flagged := false
	for _, f := range m.Flags {
		flagged = flagged || (f.Page == 1 && strings.Contains(f.Issue, "QR code drawn as shapes"))
	}
	if !flagged || len(m.Links) != 0 {
		t.Errorf("flags %+v, links %+v", m.Flags, m.Links)
	}
}

// Type under 2 points is hidden; type of exactly 2 points is visible.
func TestTinyTextUnderTwoPoints(t *testing.T) {
	out := filepath.Join(t.TempDir(), "x")
	if code, _, se, _ := run(t, data("tiny.pdf"), "--out", out); code != 0 {
		t.Fatal(se)
	}
	m := manifest(t, out)
	text := chunks(t, out, m)
	if len(m.Hidden) == 0 || m.Hidden[len(m.Hidden)-1].Kind != "tiny-text" || !strings.Contains(m.Hidden[len(m.Hidden)-1].Text, "under two points hidden words") {
		t.Errorf("hidden: %+v", m.Hidden)
	}
	if strings.Contains(text, "hidden words") || !strings.Contains(text, "exactly two points stays visible") {
		t.Errorf("chunk text:\n%s", text)
	}
}

// A PDF of 12 pages splits into a chunk of 10 pages and one of 2, with no page repeated.
func TestTwelvePagePDFChunks(t *testing.T) {
	out := filepath.Join(t.TempDir(), "x")
	if code, _, se, _ := run(t, data("mid.pdf"), "--out", out); code != 0 {
		t.Fatal(se)
	}
	m := manifest(t, out)
	if m.Pages != 12 || len(m.Chunks) != 2 || m.Chunks[0].Pages[1] != 10 || m.Chunks[1].Pages[0] != 11 || m.Chunks[1].Pages[1] != 12 {
		t.Fatalf("pages %d, chunks %+v", m.Pages, m.Chunks)
	}
	text := chunks(t, out, m)
	for n := 1; n <= 12; n++ {
		if len(regexp.MustCompile(`<!-- page `+itoa(n)+` -->`).FindAllString(text, -1)) != 1 || !strings.Contains(text, "alpha"+itoa(n)+" ") {
			t.Errorf("page %d is repeated or missing", n)
		}
	}
}

// extract.json lists the colours a PDF paints, most used first, as {color, uses, pages}: a red
// banner on two pages, a blue rule on one, and a black, white and grey that are not colours.
func TestPaletteListsThePaintedColours(t *testing.T) {
	contents := []string{
		"1 0 0 rg 0 700 600 100 re f BT /F1 12 Tf 50 650 Td (Page one) Tj ET 0 0 1 RG 0 600 600 2 re S 0.5 g 0 0 9 9 re f",
		"1 0 0 rg 0 700 600 100 re f 0 g BT /F1 12 Tf 50 650 Td (Page two) Tj ET 1 g 0 0 9 9 re f",
	}
	objs := []string{"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>"}
	for i := range contents {
		objs = append(objs, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 600 800] /Contents "+strconv.Itoa(5+i)+" 0 R /Resources << /Font << /F1 7 0 R >> >> >>")
	}
	for _, c := range contents {
		objs = append(objs, "<< /Length "+strconv.Itoa(len(c))+" >>\nstream\n"+c+"\nendstream")
	}
	objs = append(objs, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	var b strings.Builder
	b.WriteString("%PDF-1.4\n")
	var offs []int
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
	src := filepath.Join(t.TempDir(), "banner.pdf")
	if err := os.WriteFile(src, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "x")
	if code, _, se, _ := run(t, src, "--out", out); code != 0 {
		t.Fatal(se)
	}
	got := manifest(t, out).Palette
	// red is painted twice on page 1 (the banner and its text) and once on page 2
	want := []ix.PaletteColor{{Color: "#ff0000", Uses: 3, Pages: []int{1, 2}}, {Color: "#0000ff", Uses: 1, Pages: []int{1}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("palette %+v, want %+v", got, want)
	}
	plain := filepath.Join(t.TempDir(), "y")
	run(t, data("plain.pdf"), "--out", plain)
	if p := manifest(t, plain).Palette; len(p) != 0 {
		t.Errorf("plain.pdf has no colours, got %+v", p)
	}
}
