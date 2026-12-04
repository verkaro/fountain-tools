package main

import (
	"bytes"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// These tests run the built command and compare everything it writes with files
// recorded earlier. After an intended change in output, run
//
//	go test ./cmd/scrip2go -update
//
// and review the difference.
var update = flag.Bool("update", false, "rewrite the golden files")

const (
	testdata = "../../testdata"
	// localScript is an optional full-length script that is not part of the
	// repository. Its golden files stay beside it, untracked.
	localScript = testdata + "/local/Big-Fish.fountain"
)

type variant struct {
	name  string
	flags []string
}

var variants = []variant{
	{"default", nil},
	{"threshold2", []string{"-principal-scenes", "2"}},
	{"split", []string{"-split-overdubs"}},
	{"threshold2-split", []string{"-principal-scenes", "2", "-split-overdubs"}},
	{"calibrated", []string{"-principal-scenes", "2", "-words-per-hour", "40", "-min-effort", "0.5", "-start-date", "2030-02-03", "-v"}},
	{"inspect", []string{"-inspect"}},
	{"inspect-threshold2", []string{"-principal-scenes", "2", "-inspect"}},
	{"inspect-split", []string{"-principal-scenes", "2", "-split-overdubs", "-inspect"}},
}

func build(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "scrip2go")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	return bin
}

// run returns standard output, standard error and the written file, if any.
func run(t *testing.T, bin, script string, flags []string) string {
	t.Helper()
	abs, err := filepath.Abs(script)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	args := append(append([]string{"-o", "out.tjp"}, flags...), abs)
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(bin, args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("%v: %v\n%s", args, err, stderr.String())
	}
	var all strings.Builder
	all.WriteString("=== stdout ===\n" + stdout.String())
	all.WriteString("=== stderr ===\n" + stderr.String())
	if file, err := os.ReadFile(filepath.Join(dir, "out.tjp")); err == nil {
		all.WriteString("=== out.tjp ===\n")
		all.Write(file)
	}
	return all.String()
}

func compare(t *testing.T, bin, script, goldenDir string, mustExist bool, variants []variant) {
	t.Helper()
	stem := strings.TrimSuffix(filepath.Base(script), ".fountain")
	for _, v := range variants {
		t.Run(stem+"/"+v.name, func(t *testing.T) {
			got := run(t, bin, script, v.flags)
			path := filepath.Join(goldenDir, stem+"."+v.name+".golden")
			if *update {
				if err := os.MkdirAll(goldenDir, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if os.IsNotExist(err) && !mustExist {
				t.Skip("no golden file recorded; run with -update")
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				g, w := strings.Split(got, "\n"), strings.Split(string(want), "\n")
				i := 0
				for i < len(g)-1 && i < len(w)-1 && g[i] == w[i] {
					i++
				}
				t.Errorf("%s differs from line %d:\n got: %s\nwant: %s", path, i+1, g[i], w[i])
			}
		})
	}
}

func TestGolden(t *testing.T) {
	bin := build(t)
	for _, name := range []string{"stress", "signal", "blocks", "names", "ensemble", "hamlet"} {
		compare(t, bin, filepath.Join(testdata, name+".fountain"), filepath.Join(testdata, "golden"), true, variants)
	}
}

func TestCastGolden(t *testing.T) {
	castFile, err := filepath.Abs(filepath.Join(testdata, "ensemble.cast"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []variant
	for _, v := range variants {
		cases = append(cases, variant{"cast-" + v.name, append([]string{"-cast", castFile}, v.flags...)})
	}
	compare(t, build(t), filepath.Join(testdata, "ensemble.fountain"), filepath.Join(testdata, "golden"), true, cases)
}

func TestLocalGolden(t *testing.T) {
	if _, err := os.Stat(localScript); err != nil {
		t.Skip("no local full-length script")
	}
	compare(t, build(t), localScript, filepath.Join(testdata, "local", "golden"), false, variants)
}
