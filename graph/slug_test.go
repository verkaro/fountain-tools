package graph

import (
	"regexp"
	"testing"
)

func TestSlug(t *testing.T) {
	for name, want := range map[string]string{
		"EDWARD":      "edward",
		"MR. SMITH":   "mr_smith",
		"WILL'S DATE": "wills_date",
		"JEAN-LUC":    "jeanluc",
		"RENÉE":       "renee",
		"RENÉE":      "renee", // combining accent
		"STRAẞE ØDÅ":  "strasse_oda",
		"CHARACTER 2": "character_2",
	} {
		if got := Slug(name); got != want {
			t.Errorf("%q: got %q, want %q", name, got, want)
		}
	}

	hashed := regexp.MustCompile(`^actor_[0-9a-f]{6}$`)
	for _, name := range []string{"ИВАН", "ИВАН 2", "李", "???", ""} {
		if got := Slug(name); !hashed.MatchString(got) {
			t.Errorf("%q: got %q, want a hash", name, got)
		}
	}
	if Slug("ИВАН") == Slug("ОЛЬГА") {
		t.Error("different names share a hash")
	}
}
