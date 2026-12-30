package settings

import (
	"reflect"
	"strings"
	"testing"
)

func tags(t reflect.Type) []string {
	var out []string
	for i := 0; i < t.NumField(); i++ {
		if tag, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ","); tag != "" && tag != "-" {
			out = append(out, tag)
		}
	}
	return out
}

func keyNames(ks []KeyDoc) map[string]bool {
	m := map[string]bool{}
	for _, k := range ks {
		m[k.Name] = true
	}
	return m
}

// Every key a level takes, and every json tag of the settings structs, has a row in KeyDocs,
// and every row names a key that exists.
func TestKeyDocsCoverTheCode(t *testing.T) {
	top := keyNames(KeyDocs)
	used := map[string]bool{}
	for _, l := range Levels() {
		for _, k := range AllowedKeys(l) {
			used[k] = true
			if !top[k] {
				t.Errorf("the %s level takes %q, which KeyDocs does not describe", l, k)
			}
		}
	}
	for _, tg := range tags(reflect.TypeOf(Layer{})) {
		if !top[tg] {
			t.Errorf("Layer has the json tag %q, which KeyDocs does not describe", tg)
		}
		if !used[tg] {
			t.Errorf("Layer has the json tag %q, which no level takes: allowed would refuse it as unknown-field", tg)
		}
	}
	for k := range top {
		if !used[k] {
			t.Errorf("KeyDocs describes %q, which no level takes", k)
		}
	}
	subs := map[string]reflect.Type{"page": reflect.TypeOf(Page{}), "colors": reflect.TypeOf(Colors{}), "text": reflect.TypeOf(TextStyle{}), "qr": reflect.TypeOf(QR{}), "image": reflect.TypeOf(Image{}), "assets": reflect.TypeOf(Alias{})}
	for name, typ := range subs {
		k, _ := KeyDocFor(name)
		have := keyNames(k.Sub)
		want := map[string]bool{}
		for _, tg := range tags(typ) {
			want[tg] = true
			if !have[tg] {
				t.Errorf("%s has the json tag %q, which KeyDocs does not describe", name, tg)
			}
		}
		for n := range have {
			if !want[n] {
				t.Errorf("KeyDocs describes %s.%s, which the struct does not have", name, n)
			}
		}
	}
	for _, k := range KeyDocs {
		if k.Text == "" || k.Type == "" {
			t.Errorf("KeyDocs row %q has no type or text", k.Name)
		}
	}
}

// The systems example in KeyDocs is one a person can paste into user.smit.json. The struct holds
// maps, which TestKeyDocsCoverTheCode does not look into.
func TestTheSystemsExampleLoads(t *testing.T) {
	k, ok := KeyDocFor("systems")
	if !ok {
		t.Fatal("KeyDocs has no row for systems")
	}
	from, to := strings.Index(k.Text, "{"), strings.LastIndex(k.Text, "}")
	if from < 0 || to < from {
		t.Fatalf("no example in %q", k.Text)
	}
	l, fs := ReadBytes([]byte(`{"systems": `+k.Text[from:to+1]+`}`), User, "user.smit.json", "")
	if len(fs) != 0 || len(l.Systems) != 1 {
		t.Errorf("the example gives %v, systems %v", fs, l.Systems)
	}
	want := tags(reflect.TypeOf(System{}))
	if got := "object of name to {" + strings.Join(want, ", ") + "}"; k.Type != got {
		t.Errorf("the type says %q, the struct %q", k.Type, got)
	}
}
