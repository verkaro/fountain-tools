package emit_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// localScript is an optional full-length script that is not part of the
// repository. See testdata/README.md.
const localScript = "../testdata/local/Big-Fish.fountain"

// TestPlannersAcceptOutput feeds generated files to whichever planners are
// installed.
func TestPlannersAcceptOutput(t *testing.T) {
	scripts := []string{"../testdata/stress.fountain", "../testdata/signal.fountain", "../testdata/names.fountain", "../testdata/hamlet.fountain"}
	if _, err := os.Stat(localScript); err == nil {
		scripts = append(scripts, localScript)
	}

	for _, planner := range []string{"q28e", "q28p"} {
		t.Run(planner, func(t *testing.T) {
			bin, err := exec.LookPath(planner)
			if err != nil {
				t.Skipf("%s not installed", planner)
			}
			for _, script := range append(scripts, castScript) {
				for _, split := range []bool{false, true} {
					for _, threshold := range []int{2, 5} {
						path := filepath.Join(t.TempDir(), "out.tjp")
						if err := os.WriteFile(path, []byte(generate(t, script, threshold, split)), 0o644); err != nil {
							t.Fatal(err)
						}
						if out, err := exec.Command(bin, "plan", path).CombinedOutput(); err != nil {
							t.Errorf("%s split=%v threshold=%d: %v\n%.400s", script, split, threshold, err, out)
						}
					}
				}
			}
		})
	}
}
