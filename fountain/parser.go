// Package fountain reads Fountain screenplays and audio-drama scripts.
package fountain

import (
	"io"
	"regexp"
	"strings"
)

var sceneHeadingRegex = regexp.MustCompile(`(?i)^((?:INT|EXT|EST|I/E|INT\/EXT|EXT\/INT)[\.\s\/]|\.[\p{L}\p{N}])`)
var contdRegex = regexp.MustCompile(`(?i)\s*\(CONT['’]?D\)$`)
var sceneNumberRegex = regexp.MustCompile(`\s*#([\p{L}\p{N}.-]+)#$`)

// Parse reads a Fountain screenplay. It returns an error if the reader cannot be
// read; a script with no scenes or no speech is not an error.
func Parse(r io.Reader) (*Script, error) {
	raw, err := readLines(r)
	if err != nil {
		return nil, err
	}
	lines := skipTitlePage(visibleLines(raw))

	script := &Script{}
	// Speech before the first heading goes into a pre-scene.
	preScene := &Scene{Number: 0, Header: "PRE-SCENE"}
	scene := preScene
	number := 0

	for i := 0; i < len(lines); i++ {
		text := lines[i].text()
		if text == "" {
			continue
		}
		// A heading needs a blank line before it; what follows the title page, or
		// starts the file, counts as having one.
		blankBefore := i == 0 || lines[i-1].text() == ""
		if blankBefore && isSceneHeading(text) {
			number++
			scene = &Scene{Number: number}
			scene.Header, scene.SourceNumber = parseHeading(text)
			script.Scenes = append(script.Scenes, scene)
			continue
		}

		// A cue has a blank line before it and dialogue straight after it.
		if !blankBefore {
			continue
		}
		if i+1 == len(lines) || lines[i+1].text() == "" {
			continue
		}
		speech, ok := parseCue(text)
		if !ok {
			continue
		}
		speech.SourceLine = lines[i].num
		var n int
		speech.Lines, n = readDialogue(lines[i+1:])
		scene.Speeches = append(scene.Speeches, speech)
		i += n
	}

	if len(preScene.Speeches) > 0 {
		script.Scenes = append([]*Scene{preScene}, script.Scenes...)
	}
	return script, nil
}

func isSceneHeading(text string) bool { return sceneHeadingRegex.MatchString(text) }

// parseHeading separates a scene heading from its scene number and (CONT'D).
func parseHeading(text string) (header, number string) {
	header = strings.TrimPrefix(text, ".")
	for {
		header = strings.TrimSpace(header)
		if m := sceneNumberRegex.FindStringSubmatchIndex(header); m != nil {
			header, number = header[:m[0]], header[m[2]:m[3]]
		} else if m := contdRegex.FindStringIndex(header); m != nil {
			header = header[:m[0]]
		} else {
			return header, number
		}
	}
}

// readDialogue reads the speech that starts lines, which runs to a blank line. It
// also returns the number of lines read. A line in it that looks like a scene
// heading is speech, having no blank line before it.
func readDialogue(lines []sourceLine) ([]Line, int) {
	var speech []Line
	n := 0
	for ; n < len(lines); n++ {
		text := lines[n].text()
		if lines[n].keepsSpeechOpen() {
			continue
		}
		if text == "" {
			break
		}
		speech = append(speech, Line{Text: text})
	}
	markParentheticals(speech)
	return speech, n
}
