package fountain

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func speaks(names []string, name string) bool { return slices.Contains(names, name) }

func TestParse_Empty(t *testing.T) {
	r, err := Parse(strings.NewReader(""))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Scenes) != 0 {
		t.Errorf("expected 0 scenes, got %d", len(r.Scenes))
	}
	if len(r.Characters()) != 0 {
		t.Errorf("expected 0 characters, got %d", len(r.Characters()))
	}
}

func TestParse_BasicScene(t *testing.T) {
	input := `INT. KITCHEN - DAY

ALICE
Hello world.

BOB
Hi there.
`
	r, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Scenes) != 1 {
		t.Fatalf("expected 1 scene, got %d", len(r.Scenes))
	}
	scene := r.Scenes[0]
	if scene.Number != 1 {
		t.Errorf("expected scene number 1, got %d", scene.Number)
	}
	if !speaks(scene.Speakers(), "ALICE") {
		t.Error("expected ALICE in scene")
	}
	if !speaks(scene.Speakers(), "BOB") {
		t.Error("expected BOB in scene")
	}
	if !speaks(r.Characters(), "ALICE") {
		t.Error("expected ALICE in characters")
	}
}

func TestParse_MultipleScenes(t *testing.T) {
	input := `INT. KITCHEN - DAY

ALICE
Hello.

EXT. PARK - DAY

BOB
Outside.

CAROL
Also outside.
`
	r, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Scenes) != 2 {
		t.Fatalf("expected 2 scenes, got %d", len(r.Scenes))
	}
	if !speaks(r.Scenes[0].Speakers(), "ALICE") {
		t.Error("scene 1 should have ALICE")
	}
	if speaks(r.Scenes[0].Speakers(), "BOB") {
		t.Error("scene 1 should not have BOB")
	}
	if !speaks(r.Scenes[1].Speakers(), "BOB") {
		t.Error("scene 2 should have BOB")
	}
	if !speaks(r.Scenes[1].Speakers(), "CAROL") {
		t.Error("scene 2 should have CAROL")
	}
}

func TestParse_PreScene(t *testing.T) {
	// Characters before first scene heading land in PRE-SCENE
	input := `NARRATOR
Once upon a time...

INT. HOUSE - DAY

ALICE
Yes.
`
	r, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	// Should have pre-scene + 1 real scene
	if len(r.Scenes) != 2 {
		t.Fatalf("expected 2 scenes (pre-scene + 1), got %d", len(r.Scenes))
	}
	preScene := r.Scenes[0]
	if preScene.Header != "PRE-SCENE" {
		t.Errorf("expected PRE-SCENE header, got %q", preScene.Header)
	}
	if !speaks(preScene.Speakers(), "NARRATOR") {
		t.Error("NARRATOR should be in PRE-SCENE")
	}
}

func TestParse_ContdStripped(t *testing.T) {
	input := `INT. ROOM - DAY (CONT'D)

ALICE
Hello.
`
	r, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Scenes) != 1 {
		t.Fatalf("expected 1 scene, got %d", len(r.Scenes))
	}
	if strings.Contains(r.Scenes[0].Header, "CONT'D") {
		t.Errorf("CONT'D should be stripped from header, got %q", r.Scenes[0].Header)
	}
}

func TestParse_CharacterCleaning(t *testing.T) {
	input := `INT. ROOM - DAY

ALICE (V.O.)
Voice over line.

BOB (CONT'D)
Continued line.
`
	r, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if !speaks(r.Characters(), "ALICE") {
		t.Error("ALICE (V.O.) should clean to ALICE")
	}
	if !speaks(r.Characters(), "BOB") {
		t.Error("BOB (CONT'D) should clean to BOB")
	}
}

func TestParse_TransitionsNotCharacters(t *testing.T) {
	input := `INT. ROOM - DAY

ALICE
Hello.

CUT TO:

INT. OTHER ROOM - DAY

BOB
Hi.
`
	r, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if speaks(r.Characters(), "CUT TO") {
		t.Error("CUT TO should not be a character")
	}
}

func TestParse_StressTest(t *testing.T) {
	f, err := os.Open("../testdata/stress.fountain")
	if err != nil {
		t.Skip("stress.fountain not found:", err)
	}
	defer f.Close()

	r, err := Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Scenes) == 0 {
		t.Error("expected at least one scene")
	}
	if len(r.Characters()) == 0 {
		t.Error("expected at least one character")
	}
	t.Logf("stress_test: %d scenes, %d characters", len(r.Scenes), len(r.Characters()))
}
