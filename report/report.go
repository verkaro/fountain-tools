// Package report builds casting reports from a parsed script.
package report

import (
	"cmp"
	"slices"

	"github.com/verkaro/fountain-tools/fountain"
	"github.com/verkaro/fountain-tools/graph"
)

// Role summarizes one character.
type Role struct {
	Name     string
	Words    int     // spoken words
	Speeches int     // blocks of dialogue under a cue
	Scenes   int     // scenes in which the character speaks
	Share    float64 // percentage of all words spoken, group roles' included
}

// Roles returns every character, the most words first and ties by name.
func Roles(script *fountain.Script) []Role {
	byName := make(map[string]*Role)
	total := 0
	for _, scene := range script.Scenes {
		for _, name := range scene.Speakers() {
			if byName[name] == nil {
				byName[name] = &Role{Name: name}
			}
			byName[name].Scenes++
		}
		for _, speech := range scene.Speeches {
			total += speech.Words()
			if speech.Group {
				continue
			}
			role := byName[speech.Character]
			role.Speeches++
			role.Words += speech.Words()
		}
	}

	roles := make([]Role, 0, len(byName))
	for _, role := range byName {
		if total > 0 {
			role.Share = 100 * float64(role.Words) / float64(total)
		}
		roles = append(roles, *role)
	}
	slices.SortFunc(roles, func(a, b Role) int {
		return cmp.Or(cmp.Compare(b.Words, a.Words), cmp.Compare(a.Name, b.Name))
	})
	return roles
}

// Pair is two characters and the number of scenes in which both speak. With
// none, one actor can take both parts.
type Pair struct {
	A, B   Role // A's name sorts before B's
	Shared int
}

// Pairs returns every pair of characters, ordered by name.
func Pairs(script *fountain.Script) []Pair {
	roles := Roles(script)
	slices.SortFunc(roles, func(a, b Role) int { return cmp.Compare(a.Name, b.Name) })
	together := graph.BuildGraph(script)

	var pairs []Pair
	for i, a := range roles {
		for _, b := range roles[i+1:] {
			pairs = append(pairs, Pair{A: a, B: b, Shared: together.Adj[a.Name][b.Name]})
		}
	}
	return pairs
}

// Candidates returns the pairs that never share a scene.
func Candidates(script *fountain.Script) []Pair {
	return slices.DeleteFunc(Pairs(script), func(p Pair) bool { return p.Shared > 0 })
}
