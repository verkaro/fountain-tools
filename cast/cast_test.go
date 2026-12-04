package cast

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/verkaro/fountain-tools/fountain"
)

const script = `INT. A - DAY

YOUNG AL
One two.

AL
Three.

CROWD MEMBER
Four five six.

INT. B - DAY

THE CROWD
Seven.

GUARD #2
Eight.
`

func parse(t *testing.T) *fountain.Script {
	t.Helper()
	s, err := fountain.Parse(strings.NewReader(script))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func read(t *testing.T, text string) *Rules {
	t.Helper()
	r, err := Read(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// names lists the speakers and then the groups of each scene.
func names(s *fountain.Script) string {
	var out []string
	for _, scene := range s.Scenes {
		out = append(out, fmt.Sprintf("%q+%q", scene.Speakers(), scene.Groups()))
	}
	return strings.Join(out, " ")
}

func TestApply(t *testing.T) {
	original := parse(t)
	unchanged := names(original)
	rules := read(t, "\uFEFF# comment\n\n  YOUNG AL=AL  \nCROWD MEMBER = THE CROWD\ngroup:THE CROWD\nGUARD #2 = GUARD\nPORTER = GUARD\n")
	got, warnings := rules.Apply(original)

	if want := `["AL"]+["THE CROWD"] ["GUARD"]+["THE CROWD"]`; names(got) != want {
		t.Errorf("got %s, want %s", names(got), want)
	}
	if want := []string{"AL", "GUARD"}; !slices.Equal(got.Characters(), want) {
		t.Errorf("characters: got %q", got.Characters())
	}
	if w := got.Scenes[0].Words(); w != 6 {
		t.Errorf("words must include the group's: got %d, want 6", w)
	}
	if names(original) != unchanged {
		t.Errorf("the original changed: %s", names(original))
	}
	// PORTER is missing; GUARD #2 alone supplies the new name GUARD.
	want := []string{
		"line 6: GUARD #2 becomes GUARD, a name not in the script",
		"line 7: PORTER does not speak in the script",
	}
	if !slices.Equal(warnings, want) {
		t.Errorf("warnings: got %q", warnings)
	}
}

func TestWarnings(t *testing.T) {
	for text, want := range map[string][]string{
		"YOUNG AL = AL\ngroup: THE CROWD\n": nil,
		"YOUNG AL = BIG AL\nAL = BIG AL\n":  nil, // a new name gathering two
		"group: CROWD\n":                    {"line 1: CROWD does not speak in the script"},
		"young al = AL\n":                   {"line 1: young al does not speak in the script"},
		"YOUNG AL = LA\n":                   {"line 1: YOUNG AL becomes LA, a name not in the script"},
	} {
		if _, got := read(t, text).Apply(parse(t)); !slices.Equal(got, want) {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
}

func TestReadErrors(t *testing.T) {
	for text, want := range map[string]string{
		"AL\n":                          "line 1: want",
		"\n= AL\n":                      "line 2: want",
		"AL =\n":                        "line 1: want",
		"A = B = C\n":                   "line 1: want",
		"group:\n":                      "line 1: want",
		"group: A = B\n":                "line 1: want",
		"AL = AL\n":                     "line 1: AL is given as an alias of itself",
		"A = B\nA = C\n":                "line 2: A is already an alias of B (line 1)",
		"A = B\nB = C\n":                "line 1: B is itself an alias of C (line 2)",
		"A = B\nB = A\n":                "line 1: B is itself an alias of A (line 2)",
		"A = B\ngroup: A\n":             "line 2: A is an alias of B (line 1)",
		strings.Repeat("a", 70000) + "": "too long",
	} {
		_, err := Read(strings.NewReader(text))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%.20q: got %v, want %q", text, err, want)
		}
	}
	if _, err := Read(strings.NewReader("A = B\nA = B\n")); err != nil {
		t.Errorf("a repeated line: %v", err)
	}
}
