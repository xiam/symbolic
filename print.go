package symbolic

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/xiam/leafkit/tree"
)

// Fprint writes the tree under n back as S-expression text. Items are
// separated by one space; whitespace and comments of the source are not
// kept. The items of a File are written without brackets.
func Fprint(w io.Writer, n tree.Node) error {
	pr := printer{w: w}
	pr.node(n)
	return pr.err
}

// Encode returns the text that Fprint writes for n. Unsupported LeafKit
// tree.Node implementations cause Fprint to fail; callers that may pass
// non-symbolic nodes should call Fprint directly to inspect the error.
func Encode(n tree.Node) []byte {
	var buf bytes.Buffer
	_ = Fprint(&buf, n)
	return buf.Bytes()
}

type printer struct {
	w   io.Writer
	err error
}

func (pr *printer) print(s string) {
	if pr.err == nil {
		_, pr.err = io.WriteString(pr.w, s)
	}
}

func (pr *printer) node(n tree.Node) {
	switch n := n.(type) {
	case *Int:
		pr.print(strconv.FormatInt(n.Value, 10))
	case *Float:
		pr.print(strconv.FormatFloat(n.Value, 'g', -1, 64))
	case *String:
		pr.print(strconv.Quote(n.Value))
	case *Symbol:
		pr.print(n.Name)
	case *Atom:
		pr.print(n.Name)
	case *Expr:
		pr.items("(", n.Items, ")")
	case *List:
		pr.items("[", n.Items, "]")
	case *Map:
		pr.items("{", n.Items, "}")
	case *File:
		pr.items("", n.Items, "")
	default:
		if pr.err == nil {
			pr.err = fmt.Errorf("symbolic: unsupported node type %T", n)
		}
	}
}

func (pr *printer) items(open string, items []tree.Node, close string) {
	pr.print(open)
	for i, item := range items {
		if i > 0 {
			pr.print(" ")
		}
		pr.node(item)
	}
	pr.print(close)
}

// Dump writes one line per node of the tree under root, for debugging: the
// kind, the value of a leaf, and its byte range, indented by depth.
func Dump(w io.Writer, root tree.Node) error {
	for path, n := range tree.WalkPath(root) {
		kind, value := describe(n)
		if value != "" {
			value = " " + value
		}
		indent := strings.Repeat("  ", len(path))
		span := n.Info().Span
		if _, err := fmt.Fprintf(w, "%s%s%s %d..%d\n", indent, kind, value, span.Start, span.End); err != nil {
			return err
		}
	}
	return nil
}

func describe(n tree.Node) (kind, value string) {
	switch n := n.(type) {
	case *Int:
		return "Int", strconv.FormatInt(n.Value, 10)
	case *Float:
		return "Float", strconv.FormatFloat(n.Value, 'g', -1, 64)
	case *String:
		return "String", strconv.Quote(n.Value)
	case *Symbol:
		return "Symbol", n.Name
	case *Atom:
		return "Atom", n.Name
	case *Expr:
		return "Expr", ""
	case *List:
		return "List", ""
	case *Map:
		return "Map", ""
	case *File:
		return "File", ""
	}
	return fmt.Sprintf("%T", n), ""
}
