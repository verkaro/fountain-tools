package fountain

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
)

var transitionRegex = regexp.MustCompile(`(?i)^(FADE IN|FADE OUT|CUT TO|DISSOLVE TO|SMASH CUT|MATCH CUT|TIME CUT|WIPE TO|TRANSITION TO|TITLE OVER|CROSSFADE|INTERCUT|INTERCUT WITH|MONTAGE|SERIES OF SHOTS|FLASHBACK):?$`)
var shotHeadingRegex = regexp.MustCompile(`(?i)^(ON\s|ANGLE\s|CLOSE\s|WIDE\s|PULL\s|PUSH\s|TRACK\s|ZOOM\s)`)

// Upper-case lines that are not names: matched against the whole line, less any
// extensions and trailing periods.
var notNames = []string{
	"THE END", "ACT ONE", "ACT TWO", "ACT THREE", "WARNING!", "LATER",
	"MOMENTS LATER", "CONTINUOUS", "SAME TIME", "FINAL PRODUCTION DRAFT",
	"PREVIOUSLY ON", "COLD OPEN", "TEASER", "TAG", "ACT BREAK",
	"END OF ACT", "PRE-LAP", "TITLE CARD", "SUPER",
}

// Upper-case lines that are not names: matched at the start of the line.
var notNamePrefixes = []string{
	"ACT ONE ", "ACT TWO ", "ACT THREE ", "END OF ACT ", "THE END OF ",
	"PREVIOUSLY ON ", "LATER THAT ", "WARNING! ", "SUPER:", "TITLE CARD:",
	"PRE-LAP:",
}

// parseCue reads line as a character cue. The caller checks what surrounds it.
func parseCue(line string) (Speech, bool) {
	// Forced action, and forced transitions or centred text.
	if strings.HasPrefix(line, "!") || strings.HasPrefix(line, ">") {
		return Speech{}, false
	}
	clean, forced := strings.CutPrefix(cleanLineForLogic(line), "@")
	name, extensions, dual := splitCue(clean)
	if name == "" || !forced && !isName(name) {
		return Speech{}, false
	}
	return Speech{Character: name, Extensions: extensions, Dual: dual}, true
}

// cleanLineForLogic removes emphasis and centring marks.
func cleanLineForLogic(line string) string {
	line = strings.ReplaceAll(line, "*", "")
	line = strings.ReplaceAll(line, "_", "")
	line = strings.ReplaceAll(line, "<", "")
	line = strings.ReplaceAll(line, ">", "")
	return strings.TrimSpace(line)
}

// splitCue separates a cue into the name, its extensions and the ^ of dual
// dialogue, which may come in any order after the name.
func splitCue(s string) (name string, extensions []string, dual bool) {
	for {
		s = strings.TrimSpace(s)
		if rest, ok := strings.CutSuffix(s, "^"); ok {
			s, dual = rest, true
			continue
		}
		open := trailingParen(s)
		if open < 0 {
			return s, extensions, dual
		}
		extensions = slices.Insert(extensions, 0, strings.TrimSpace(s[open+1:len(s)-1]))
		s = s[:open]
	}
}

// trailingParen returns the index of the "(" that matches a ")" ending s, or -1.
func trailingParen(s string) int {
	if !strings.HasSuffix(s, ")") {
		return -1
	}
	depth := 0
	for i := len(s) - 1; i >= 0; i-- {
		switch s[i] {
		case ')':
			depth++
		case '(':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// isName reports whether an unforced cue, less its extensions, can be a name.
func isName(name string) bool {
	if len(name) > 50 {
		return false
	}
	if !strings.ContainsFunc(name, unicode.IsLetter) || strings.ContainsFunc(name, unicode.IsLower) {
		return false
	}
	// A colon marks a transition or a label; an ellipsis, a broken-off line.
	if strings.HasSuffix(name, ":") || strings.HasSuffix(name, "..") {
		return false
	}
	if strings.Contains(name, " AND ") || strings.Contains(name, " & ") {
		return false
	}
	bare := strings.TrimRight(name, ".")
	if transitionRegex.MatchString(bare) || shotHeadingRegex.MatchString(name) {
		return false
	}
	if slices.Contains(notNames, bare) {
		return false
	}
	return !slices.ContainsFunc(notNamePrefixes, func(p string) bool {
		return strings.HasPrefix(name, p)
	})
}
