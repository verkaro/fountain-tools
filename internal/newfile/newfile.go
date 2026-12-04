// Package newfile writes output files without replacing any.
package newfile

import (
	"fmt"
	"io"
	"os"
)

// Create writes a new file, refusing to replace an existing one. Nothing is left
// behind if writing fails.
func Create(path string, write func(io.Writer) error) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	err = write(f)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
		return fmt.Errorf("writing %s: %w", path, err)
	}
	return nil
}
