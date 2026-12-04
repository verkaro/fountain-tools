package main

import (
	"bufio"
	"flag"
	"fmt"
	"github.com/verkaro/fountain-tools/cast"
	"github.com/verkaro/fountain-tools/emit"
	"github.com/verkaro/fountain-tools/fountain"
	"github.com/verkaro/fountain-tools/graph"
	"github.com/verkaro/fountain-tools/internal/newfile"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func main() {
	var (
		outputPath      = flag.String("o", "", "Output .tjp path, which must not exist yet (default: <script-stem>.tjp)")
		startDate       = flag.String("start-date", "2026-01-01", "Project start date (YYYY-MM-DD)")
		principalScenes = flag.Int("principal-scenes", 5, "Min scene count for an actor to be a principal anchor")
		wordsPerHour    = flag.Float64("words-per-hour", 150.0, "Spoken words per studio hour (effort calibration)")
		minEffort       = flag.Float64("min-effort", 0.25, "Minimum hours per scene task")
		splitOverdubs   = flag.Bool("split-overdubs", false, "Split scenes into principal (_p) and overdub (_o) tasks")
		inspect         = flag.Bool("inspect", false, "Print analysis table; do not emit .tjp")
		castPath        = flag.String("cast", "", "Cast file with aliases and group roles")
		verbose         = flag.Bool("v", false, "Verbose: print actor weights, signatures, block assignments to stderr")
	)
	flag.Parse()

	args := flag.Args()
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "Usage: scrip2go [flags] <script.fountain>")
		fmt.Fprintln(os.Stderr, "       scrip2go -help for flag list")
		os.Exit(1)
	}
	scriptPath := args[0]

	if err := checkValues(*startDate, *wordsPerHour, *minEffort, *principalScenes); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Open and parse source file.
	f, err := os.Open(scriptPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening %s: %v\n", scriptPath, err)
		os.Exit(1)
	}
	defer f.Close()

	script, err := fountain.Parse(f)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing %s: %v\n", scriptPath, err)
		os.Exit(1)
	}

	if *castPath != "" {
		rules, err := cast.Load(*castPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		var warnings []string
		script, warnings = rules.Apply(script)
		for _, warning := range warnings {
			fmt.Fprintf(os.Stderr, "Warning: %s: %s\n", *castPath, warning)
		}
	}

	if len(script.Scenes) == 0 {
		fmt.Fprintf(os.Stderr, "Warning: no scene headings found in %s\n", scriptPath)
	}

	// Cluster into blocks (needed for both inspect and emit).
	blocks, weights := graph.ClusterBlocks(script, *principalScenes)

	// The settings that decide how much work there is.
	effort := emit.TJPOptions{
		WordsPerHour:  *wordsPerHour,
		MinEffort:     *minEffort,
		SplitOverdubs: *splitOverdubs,
	}

	if *inspect {
		printInspection(blocks, weights, *principalScenes, effort)
		return
	}

	if *verbose {
		printVerbose(blocks, weights)
	}

	// Determine output path.
	outPath := *outputPath
	if outPath == "" {
		base := filepath.Base(scriptPath)
		stem := strings.TrimSuffix(base, filepath.Ext(base))
		outPath = stem + ".tjp"
	}

	base := filepath.Base(scriptPath)
	projectName := strings.TrimSuffix(base, filepath.Ext(base))

	opts := emit.TJPOptions{
		ProjectName:     projectName,
		SourceFile:      scriptPath,
		StartDate:       *startDate,
		WordsPerHour:    *wordsPerHour,
		MinEffort:       *minEffort,
		PrincipalScenes: *principalScenes,
		SplitOverdubs:   *splitOverdubs,
		LoadSummary:     true,
	}

	err = newfile.Create(outPath, func(w io.Writer) error {
		// EmitTJP does not check each write; the buffer keeps the first error.
		buffered := bufio.NewWriter(w)
		if err := emit.EmitTJP(buffered, blocks, weights, opts); err != nil {
			return err
		}
		return buffered.Flush()
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	scenes, overdubs, _ := workload(blocks, effort)
	fmt.Fprintf(os.Stderr, "%d tasks, %d actors → %s\n",
		scenes+overdubs, len(script.Characters()), outPath)
}

// leastEffort is the smallest -min-effort. Efforts are kept in tenths of an hour,
// so much less would round to nothing.
const leastEffort = 0.1

// checkValues rejects flag values that would give a meaningless schedule.
func checkValues(startDate string, wordsPerHour, minEffort float64, principalScenes int) error {
	if _, err := time.Parse("2006-01-02", startDate); err != nil {
		return fmt.Errorf("-start-date %q is not a date written as YYYY-MM-DD", startDate)
	}
	// Written this way round so that NaN fails too.
	if !(wordsPerHour > 0) || math.IsInf(wordsPerHour, 0) {
		return fmt.Errorf("-words-per-hour must be a number above zero, not %v", wordsPerHour)
	}
	if !(minEffort >= leastEffort) || math.IsInf(minEffort, 0) {
		return fmt.Errorf("-min-effort must be a number of at least %v, not %v", leastEffort, minEffort)
	}
	if principalScenes < 1 {
		return fmt.Errorf("-principal-scenes must be at least 1, not %d", principalScenes)
	}
	return nil
}

// workload counts the scene tasks and the overdub tasks split from them, and adds
// up the hours of both.
func workload(blocks []graph.Block, opts emit.TJPOptions) (scenes, overdubs int, hours float64) {
	for _, b := range blocks {
		for _, task := range b.Tasks {
			scenes++
			hours += emit.SceneEffort(task.Scene.Words(), opts.WordsPerHour, opts.MinEffort)
			if extra, split := emit.Overdub(b, task, opts); split {
				overdubs++
				hours += extra
			}
		}
	}
	return scenes, overdubs, hours
}

func printInspection(blocks []graph.Block, weights []graph.ActorWeight, principalScenes int, opts emit.TJPOptions) {
	// Build helper maps.
	principalSet := make(map[string]bool)
	for _, w := range weights {
		if w.IsPrincipal {
			principalSet[w.Name] = true
		}
	}
	// Map task ID → scene for nearest-prior display in solo section.
	taskIDToScene := make(map[string]*fountain.Scene)
	for _, b := range blocks {
		if b.Signature != "" {
			for _, task := range b.Tasks {
				taskIDToScene[task.ID] = task.Scene
			}
		}
	}

	// --- ACTOR WEIGHTS ---
	maxScenes := 0
	for _, w := range weights {
		if w.SceneCount > maxScenes {
			maxScenes = w.SceneCount
		}
	}

	var principals, supporting []graph.ActorWeight
	for _, w := range weights {
		if w.IsPrincipal {
			principals = append(principals, w)
		} else {
			supporting = append(supporting, w)
		}
	}

	fmt.Printf("ACTOR WEIGHTS\n")
	if len(principals) > 0 {
		fmt.Printf("  Principal actors (>= %d scenes):\n", principalScenes)
		for _, w := range principals {
			bar := barChart(w.SceneCount, maxScenes, 20)
			fmt.Printf("    %-20s %3d scenes   %s\n", w.Name, w.SceneCount, bar)
		}
	} else {
		fmt.Printf("  (no principals at threshold %d)\n", principalScenes)
	}
	fmt.Printf("\n")
	if len(supporting) > 0 {
		fmt.Printf("  Supporting actors (< %d scenes):\n", principalScenes)
		shown := supporting
		extra := 0
		if len(supporting) > 20 {
			shown = supporting[:20]
			extra = len(supporting) - 20
		}
		for _, w := range shown {
			fmt.Printf("    %-20s %3d scenes\n", w.Name, w.SceneCount)
		}
		if extra > 0 {
			fmt.Printf("    ... (%d others)\n", extra)
		}
	}
	fmt.Printf("\n")

	// --- RECORDING BLOCKS ---
	var soloBlock *graph.Block
	var principalBlocks []*graph.Block
	for i := range blocks {
		if blocks[i].Signature == "" {
			soloBlock = &blocks[i]
		} else {
			principalBlocks = append(principalBlocks, &blocks[i])
		}
	}

	fmt.Printf("RECORDING BLOCKS\n")
	for idx, b := range principalBlocks {
		_, _, estHours := workload([]graph.Block{*b}, opts)
		fmt.Printf("  Block %d:  %-25s %d scenes   est. %.1fh\n",
			idx+1, b.Label, len(b.Tasks), estHours)
		for _, task := range b.Tasks {
			fmt.Printf("    Sc.%-4d %-35s %s\n",
				task.Scene.Number, task.Scene.Header, inScene(task))
		}
	}
	if len(principalBlocks) == 0 {
		fmt.Printf("  (none — no principal actors at threshold %d)\n", principalScenes)
	}
	fmt.Printf("\n")

	// --- OVERDUB CANDIDATES ---
	fmt.Printf("OVERDUB CANDIDATES (scenes with both principal and supporting actors)\n")
	overdubCount := 0
	for _, b := range principalBlocks {
		for _, task := range b.Tasks {
			supp := sortedSupporting(task.Actors, principalSet)
			pacts := sortedPrincipals(task.Actors, principalSet)
			if len(supp) > 0 {
				overdubCount++
				fmt.Printf("  Sc.%-4d %-35s principal: %s   overdub: %s\n",
					task.Scene.Number, task.Scene.Header,
					strings.Join(pacts, ", "), strings.Join(supp, ", "))
			}
		}
	}
	if overdubCount == 0 {
		fmt.Printf("  (none)\n")
	}
	fmt.Printf("\n")

	// --- SOLO SUPPORTING SCENES ---
	fmt.Printf("SOLO SUPPORTING SCENES → scheduled after nearest prior principal\n")
	if soloBlock != nil && len(soloBlock.Tasks) > 0 {
		for _, task := range soloBlock.Tasks {
			afterDesc := "(no prior principal)"
			if task.DependsOn != "" {
				if sc, ok := taskIDToScene[task.DependsOn]; ok {
					afterDesc = fmt.Sprintf("(after Sc.%d)", sc.Number)
				} else {
					afterDesc = fmt.Sprintf("(after %s)", task.DependsOn)
				}
			}
			fmt.Printf("  Sc.%-4d %-35s %-25s %s\n",
				task.Scene.Number, task.Scene.Header,
				inScene(task), afterDesc)
		}
	} else {
		fmt.Printf("  (none)\n")
	}
	fmt.Printf("\n")

	// --- TOTALS ---
	numBlocks := len(principalBlocks)
	numSolo := 0
	if soloBlock != nil {
		numSolo = len(soloBlock.Tasks)
	}
	scenes, overdubs, totalHours := workload(blocks, opts)
	fmt.Printf("TOTALS\n")
	fmt.Printf("  Blocks: %d   Solo scenes: %d   Total tasks: %d", numBlocks, numSolo, scenes+overdubs)
	if opts.SplitOverdubs {
		fmt.Printf("  (%d principal + %d overdub)", scenes, overdubs)
	}
	fmt.Printf("\n")
	fmt.Printf("  Estimated recording hours: %.1fh  (not counting breaks, setup, direction)\n", totalHours)
}

// inScene lists who speaks in a task's scene.
func inScene(task *graph.SceneTask) string {
	names := sortedKeys(task.Actors)
	for _, g := range task.Groups {
		names = append(names, g+" (group)")
	}
	return strings.Join(names, ", ")
}

func printVerbose(blocks []graph.Block, weights []graph.ActorWeight) {
	fmt.Fprintln(os.Stderr, "=== ACTOR WEIGHTS ===")
	for _, w := range weights {
		role := "supporting"
		if w.IsPrincipal {
			role = "principal"
		}
		fmt.Fprintf(os.Stderr, "  %-25s %3d scenes  [%s]\n", w.Name, w.SceneCount, role)
	}
	fmt.Fprintln(os.Stderr, "=== BLOCK ASSIGNMENTS ===")
	for _, b := range blocks {
		if b.Signature == "" {
			fmt.Fprintf(os.Stderr, "  [solo] %d scenes\n", len(b.Tasks))
		} else {
			fmt.Fprintf(os.Stderr, "  %-30s sig=%q  %d scenes\n", b.ID, b.Signature, len(b.Tasks))
		}
	}
}

func sortedPrincipals(actors map[string]bool, principalSet map[string]bool) []string {
	var out []string
	for a := range actors {
		if principalSet[a] {
			out = append(out, a)
		}
	}
	sort.Strings(out)
	return out
}

func sortedSupporting(actors map[string]bool, principalSet map[string]bool) []string {
	var out []string
	for a := range actors {
		if !principalSet[a] {
			out = append(out, a)
		}
	}
	sort.Strings(out)
	return out
}

func barChart(value, max, width int) string {
	if max == 0 {
		return ""
	}
	n := int(math.Round(float64(value) / float64(max) * float64(width)))
	return strings.Repeat("█", n)
}

func sortedKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
