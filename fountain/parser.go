package fountain

import (
	"bufio"
	"io"
	"regexp"
	"strings"
)

// Scene is one scene heading and the set of character names present in it.
type Scene struct {
	Number    int
	Header    string
	Chars     map[string]bool // keyed by cleaned name
	WordCount int             // total spoken words in this scene (dialogue only)
}

// ScriptReport is the full parsed result needed by scrip2go.
type ScriptReport struct {
	Scenes     []*Scene
	Characters map[string]bool // set of all unique cleaned character names
}

// Regexes copied verbatim from script-auditor.
var sceneHeadingRegex = regexp.MustCompile(`(?i)^((?:INT|EXT|EST|I/E|INT\/EXT|EXT\/INT)[\.\s\/]|\.[a-zA-Z0-9])`)
var upperCaseRegex = regexp.MustCompile(`^[^a-z]*$`)
var transitionRegex = regexp.MustCompile(`(?i)^(FADE IN|FADE OUT|CUT TO|DISSOLVE TO|SMASH CUT|MATCH CUT|TIME CUT|WIPE TO|TRANSITION TO|TITLE OVER|CROSSFADE|INTERCUT|INTERCUT WITH|MONTAGE|SERIES OF SHOTS|FLASHBACK):?$`)
var shotHeadingRegex = regexp.MustCompile(`(?i)^(ON\s|ANGLE\s|CLOSE\s|WIDE\s|PULL\s|PUSH\s|TRACK\s|ZOOM\s)`)
var metadataKeyRegex = regexp.MustCompile(`^\s*[A-Za-z0-9\s]+:\s*.+`)
var contdRegex = regexp.MustCompile(`(?i)\s*\(CONT'?D\)$`)

// ParseFountain reads a Fountain screenplay and returns a ScriptReport.
// Returns an error if the reader cannot be read; a script with no scenes
// or no characters returns an empty report (not an error).
func ParseFountain(r io.Reader) (*ScriptReport, error) {
	scanner := bufio.NewScanner(r)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	report := &ScriptReport{
		Characters: make(map[string]bool),
	}

	// Synthetic pre-scene to capture characters before the first scene heading.
	preScene := &Scene{
		Number: 0,
		Header: "PRE-SCENE",
		Chars:  make(map[string]bool),
	}
	currentScene := preScene
	sceneCounter := 0
	inMetadataBlock := true

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])

		if line == "" {
			continue
		}

		// 1. Scene Heading
		if sceneHeadingRegex.MatchString(line) {
			// Flush pre-scene if it captured any characters.
			if currentScene == preScene && len(preScene.Chars) > 0 {
				report.Scenes = append(report.Scenes, preScene)
			}
			inMetadataBlock = false
			sceneCounter++
			cleanHeader := strings.TrimPrefix(line, ".")
			cleanHeader = strings.TrimSpace(contdRegex.ReplaceAllString(cleanHeader, ""))
			currentScene = &Scene{
				Number: sceneCounter,
				Header: cleanHeader,
				Chars:  make(map[string]bool),
			}
			report.Scenes = append(report.Scenes, currentScene)
			continue
		}

		// 2. Metadata block
		if inMetadataBlock {
			if metadataKeyRegex.MatchString(line) {
				continue
			}
			if strings.HasPrefix(lines[i], "\t") || strings.HasPrefix(lines[i], "   ") {
				continue
			}
			inMetadataBlock = false
		}

		// 3. Character cue — must be preceded by a blank line
		prevBlank := i == 0 || strings.TrimSpace(lines[i-1]) == ""
		if prevBlank && isPotentialCharacter(line) {
			dialogueIdx := -1
			if i+1 < len(lines) {
				trimmedNext := strings.TrimSpace(lines[i+1])
				if trimmedNext != "" && !sceneHeadingRegex.MatchString(trimmedNext) {
					dialogueIdx = i + 1
				}
			}

			if dialogueIdx != -1 {
				rawCharName := cleanLineForLogic(line)
				charName := cleanCharacterName(rawCharName)

				if isValidCharacterName(charName) {
					report.Characters[charName] = true
					if !currentScene.Chars[charName] {
						currentScene.Chars[charName] = true
					}

					// Skip dialogue lines, counting words for effort estimation.
					i = dialogueIdx
					for i < len(lines) {
						dLine := strings.TrimSpace(lines[i])
						if dLine == "" {
							break
						}
						if sceneHeadingRegex.MatchString(dLine) {
							i--
							break
						}
						currentScene.WordCount += len(strings.Fields(dLine))
						i++
					}
					continue
				}
			}
		}
	}

	// Include pre-scene only if it has characters and wasn't already added.
	if currentScene == preScene && len(preScene.Chars) > 0 {
		report.Scenes = append(report.Scenes, preScene)
	}

	return report, nil
}

func cleanLineForLogic(line string) string {
	line = strings.ReplaceAll(line, "*", "")
	line = strings.ReplaceAll(line, "_", "")
	line = strings.ReplaceAll(line, "<", "")
	line = strings.ReplaceAll(line, ">", "")
	return strings.TrimSpace(line)
}

func isPotentialCharacter(line string) bool {
	clean := cleanLineForLogic(line)
	if clean == "" {
		return false
	}
	if !upperCaseRegex.MatchString(clean) {
		return false
	}
	if transitionRegex.MatchString(clean) {
		return false
	}
	if strings.HasSuffix(clean, "TO:") || strings.HasSuffix(clean, ":") {
		return false
	}
	if strings.HasSuffix(clean, ".") {
		return false
	}
	if shotHeadingRegex.MatchString(clean) {
		return false
	}
	if strings.Contains(clean, " AND ") || strings.Contains(clean, " & ") {
		return false
	}
	blacklist := []string{
		"THE END", "ACT ONE", "ACT TWO", "ACT THREE", "WARNING!", "LATER",
		"MOMENTS LATER", "CONTINUOUS", "SAME TIME", "FINAL PRODUCTION DRAFT",
		"PREVIOUSLY ON", "COLD OPEN", "TEASER", "TAG", "ACT BREAK",
		"END OF ACT", "PRE-LAP", "TITLE CARD", "SUPER",
	}
	for _, b := range blacklist {
		if strings.Contains(clean, b) {
			return false
		}
	}
	return true
}

func cleanCharacterName(raw string) string {
	re := regexp.MustCompile(`\s*\(.*\)$`)
	clean := re.ReplaceAllString(raw, "")
	clean = strings.TrimSuffix(clean, "^")
	return strings.TrimSpace(clean)
}

func isValidCharacterName(name string) bool {
	if name == "" {
		return false
	}
	if len(name) > 50 {
		return false
	}
	return true
}
