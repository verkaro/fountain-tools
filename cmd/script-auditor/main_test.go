package main

import (
	"bytes"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/verkaro/fountain-tools/report"
)

// The reports on the test scripts are compared with files recorded earlier.
// After an intended change, run
//
//	go test ./cmd/script-auditor -update
//
// and review the difference.
var update = flag.Bool("update", false, "rewrite the golden files")

const testdata = "../../testdata"

func build(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "script-auditor")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	return bin
}

type result struct {
	stdout, stderr string
	err            error
}

func invoke(dir, stdin, bin string, args ...string) result {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(bin, args...)
	cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = dir, strings.NewReader(stdin), &stdout, &stderr
	err := cmd.Run()
	return result{stdout.String(), stderr.String(), err}
}

// compare checks every report on script, with the flags given. label tells the
// golden files for different flags apart.
func compare(t *testing.T, bin, script, goldenDir string, mustExist bool, label string, flags ...string) {
	t.Helper()
	abs, err := filepath.Abs(script)
	if err != nil {
		t.Fatal(err)
	}
	stem := strings.TrimSuffix(filepath.Base(script), ".fountain")
	for _, name := range report.Names {
		t.Run(stem+"/"+label+name, func(t *testing.T) {
			dir := t.TempDir()
			got := invoke(dir, "", bin, append(slices.Clone(flags), "-report", name, abs)...)
			if got.err != nil || got.stderr != "" {
				t.Fatalf("%v: %s", got.err, got.stderr)
			}
			if left, _ := os.ReadDir(dir); len(left) != 0 {
				t.Errorf("wrote files in the current directory: %v", left)
			}
			path := filepath.Join(goldenDir, stem+"."+label+name+".golden")
			if *update {
				if err := os.MkdirAll(goldenDir, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(got.stdout), 0o644); err != nil {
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
			if got.stdout != string(want) {
				t.Errorf("output differs from %s; run with -update and review", path)
			}
		})
	}
}

func TestGolden(t *testing.T) {
	bin := build(t)
	for _, name := range []string{"stress", "signal", "blocks", "names", "ensemble", "hamlet"} {
		compare(t, bin, filepath.Join(testdata, name+".fountain"), filepath.Join(testdata, "golden"), true, "")
	}
}

func TestCastGolden(t *testing.T) {
	castFile, err := filepath.Abs(filepath.Join(testdata, "ensemble.cast"))
	if err != nil {
		t.Fatal(err)
	}
	compare(t, build(t), filepath.Join(testdata, "ensemble.fountain"), filepath.Join(testdata, "golden"), true, "cast-", "-cast", castFile)
}

func TestCastMessages(t *testing.T) {
	bin := build(t)
	dir := t.TempDir()
	for name, text := range map[string]string{"typo.cast": "group: AL\ngroup: NOBODY\n", "bad.cast": "AL = AL\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got := invoke(dir, small, bin, "-cast", "typo.cast", "-")
	if got.err != nil || !strings.Contains(got.stderr, "typo.cast: line 2: NOBODY does not speak") {
		t.Errorf("warning: %v %q", got.err, got.stderr)
	}
	for _, file := range []string{"bad.cast", "none.cast"} {
		got := invoke(dir, small, bin, "-cast", file, "-o", "new.csv", "-")
		if got.err == nil || !strings.Contains(got.stderr, file) {
			t.Errorf("%s: %v %q", file, got.err, got.stderr)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "new.csv")); err == nil {
		t.Error("a failed run created its output file")
	}
}

func TestLocalGolden(t *testing.T) {
	script := filepath.Join(testdata, "local", "Big-Fish.fountain")
	if _, err := os.Stat(script); err != nil {
		t.Skip("no local full-length script")
	}
	compare(t, build(t), script, filepath.Join(testdata, "local", "golden"), false, "")
}

const small = "INT. A - DAY\n\nAL\nHi.\n"

func TestCommand(t *testing.T) {
	bin := build(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "s.fountain"), []byte(small), 0o644); err != nil {
		t.Fatal(err)
	}
	roles := "Character,Words,Speeches,Share %,Scenes\nAL,1,1,100.00,1\n"
	exists := func(name string) bool {
		_, err := os.Stat(filepath.Join(dir, name))
		return err == nil
	}

	if got := invoke(dir, "", bin, "s.fountain"); got.err != nil || got.stdout != roles {
		t.Errorf("default report: %v %q", got.err, got.stdout)
	}
	if got := invoke(dir, small, bin, "-"); got.err != nil || got.stdout != roles {
		t.Errorf("standard input: %v %q", got.err, got.stdout)
	}
	if got := invoke(dir, "", bin, "-o", "roles.csv", "s.fountain"); got.err != nil || got.stdout != "" {
		t.Errorf("-o: %v %q %q", got.err, got.stdout, got.stderr)
	}
	if file, _ := os.ReadFile(filepath.Join(dir, "roles.csv")); string(file) != roles {
		t.Errorf("-o wrote %q", file)
	}

	for name, args := range map[string][]string{
		"existing output":       {"-report", "scenes", "-o", "roles.csv", "s.fountain"},
		"output over the input": {"-o", "s.fountain", "s.fountain"},
		"unknown report":        {"-report", "all", "-o", "new.csv", "s.fountain"},
		"missing script":        {"-o", "new.csv", "none.fountain"},
		"no directory":          {"-o", "none/new.csv", "s.fountain"},
		"no script named":       {},
		"flag after the script": {"s.fountain", "-report", "scenes"},
	} {
		if got := invoke(dir, "", bin, args...); got.err == nil || got.stderr == "" || got.stdout != "" {
			t.Errorf("%s: err %v, stdout %q, stderr %q", name, got.err, got.stdout, got.stderr)
		}
	}
	if exists("new.csv") {
		t.Error("a failed run created its output file")
	}
	for name, want := range map[string]string{"roles.csv": roles, "s.fountain": small} {
		if file, _ := os.ReadFile(filepath.Join(dir, name)); string(file) != want {
			t.Errorf("%s was changed: %q", name, file)
		}
	}
}

func TestFailedWriteExitsNonZero(t *testing.T) {
	full, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)
	if err != nil {
		t.Skip("no /dev/full")
	}
	defer full.Close()

	cmd := exec.Command(build(t), "-")
	cmd.Stdin, cmd.Stdout = strings.NewReader(small), full
	if err := cmd.Run(); err == nil {
		t.Error("exit status 0 after a failed write")
	}
}
