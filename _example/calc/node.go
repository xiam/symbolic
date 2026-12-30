// Package calc is an arithmetic calculator with its own typed abstract
// syntax tree. It is the second concrete AST of symbolic, next to the
// S-expression AST of package symbolic, and it has the same shape: one struct
// type per kind of node implementing github.com/xiam/leafkit/tree.Node, behind
// a sealed interface with a span on every node. Package tree of leafkit walks
// its trees through Info and Child:
//
//	for n := range tree.All[*calc.Number](root) { ... }
//
// The grammar has numbers, the operators + - * /, unary + and -, and
// parentheses, with the usual precedence and left associativity:
//
//	expr    = term { ("+" | "-") term } .
//	term    = unary { ("*" | "/") unary } .
//	unary   = ("+" | "-") unary | primary .
//	primary = number | "(" expr ")" .
//
// Parse builds a tree, and Eval computes its value. A consumer reads a tree
// with a type switch and the exported fields of each type:
//
//	switch n := n.(type) {
//	case *calc.Number:
//		fmt.Println("number", n.Value)
//	case *calc.Binary:
//		fmt.Println("operator", n.Op)
//	}
//
// Every node records the half-open span of its source text. A node that a
// program builds by hand has the zero span. The operands of a node must not
// be nil.
package calc

import (
	"iter"
	"sync"

	"github.com/xiam/bytescan/cursor"
	"github.com/xiam/leafkit/tree"
)

// Node is a node of a calculator tree. Only the types of this package
// implement it: Number, Paren, Unary and Binary.
type Node interface {
	tree.Node

	// Span returns the half-open range of the source text of the node.
	Span() cursor.Span

	// Children returns the direct children of the node, in source order. A
	// leaf has no children.
	Children() iter.Seq[Node]

	// node seals the interface: no type outside this package implements
	// Node.
	node()
}

// Op is an arithmetic operator.
type Op byte

// The operators. A Unary node uses Add and Sub, a Binary node uses all four.
const (
	Add Op = '+'
	Sub Op = '-'
	Mul Op = '*'
	Div Op = '/'
)

// String returns the operator as it is written, such as "+".
func (op Op) String() string { return string(rune(op)) }

// Number is a number, such as 42 or 3.25.
type Number struct {
	Value    float64
	Loc      cursor.Span
	src      tree.SourceID
	infoOnce sync.Once
	info     tree.Envelope
}

// Paren is an expression in parentheses: ( X ). Loc includes both
// parentheses.
type Paren struct {
	X        Node
	Loc      cursor.Span
	src      tree.SourceID
	infoOnce sync.Once
	info     tree.Envelope
}

// Unary is a unary operation: Op X, such as -3. Op is Add or Sub.
type Unary struct {
	Op       Op
	X        Node
	Loc      cursor.Span
	src      tree.SourceID
	infoOnce sync.Once
	info     tree.Envelope
}

// Binary is a binary operation: X Op Y, such as 2 * 3. OpPos is the position
// of the operator, where Eval reports a division by zero.
type Binary struct {
	Op    Op
	OpPos cursor.Pos
	X, Y  Node
	Loc   cursor.Span

	src      tree.SourceID
	infoOnce sync.Once
	info     tree.Envelope
}

func (n *Number) Span() cursor.Span { return n.Loc }
func (n *Paren) Span() cursor.Span  { return n.Loc }
func (n *Unary) Span() cursor.Span  { return n.Loc }
func (n *Binary) Span() cursor.Span { return n.Loc }

// noChildren is the empty sequence of the children of a leaf.
func noChildren(func(Node) bool) {}

func (n *Number) Children() iter.Seq[Node] { return noChildren }
func (n *Paren) Children() iter.Seq[Node]  { return one(n.X) }
func (n *Unary) Children() iter.Seq[Node]  { return one(n.X) }

func (n *Binary) Children() iter.Seq[Node] {
	return func(yield func(Node) bool) {
		_ = yield(n.X) && yield(n.Y)
	}
}

// one returns the sequence of the single child x.
func one(x Node) iter.Seq[Node] {
	return func(yield func(Node) bool) {
		yield(x)
	}
}

func (n *Number) Info() tree.Envelope {
	n.infoOnce.Do(func() { n.info = calcEnvelope("calc:number", n.src, n.Loc) })
	return n.info
}
func (n *Paren) Info() tree.Envelope {
	n.infoOnce.Do(func() { n.info = calcEnvelope("calc:paren", n.src, n.Loc) })
	return n.info
}
func (n *Unary) Info() tree.Envelope {
	n.infoOnce.Do(func() { n.info = calcEnvelope("calc:unary", n.src, n.Loc) })
	return n.info
}
func (n *Binary) Info() tree.Envelope {
	n.infoOnce.Do(func() { n.info = calcEnvelope("calc:binary", n.src, n.Loc) })
	return n.info
}

func calcEnvelope(kind tree.Kind, src tree.SourceID, loc cursor.Span) tree.Envelope {
	if src == "" {
		src = tree.SourceID("calc")
	}
	return tree.NewEnvelope(kind, tree.Span{
		Source: src,
		Start:  loc.Start().ByteOffset(),
		End:    loc.End().ByteOffset(),
	})
}

func (*Number) Child(int) (tree.Node, bool) { return nil, false }
func (n *Paren) Child(i int) (tree.Node, bool) {
	if i == 0 && n.X != nil {
		return n.X, true
	}
	return nil, false
}
func (n *Unary) Child(i int) (tree.Node, bool) {
	if i == 0 && n.X != nil {
		return n.X, true
	}
	return nil, false
}
func (n *Binary) Child(i int) (tree.Node, bool) {
	switch i {
	case 0:
		if n.X != nil {
			return n.X, true
		}

	case 1:
		if n.Y != nil {
			return n.Y, true
		}
	}
	return nil, false
}

func (*Number) node() {}
func (*Paren) node()  {}
func (*Unary) node()  {}
func (*Binary) node() {}
