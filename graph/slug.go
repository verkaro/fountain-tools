package graph

import (
	"strings"
	"unicode"
)

// accented maps lower-case Latin letters beyond ASCII to the letters that stand
// for them in identifiers.
var accented = func() map[rune]string {
	m := make(map[rune]string)
	for plain, letters := range map[string]string{
		"a": "àáâãäåāăą", "c": "çćĉċč", "d": "ðďđ", "e": "èéêëēĕėęě",
		"g": "ĝğġģ", "h": "ĥħ", "i": "ìíîïĩīĭįı", "j": "ĵ", "k": "ķ",
		"l": "ĺļľŀł", "n": "ñńņňŉ", "o": "òóôõöøōŏő", "r": "ŕŗř",
		"s": "śŝşšș", "t": "ţťŧț", "u": "ùúûüũūŭůűų", "w": "ŵ", "y": "ýÿŷ",
		"z": "źżž", "ae": "æ", "ij": "ĳ", "ng": "ŋ", "oe": "œ", "ss": "ß",
		"th": "þ",
	} {
		for _, r := range letters {
			m[r] = plain
		}
	}
	return m
}()

// Slug turns a name into the lower-case ASCII letters, digits and underscores
// that the planners allow in an identifier. Spaces become underscores, accents
// are removed and punctuation is dropped. A name that cannot be written that way,
// such as one in a non-Latin script, becomes "actor_" and a hash of the name.
// Different names can give the same slug.
func Slug(name string) string {
	var b strings.Builder
	usable := false
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
			usable = true
		case r == ' ' || r == '_':
			b.WriteByte('_')
		case accented[r] != "":
			b.WriteString(accented[r])
			usable = true
		case unicode.IsLetter(r) || unicode.IsNumber(r):
			return "actor_" + shortHash(name)
		}
	}
	if !usable {
		return "actor_" + shortHash(name)
	}
	return b.String()
}
