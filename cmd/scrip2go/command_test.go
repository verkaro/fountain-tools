package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const small = "INT. A - DAY\n\nAL\nHi.\n"

// inDir runs the command in dir and returns everything it printed.
func inDir(dir, bin string, args ...string) (string, error) {
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// scriptDir returns a directory holding small as s.fountain.
func scriptDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "s.fountain"), []byte(small), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestExistingFileIsNotReplaced(t *testing.T) {
	bin, dir := build(t), scriptDir(t)
	if out, err := inDir(dir, bin, "s.fountain"); err != nil {
		t.Fatalf("first run: %v\n%s", err, out)
	}
	const edited = "edited by hand\n"
	if err := os.WriteFile(filepath.Join(dir, "s.tjp"), []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}

	for file, args := range map[string][]string{
		"s.tjp":      {"s.fountain"},
		"s.fountain": {"-o", "s.fountain", "s.fountain"},
	} {
		before, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			t.Fatal(err)
		}
		out, err := inDir(dir, bin, args...)
		if err == nil || !strings.Contains(out, file) {
			t.Errorf("%v: %v %q", args, err, out)
		}
		if after, err := os.ReadFile(filepath.Join(dir, file)); err != nil || string(after) != string(before) {
			t.Errorf("%v changed %s: %q, %v", args, file, after, err)
		}
	}

	// Inspecting writes nothing, so an existing file is no obstacle.
	if out, err := inDir(dir, bin, "-inspect", "s.fountain"); err != nil {
		t.Errorf("-inspect: %v\n%s", err, out)
	}
}

func TestBadValuesAreRejected(t *testing.T) {
	bin, dir := build(t), scriptDir(t)
	for _, args := range [][]string{
		{"-start-date", "nonsense"},
		{"-start-date", "2026-13-01"},
		{"-start-date", "2026-1-5"},
		{"-start-date", ""},
		{"-words-per-hour", "0"},
		{"-words-per-hour", "-5"},
		{"-words-per-hour", "NaN"},
		{"-words-per-hour", "Inf"},
		{"-min-effort", "0"},
		{"-min-effort", "0.01"},
		{"-min-effort", "NaN"},
		{"-min-effort", "Inf"},
		{"-principal-scenes", "0"},
	} {
		for _, extra := range [][]string{nil, {"-inspect"}} {
			all := append(append(append([]string{}, args...), extra...), "s.fountain")
			out, err := inDir(dir, bin, all...)
			if err == nil || !strings.Contains(out, args[0]) {
				t.Errorf("%q: %v %q", all, err, out)
			}
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "s.tjp")); err == nil {
		t.Error("a rejected run wrote a file")
	}
}

func TestSmallestValuesAreAccepted(t *testing.T) {
	bin, dir := build(t), scriptDir(t)
	out, err := inDir(dir, bin, "-min-effort", "0.1", "-principal-scenes", "1", "-words-per-hour", "0.5", "s.fountain")
	if err != nil {
		t.Errorf("%v\n%s", err, out)
	}
}
