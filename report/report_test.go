package report

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/verkaro/fountain-tools/fountain"
)

func parse(t *testing.T, text string) *fountain.Script {
	t.Helper()
	s, err := fountain.Parse(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func parseFile(t *testing.T, path string) *fountain.Script {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return parse(t, string(text))
}

func csvOf(t *testing.T, name string, s *fountain.Script) string {
	t.Helper()
	var b strings.Builder
	if err := Write(&b, name, s); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// Expected values for stress.fountain were counted by hand.
func TestStressScript(t *testing.T) {
	s := parseFile(t, "../testdata/stress.fountain")
	for name, want := range map[string]string{
		"roles": `Character,Words,Speeches,Share %,Scenes
BOB,42,4,41.58,4
ALICE,33,5,32.67,4
CHARLIE,13,2,12.87,2
DAVE,13,1,12.87,1
`,
		"scenes": `Scene,Script number,Header,Speakers,Cast size,Words,Group roles
1,,INT. QUIET ROOM - DAY,ALICE; BOB,2,37,
2,,FORCED SCENE HEADER,ALICE; BOB,2,23,
3,,EXT. NOISY STREET - DAY,ALICE; CHARLIE,2,17,
4,,INT. THE VOID - NIGHT,BOB; DAVE,2,18,
5,,INT. THE SILENT ROOM - DAY,,0,0,
6,,EXT. THE FINALE - DAY,ALICE; BOB; CHARLIE,3,6,
`,
		"doubling": `Character A,Character B,Shared scenes,Can double
ALICE,BOB,3,no
ALICE,CHARLIE,2,no
ALICE,DAVE,0,yes
BOB,CHARLIE,1,no
BOB,DAVE,1,no
CHARLIE,DAVE,0,yes
`,
		"candidates": `Character A,Words A,Scenes A,Character B,Words B,Scenes B
ALICE,33,4,DAVE,13,1
CHARLIE,13,2,DAVE,13,1
`,
	} {
		if got := csvOf(t, name, s); got != want {
			t.Errorf("%s:\n%s\nwant:\n%s", name, got, want)
		}
	}
}

func TestSharedScenesCountedOncePerScene(t *testing.T) {
	s := parse(t, "INT. A - DAY\n\nAL\nHi.\n\nBOB\nHi.\n\nAL\nHi.\n\nBOB\nHi.\n")
	if p := Pairs(s); len(p) != 1 || p[0].Shared != 1 {
		t.Errorf("got %+v, want one shared scene", p)
	}
}

func TestRepeatedHeadersAreSeparateScenes(t *testing.T) {
	s := parse(t, strings.Repeat("INT. A - DAY\n\nAL\nHi.\n\nBOB\nHi.\n\n", 2))
	if r := Roles(s); r[0].Scenes != 2 {
		t.Errorf("scenes: got %d, want 2", r[0].Scenes)
	}
	if p := Pairs(s); p[0].Shared != 2 {
		t.Errorf("shared: got %d, want 2", p[0].Shared)
	}
}

func TestTiesAreOrderedByName(t *testing.T) {
	s := parse(t, "INT. A - DAY\n\nZED\nHi.\n\nMAX\nHi.\n\nAMY\nHi.\n\nBOB\nHi there.\n")
	for range 20 { // map order must not show through
		var names []string
		for _, r := range Roles(s) {
			names = append(names, r.Name)
		}
		if got := fmt.Sprint(names); got != "[BOB AMY MAX ZED]" {
			t.Fatalf("got %s", got)
		}
	}
}

func TestPreSceneAndSilentPart(t *testing.T) {
	// A part that is only a parenthetical has speeches but no words.
	s := parse(t, "SMITH, JR.\n(gasps)\n\nINT. A - DAY #4A#\n\nAL\nHi.\n")
	if got, want := csvOf(t, "scenes", s), `Scene,Script number,Header,Speakers,Cast size,Words,Group roles
0,,PRE-SCENE,"SMITH, JR.",1,0,
1,4A,INT. A - DAY,AL,1,1,
`; got != want {
		t.Errorf("got:\n%s", got)
	}
	if r := Roles(s)[1]; r.Name != "SMITH, JR." || r.Words != 0 || r.Speeches != 1 || r.Scenes != 1 {
		t.Errorf("got %+v", r)
	}
}

func TestNothingSpoken(t *testing.T) {
	s := parse(t, "INT. A - DAY\n\nAL\n(waves)\n")
	if r := Roles(s); r[0].Share != 0 {
		t.Errorf("share: got %v", r[0].Share)
	}
	if got := csvOf(t, "roles", parse(t, "")); got != "Character,Words,Speeches,Share %,Scenes\n" {
		t.Errorf("got %q", got)
	}
}

// A group role has no row of its own and cannot double, but what it says is
// still part of the script.
func TestGroupRoles(t *testing.T) {
	s := parse(t, "INT. A - DAY\n\nAL\nOne.\n\nCROWD\nTwo three four.\n\nINT. B - DAY\n\nCROWD\nFive.\n")
	for _, scene := range s.Scenes {
		for i := range scene.Speeches {
			scene.Speeches[i].Group = scene.Speeches[i].Character == "CROWD"
		}
	}
	for name, want := range map[string]string{
		"roles":    "Character,Words,Speeches,Share %,Scenes\nAL,1,1,20.00,1\n",
		"doubling": "Character A,Character B,Shared scenes,Can double\n",
		"scenes": "Scene,Script number,Header,Speakers,Cast size,Words,Group roles\n" +
			"1,,INT. A - DAY,AL,1,4,CROWD\n2,,INT. B - DAY,,0,1,CROWD\n",
	} {
		if got := csvOf(t, name, s); got != want {
			t.Errorf("%s:\n%s\nwant:\n%s", name, got, want)
		}
	}
}

type failing struct{}

func (failing) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestWriteErrors(t *testing.T) {
	s := parse(t, "INT. A - DAY\n\nAL\nHi.\n")
	for _, name := range Names {
		if !Known(name) {
			t.Errorf("%s: not known", name)
		}
		if err := Write(failing{}, name, s); err == nil {
			t.Errorf("%s: failed write not reported", name)
		}
	}
	var b strings.Builder
	if err := Write(&b, "everything", s); err == nil || b.Len() != 0 {
		t.Errorf("unknown report: err %v, wrote %q", err, b.String())
	}
}

// EDWARD and WILL share 13 scenes of the local full-length script.
func TestLocalFullScript(t *testing.T) {
	const path = "../testdata/local/Big-Fish.fountain"
	if _, err := os.Stat(path); err != nil {
		t.Skip("no local full-length script")
	}
	s := parseFile(t, path)
	if got := csvOf(t, "doubling", s); !strings.Contains(got, "\nEDWARD,WILL,13,no\n") {
		t.Error("EDWARD and WILL should share 13 scenes")
	}
	if n := len(Roles(s)); len(Pairs(s)) != n*(n-1)/2 {
		t.Errorf("%d pairs for %d characters", len(Pairs(s)), n)
	}
}
