package symbolic

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/xiam/bytescan/cursor"
	p "github.com/xiam/leafkit/parser"
	"github.com/xiam/leafkit/tree"
)

// REPLOptions configures an interactive symbolic REPL loop.
type REPLOptions struct {
	// Prompt is printed before each new form (defaults to "symbolic> ").
	Prompt string
	// ContPrompt is printed when a form continues across lines (defaults to "... ").
	ContPrompt string
	// Eval is called for each parsed *File. When nil, the REPL prints the
	// canonical encoded S-expression via Fprint.
	Eval func(w io.Writer, file *File) error
}

// replState tracks incremental bracket and string nesting across lines so
// Enter-time continuation runs in O(len(line)) without re-parsing the prefix.
type replState struct {
	stack    []byte
	inString bool
	mismatch bool
}

func (s *replState) reset() {
	s.stack = s.stack[:0]
	s.inString = false
	s.mismatch = false
}

func (s *replState) feedLine(line string) {
	if s.inString {
		idx := strings.IndexByte(line, '"')
		if idx < 0 {
			return
		}
		s.inString = false
		line = line[idx+1:]
	}

	if line == "" {
		return
	}

	sc := newScanner(cursor.NewReader(strings.NewReader(line)))
	for {
		tok, err := sc.Next()
		if err != nil {
			return
		}
		switch p.TokenKind(tok.Type()) {
		case LParenToken:
			s.stack = append(s.stack, '(')
		case LBracketToken:
			s.stack = append(s.stack, '[')
		case LBraceToken:
			s.stack = append(s.stack, '{')
		case RParenToken:
			if len(s.stack) == 0 || s.stack[len(s.stack)-1] != '(' {
				s.mismatch = true
				return
			}
			s.stack = s.stack[:len(s.stack)-1]
		case RBracketToken:
			if len(s.stack) == 0 || s.stack[len(s.stack)-1] != '[' {
				s.mismatch = true
				return
			}
			s.stack = s.stack[:len(s.stack)-1]
		case RBraceToken:
			if len(s.stack) == 0 || s.stack[len(s.stack)-1] != '{' {
				s.mismatch = true
				return
			}
			s.stack = s.stack[:len(s.stack)-1]
		case ColonToken, DotToken, BackslashToken:
			s.mismatch = true
			return
		case UnterminatedStringToken:
			s.inString = true
			return
		}
	}
}

func (s *replState) incomplete() bool {
	if s.mismatch {
		return false
	}
	return s.inString || len(s.stack) > 0
}

// Incomplete reports whether src has an unclosed bracket or string that
// requires additional input lines before it can be parsed.
func Incomplete(src []byte) bool {
	s := strings.TrimPrefix(string(src), "\ufeff")
	var st replState
	for _, line := range strings.Split(s, "\n") {
		st.feedLine(line)
	}
	return st.incomplete()
}

// RunREPL runs a line-oriented symbolic REPL reading from in and writing
// prompts, results, and errors to out. It continues reading lines when a form
// has unclosed brackets or strings, handles arbitrarily long lines, and stops
// cleanly on io.EOF.
func RunREPL(in io.Reader, out io.Writer, opts REPLOptions) error {
	prompt := opts.Prompt
	if prompt == "" {
		prompt = "symbolic> "
	}
	contPrompt := opts.ContPrompt
	if contPrompt == "" {
		contPrompt = "... "
	}

	evalFn := opts.Eval
	if evalFn == nil {
		evalFn = func(w io.Writer, file *File) error {
			if len(file.Items) == 0 {
				return nil
			}
			if err := Fprint(w, file); err != nil {
				return err
			}
			_, err := io.WriteString(w, "\n")
			return err
		}
	}

	reader := bufio.NewReader(in)
	var buf strings.Builder
	var st replState

	for {
		if buf.Len() == 0 {
			if _, err := io.WriteString(out, prompt); err != nil {
				return err
			}
		} else {
			if _, err := io.WriteString(out, contPrompt); err != nil {
				return err
			}
		}

		rawLine, readErr := reader.ReadString('\n')
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return readErr
		}
		if errors.Is(readErr, io.EOF) && len(rawLine) == 0 {
			if buf.Len() > 0 {
				if _, err := Parse([]byte(buf.String())); err != nil {
					if _, werr := fmt.Fprintf(out, "error: %v\n", err); werr != nil {
						return werr
					}
				}
			}
			return nil
		}

		line := strings.TrimSuffix(rawLine, "\n")
		scanLine := line
		if buf.Len() == 0 {
			scanLine = strings.TrimPrefix(line, "\ufeff")
		} else {
			buf.WriteByte('\n')
		}
		buf.WriteString(line)
		st.feedLine(scanLine)

		if st.incomplete() {
			if errors.Is(readErr, io.EOF) {
				if _, err := Parse([]byte(buf.String())); err != nil {
					if _, werr := fmt.Fprintf(out, "error: %v\n", err); werr != nil {
						return werr
					}
				}
				return nil
			}
			continue
		}

		src := []byte(buf.String())
		buf.Reset()
		st.reset()

		file, err := Parse(src)
		if err != nil {
			if _, werr := fmt.Fprintf(out, "error: %v\n", err); werr != nil {
				return werr
			}
		} else if len(file.Items) > 0 {
			if err := evalFn(out, file); err != nil {
				if _, werr := fmt.Fprintf(out, "error: %v\n", err); werr != nil {
					return werr
				}
			}
		}

		if errors.Is(readErr, io.EOF) {
			return nil
		}
	}
}

// DumpEval is a REPL Eval callback that dumps the LeafKit tree for each form.
func DumpEval(w io.Writer, file *File) error {
	if len(file.Items) == 0 {
		return nil
	}
	return Dump(w, tree.Node(file))
}
