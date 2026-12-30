# Building an AST

> How to build a typed abstract syntax tree for a grammar on
> [bytescan](https://github.com/xiam/bytescan) and
> [`leafkit/tree`](https://github.com/xiam/leafkit), in five steps.

This repository has two ASTs that follow the same five steps:

- **The S-expression AST**: the lexical rules in
  [`internal/lex/lex.prosa`](../internal/lex/lex.prosa), the nodes in
  [`ast.go`](../ast.go), and the grammar/parser in
  [`grammar.prosa`](../grammar.prosa) and [`grammar.go`](../grammar.go).
- **The calculator**: an arithmetic grammar with numbers, `+ - * /` and
  parentheses, all in one package, [`_example/calc`](../_example/calc).

Each code block below is copied from a file of this repository, and the text
above the block names that file. The tests build every one of these files.

The five steps:

1. [The rules](#step-1-the-rules): split the input into tokens.
2. [The node types](#step-2-the-node-types): one struct type per kind of
   node.
3. [Info and Child](#step-3-info-and-child): each node exposes its envelope and direct children.
4. [The parser](#step-4-the-parser): build the tree from the tokens.
5. [Walking the tree](#step-5-walking-the-tree): package `tree` does it for
   you.

## Step 1: the rules

A bytescan scanner splits text into tokens. Give it one rule per kind of
token. Each rule has a token type, which is a name that you choose.

The calculator has a table of rules, in
[`_example/calc/lexer.go`](../_example/calc/lexer.go):

```go
var rules = []struct {
	typ  bytescan.TokenType
	rule func() bytescan.Rule
}{
	// A number is an integer, such as 42, or a decimal, such as 3.25. Choice
	// takes the longer match, so "3.25" is one decimal and not the integer 3.
	// A sign is not part of a number: "-3" is a unary minus and a number.
	{tokenNumber, func() bytescan.Rule { return core.Choice(base.Decimal(), base.Integer()) }},
	{tokenPlus, func() bytescan.Rule { return core.Literal("+") }},
	{tokenMinus, func() bytescan.Rule { return core.Literal("-") }},
	{tokenStar, func() bytescan.Rule { return core.Literal("*") }},
	{tokenSlash, func() bytescan.Rule { return core.Literal("/") }},
	{tokenLParen, func() bytescan.Rule { return core.Literal("(") }},
	{tokenRParen, func() bytescan.Rule { return core.Literal(")") }},
	{tokenSpace, base.Whitespace},
	{tokenNewline, base.Newline},
}
```

The scanner takes the longest match. Whitespace and line breaks are tokens
too: the parser skips them.

The S-expression lexical rules are declared in
[`internal/lex/lex.prosa`](../internal/lex/lex.prosa) and compiled to
bytescan matchers with Prosa (`internal/lex/lex_gen.go`).

## Step 2: the node types

Write one struct type for each kind of node implementing
`github.com/xiam/leafkit/tree.Node` (`Info() tree.Envelope` and
`Child(index int) (tree.Node, bool)`).

A node type holds what the grammar needs, with Go types. An S-expression
container holds a slice of `tree.Node`, from [`ast.go`](../ast.go):

```go
type Expr struct {
	info  tree.Envelope
	Items []tree.Node
}
```

A calculator operation holds its two operands in named fields, from
[`_example/calc/node.go`](../_example/calc/node.go):

```go
type Binary struct {
	Op       Op
	OpPos    cursor.Pos
	X, Y     Node
	Loc      cursor.Span
	src      tree.SourceID
	infoOnce sync.Once
	info     tree.Envelope
}
```

Notes:

- Every node returns a `tree.Envelope` from `Info()` with its `tree.Kind`,
  byte-range `tree.Span`, and a fresh `tree.ID` from `tree.NewEnvelope`.
- A span is often not enough. The calculator reports a division by zero at
  the operator, so `Binary` keeps the position of the operator in `OpPos`.
- A consumer reads a tree with a type switch on the node types. The
  calculator's `Eval` in [`_example/calc/eval.go`](../_example/calc/eval.go)
  is one type switch.

## Step 3: Info and Child

`leafkit/tree` walks any type implementing `Info() tree.Envelope` and
`Child(index int) (tree.Node, bool)`.

A leaf has no children, and a node with a slice indexes into it. From
[`ast.go`](../ast.go):

```go
func (n *Int) Info() tree.Envelope        { return n.info }
func (n *Int) Child(int) (tree.Node, bool) { return nil, false }

func (n *Expr) Info() tree.Envelope { return n.info }
func (n *Expr) Child(i int) (tree.Node, bool) {
	if i < 0 || i >= len(n.Items) {
		return nil, false
	}
	return n.Items[i], true
}
```

A node with fixed fields maps indices `0, 1, ...` to its fields. From
[`_example/calc/node.go`](../_example/calc/node.go):

```go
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
```

`Info` and `Child` are the only methods that `leafkit/tree` uses.

## Step 4: the parser

The parser reads the tokens and builds the nodes. It also sets the span of
each node.

The calculator is a recursive descent parser: one function per level of
precedence. The loop of one level builds a `Binary` from left to right, so
`1 - 2 - 3` is `(1 - 2) - 3`. From
[`_example/calc/parser.go`](../_example/calc/parser.go):

```go
	for {
		op, ok := p.op(ops...)
		if !ok {
			return x, nil
		}
		opPos := p.tok.Span().Start()
		if err := p.advance(); err != nil {
			return nil, err
		}
		y, err := operand()
		if err != nil {
			return nil, err
		}
		span := cursor.NewSpan(x.Span().Start(), y.Span().End())
		x = &Binary{Op: op, OpPos: opPos, X: x, Y: y, Loc: span}
	}
```

A bytescan token has a span, so a leaf takes the span of its token, and an
inner node spans from its first token to its last.

The S-expression parser in [`grammar.prosa`](../grammar.prosa) and
[`grammar.go`](../grammar.go) is generated with Prosa and runs on LeafKit.
Its spans follow the same rule: each leaf takes its token's byte range, and a
container spans from its opening bracket to its closing bracket.

Each grammar has its own error type with the position of the error: see
`*calc.Error` in [`_example/calc/errors.go`](../_example/calc/errors.go) and
`*symbolic.SyntaxError` in [`errors.go`](../errors.go).

## Step 5: walking the tree

Do not write the walk. [`github.com/xiam/leafkit/tree`](https://github.com/xiam/leafkit)
walks every node type that implements `tree.Node`:

```go
type Node interface {
	Info() tree.Envelope
	Child(index int) (tree.Node, bool)
}
```

Both `symbolic` nodes and `calc.Node` satisfy it. `leafkit/tree` provides
iterator-based traversals where a `break` stops the walk:

- `tree.Walk(root)`: every node, depth first, parents before children;
- `tree.WalkPath(root)`: the same nodes, each with a borrowed `[]tree.Step`
  of parent/index steps;
- `tree.WalkUnique(root)`: visits each node ID at most once.

The calculator prints a tree with `tree.WalkPath`: the length of the path is
the depth of the node. From [`_example/calc/dump.go`](../_example/calc/dump.go):

```go
	for path, raw := range tree.WalkPath(root) {
		n := raw.(Node)
		kind, value := describe(n)
		if value != "" {
			value = " " + value
		}
		indent := strings.Repeat("  ", len(path))
```

To filter by node type or stop at the first match, use a type assertion in a
`tree.Walk` loop. From
[`_example/calc/example_test.go`](../_example/calc/example_test.go):

```go
	for n := range tree.Walk(root) {
		if b, ok := n.(*calc.Binary); ok {
			fmt.Println(b.Op, b.Span())
		}
	}
```

The package documentation is at
[pkg.go.dev/github.com/xiam/leafkit/tree](https://pkg.go.dev/github.com/xiam/leafkit/tree).
