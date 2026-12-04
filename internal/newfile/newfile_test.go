package newfile

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func write(text string, err error) func(io.Writer) error {
	return func(w io.Writer) error {
		io.WriteString(w, text)
		return err
	}
}

func TestCreate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out")
	if err := Create(path, write("first", nil)); err != nil {
		t.Fatal(err)
	}
	if err := Create(path, write("second", nil)); !errors.Is(err, os.ErrExist) {
		t.Errorf("existing file: %v", err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "first" {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestCreateFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out")
	failed := errors.New("failed")
	if err := Create(path, write("part", failed)); !errors.Is(err, failed) {
		t.Errorf("got %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("file left behind: %v", err)
	}
}
