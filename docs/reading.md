# Inspect nodes and walk a tree

## Parse and inspect leaf nodes

Use [`symbolic.Parse`](../_example/lexer/lexer_example.go) to parse input
into a LeafKit syntax tree, and `github.com/xiam/leafkit/tree.Walk` to visit
every node. Use `symbolic.PositionAt` to convert any byte offset into a
1-based line and 0-based rune column.

```go
package main

import (
	"fmt"
	"log"

	"github.com/xiam/leafkit/tree"
	"github.com/xiam/symbolic"
)

func main() {
	src := []byte("(+ -12 3)")
	root, err := symbolic.Parse(src)
	if err != nil {
		log.Fatal(err)
	}

	for n := range tree.Walk(root) {
		if _, hasChild := n.Child(0); hasChild {
			continue
		}

		span := n.Info().Span
		pos := symbolic.PositionAt(src, span.Start)
		text := string(src[span.Start:span.End])
		fmt.Printf("%s %s %q\n", pos, n.Info().Kind, text)
	}
}
```

Output:

```text
1:1 symbolic:symbol "+"
1:3 symbolic:int "-12"
1:7 symbolic:int "3"
```

Columns count runes. The space after `+` occupies one column.

## Read the nodes

The [parser example](../_example/parser/parser_example.go) parses an
expression into a `*symbolic.File` holding the top-level items. Look at each
item's type to choose which field to read.

| Type | Field | Example |
| --- | --- | --- |
| `*symbolic.Expr`   | `Items []tree.Node` | `(fib 1)` |
| `*symbolic.List`   | `Items []tree.Node` | `[1 2 3]` |
| `*symbolic.Map`    | `Items []tree.Node` | `{:A 65}` |
| `*symbolic.Int`    | `Value int64`       | `-123`    |
| `*symbolic.Float`  | `Value float64`     | `1.23`    |
| `*symbolic.Symbol` | `Name string`       | `hello`   |
| `*symbolic.Atom`   | `Name string`       | `:hello`  |
| `*symbolic.String` | `Value string`      | `"hello"` |

`Map.Pairs` reads a map's alternating keys and values as pairs.
Each node implements [`tree.Node`](https://pkg.go.dev/github.com/xiam/leafkit/tree#Node)
with `Info().Span` (half-open byte range) and `Child(index)`.

For example, this expression contains nested lists and calls.

```lisp
(fn_a (fn_b [89 :A :B [67 3.27]]) (fn_c 66 3 53 "Hello world!"))
```

![Tree showing the two expressions inside fn_a](../_res/ast.png)

Use `symbolic.Dump` to inspect nodes and `symbolic.Encode` to write the tree as text.

## Find every symbol

`tree.Walk` visits parents before children. Use `tree.WalkPath` when you
also need each node's parent/index steps.

```go
package main

import (
	"fmt"
	"log"

	"github.com/xiam/leafkit/tree"
	"github.com/xiam/symbolic"
)

func main() {
	src := []byte(`(fn_a (fn_b [89 :A]) (fn_c "hi" 3.27))`)
	root, err := symbolic.Parse(src)
	if err != nil {
		log.Fatal(err)
	}

	for n := range tree.Walk(root) {
		if sym, ok := n.(*symbolic.Symbol); ok {
			fmt.Println(sym.Name, "at", symbolic.PositionAt(src, sym.Info().Span.Start))
		}
	}
}
```

Output:

```text
fn_a at 1:1
fn_b at 1:7
fn_c at 1:22
```

A `break` stops the walk. [`github.com/xiam/leafkit/tree`](https://github.com/xiam/leafkit)
provides the same traversal for [other grammars](building-an-ast.md) whose
nodes implement `tree.Node`.
