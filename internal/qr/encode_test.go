package qr

import "testing"

func TestEncodeRoundTrips(t *testing.T) {
	for _, u := range []string{"https://example.org/x", "http://www.example.org/HealthandSafety/form.aspx"} {
		b, err := Encode(u)
		if err != nil {
			t.Fatal(err)
		}
		got, err := Decode(b, 0)
		if err != nil || got != u {
			t.Errorf("decoded %q (%v), want %q", got, err, u)
		}
	}
	if _, err := Encode(""); err == nil {
		t.Error("an empty text is an error")
	}
}
