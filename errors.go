package symbolic

import (
	"fmt"

	p "github.com/xiam/leafkit/parser"
	"github.com/xiam/leafkit/tree"
)

// SyntaxError describes a syntax or literal-conversion error returned by Parse.
type SyntaxError struct {
	Span tree.Span
	Kind p.TokenKind
	Text string
	EOF  bool
	Err  error
}

func (e *SyntaxError) Error() string {
	switch {
	case e.Err != nil:
		return fmt.Sprintf("syntax error at byte %d..%d: %v", e.Span.Start, e.Span.End, e.Err)
	case e.EOF:
		return fmt.Sprintf("syntax error at byte %d: unexpected EOF", e.Span.Start)
	default:
		return fmt.Sprintf("syntax error at byte %d..%d: unexpected %s %q", e.Span.Start, e.Span.End, e.Kind, e.Text)
	}
}

// Unwrap returns the underlying error, if any (for example *strconv.NumError).
func (e *SyntaxError) Unwrap() error {
	return e.Err
}
