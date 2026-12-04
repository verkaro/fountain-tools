package report

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/verkaro/fountain-tools/fountain"
)

var tables = map[string]func(*fountain.Script) [][]string{
	"roles":      rolesTable,
	"scenes":     scenesTable,
	"doubling":   doublingTable,
	"candidates": candidatesTable,
}

// Names lists the reports that Write knows.
var Names = []string{"roles", "scenes", "doubling", "candidates"}

// Known reports whether name is one of Names.
func Known(name string) bool { return tables[name] != nil }

// Write writes the named report as CSV, with a header row.
func Write(w io.Writer, name string, script *fountain.Script) error {
	table := tables[name]
	if table == nil {
		return fmt.Errorf("unknown report %q (want %s)", name, strings.Join(Names, ", "))
	}
	return csv.NewWriter(w).WriteAll(table(script)) // WriteAll flushes
}

func rolesTable(script *fountain.Script) [][]string {
	rows := [][]string{{"Character", "Words", "Speeches", "Share %", "Scenes"}}
	for _, r := range Roles(script) {
		rows = append(rows, []string{
			r.Name, strconv.Itoa(r.Words), strconv.Itoa(r.Speeches),
			strconv.FormatFloat(r.Share, 'f', 2, 64), strconv.Itoa(r.Scenes),
		})
	}
	return rows
}

// scenesTable lists every scene, including those where nobody speaks. Names are
// separated by semicolons, since a name may hold a comma. Group roles have their
// own column and are not part of the cast size.
func scenesTable(script *fountain.Script) [][]string {
	rows := [][]string{{"Scene", "Script number", "Header", "Speakers", "Cast size", "Words", "Group roles"}}
	for _, s := range script.Scenes {
		speakers := s.Speakers()
		rows = append(rows, []string{
			strconv.Itoa(s.Number), s.SourceNumber, s.Header, strings.Join(speakers, "; "),
			strconv.Itoa(len(speakers)), strconv.Itoa(s.Words()), strings.Join(s.Groups(), "; "),
		})
	}
	return rows
}

func doublingTable(script *fountain.Script) [][]string {
	rows := [][]string{{"Character A", "Character B", "Shared scenes", "Can double"}}
	for _, p := range Pairs(script) {
		can := "no"
		if p.Shared == 0 {
			can = "yes"
		}
		rows = append(rows, []string{p.A.Name, p.B.Name, strconv.Itoa(p.Shared), can})
	}
	return rows
}

// candidatesTable lists the pairs that can double, with the size of each part.
func candidatesTable(script *fountain.Script) [][]string {
	rows := [][]string{{"Character A", "Words A", "Scenes A", "Character B", "Words B", "Scenes B"}}
	for _, p := range Candidates(script) {
		rows = append(rows, []string{
			p.A.Name, strconv.Itoa(p.A.Words), strconv.Itoa(p.A.Scenes),
			p.B.Name, strconv.Itoa(p.B.Words), strconv.Itoa(p.B.Scenes),
		})
	}
	return rows
}
