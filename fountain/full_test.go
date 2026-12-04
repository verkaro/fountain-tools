package fountain

import (
	"fmt"
	"os"
	"slices"
	"testing"
)

// totals summarizes a whole script.
func totals(r *Script) string {
	var speeches, words, dual, continued int
	for _, scene := range r.Scenes {
		words += scene.Words()
		for _, s := range scene.Speeches {
			speeches++
			if s.Dual {
				dual++
			}
			if slices.Contains(s.Extensions, "CONT'D") {
				continued++
			}
		}
	}
	return fmt.Sprintf("%d scenes, %d characters, %d speeches, %d words, %d dual, %d continued",
		len(r.Scenes), len(r.Characters()), speeches, words, dual, continued)
}

// The full-length script in the repository. The expected values are what this
// parser reads; see testdata/README.md for how the script was made.
func TestHamlet(t *testing.T) {
	got := totals(parseFile(t, "../testdata/hamlet.fountain"))
	want := "20 scenes, 35 characters, 1168 speeches, 29553 words, 12 dual, 18 continued"
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// Another full-length script, written in Fountain by its authors, when a copy is
// available locally.
func TestLocalBarrier15(t *testing.T) {
	const path = "../testdata/local/Barrier15-ep01.fountain"
	if _, err := os.Stat(path); err != nil {
		t.Skip("no local copy of Barrier_15 episode 1")
	}
	r := parseFile(t, path)
	words := 0
	for _, s := range r.Scenes {
		words += s.Words()
	}
	got := fmt.Sprintf("%d scenes, %d characters, %d words", len(r.Scenes), len(r.Characters()), words)
	if want := "115 scenes, 27 characters, 10179 words"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
