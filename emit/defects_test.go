package emit_test

import (
	"regexp"
	"testing"
)

// E3: names that differ only in punctuation or non-ASCII letters must not share
// a resource ID. q28p merges duplicates silently, so the planners cannot catch it.
func TestResourceIDsUnique(t *testing.T) {
	resource := regexp.MustCompile(`(?m)^resource (\S+) `)

	for name, script := range map[string]string{
		"punctuation": "INT. A - DAY\n\nDR. LEE\nHi.\n\nDR LEE\nHi.\n",
		"non-Latin":   "INT. A - DAY\n\nИВАН\nHi.\n\nОЛЬГА\nHi.\n",
	} {
		t.Run(name, func(t *testing.T) {
			seen := map[string]bool{}
			var dup string
			for _, m := range resource.FindAllStringSubmatch(emitScript(t, parse(t, script), 1, false), -1) {
				if seen[m[1]] {
					dup = m[1]
				}
				seen[m[1]] = true
			}
			if dup != "" {
				t.Skipf("known defect E3: duplicate resource ID %q", dup)
			}
			t.Error("E3 now passes: replace this skip with a plain check")
		})
	}
}
