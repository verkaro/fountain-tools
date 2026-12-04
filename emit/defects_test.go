package emit_test

import (
	"regexp"
	"strings"
	"testing"
)

// E3: names that differ only in punctuation, accents or script must not share a
// resource ID. q28p merges duplicates silently, so the planners cannot catch it.
func TestResourceIDsUnique(t *testing.T) {
	resource := regexp.MustCompile(`(?m)^resource (\S+) "(.*)"$`)
	valid := regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)
	allocated := regexp.MustCompile(`(?m)^ +allocate (\S+)(?: +# also requires: (.*))?$`)
	long := "THE VERY LONG NAMED KEEPER OF THE NORTHERN "

	for _, c := range []struct {
		name  string
		cast  []string
		wants map[string]string // expected IDs, where they matter
	}{
		{"punctuation", []string{"DR. LEE", "DR LEE"}, map[string]string{"DR LEE": "dr_lee", "DR. LEE": "dr_lee_2"}},
		{"suffix taken", []string{"DR LEE", "DR LEE 2", "DR. LEE"}, map[string]string{"DR LEE 2": "dr_lee_2", "DR. LEE": "dr_lee_3"}},
		{"accents", []string{"JOSE", "JOSÉ", "ZOË", "ŁUCJA"}, map[string]string{"JOSE": "jose", "JOSÉ": "jose_2", "ZOË": "zoe", "ŁUCJA": "lucja"}},
		{"combining accent", []string{"ZOE\u0308"}, map[string]string{"ZOE\u0308": "zoe"}},
		{"non-Latin", []string{"ИВАН", "ОЛЬГА", "ИВАН 2"}, nil},
		{"keyword", []string{"TASK", "R TASK"}, map[string]string{"R TASK": "r_task", "TASK": "r_task_2"}},
		{"long names", []string{long + "DOOR", long + "GATE"}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			text := "INT. A - DAY\n\n"
			for _, name := range c.cast {
				text += name + "\nHi.\n\n"
			}
			out := emitScript(t, parse(t, text), 1, false)

			ids := map[string]string{} // by name
			seen := map[string]bool{}
			for _, m := range resource.FindAllStringSubmatch(out, -1) {
				id, name := m[1], m[2]
				if seen[id] || !valid.MatchString(id) {
					t.Errorf("duplicate or invalid resource ID %q", id)
				}
				seen[id], ids[name] = true, id
			}
			if len(ids) != len(c.cast) {
				t.Fatalf("want %d resources:\n%s", len(c.cast), out)
			}
			for name, want := range c.wants {
				if ids[name] != want {
					t.Errorf("%s: got %q, want %q", name, ids[name], want)
				}
			}

			// The allocation and its comment use the same IDs.
			m := allocated.FindStringSubmatch(out)
			if m == nil {
				t.Fatalf("no allocate line:\n%s", out)
			}
			named := []string{m[1]}
			if m[2] != "" {
				named = append(named, strings.Split(m[2], ", ")...)
			}
			for _, id := range named {
				if !seen[id] {
					t.Errorf("allocate refers to unknown resource %q", id)
				}
				delete(seen, id)
			}
			if len(seen) != 0 {
				t.Errorf("resources missing from the allocation: %v", seen)
			}
		})
	}
}
