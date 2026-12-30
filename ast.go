package symbolic

import (
	"fmt"
	"iter"
	"strconv"

	p "github.com/xiam/leafkit/parser"
	"github.com/xiam/leafkit/tree"
)

// Node kinds for the symbolic LeafKit syntax tree.
const (
	FileKind   tree.Kind = "symbolic:file"
	ExprKind   tree.Kind = "symbolic:expr"
	ListKind   tree.Kind = "symbolic:list"
	MapKind    tree.Kind = "symbolic:map"
	IntKind    tree.Kind = "symbolic:int"
	FloatKind  tree.Kind = "symbolic:float"
	StringKind tree.Kind = "symbolic:string"
	SymbolKind tree.Kind = "symbolic:symbol"
	AtomKind   tree.Kind = "symbolic:atom"
)

// Int is an integer literal, such as 42 or -7.
type Int struct {
	info  tree.Envelope
	Value int64
}

// Float is a floating-point literal, such as 3.27 or -0.5.
type Float struct {
	info  tree.Envelope
	Value float64
}

// String is a double-quoted string. Value holds the text between the quotes.
type String struct {
	info  tree.Envelope
	Value string
}

// Symbol is a bare word or operator sequence, such as fn_a or +.
type Symbol struct {
	info tree.Envelope
	Name string
}

// Atom is a colon-prefixed word, such as :A. Name includes the colon.
type Atom struct {
	info tree.Envelope
	Name string
}

// Expr is a parenthesized expression: ( ... ).
type Expr struct {
	info  tree.Envelope
	Items []tree.Node
}

// List is a bracketed list: [ ... ].
type List struct {
	info  tree.Envelope
	Items []tree.Node
}

// Map is a braced map: { ... }. Items is a flat sequence of keys and values.
type Map struct {
	info  tree.Envelope
	Items []tree.Node
}

// File is the root of a parsed input. Its span covers the full BOM-stripped
// input, including leading and trailing trivia.
type File struct {
	info  tree.Envelope
	Items []tree.Node
}

// NewInt constructs an Int node with valid LeafKit metadata (IntKind and a fresh ID).
func NewInt(value int64) *Int {
	return &Int{info: tree.NewEnvelope(IntKind, tree.Span{}), Value: value}
}

// NewFloat constructs a Float node with valid LeafKit metadata (FloatKind and a fresh ID).
func NewFloat(value float64) *Float {
	return &Float{info: tree.NewEnvelope(FloatKind, tree.Span{}), Value: value}
}

// NewString constructs a String node with valid LeafKit metadata (StringKind and a fresh ID).
func NewString(value string) *String {
	return &String{info: tree.NewEnvelope(StringKind, tree.Span{}), Value: value}
}

// NewSymbol constructs a Symbol node with valid LeafKit metadata (SymbolKind and a fresh ID).
func NewSymbol(name string) *Symbol {
	return &Symbol{info: tree.NewEnvelope(SymbolKind, tree.Span{}), Name: name}
}

// NewAtom constructs an Atom node with valid LeafKit metadata (AtomKind and a fresh ID).
func NewAtom(name string) *Atom {
	return &Atom{info: tree.NewEnvelope(AtomKind, tree.Span{}), Name: name}
}

// NewExpr constructs an Expr node with valid LeafKit metadata (ExprKind and a fresh ID).
func NewExpr(items ...tree.Node) *Expr {
	return &Expr{info: tree.NewEnvelope(ExprKind, tree.Span{}), Items: items}
}

// NewList constructs a List node with valid LeafKit metadata (ListKind and a fresh ID).
func NewList(items ...tree.Node) *List {
	return &List{info: tree.NewEnvelope(ListKind, tree.Span{}), Items: items}
}

// NewMap constructs a Map node with valid LeafKit metadata (MapKind and a fresh ID).
func NewMap(items ...tree.Node) *Map {
	return &Map{info: tree.NewEnvelope(MapKind, tree.Span{}), Items: items}
}

// NewFile constructs a File node with valid LeafKit metadata (FileKind and a fresh ID).
func NewFile(items ...tree.Node) *File {
	return &File{info: tree.NewEnvelope(FileKind, tree.Span{}), Items: items}
}

func (n *Int) Info() tree.Envelope    { return n.info }
func (n *Float) Info() tree.Envelope  { return n.info }
func (n *String) Info() tree.Envelope { return n.info }
func (n *Symbol) Info() tree.Envelope { return n.info }
func (n *Atom) Info() tree.Envelope   { return n.info }
func (n *Expr) Info() tree.Envelope   { return n.info }
func (n *List) Info() tree.Envelope   { return n.info }
func (n *Map) Info() tree.Envelope    { return n.info }
func (n *File) Info() tree.Envelope   { return n.info }

func (n *Int) Child(int) (tree.Node, bool)    { return nil, false }
func (n *Float) Child(int) (tree.Node, bool)  { return nil, false }
func (n *String) Child(int) (tree.Node, bool) { return nil, false }
func (n *Symbol) Child(int) (tree.Node, bool) { return nil, false }
func (n *Atom) Child(int) (tree.Node, bool)   { return nil, false }

func childAt(items []tree.Node, index int) (tree.Node, bool) {
	if index < 0 || index >= len(items) {
		return nil, false
	}
	return items[index], true
}

func (n *Expr) Child(i int) (tree.Node, bool) { return childAt(n.Items, i) }
func (n *List) Child(i int) (tree.Node, bool) { return childAt(n.Items, i) }
func (n *Map) Child(i int) (tree.Node, bool)  { return childAt(n.Items, i) }
func (n *File) Child(i int) (tree.Node, bool) { return childAt(n.Items, i) }

// Pairs yields key/value pairs of m in source order. When the map has an odd
// number of items, the last item has no value and Pairs skips it.
func (m *Map) Pairs() iter.Seq2[tree.Node, tree.Node] {
	return func(yield func(tree.Node, tree.Node) bool) {
		for i := 0; i+1 < len(m.Items); i += 2 {
			if !yield(m.Items[i], m.Items[i+1]) {
				return
			}
		}
	}
}

// Odd reports whether m has an odd number of items.
func (m *Map) Odd() bool { return len(m.Items)%2 == 1 }

// Builders returns the LeafKit node builders for symbolic.
func Builders() p.Builders[tree.Node] {
	return p.Builders[tree.Node]{
		Node: func(b p.Build[tree.Node]) (tree.Node, error) {
			env := tree.NewEnvelope(b.Kind, b.Span)
			switch b.Kind {
			case IntKind:
				tok, _ := b.Tokens.At(0)
				v, err := strconv.ParseInt(tok.Text, 10, 64)
				if err != nil {
					return nil, &SyntaxError{Span: tok.Span, Kind: tok.Kind, Text: tok.Text, Err: err}
				}
				return &Int{info: tree.NewEnvelope(b.Kind, tok.Span), Value: v}, nil

			case FloatKind:
				tok, _ := b.Tokens.At(0)
				v, err := strconv.ParseFloat(tok.Text, 64)
				if err != nil {
					return nil, &SyntaxError{Span: tok.Span, Kind: tok.Kind, Text: tok.Text, Err: err}
				}
				return &Float{info: tree.NewEnvelope(b.Kind, tok.Span), Value: v}, nil

			case StringKind:
				tok, _ := b.Tokens.At(0)
				raw := tok.Text
				if len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"' {
					raw = raw[1 : len(raw)-1]
				}
				return &String{info: tree.NewEnvelope(b.Kind, tok.Span), Value: raw}, nil

			case SymbolKind:
				tok, _ := b.Tokens.At(0)
				return &Symbol{info: tree.NewEnvelope(b.Kind, tok.Span), Name: tok.Text}, nil

			case AtomKind:
				tok, _ := b.Tokens.At(0)
				return &Atom{info: tree.NewEnvelope(b.Kind, tok.Span), Name: tok.Text}, nil

			case ExprKind:
				return &Expr{info: tree.NewEnvelope(b.Kind, containerSpan(b)), Items: extractItems(b.Fields)}, nil

			case ListKind:
				return &List{info: tree.NewEnvelope(b.Kind, containerSpan(b)), Items: extractItems(b.Fields)}, nil

			case MapKind:
				return &Map{info: tree.NewEnvelope(b.Kind, containerSpan(b)), Items: extractItems(b.Fields)}, nil

			case FileKind:
				return &File{info: env, Items: extractItems(b.Fields)}, nil

			default:
				return nil, fmt.Errorf("symbolic: unknown node kind %q", b.Kind)
			}
		},
		File: func(span tree.Span, children []tree.Node, _ []p.Trivia) (tree.Node, error) {
			if len(children) == 1 {
				if f, ok := children[0].(*File); ok {
					f.info = tree.NewEnvelope(FileKind, span)
					return f, nil
				}
			}
			return &File{
				info:  tree.NewEnvelope(FileKind, span),
				Items: children,
			}, nil
		},
	}
}

func containerSpan(b p.Build[tree.Node]) tree.Span {
	if n := b.Tokens.Len(); n > 0 {
		first, _ := b.Tokens.At(0)
		last, _ := b.Tokens.At(n - 1)
		return tree.Span{
			Source: first.Span.Source,
			Start:  first.Span.Start,
			End:    last.Span.End,
		}
	}
	return b.Span
}

func extractItems(fields []p.Field[tree.Node]) []tree.Node {
	var items []tree.Node
	for _, f := range fields {
		items = append(items, f.Nodes...)
	}
	return items
}
