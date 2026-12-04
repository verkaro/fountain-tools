package fountain

import (
	"slices"
	"strings"
)

// Script is a parsed screenplay.
type Script struct {
	Scenes []*Scene // number 0, if present, is the pre-scene
}

// Scene is one scene heading and the speeches under it.
type Scene struct {
	Number       int    // sequence number; this, not Header, identifies a scene
	Header       string // heading without its scene number or (CONT'D)
	SourceNumber string // from #12#
	Speeches     []Speech
}

// Speech is one character cue and the dialogue under it.
type Speech struct {
	Character  string   // cleaned name
	Extensions []string // V.O., CONT'D, ...
	Dual       bool     // marked with ^
	Lines      []Line
	SourceLine int // line of the cue, counting from 1
}

// Line is one line of a speech.
type Line struct {
	Text          string
	Parenthetical bool // not spoken
}

// Characters returns the names of everyone who speaks, sorted.
func (s *Script) Characters() []string {
	var names []string
	for _, scene := range s.Scenes {
		names = append(names, scene.Speakers()...)
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// Speakers returns the names of those who speak in the scene, sorted.
func (s *Scene) Speakers() []string {
	var names []string
	for _, speech := range s.Speeches {
		names = append(names, speech.Character)
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// Words returns the number of words spoken in the scene.
func (s *Scene) Words() int {
	n := 0
	for _, speech := range s.Speeches {
		n += speech.Words()
	}
	return n
}

// Words returns the number of words spoken, leaving out parentheticals.
func (s Speech) Words() int {
	n := 0
	for _, line := range s.Lines {
		if !line.Parenthetical {
			n += len(strings.Fields(line.Text))
		}
	}
	return n
}
