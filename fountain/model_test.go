package fountain

import (
	"reflect"
	"strings"
	"testing"
)

func parseString(t *testing.T, text string) *Script {
	t.Helper()
	s, err := Parse(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSpeechIsKept(t *testing.T) {
	s := parseString(t, "Title: X\n\n/* cut\n\ntext */\nINT. A - DAY #1-A# (CONT'D)\n\n"+
		"BOB (V.O.) ^ (cont'd)\n(softly)\nHi [[why?]] there.\n[[a line\n  \nof notes]]\n(a long\naside)\nBye.\n")
	want := &Script{Scenes: []*Scene{{
		Number:       1,
		Header:       "INT. A - DAY",
		SourceNumber: "1-A",
		Speeches: []Speech{{
			Character:  "BOB",
			Extensions: []string{"V.O.", "cont'd"},
			Dual:       true,
			Lines: []Line{
				{Text: "(softly)", Parenthetical: true},
				{Text: "Hi  there."},
				{Text: "(a long", Parenthetical: true},
				{Text: "aside)", Parenthetical: true},
				{Text: "Bye."},
			},
			SourceLine: 8,
		}},
	}}}
	if !reflect.DeepEqual(s, want) {
		t.Errorf("got %+v %+v", s.Scenes[0], s.Scenes[0].Speeches)
	}
	if got := s.Scenes[0].Words(); got != 3 {
		t.Errorf("words: got %d, want 3", got)
	}
}

func TestParsingEdges(t *testing.T) {
	cases := []struct {
		name, script string
		view         view
		want         string
	}{
		{"tab on a blank line ends a speech", h + "BOB\nHi.\n\t\nAL\nHi.\n", speakers, "[AL BOB]"},
		{"indented blank line ends a speech", h + "BOB\nHi.\n    \nAL\nHi.\n", speakers, "[AL BOB]"},
		{"indented blank line ends the title page", "Title: X\n    \nNARRATOR\nHi.\n\n" + cue("BOB"), speakers, "[NARRATOR] [BOB]"},
		{"two spaces end the title page", "Title: X\n  \nNARRATOR\nHi.\n", speakers, "[NARRATOR]"},
		{"two spaces within a title page value", "Title:\n\tX\n  \n\tDRAFT\n\tfor review\n\n" + cue("BOB"), speakers, "[BOB]"},
		{"title page with an empty key", "Title:\n\tBIG\n\n" + cue("BOB"), speakers, "[BOB]"},
		{"unclosed boneyard is text", h + "BOB\nHi /* there.\n\nAL\nHi.\n", speakers, "[AL BOB]"},
		{"unclosed note is text", h + "BOB\nHi [[ there.\n\nAL\nHi ]] there.\n", speakers, "[AL BOB]"},
		{"removed line does not end a speech", h + "BOB\nOne.\n/* gone */\nTwo.\n", words, "[2]"},
		{"removed line is not the blank before a cue", h + "He reads\n[[x]]\nDANGER\nand runs.\n", speakers, "[]"},
		{"inline aside is speech", h + "BOB\n(aside) Hi (beat)\n", words, "[3]"},
		{"unclosed parenthetical is speech", h + "BOB\n(beat\nHi.\n", words, "[2]"},
		{"ellipsis is not a name", cue("AND THEN..."), speakers, "[]"},
		{"a name needs a letter", cue("1999."), speakers, "[]"},
		{"transition with a period", cue("FADE OUT."), speakers, "[]"},
		{"centred text", cue("> INTERLUDE <"), speakers, "[]"},
		{"blacklisted line", cue("THE END."), speakers, "[]"},
		{"blacklisted prefix", cue("SUPER: 1999"), speakers, "[]"},
		{"forced cue beats the blacklist", cue("@TAG"), speakers, "[TAG]"},
		{"non-Latin lower case is action", cue("привет"), speakers, "[]"},
		{"scene number after (CONT'D)", "INT. A - DAY (CONT'D) #2.#\n", headers, `"INT. A - DAY"`},
		{"opening transition is not a title page", "FADE IN:\n\n" + cue("BOB"), speakers, "[BOB]"},
		{"byte order mark before a title page", "\uFEFFTitle: X\n\n" + cue("BOB"), speakers, "[BOB]"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.view(parseString(t, c.script)); got != c.want {
				t.Errorf("got %s, want %s", got, c.want)
			}
		})
	}
}
