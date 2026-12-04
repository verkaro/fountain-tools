// Command script-auditor writes casting reports for a Fountain script.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/verkaro/fountain-tools/cast"
	"github.com/verkaro/fountain-tools/fountain"
	"github.com/verkaro/fountain-tools/report"
)

func main() {
	name := flag.String("report", "roles", "Report to write: "+strings.Join(report.Names, ", "))
	output := flag.String("o", "", "Output file, which must not exist yet (default: standard output)")
	castPath := flag.String("cast", "", "Cast file with aliases and group roles")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: script-auditor [flags] <script.fountain>    (- reads standard input)")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(1)
	}
	if err := run(*name, *castPath, flag.Arg(0), *output); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(name, castPath, scriptPath, outputPath string) error {
	// Checked first, so that a mistake leaves no empty output file behind.
	if !report.Known(name) {
		return fmt.Errorf("unknown report %q (want %s)", name, strings.Join(report.Names, ", "))
	}

	var rules *cast.Rules
	if castPath != "" {
		var err error
		if rules, err = cast.Load(castPath); err != nil {
			return err
		}
	}
	script, err := read(scriptPath)
	if err != nil {
		return err
	}
	if rules != nil {
		var warnings []string
		script, warnings = rules.Apply(script)
		for _, warning := range warnings {
			fmt.Fprintf(os.Stderr, "Warning: %s: %s\n", castPath, warning)
		}
	}
	if len(script.Characters()) == 0 {
		fmt.Fprintf(os.Stderr, "Warning: no speech found in %s\n", scriptPath)
	}

	if outputPath == "" {
		if err := report.Write(os.Stdout, name, script); err != nil {
			return fmt.Errorf("writing the report: %w", err)
		}
		return nil
	}
	return create(outputPath, func(w io.Writer) error { return report.Write(w, name, script) })
}

func read(path string) (*fountain.Script, error) {
	in := os.Stdin
	if path != "-" {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		in = f
	}
	script, err := fountain.Parse(in)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return script, nil
}

// create writes a new file, refusing to replace an existing one. Nothing is left
// behind if writing fails.
func create(path string, write func(io.Writer) error) error {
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
