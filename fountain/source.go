package fountain

import (
	"bufio"
	"io"
	"regexp"
	"strings"
)

// sourceLine is a line of the script that may hold something to be read.
type sourceLine struct {
	raw string // as written, less any boneyard and notes
	num int    // line number in the file, counting from 1
}

func (l sourceLine) text() string { return strings.TrimSpace(l.raw) }

// keepsSpeechOpen reports whether l is the line of exactly two spaces that does
// not end a speech. Other whitespace, such as leftover indentation, is blank.
func (l sourceLine) keepsSpeechOpen() bool {
	return l.raw == "  "
}

func (l sourceLine) indented() bool {
	return strings.HasPrefix(l.raw, "\t") || strings.HasPrefix(l.raw, "   ")
}

func readLines(r io.Reader) ([]string, error) {
	scanner := bufio.NewScanner(r)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(lines) > 0 {
		lines[0] = strings.TrimPrefix(lines[0], "\uFEFF") // byte order mark
	}
	return lines, nil
}

// visibleLines removes what is never printed: boneyard, notes, sections,
// synopses and page breaks. A line left empty by this is dropped altogether, so
// that it neither ends a speech nor counts as the blank line before a cue.
func visibleLines(lines []string) []sourceLine {
	text, touched := removeHidden(strings.Join(lines, "\n"))
	var out []sourceLine
	for i, raw := range strings.Split(text, "\n") {
		l := sourceLine{raw: raw, num: i + 1}
		if touched[i] && l.text() == "" {
			continue
		}
		if t := l.text(); strings.HasPrefix(t, "#") || strings.HasPrefix(t, "=") {
			continue
		}
		out = append(out, l)
	}
	return out
}

// removeHidden cuts boneyard and notes out of text, keeping every newline so that
// line numbers hold. touched marks the lines, counting from 0, that lost
// something. An opening mark that is never closed is left as written.
func removeHidden(text string) (string, map[int]bool) {
	var out strings.Builder
	touched := make(map[int]bool)
	line := 0
	keep := func(s string) {
		out.WriteString(s)
		line += strings.Count(s, "\n")
	}
	for {
		start := strings.Index(text, "/*")
		if note := strings.Index(text, "[["); note >= 0 && (start < 0 || note < start) {
			start = note
		}
		if start < 0 {
			keep(text)
			return out.String(), touched
		}
		keep(text[:start])
		text = text[start:]

		n := hiddenLength(text)
		if n == 0 {
			keep(text[:2])
			text = text[2:]
			continue
		}
		newlines := strings.Count(text[:n], "\n")
		for i := 0; i <= newlines; i++ {
			touched[line+i] = true
		}
		keep(strings.Repeat("\n", newlines))
		text = text[n:]
	}
}

// hiddenLength returns the length of the boneyard or note that starts text, or 0
// if it is not closed. A note cannot cross an empty line, unless that line holds
// two spaces.
func hiddenLength(text string) int {
	closer := "*/"
	if strings.HasPrefix(text, "[[") {
		closer = "]]"
	}
	end := strings.Index(text[2:], closer)
	if end < 0 {
		return 0
	}
	end += 2
	if closer == "]]" {
		parts := strings.Split(text[:end], "\n")
		for i := 1; i < len(parts)-1; i++ {
			if l := (sourceLine{raw: parts[i]}); l.text() == "" && !l.keepsSpeechOpen() {
				return 0
			}
		}
	}
	return end + len(closer)
}

var titleKeyRegex = regexp.MustCompile(`^\p{L}[\p{L}\p{N} _'-]*:(.*)$`)

// skipTitlePage returns the lines that follow the title page. There is one when
// the script opens with a "Key: value" line, or with a key whose value is
// indented below it. It ends at the first blank line, other than a line of two
// spaces with more of an indented value after it.
func skipTitlePage(lines []sourceLine) []sourceLine {
	first := 0
	for first < len(lines) && lines[first].text() == "" {
		first++
	}
	if first == len(lines) || isSceneHeading(lines[first].text()) {
		return lines
	}
	m := titleKeyRegex.FindStringSubmatch(lines[first].raw)
	if m == nil {
		return lines
	}
	if strings.TrimSpace(m[1]) == "" {
		next := first + 1
		if next == len(lines) || !lines[next].indented() || lines[next].text() == "" {
			return lines
		}
	}
	for i := first + 1; i < len(lines); i++ {
		l := lines[i]
		if l.text() == "" {
			if l.keepsSpeechOpen() && i+1 < len(lines) && lines[i+1].indented() && lines[i+1].text() != "" {
				continue
			}
			return lines[i:]
		}
		if !l.indented() && isSceneHeading(l.text()) {
			return lines[i:]
		}
	}
	return nil
}
