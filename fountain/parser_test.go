package fountain

import (
	"os"
	"strings"
	"testing"
)

func TestParseFountain_Empty(t *testing.T) {
	r, err := ParseFountain(strings.NewReader(""))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Scenes) != 0 {
		t.Errorf("expected 0 scenes, got %d", len(r.Scenes))
	}
	if len(r.Characters) != 0 {
		t.Errorf("expected 0 characters, got %d", len(r.Characters))
	}
}

func TestParseFountain_BasicScene(t *testing.T) {
	input := `INT. KITCHEN - DAY

ALICE
Hello world.

BOB
Hi there.
`
	r, err := ParseFountain(strings.NewReader(input))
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
	if !scene.Chars["ALICE"] {
		t.Error("expected ALICE in scene")
	}
	if !scene.Chars["BOB"] {
		t.Error("expected BOB in scene")
	}
	if !r.Characters["ALICE"] {
		t.Error("expected ALICE in characters")
	}
}

func TestParseFountain_MultipleScenes(t *testing.T) {
	input := `INT. KITCHEN - DAY

ALICE
Hello.

EXT. PARK - DAY

BOB
Outside.

CAROL
Also outside.
`
	r, err := ParseFountain(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Scenes) != 2 {
		t.Fatalf("expected 2 scenes, got %d", len(r.Scenes))
	}
	if !r.Scenes[0].Chars["ALICE"] {
		t.Error("scene 1 should have ALICE")
	}
	if r.Scenes[0].Chars["BOB"] {
		t.Error("scene 1 should not have BOB")
	}
	if !r.Scenes[1].Chars["BOB"] {
		t.Error("scene 2 should have BOB")
	}
	if !r.Scenes[1].Chars["CAROL"] {
		t.Error("scene 2 should have CAROL")
	}
}

func TestParseFountain_PreScene(t *testing.T) {
	// Characters before first scene heading land in PRE-SCENE
	input := `NARRATOR
Once upon a time...

INT. HOUSE - DAY

ALICE
Yes.
`
	r, err := ParseFountain(strings.NewReader(input))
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
	if !preScene.Chars["NARRATOR"] {
		t.Error("NARRATOR should be in PRE-SCENE")
	}
}

func TestParseFountain_ContdStripped(t *testing.T) {
	input := `INT. ROOM - DAY (CONT'D)

ALICE
Hello.
`
	r, err := ParseFountain(strings.NewReader(input))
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

func TestParseFountain_CharacterCleaning(t *testing.T) {
	input := `INT. ROOM - DAY

ALICE (V.O.)
Voice over line.

BOB (CONT'D)
Continued line.
`
	r, err := ParseFountain(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if !r.Characters["ALICE"] {
		t.Error("ALICE (V.O.) should clean to ALICE")
	}
	if !r.Characters["BOB"] {
		t.Error("BOB (CONT'D) should clean to BOB")
	}
}

func TestParseFountain_TransitionsNotCharacters(t *testing.T) {
	input := `INT. ROOM - DAY

ALICE
Hello.

CUT TO:

INT. OTHER ROOM - DAY

BOB
Hi.
`
	r, err := ParseFountain(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if r.Characters["CUT TO"] {
		t.Error("CUT TO should not be a character")
	}
}

func TestParseFountain_StressTest(t *testing.T) {
	f, err := os.Open("../testdata/stress.fountain")
	if err != nil {
		t.Skip("stress.fountain not found:", err)
	}
	defer f.Close()

	r, err := ParseFountain(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Scenes) == 0 {
		t.Error("expected at least one scene")
	}
	if len(r.Characters) == 0 {
		t.Error("expected at least one character")
	}
	t.Logf("stress_test: %d scenes, %d characters", len(r.Scenes), len(r.Characters))
}
