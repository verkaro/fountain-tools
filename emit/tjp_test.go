package emit

import (
	"github.com/verkaro/fountain-tools/fountain"
	"github.com/verkaro/fountain-tools/graph"
	"strings"
	"testing"
)

func makeScene(number int, header string, chars ...string) *fountain.Scene {
	s := &fountain.Scene{Number: number, Header: header}
	for _, c := range chars {
		s.Speeches = append(s.Speeches, fountain.Speech{Character: c})
	}
	return s
}

func makeTask(id, label string, scene *fountain.Scene, dependsOn string, actors ...string) *graph.SceneTask {
	actorMap := make(map[string]bool)
	for _, a := range actors {
		actorMap[a] = true
	}
	return &graph.SceneTask{
		ID:        id,
		Label:     label,
		Scene:     scene,
		Actors:    actorMap,
		DependsOn: dependsOn,
	}
}

func makeBlock(id, label, sig string, principals []string, tasks ...*graph.SceneTask) graph.Block {
	allActors := make(map[string]bool)
	for _, t := range tasks {
		for a := range t.Actors {
			allActors[a] = true
		}
	}
	return graph.Block{
		ID:         id,
		Label:      label,
		Signature:  sig,
		Principals: principals,
		AllActors:  allActors,
		Tasks:      tasks,
	}
}

func TestEmitTJP_Basic(t *testing.T) {
	scene := makeScene(1, "INT. KITCHEN - DAY", "ALICE", "BOB")
	task := makeTask("block_alice_bob_s001", "Sc.1 INT. KITCHEN - DAY", scene, "", "ALICE", "BOB")
	blocks := []graph.Block{
		makeBlock("block_alice_bob", "ALICE + BOB", "ALICE|BOB", []string{"ALICE", "BOB"}, task),
	}
	weights := []graph.ActorWeight{
		{Name: "ALICE", SceneCount: 1, IsPrincipal: true},
		{Name: "BOB", SceneCount: 1, IsPrincipal: true},
	}
	opts := TJPOptions{
		ProjectName: "Test Show",
		StartDate:   "2026-01-01",
		LoadSummary: true,
	}

	var sb strings.Builder
	err := EmitTJP(&sb, blocks, weights, opts)
	if err != nil {
		t.Fatal(err)
	}
	out := sb.String()

	if !strings.Contains(out, "project \"Test Show\" 2026-01-01") {
		t.Error("missing project declaration")
	}
	if !strings.Contains(out, "resource alice") {
		t.Error("missing alice resource")
	}
	if !strings.Contains(out, "resource bob") {
		t.Error("missing bob resource")
	}
	if !strings.Contains(out, "task block_alice_bob_s001") {
		t.Error("missing task declaration")
	}
	if !strings.Contains(out, "effort") {
		t.Error("missing effort")
	}
	if !strings.Contains(out, "allocate") {
		t.Error("missing allocate")
	}
	// First (only) task has no depends.
	if strings.Contains(out, "depends") {
		t.Error("first task should not have depends")
	}
}

func TestEmitTJP_LinearDepends(t *testing.T) {
	sc1 := makeScene(1, "INT. A", "ALICE")
	sc2 := makeScene(2, "INT. B", "BOB")
	sc3 := makeScene(3, "INT. C", "CAROL")
	t1 := makeTask("block_alice_s001", "Sc.1 INT. A", sc1, "", "ALICE")
	t2 := makeTask("block_bob_s002", "Sc.2 INT. B", sc2, "block_alice_s001", "BOB")
	t3 := makeTask("block_carol_s003", "Sc.3 INT. C", sc3, "block_bob_s002", "CAROL")
	blocks := []graph.Block{
		makeBlock("block_alice", "ALICE", "ALICE", []string{"ALICE"}, t1),
		makeBlock("block_bob", "BOB", "BOB", []string{"BOB"}, t2),
		makeBlock("block_carol", "CAROL", "CAROL", []string{"CAROL"}, t3),
	}

	opts := TJPOptions{StartDate: "2026-01-01"}
	var sb strings.Builder
	EmitTJP(&sb, blocks, nil, opts)
	out := sb.String()

	if !strings.Contains(out, "depends block_alice_s001") {
		t.Error("t2 should depend on block_alice_s001")
	}
	if !strings.Contains(out, "depends block_bob_s002") {
		t.Error("t3 should depend on block_bob_s002")
	}
}

func TestEmitTJP_ActorIDGeneration(t *testing.T) {
	tests := []struct {
		name     string
		expected string
	}{
		{"ALICE", "alice"},
		{"MR. SMITH", "mr_smith"},
		{"CHARACTER 2", "character_2"},
		{"2PAC", "actor_2pac"},
	}
	for _, tt := range tests {
		got := actorIDFromName(tt.name)
		if got != tt.expected {
			t.Errorf("actorIDFromName(%q) = %q, want %q", tt.name, got, tt.expected)
		}
	}
}

func TestEmitTJP_KeywordCollision(t *testing.T) {
	if resourceID("task") != "r_task" {
		t.Errorf("expected r_task, got %s", resourceID("task"))
	}
	if resourceID("project") != "r_project" {
		t.Errorf("expected r_project, got %s", resourceID("project"))
	}
}

func TestEmitTJP_LoadSummary(t *testing.T) {
	sc1 := makeScene(1, "INT. A", "ALICE")
	sc2 := makeScene(2, "INT. B", "ALICE", "BOB")
	t1 := makeTask("block_alice_s001", "Sc.1 INT. A", sc1, "", "ALICE")
	t2 := makeTask("block_alice_bob_s002", "Sc.2 INT. B", sc2, "block_alice_s001", "ALICE", "BOB")
	blocks := []graph.Block{
		makeBlock("block_alice", "ALICE", "ALICE", []string{"ALICE"}, t1),
		makeBlock("block_alice_bob", "ALICE + BOB", "ALICE|BOB", []string{"ALICE", "BOB"}, t2),
	}
	weights := []graph.ActorWeight{
		{Name: "ALICE", SceneCount: 2, IsPrincipal: true},
		{Name: "BOB", SceneCount: 1, IsPrincipal: true},
	}
	opts := TJPOptions{
		StartDate:   "2026-01-01",
		LoadSummary: true,
	}

	var sb strings.Builder
	EmitTJP(&sb, blocks, weights, opts)
	out := sb.String()

	if !strings.Contains(out, "ACTOR LOAD SUMMARY") {
		t.Error("missing load summary")
	}
	if !strings.Contains(out, "ALICE") {
		t.Error("ALICE should appear in load summary")
	}
}

func TestEmitTJP_Empty(t *testing.T) {
	opts := TJPOptions{StartDate: "2026-01-01"}
	var sb strings.Builder
	err := EmitTJP(&sb, nil, nil, opts)
	if err != nil {
		t.Fatal(err)
	}
	out := sb.String()
	if !strings.Contains(out, "project") {
		t.Error("empty blocks should still emit project declaration")
	}
}

func TestSceneEffort_Basic(t *testing.T) {
	// 150 words at 150 wph = 1.0h
	if got := SceneEffort(150, 150, 0.25); got != 1.0 {
		t.Errorf("expected 1.0h, got %v", got)
	}
	// 0 words with minEffort=0.25 → max(0.25,0)=0.25 → round to 0.3
	if got := SceneEffort(0, 150, 0.25); got != 0.3 {
		t.Errorf("expected 0.3h for 0 words, got %v", got)
	}
	// 75 words at 150 wph = 0.5h
	if got := SceneEffort(75, 150, 0.25); got != 0.5 {
		t.Errorf("expected 0.5h, got %v", got)
	}
}

func TestEmitTJP_SoloBlock(t *testing.T) {
	// Solo block (empty signature) should appear under SOLO SUPPORTING SCENES.
	sc := makeScene(36, "EXT. SCHOOL FIELDS - DAY", "GIRL")
	task := makeTask("scene_solo_girl_s036", "Sc.36 EXT. SCHOOL FIELDS - DAY", sc, "", "GIRL")
	blocks := []graph.Block{
		makeBlock("scene_solo", "Solo Supporting Scenes", "", nil, task),
	}

	opts := TJPOptions{StartDate: "2026-01-01"}
	var sb strings.Builder
	EmitTJP(&sb, blocks, nil, opts)
	out := sb.String()

	if !strings.Contains(out, "SOLO SUPPORTING SCENES") {
		t.Error("missing solo supporting scenes header")
	}
	if !strings.Contains(out, "task scene_solo_girl_s036") {
		t.Error("missing solo task")
	}
}

func TestEmitTJP_SplitOverdubs_BasicSplit(t *testing.T) {
	// Scene has ALICE (principal) and BOB (supporting) → split into _p and _o.
	sc := makeScene(1, "INT. KITCHEN - DAY", "ALICE", "BOB")
	sc.Speeches[0].Lines = []fountain.Line{{Text: strings.Repeat("word ", 150)}} // 1.0h at 150 wph
	task := makeTask("block_alice_s001", "Sc.1 INT. KITCHEN - DAY", sc, "", "ALICE", "BOB")
	blocks := []graph.Block{
		makeBlock("block_alice", "ALICE", "ALICE", []string{"ALICE"}, task),
	}
	weights := []graph.ActorWeight{
		{Name: "ALICE", SceneCount: 1, IsPrincipal: true},
		{Name: "BOB", SceneCount: 1, IsPrincipal: false},
	}
	opts := TJPOptions{StartDate: "2026-01-01", SplitOverdubs: true}

	var sb strings.Builder
	EmitTJP(&sb, blocks, weights, opts)
	out := sb.String()

	if !strings.Contains(out, "task block_alice_s001_p") {
		t.Error("missing _p task")
	}
	if !strings.Contains(out, "task block_alice_s001_o") {
		t.Error("missing _o task")
	}
	// _o must depend on _p
	if !strings.Contains(out, "depends block_alice_s001_p") {
		t.Error("_o task must depend on _p task")
	}
	// _p allocates only principal
	if !strings.Contains(out, "allocate alice\n") {
		t.Error("_p task should allocate only alice")
	}
	// _o allocates only supporting
	if !strings.Contains(out, "allocate bob\n") {
		t.Error("_o task should allocate only bob")
	}
}

func TestEmitTJP_SplitOverdubs_PrincipalOnly_NoSplit(t *testing.T) {
	// Scene with only principal → no split, no suffix.
	sc := makeScene(1, "INT. A", "ALICE")
	task := makeTask("block_alice_s001", "Sc.1 INT. A", sc, "", "ALICE")
	blocks := []graph.Block{
		makeBlock("block_alice", "ALICE", "ALICE", []string{"ALICE"}, task),
	}
	weights := []graph.ActorWeight{
		{Name: "ALICE", SceneCount: 1, IsPrincipal: true},
	}
	opts := TJPOptions{StartDate: "2026-01-01", SplitOverdubs: true}

	var sb strings.Builder
	EmitTJP(&sb, blocks, weights, opts)
	out := sb.String()

	// Should have base task, not _p or _o
	if !strings.Contains(out, "task block_alice_s001 ") {
		t.Error("principal-only scene should emit base task (no suffix)")
	}
	if strings.Contains(out, "block_alice_s001_p") {
		t.Error("principal-only scene should not emit _p variant")
	}
}

func TestEmitTJP_SplitOverdubs_NextSceneDependsOnP(t *testing.T) {
	// Scene 1 splits (_p/_o). Scene 2 must depend on _p, not _o.
	sc1 := makeScene(1, "INT. A", "ALICE", "BOB")
	sc2 := makeScene(2, "INT. B", "ALICE")
	t1 := makeTask("block_alice_s001", "Sc.1 INT. A", sc1, "", "ALICE", "BOB")
	t2 := makeTask("block_alice_s002", "Sc.2 INT. B", sc2, "block_alice_s001", "ALICE")
	blocks := []graph.Block{
		makeBlock("block_alice", "ALICE", "ALICE", []string{"ALICE"}, t1, t2),
	}
	weights := []graph.ActorWeight{
		{Name: "ALICE", SceneCount: 2, IsPrincipal: true},
		{Name: "BOB", SceneCount: 1, IsPrincipal: false},
	}
	opts := TJPOptions{StartDate: "2026-01-01", SplitOverdubs: true}

	var sb strings.Builder
	EmitTJP(&sb, blocks, weights, opts)
	out := sb.String()

	// Scene 2 should depend on _p of scene 1, not _o
	if !strings.Contains(out, "depends block_alice_s001_p") {
		t.Error("scene 2 should depend on block_alice_s001_p (not _o)")
	}
}

func TestEmitTJP_SplitOverdubs_HeaderShowsBreakdown(t *testing.T) {
	sc := makeScene(1, "INT. A", "ALICE", "BOB")
	task := makeTask("block_alice_s001", "Sc.1 INT. A", sc, "", "ALICE", "BOB")
	blocks := []graph.Block{
		makeBlock("block_alice", "ALICE", "ALICE", []string{"ALICE"}, task),
	}
	weights := []graph.ActorWeight{
		{Name: "ALICE", SceneCount: 1, IsPrincipal: true},
		{Name: "BOB", SceneCount: 1, IsPrincipal: false},
	}

	var sb strings.Builder
	EmitTJP(&sb, blocks, weights, TJPOptions{StartDate: "2026-01-01", SplitOverdubs: true})
	out := sb.String()

	if !strings.Contains(out, "Overdub split: enabled") {
		t.Error("header should show 'Overdub split: enabled'")
	}
	if !strings.Contains(out, "principal + 1 overdub") {
		t.Error("header should show breakdown of principal + overdub tasks")
	}
}

func TestEmitTJP_NoSplit_HeaderShowsDisabled(t *testing.T) {
	opts := TJPOptions{StartDate: "2026-01-01", SplitOverdubs: false}
	var sb strings.Builder
	EmitTJP(&sb, nil, nil, opts)
	out := sb.String()

	if !strings.Contains(out, "Overdub split: disabled") {
		t.Error("header should show 'Overdub split: disabled'")
	}
}
