// Package cast applies casting decisions that a script does not hold: which
// names are the same character, and which are group roles.
//
// A cast file has one decision on each line:
//
//	# The same part at two ages.
//	YOUNG EDWARD = EDWARD
//	group: THE CROWD
//
// Names are matched exactly, as the roles report prints them. Aliases are applied
// first, so a group is named as the alias target. A group role is left out of the
// cast: it has no role in the reports, cannot double and does not count towards a
// recording block. Its words are still spoken words.
package cast

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/verkaro/fountain-tools/fountain"
)

// Rules are the contents of a cast file.
type Rules struct {
	aliases map[string]alias
	groups  map[string]int // line numbers
}

type alias struct {
	target string
	line   int
}

// Load reads the cast file at path.
func Load(path string) (*Rules, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rules, err := Read(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return rules, nil
}

// Read reads a cast file.
func Read(r io.Reader) (*Rules, error) {
	rules := &Rules{aliases: make(map[string]alias), groups: make(map[string]int)}
	scanner := bufio.NewScanner(r)
	for n := 1; scanner.Scan(); n++ {
		line := scanner.Text()
		if n == 1 {
			line = strings.TrimPrefix(line, "\uFEFF")
		}
		line = strings.TrimSpace(line)
		// "#" starts a comment only at the start: GUARD #2 is a name.
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if err := rules.add(line, n); err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return rules, rules.check()
}

func (r *Rules) add(line string, n int) error {
	malformed := fmt.Errorf("want %q or %q, got %q", "ALIAS = NAME", "group: NAME", line)

	if name, ok := strings.CutPrefix(line, "group:"); ok {
		name = strings.TrimSpace(name)
		if name == "" || strings.Contains(name, "=") {
			return malformed
		}
		r.groups[name] = n
		return nil
	}

	from, to, ok := strings.Cut(line, "=")
	from, to = strings.TrimSpace(from), strings.TrimSpace(to)
	if !ok || from == "" || to == "" || strings.Contains(to, "=") {
		return malformed
	}
	if from == to {
		return fmt.Errorf("%s is given as an alias of itself", from)
	}
	if old, ok := r.aliases[from]; ok && old.target != to {
		return fmt.Errorf("%s is already an alias of %s (line %d)", from, old.target, old.line)
	}
	r.aliases[from] = alias{to, n}
	return nil
}

// check rejects rules that contradict each other. Reporting the earliest line
// keeps the message the same from run to run.
func (r *Rules) check() error {
	var found []problem
	for _, a := range r.aliases {
		if next, ok := r.aliases[a.target]; ok {
			found = append(found, problem{a.line, fmt.Sprintf(
				"%s is itself an alias of %s (line %d); name that instead", a.target, next.target, next.line)})
		}
	}
	for name, line := range r.groups {
		if a, ok := r.aliases[name]; ok {
			found = append(found, problem{line, fmt.Sprintf(
				"%s is an alias of %s (line %d); mark that as the group", name, a.target, a.line)})
		}
	}
	if len(found) == 0 {
		return nil
	}
	sortProblems(found)
	return fmt.Errorf("%s", found[0])
}

type problem struct {
	line int
	text string
}

func (p problem) String() string { return fmt.Sprintf("line %d: %s", p.line, p.text) }

func sortProblems(p []problem) {
	slices.SortFunc(p, func(a, b problem) int {
		return cmp.Or(cmp.Compare(a.line, b.line), cmp.Compare(a.text, b.text))
	})
}

// Apply returns a copy of script with aliases renamed and group roles marked. The
// script itself is not changed. The warnings point out names that look mistyped.
func (r *Rules) Apply(script *fountain.Script) (*fountain.Script, []string) {
	before := make(map[string]bool)
	after := make(map[string]bool)
	out := &fountain.Script{}
	for _, scene := range script.Scenes {
		copied := *scene
		copied.Speeches = slices.Clone(scene.Speeches)
		for i := range copied.Speeches {
			speech := &copied.Speeches[i]
			before[speech.Character] = true
			if a, ok := r.aliases[speech.Character]; ok {
				speech.Character = a.target
			}
			after[speech.Character] = true
			if _, ok := r.groups[speech.Character]; ok {
				speech.Group = true
			}
		}
		out.Scenes = append(out.Scenes, &copied)
	}
	return out, r.warnings(before, after)
}

func (r *Rules) warnings(before, after map[string]bool) []string {
	var found []problem
	sources := make(map[string]int) // aliases seen in the script, by target
	for from, a := range r.aliases {
		if before[from] {
			sources[a.target]++
		} else {
			found = append(found, problem{a.line, from + " does not speak in the script"})
		}
	}
	// A new name that gathers several aliases is deliberate; a new name for just
	// one may be a spelling mistake.
	for from, a := range r.aliases {
		if before[from] && !before[a.target] && sources[a.target] == 1 {
			found = append(found, problem{a.line, fmt.Sprintf("%s becomes %s, a name not in the script", from, a.target)})
		}
	}
	for name, line := range r.groups {
		if !after[name] {
			found = append(found, problem{line, name + " does not speak in the script"})
		}
	}
	sortProblems(found)
	var out []string
	for _, p := range found {
		out = append(out, p.String())
	}
	return out
}
