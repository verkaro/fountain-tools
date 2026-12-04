package fountain

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

// The parsing rules in docs/knowledge-base.md, as tests. A case with known set
// is a defect that is not fixed yet: it is skipped while it fails, and fails
// once it passes so that the flag gets removed. Skips therefore list what is
// left to do.

type view func(*Script) string

// speakers lists who speaks in each scene, e.g. "[AL BOB] []".
func speakers(r *Script) string {
	var out []string
	for _, s := range r.Scenes {
		out = append(out, fmt.Sprint(s.Speakers()))
	}
	return strings.Join(out, " ")
}

// words lists the spoken word count of each scene.
func words(r *Script) string {
	var out []int
	for _, s := range r.Scenes {
		out = append(out, s.Words())
	}
	return fmt.Sprint(out)
}

// headers lists each scene heading, quoted.
func headers(r *Script) string {
	var out []string
	for _, s := range r.Scenes {
		out = append(out, fmt.Sprintf("%q", s.Header))
	}
	return strings.Join(out, " ")
}

const h = "INT. A - DAY\n\n"

// cue is a one-scene script with a single speech under the given cue line.
func cue(line string) string { return h + line + "\nHi.\n" }

func TestParsingRules(t *testing.T) {
	cases := []struct {
		id, name, script string
		view             view
		want             string
		known            bool
	}{
		{"P1", "presence once per scene", h + "BOB\nHi.\n\nAL\nHi.\n\nBOB\nHi.\n\nAL\nHi.\n", speakers, "[AL BOB]", false},
		{"P3", "wrapped parenthetical", h + "BOB\n(very long\nwrapped aside)\nHi.\n", words, "[1]", false},
		{"P4", "speech before first heading", "BOB (V.O.)\nHi.\n\n" + h + "AL\nHi.\n", speakers, "[BOB] [AL]", false},
		{"P5", "repeated headers", h + "BOB\nHi.\n\n" + h + "BOB\nHi.\n", speakers, "[BOB] [BOB]", false},
		{"P6", "name containing LATER", cue("SLATER"), speakers, "[SLATER]", false},
		{"P6", "name containing TAG", cue("MONTAGUE"), speakers, "[MONTAGUE]", false},
		{"P6", "name containing SUPER", cue("SUPERMAN"), speakers, "[SUPERMAN]", false},
		{"P7", "trailing period", cue("SAMMY JR."), speakers, "[SAMMY JR.]", false},
		{"P7", "forced cue", cue("@McCLANE"), speakers, "[McCLANE]", false},
		{"P7", "lower-case extension", cue("BOB (on phone)"), speakers, "[BOB]", false},
		{"P8", "upper-case action", h + "He sees the sign\nDANGER\nand runs away fast.\n", speakers, "[]", false},
		{"P9", "caret after extension", h + "BOB\nHi.\n\nAL (O.S.) ^\nHi.\n", speakers, "[AL BOB]", false},
		{"P10", "byte order mark", "\xef\xbb\xbf" + h + "BOB\nHi.\n", headers, `"INT. A - DAY"`, false},
		{"F1", "boneyard", h + "/*\nCUTGUY\nDeleted.\n*/\n\nBOB\nHi.\n", speakers, "[BOB]", false},
		{"F2", "note in dialogue", h + "BOB\nHi [[fix this]] there.\n", words, "[2]", false},
		{"F3", "section heading", h + "# TWO\nsection text\n", speakers, "[]", false},
		{"F3", "page break", h + "====\ntext after break\n", speakers, "[]", false},
		{"F4", "scene number", "INT. A - DAY #12#\n\nBOB\nHi.\n", headers, `"INT. A - DAY"`, false},
		{"F5", "continued heading", "INT. A - DAY (CONT'D)\n\nBOB\nHi.\n", headers, `"INT. A - DAY"`, false},
		{"F6", "forced action", h + "!BANG\nThe door falls.\n", speakers, "[]", false},
		{"F7", "two-space line in dialogue", h + "BOB\nFirst part.\n  \nSecond part.\n", words, "[4]", false},
		{"F8", "indented script without a title page", "    BOB\n    Hi.\n", speakers, "[BOB]", false},
		{"F8", "indented speech after the title page", "Title: X\n\n    BOB\n    Hi.\n", speakers, "[BOB]", false},
		{"F9", "forced heading in another alphabet", h + "BOB\nHi.\n\n.КУХНЯ\n\nAL\nHi.\n", speakers, "[BOB] [AL]", false},
		{"F9", "forced heading starting with an accent", h + "BOB\nHi.\n\n.Écurie\n\nAL\nHi.\n", headers, `"INT. A - DAY" "Écurie"`, false},
		{"F9", "ellipsis is not a forced heading", h + "BOB\nHi.\n\n...and then\n\nAL\nHi.\n", speakers, "[AL BOB]", false},
		{"F10", "continued heading with a typographic apostrophe", "INT. A - DAY (CONT’D)\n\nBOB\nHi.\n", headers, `"INT. A - DAY"`, false},
		{"F10", "lower case, typographic apostrophe", "INT. A - DAY (cont’d)\n\nBOB\nHi.\n", headers, `"INT. A - DAY"`, false},
		{"F11", "speech line starting like a heading", h + "BOB\nHello.\nEst ce que.\nMore.\n", words, "[5]", false},
		{"F11", "first line of a speech starting like a heading", h + "BOB\nEst ce que.\n", words, "[3]", false},
		{"F11", "heading straight after action", h + "BOB\nHi.\n\nHe goes.\nINT. B - DAY\n\nAL\nHi.\n", speakers, "[AL BOB]", false},
		{"F11", "heading straight after the title page", "Title: X\nINT. A - DAY\n\nBOB\nHi.\n", headers, `"INT. A - DAY"`, false},
		{"F11", "heading with text straight after it", "INT. A - DAY\nHe sits.\n\nBOB\nHi.\n", headers, `"INT. A - DAY"`, false},
	}

	for _, c := range cases {
		t.Run(c.id+" "+c.name, func(t *testing.T) {
			r, err := Parse(strings.NewReader(c.script))
			if err != nil {
				t.Fatal(err)
			}
			got := c.view(r)
			switch {
			case c.known && got == c.want:
				t.Errorf("%s now passes: set known to false", c.id)
			case c.known:
				t.Skipf("known defect %s: got %s, want %s", c.id, got, c.want)
			case got != c.want:
				t.Errorf("got %s, want %s", got, c.want)
			}
		})
	}
}

func TestLongLineIsNotSilentlyDropped(t *testing.T) { // P2
	script := h + "BOB\nHi.\n\n" + strings.Repeat("a", 70000) + "\n\nINT. B - DAY\n\nAL\nHi.\n"
	r, err := Parse(strings.NewReader(script))
	if err == nil && speakers(r) != "[BOB] [AL]" {
		t.Errorf("no error, but got %s", speakers(r))
	}
}

func parseFile(t *testing.T, path string) *Script {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r, err := Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// Expected values for stress.fountain were counted by hand.
func TestStressScript(t *testing.T) {
	r := parseFile(t, "../testdata/stress.fountain")

	want := "[ALICE BOB] [ALICE BOB] [ALICE CHARLIE] [BOB DAVE] [] [ALICE BOB CHARLIE]"
	if got := speakers(r); got != want {
		t.Errorf("speakers: got %s, want %s", got, want)
	}

	if got, want := words(r), "[37 23 17 18 0 6]"; got != want {
		t.Errorf("words: got %s, want %s", got, want)
	}
}

// A baseline on a full-length script, when one is available locally.
func TestLocalFullScript(t *testing.T) {
	const path = "../testdata/local/Big-Fish.fountain"
	if _, err := os.Stat(path); err != nil {
		t.Skip("no local full-length script")
	}
	r := parseFile(t, path)

	together := 0
	for _, s := range r.Scenes {
		if names := s.Speakers(); slices.Contains(names, "EDWARD") && slices.Contains(names, "WILL") {
			together++
		}
	}
	got := fmt.Sprintf("%d scenes, %d characters, %d shared", len(r.Scenes), len(r.Characters()), together)
	if want := "193 scenes, 47 characters, 13 shared"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
