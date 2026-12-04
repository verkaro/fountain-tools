package emit_test

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/verkaro/fountain-tools/emit"
	"github.com/verkaro/fountain-tools/fountain"
	"github.com/verkaro/fountain-tools/graph"
)

// generate runs the whole pipeline on a script file.
func generate(t *testing.T, path string, principalScenes int, split bool) string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	report, err := fountain.ParseFountain(f)
	if err != nil {
		t.Fatal(err)
	}
	return emitReport(t, report, principalScenes, split)
}

func emitReport(t *testing.T, report *fountain.ScriptReport, principalScenes int, split bool) string {
	t.Helper()
	blocks, weights := graph.ClusterBlocks(report, principalScenes)

	var sb strings.Builder
	opts := emit.TJPOptions{
		ProjectName:     "test",
		PrincipalScenes: principalScenes,
		SplitOverdubs:   split,
		LoadSummary:     true,
	}
	if err := emit.EmitTJP(&sb, blocks, weights, opts); err != nil {
		t.Fatal(err)
	}
	return sb.String()
}

func parse(t *testing.T, script string) *fountain.ScriptReport {
	t.Helper()
	report, err := fountain.ParseFountain(strings.NewReader(script))
	if err != nil {
		t.Fatal(err)
	}
	return report
}

var oneResource = regexp.MustCompile(`^ +allocate [A-Za-z0-9_-]+( +#.*)?$`)

func TestAllocateTakesOneResource(t *testing.T) {
	for _, path := range []string{"../testdata/stress.fountain", "../testdata/signal.fountain"} {
		// A threshold of 2 gives both principals and supporting actors.
		for _, split := range []bool{false, true} {
			lines := 0
			for _, line := range strings.Split(generate(t, path, 2, split), "\n") {
				if !strings.HasPrefix(strings.TrimSpace(line), "allocate") {
					continue
				}
				lines++
				if !oneResource.MatchString(line) {
					t.Errorf("%s split=%v: %q", path, split, line)
				}
			}
			if lines == 0 {
				t.Errorf("%s split=%v: no allocate lines", path, split)
			}
		}
	}
}

func TestAllocatePrimary(t *testing.T) {
	// BOB has more scenes than ALICE, so BOB is allocated where they meet.
	out := emitReport(t, parse(t, "INT. A - DAY\n\nALICE\nHi.\n\nBOB\nHi.\n\nINT. B - DAY\n\nBOB\nHi.\n"), 1, false)
	if !strings.Contains(out, "allocate bob  # also requires: alice\n") {
		t.Errorf("want bob allocated:\n%s", out)
	}

	// Equal scene counts: first name alphabetically.
	out = emitReport(t, parse(t, "INT. A - DAY\n\nZED\nHi.\n\nAMY\nHi.\n"), 1, false)
	if !strings.Contains(out, "allocate amy  # also requires: zed\n") {
		t.Errorf("want amy allocated:\n%s", out)
	}
}

func TestQuotesAndBackslashesRemovedFromStrings(t *testing.T) {
	out := emitReport(t, parse(t, "INT. THE \"RED\" ROOM \\ DEN - DAY\n\nAL \"ACE\" LEE\nHi.\n"), 1, false)
	for _, want := range []string{`"Sc.1 INT. THE 'RED' ROOM / DEN - DAY"`, `"AL 'ACE' LEE"`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s:\n%s", want, out)
		}
	}
}
