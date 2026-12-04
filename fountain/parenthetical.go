package fountain

import (
	"strings"
	"unicode"
)

// markParentheticals marks the lines of a speech that belong to parentheticals.
func markParentheticals(lines []Line) {
	for i := 0; i < len(lines); i++ {
		for n := parentheticalLength(lines[i:]); n > 0; n-- {
			lines[i].Parenthetical = true
			if n > 1 {
				i++
			}
		}
	}
}

// parentheticalLength returns the number of lines taken by a parenthetical that
// starts lines, or 0 if none does. A parenthetical may wrap, and holds nothing
// outside its parentheses. One that is never closed is read as speech.
func parentheticalLength(lines []Line) int {
	if !strings.HasPrefix(cleanLineForLogic(lines[0].Text), "(") {
		return 0
	}
	depth := 0
	for i, line := range lines {
		for _, r := range cleanLineForLogic(line.Text) {
			switch {
			case r == '(':
				depth++
			case depth == 0 && !unicode.IsSpace(r):
				return 0 // speech beside the parentheses
			case r == ')':
				depth--
			}
		}
		if depth == 0 {
			return i + 1
		}
	}
	return 0
}
