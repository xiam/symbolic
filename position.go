package symbolic

import (
	"bytes"
	"fmt"
	"unicode/utf8"
)

// Position is a 1-based line and 0-based rune column in a source buffer.
type Position struct {
	Line   int
	Column int
	Offset int
}

// String formats p as "line:column".
func (p Position) String() string {
	return fmt.Sprintf("%d:%d", p.Line, p.Column)
}

// PositionAt converts a byte offset in src (after an optional leading UTF-8
// BOM) to a 1-based line and 0-based rune column. Offsets past the end of src
// clamp to the end of src; negative offsets clamp to 0.
func PositionAt(src []byte, offset int) Position {
	s := bytes.TrimPrefix(src, []byte("\ufeff"))
	if offset < 0 {
		offset = 0
	}
	if offset > len(s) {
		offset = len(s)
	}

	line := 1
	col := 0
	for i := 0; i < offset; {
		r, size := utf8.DecodeRune(s[i:offset])
		if r == '\n' {
			line++
			col = 0
		} else {
			col++
		}
		i += size
	}
	return Position{Line: line, Column: col, Offset: offset}
}
