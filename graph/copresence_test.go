package graph

import (
	"github.com/verkaro/fountain-tools/fountain"
	"slices"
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

func makeScript(scenes ...*fountain.Scene) *fountain.Script {
	return &fountain.Script{Scenes: scenes}
}

func TestBuildGraph_Basic(t *testing.T) {
	script := makeScript(
		makeScene(1, "INT. KITCHEN", "ALICE", "BOB"),
		makeScene(2, "EXT. PARK", "ALICE", "CAROL"),
		makeScene(3, "INT. ROOM", "BOB"),
	)
	g := BuildGraph(script)

	if !g.Actors["ALICE"] || !g.Actors["BOB"] || !g.Actors["CAROL"] {
		t.Error("all actors should be in graph")
	}
	if g.Adj["ALICE"]["BOB"] != 1 {
		t.Error("ALICE and BOB should be co-present")
	}
	if g.Adj["ALICE"]["CAROL"] != 1 {
		t.Error("ALICE and CAROL should be co-present")
	}
	if g.Adj["BOB"]["CAROL"] != 0 {
		t.Error("BOB and CAROL should NOT be co-present")
	}
	if len(g.Edges) != 2 {
		t.Errorf("expected 2 edges, got %d", len(g.Edges))
	}
}

func TestBuildGraph_CountsScenesNotSpeeches(t *testing.T) {
	g := BuildGraph(makeScript(
		makeScene(1, "INT. A", "ALICE", "BOB", "ALICE", "BOB", "ALICE"),
		makeScene(2, "INT. A", "BOB", "ALICE"),
	))
	want := []Edge{{A: "ALICE", B: "BOB", Shared: 2}}
	if !slices.Equal(g.Edges, want) || g.Adj["ALICE"]["BOB"] != 2 || g.Adj["BOB"]["ALICE"] != 2 {
		t.Errorf("got %v %v", g.Edges, g.Adj)
	}
}

func TestBuildGraph_Empty(t *testing.T) {
	script := makeScript()
	g := BuildGraph(script)
	if len(g.Actors) != 0 {
		t.Error("expected no actors")
	}
	if len(g.Edges) != 0 {
		t.Error("expected no edges")
	}
}

func TestClusterBlocks_Empty(t *testing.T) {
	script := makeScript()
	blocks, weights := ClusterBlocks(script, 5)
	if len(blocks) != 0 {
		t.Errorf("expected 0 blocks, got %d", len(blocks))
	}
	if len(weights) != 0 {
		t.Errorf("expected 0 weights, got %d", len(weights))
	}
}

func TestClusterBlocks_PrincipalGrouping(t *testing.T) {
	// With threshold=2, ALICE and BOB (2 scenes each) are both principals.
	// Both scenes share the same signature → one block with 2 tasks.
	script := makeScript(
		makeScene(1, "INT. KITCHEN", "ALICE", "BOB"),
		makeScene(2, "EXT. PARK", "ALICE", "BOB"),
	)
	blocks, weights := ClusterBlocks(script, 2)

	for _, w := range weights {
		if !w.IsPrincipal {
			t.Errorf("expected %s to be principal at threshold=2", w.Name)
		}
	}
	if len(blocks) != 1 {
		t.Fatalf("expected 1 block, got %d", len(blocks))
	}
	if blocks[0].Signature != "ALICE|BOB" {
		t.Errorf("expected signature ALICE|BOB, got %q", blocks[0].Signature)
	}
	if len(blocks[0].Tasks) != 2 {
		t.Errorf("expected 2 tasks, got %d", len(blocks[0].Tasks))
	}
}

func TestClusterBlocks_SoloSupportingScenes(t *testing.T) {
	// With threshold=5, no actor is principal → all scenes become solo tasks
	// in one solo block.
	script := makeScript(
		makeScene(1, "INT. KITCHEN", "ALICE"),
		makeScene(2, "EXT. PARK", "BOB"),
	)
	blocks, _ := ClusterBlocks(script, 5)

	if len(blocks) != 1 {
		t.Fatalf("expected 1 solo block, got %d", len(blocks))
	}
	if blocks[0].Signature != "" {
		t.Errorf("expected empty signature for solo block, got %q", blocks[0].Signature)
	}
	if len(blocks[0].Tasks) != 2 {
		t.Errorf("expected 2 solo tasks, got %d", len(blocks[0].Tasks))
	}
}

func TestClusterBlocks_MixedPrincipals(t *testing.T) {
	// ALICE appears 3 times (principal at threshold=2), BOB 1 time (supporting).
	// All 3 scenes have signature "ALICE" → 1 principal block.
	script := makeScript(
		makeScene(1, "INT. A", "ALICE", "BOB"),
		makeScene(2, "INT. B", "ALICE"),
		makeScene(3, "INT. C", "ALICE"),
	)
	blocks, weights := ClusterBlocks(script, 2)

	alicePrincipal, bobPrincipal := false, false
	for _, w := range weights {
		if w.Name == "ALICE" {
			alicePrincipal = w.IsPrincipal
		}
		if w.Name == "BOB" {
			bobPrincipal = w.IsPrincipal
		}
	}
	if !alicePrincipal {
		t.Error("ALICE should be principal")
	}
	if bobPrincipal {
		t.Error("BOB should not be principal")
	}

	principalBlocks := 0
	for _, b := range blocks {
		if b.Signature != "" {
			principalBlocks++
		}
	}
	if principalBlocks != 1 {
		t.Errorf("expected 1 principal block, got %d", principalBlocks)
	}
}

func TestClusterBlocks_IntraBlockDepends(t *testing.T) {
	// Three scenes, all with same principals → one block, linear depends chain.
	script := makeScript(
		makeScene(1, "INT. A", "ALICE", "BOB"),
		makeScene(2, "INT. B", "ALICE", "BOB"),
		makeScene(3, "INT. C", "ALICE", "BOB"),
	)
	blocks, _ := ClusterBlocks(script, 1)

	if len(blocks) != 1 {
		t.Fatalf("expected 1 block, got %d", len(blocks))
	}
	tasks := blocks[0].Tasks
	if len(tasks) != 3 {
		t.Fatalf("expected 3 tasks, got %d", len(tasks))
	}
	if tasks[0].DependsOn != "" {
		t.Errorf("first task should have no depends, got %q", tasks[0].DependsOn)
	}
	if tasks[1].DependsOn != tasks[0].ID {
		t.Errorf("task 2 should depend on task 1 (%q), got %q", tasks[0].ID, tasks[1].DependsOn)
	}
	if tasks[2].DependsOn != tasks[1].ID {
		t.Errorf("task 3 should depend on task 2 (%q), got %q", tasks[1].ID, tasks[2].DependsOn)
	}
}

func TestClusterBlocks_CrossBlockDepends(t *testing.T) {
	// Two disjoint principal groups: ALICE (scenes 1-2), BOB (scenes 3-4).
	// With threshold=1, both are principals. Second block's first task
	// must depend on last task of first block.
	script := makeScript(
		makeScene(1, "INT. A", "ALICE"),
		makeScene(2, "INT. B", "ALICE"),
		makeScene(3, "INT. C", "BOB"),
		makeScene(4, "INT. D", "BOB"),
	)
	blocks, _ := ClusterBlocks(script, 1)

	principalBlocks := []*Block{}
	for i := range blocks {
		if blocks[i].Signature != "" {
			principalBlocks = append(principalBlocks, &blocks[i])
		}
	}
	if len(principalBlocks) != 2 {
		t.Fatalf("expected 2 principal blocks, got %d", len(principalBlocks))
	}

	b1 := principalBlocks[0]
	b2 := principalBlocks[1]

	if b1.Tasks[0].DependsOn != "" {
		t.Errorf("first task of first block should have no depends, got %q", b1.Tasks[0].DependsOn)
	}
	lastOfB1 := b1.Tasks[len(b1.Tasks)-1].ID
	if b2.Tasks[0].DependsOn != lastOfB1 {
		t.Errorf("first task of second block should depend on %q, got %q", lastOfB1, b2.Tasks[0].DependsOn)
	}
}

func TestClusterBlocks_TaskIDs(t *testing.T) {
	script := makeScript(
		makeScene(3, "INT. BLOOM FRONT HALL", "ALICE", "BOB"),
	)
	blocks, _ := ClusterBlocks(script, 1)

	if len(blocks) == 0 || len(blocks[0].Tasks) == 0 {
		t.Fatal("expected at least one task")
	}
	task := blocks[0].Tasks[0]
	if task.ID == "" {
		t.Error("task ID should not be empty")
	}
	if !strings.Contains(task.ID, "s003") {
		t.Errorf("task ID should contain s003 (scene number), got %q", task.ID)
	}
}

func TestClusterBlocks_SoloDependsNearestPrior(t *testing.T) {
	// ALICE is principal (scenes 1,2,4,5,6 = 5), BOB is supporting (scene 3 only).
	// Scene 3 is a solo supporting scene and should depend on the nearest prior
	// principal task (scene 2), NOT the last principal task overall.
	script := makeScript(
		makeScene(1, "INT. A", "ALICE"),
		makeScene(2, "INT. B", "ALICE"),
		makeScene(3, "INT. C", "BOB"), // solo, should depend on scene 2's task
		makeScene(4, "INT. D", "ALICE"),
		makeScene(5, "INT. E", "ALICE"),
		makeScene(6, "INT. F", "ALICE"),
	)
	blocks, _ := ClusterBlocks(script, 5)

	// Find solo block
	var soloBlock *Block
	for i := range blocks {
		if blocks[i].Signature == "" {
			soloBlock = &blocks[i]
			break
		}
	}
	if soloBlock == nil || len(soloBlock.Tasks) == 0 {
		t.Fatal("expected a solo block")
	}
	soloTask := soloBlock.Tasks[0]
	if soloTask.Scene.Number != 3 {
		t.Fatalf("expected solo scene 3, got %d", soloTask.Scene.Number)
	}
	// Should depend on scene 2's task (nearest prior), not scene 6
	if !strings.Contains(soloTask.DependsOn, "s002") {
		t.Errorf("solo scene 3 should depend on scene 2 task, got %q", soloTask.DependsOn)
	}
}

func TestClusterBlocks_SoloNoChaining(t *testing.T) {
	// Two solo scenes should each independently depend on their nearest prior,
	// NOT chain to each other.
	script := makeScript(
		makeScene(1, "INT. A", "ALICE"),
		makeScene(2, "INT. B", "ALICE"),
		makeScene(3, "INT. C", "ALICE"),
		makeScene(4, "INT. D", "ALICE"),
		makeScene(5, "INT. E", "ALICE"),
		makeScene(10, "INT. X", "BOB"),   // solo, nearest prior = scene 5
		makeScene(20, "INT. Y", "CAROL"), // solo, nearest prior = scene 5 (not scene 10)
	)
	blocks, _ := ClusterBlocks(script, 5)

	var soloBlock *Block
	for i := range blocks {
		if blocks[i].Signature == "" {
			soloBlock = &blocks[i]
			break
		}
	}
	if soloBlock == nil || len(soloBlock.Tasks) != 2 {
		t.Fatalf("expected solo block with 2 tasks, got %v", soloBlock)
	}

	task10 := soloBlock.Tasks[0]
	task20 := soloBlock.Tasks[1]

	// Both should depend on scene 5 (last principal), NOT on each other
	if !strings.Contains(task10.DependsOn, "s005") {
		t.Errorf("solo scene 10 should depend on scene 5 task, got %q", task10.DependsOn)
	}
	if !strings.Contains(task20.DependsOn, "s005") {
		t.Errorf("solo scene 20 should depend on scene 5 task (not scene 10), got %q", task20.DependsOn)
	}
	// Verify they don't depend on each other
	if task20.DependsOn == task10.ID {
		t.Error("solo scenes should not chain to each other")
	}
}

func TestClusterBlocks_SoloBeforeAllPrincipals(t *testing.T) {
	// Solo scene before any principal → no depends.
	script := makeScript(
		makeScene(1, "INT. A", "BOB"), // solo (threshold=2, BOB only appears once)
		makeScene(2, "INT. B", "ALICE"),
		makeScene(3, "INT. C", "ALICE"),
	)
	blocks, _ := ClusterBlocks(script, 2)

	var soloBlock *Block
	for i := range blocks {
		if blocks[i].Signature == "" {
			soloBlock = &blocks[i]
			break
		}
	}
	if soloBlock == nil || len(soloBlock.Tasks) == 0 {
		t.Fatal("expected a solo block")
	}
	if soloBlock.Tasks[0].DependsOn != "" {
		t.Errorf("solo scene before all principals should have no depends, got %q",
			soloBlock.Tasks[0].DependsOn)
	}
}

func TestClusterBlocks_AllScenesCovered(t *testing.T) {
	// 6 scenes across mixed principal/solo scenarios → all scenes covered.
	script := makeScript(
		makeScene(1, "ACT 1 SC 1", "ALICE", "BOB"),
		makeScene(2, "ACT 1 SC 2", "ALICE", "BOB"),
		makeScene(3, "ACT 2 SC 1", "BOB", "CAROL"),
		makeScene(4, "ACT 2 SC 2", "BOB", "CAROL"),
		makeScene(5, "ACT 3 SC 1", "ALICE"),
		makeScene(6, "ACT 3 SC 2", "CAROL"),
	)
	blocks, _ := ClusterBlocks(script, 2)

	total := 0
	for _, b := range blocks {
		total += len(b.Tasks)
	}
	if total != 6 {
		t.Errorf("expected 6 tasks total, got %d", total)
	}
}
