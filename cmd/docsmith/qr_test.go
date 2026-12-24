package docsmith

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestQRIsAGroupWithEncodeAndDecode(t *testing.T) {
	e := newEnv(t)
	f := filepath.Join(e.work, "x.png")
	if code, out, se := e.run("qr", "encode", "https://www.example.org", "--out", f); code != 0 || strings.TrimSpace(out) != f {
		t.Fatalf("encode: %d %q %s", code, out, se)
	}
	if code, out, se := e.run("qr", "decode", f); code != 0 || strings.TrimSpace(out) != "https://www.example.org" {
		t.Errorf("decode: %d %q %s", code, out, se)
	}
	if code, out, se := e.run("qr", "encode", "x"); code != 2 || out != "" || !strings.Contains(se, "--out") {
		t.Errorf("encode without --out: %d %q %q", code, out, se)
	}
	if code, _, se := e.run("qr"); code != 2 || !strings.Contains(se, "usage: docsmith qr <list|encode|decode|man>") {
		t.Errorf("bare qr: %d %q", code, se)
	}
	_, help, _ := e.run("--help")
	if !strings.Contains(help, "(list, encode, decode, man)\n") {
		t.Errorf("the help line of qr does not end with its verbs")
	}
	if tree := commandsTree(t); !strings.Contains(tree, "├── qr             list{jwad} · encode{out!} · decode{j}\n") {
		t.Errorf("the tree lacks the qr line:\n%s", tree)
	}
}
