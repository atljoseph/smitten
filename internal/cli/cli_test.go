package cli

import (
	"flag"
	"io"
	"reflect"
	"testing"
)

func TestParseFlagsInAnyPosition(t *testing.T) {
	fs := flag.NewFlagSet("x", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	ws := fs.String("workspace", "", "")
	pv := fs.Bool("preview", false, "")
	pos, err := Parse(fs, []string{"doc", "--workspace", "sample", "v1", "--preview"})
	if err != nil {
		t.Fatal(err)
	}
	if *ws != "sample" || !*pv || !reflect.DeepEqual(pos, []string{"doc", "v1"}) {
		t.Fatalf("ws=%q pv=%v pos=%v", *ws, *pv, pos)
	}
	if _, err := Parse(fs, []string{"--nope"}); err == nil {
		t.Fatal("unknown flag should fail")
	}
}

func TestEnvLastWins(t *testing.T) {
	c := IO{Env: []string{"A=1", "A=2", "B="}}
	if c.Getenv("A") != "2" {
		t.Fatal("last entry should win")
	}
	if _, ok := c.Lookup("C"); ok {
		t.Fatal("C is not set")
	}
}
