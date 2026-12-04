package emit_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/verkaro/fountain-tools/cast"
	"github.com/verkaro/fountain-tools/emit"
	"github.com/verkaro/fountain-tools/fountain"
	"github.com/verkaro/fountain-tools/graph"
)

// task returns the body of the task for a scene.
func task(t *testing.T, out string, scene string) string {
	t.Helper()
	m := regexp.MustCompile(`(?s)\ntask \S+ "Sc\.` + scene + ` [^\n]*\{\n(.*?)\n\}`).FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("no task for scene %s:\n%s", scene, out)
	}
	return m[1]
}

func withCast(t *testing.T, script, rules string) *fountain.Script {
	t.Helper()
	r, err := cast.Read(strings.NewReader(rules))
	if err != nil {
		t.Fatal(err)
	}
	s, _ := r.Apply(parse(t, script))
	return s
}

// A group is booked only where nobody else speaks, since every task needs a
// resource; its words count towards effort wherever it speaks.
func TestGroupRoles(t *testing.T) {
	words := strings.Repeat("word ", 150) // an hour
	script := "INT. A - DAY\n\nAL\n" + words + "\n\nCROWD\n" + words +
		"\n\nINT. B - DAY\n\nAL\nHi.\n\nINT. C - DAY\n\nCROWD\n" + words + "\n"

	out := emitScript(t, withCast(t, script, "group: CROWD\n"), 2, false)
	if got := task(t, out, "1"); got != "    effort 2.0h\n    allocate al\n    # group roles: CROWD" {
		t.Errorf("mixed scene:\n%s", got)
	}
	if got := task(t, out, "3"); !strings.HasPrefix(got, "    effort 1.0h\n    allocate crowd\n") {
		t.Errorf("group-only scene:\n%s", got)
	}
	for _, want := range []string{
		"# Group roles, not cast: CROWD\n",
		"# Principals (>=2 scenes): AL\n",
		"# CROWD                group        1       1 block        1.0h\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}

	// A group that never speaks alone is not a resource at all.
	out = emitScript(t, withCast(t, script[:strings.Index(script, "\n\nINT. C")], "group: CROWD\n"), 1, true)
	if strings.Contains(out, "resource crowd") || strings.Contains(out, "allocate crowd") {
		t.Errorf("group booked:\n%s", out)
	}
}

func TestEveryTaskHasOneResourceWithCast(t *testing.T) {
	for _, split := range []bool{false, true} {
		out := generate(t, castScript, 2, split)
		tasks := strings.Count(out, "\ntask ")
		allocations := strings.Count(out, "\n    allocate ")
		if tasks == 0 || tasks != allocations {
			t.Errorf("split=%v: %d tasks, %d allocations:\n%s", split, tasks, allocations, out)
		}
	}
}

// Roles given the same performer are booked as one resource.
func TestPerformer(t *testing.T) {
	script := parse(t, "INT. A - DAY\n\nAL\nHi.\n\nBEA\nHi.\n\nCY\nHi.\n\nINT. B - DAY\n\nCY\nHi.\n")
	blocks, weights := graph.ClusterBlocks(script, 5)
	var out strings.Builder
	err := emit.EmitTJP(&out, blocks, weights, emit.TJPOptions{Performer: func(role string) string {
		if role == "CY" {
			return "AL"
		}
		return role
	}})
	if err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "resource al \"AL\"\nresource bea \"BEA\"\n\n") {
		t.Errorf("resources:\n%s", got)
	}
	// AL, with CY's scenes as well as their own, is the one allocated.
	if want := "    allocate al  # also requires: bea\n"; !strings.Contains(task(t, got, "1"), strings.TrimSuffix(want, "\n")) {
		t.Errorf("allocation:\n%s", got)
	}
}
