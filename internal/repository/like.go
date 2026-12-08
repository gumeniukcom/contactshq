package repository

import "strings"

// likePattern builds the LIKE operand for a search needle: case-folded with Go's
// ToLower (the fold both engines' LOWER approximates — see spec 002's divergence on fold
// width), wrapped for a contains match, and with every LIKE metacharacter escaped so the
// needle is literal text: a contact whose note says `100%` is found by searching `100%`,
// and a search for `%` does not match the world.
//
// The backslash is escaped first, then `%` and `_` — escaping in any other order
// double-escapes the escape character itself. Every LIKE in a query built from user text
// must carry an explicit `ESCAPE '\'` clause: SQLite has no default LIKE escape and
// PostgreSQL's is backslash, so the clause supplies what one engine lacks and pins what
// the other guesses.
func likePattern(needle string) string {
	lowered := strings.ToLower(needle)
	var b strings.Builder
	b.Grow(len(lowered) + 2)
	for _, r := range lowered {
		switch r {
		case '\\', '%', '_':
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return "%" + b.String() + "%"
}
