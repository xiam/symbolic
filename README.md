# Symbolic

Symbolic turns expressions into trees that you can explore in Go.
In `(add 2 3)`, the parentheses group a name and two numbers.
Symbolic tells you what each piece is and where it appears.
Your program decides what `add` means.

## Install

Use Go 1.23 or later. In your Go module, run

```sh
go get github.com/xiam/symbolic@latest
```

## Read an expression

Save this program as `main.go` in an empty directory in your module.

```go
package main

import (
	"log"
	"os"

	"github.com/xiam/symbolic"
)

func main() {
	file, err := symbolic.Parse([]byte("(add 2 3)"))
	if err != nil {
		log.Fatal(err)
	}

	if err := symbolic.Dump(os.Stdout, file); err != nil {
		log.Fatal(err)
	}
}
```

Output from `go run main.go`:

```text
File 0..9
  Expr 0..9
    Symbol add 1..4
    Int 2 5..6
    Int 3 7..8
```

Indentation shows how the nodes fit together. The file contains one
expression. Its first child, `add`, occupies bytes 1..4, just after the
opening parenthesis. Use `symbolic.PositionAt` to convert any byte offset
into a 1-based line and 0-based rune column.

## Read a sentence someone has already marked up

You can also use brackets to record how words fit together.

```text
[S [N John] [VP [V hit] [NP [D the] [N ball]]]]
```

Here `NP` groups “the ball” into a noun phrase. You supply the brackets
and labels. Symbolic reads that structure. It cannot infer it from the
sentence “John hit the ball.”

## Try the REPL

Run the interactive REPL (pass `-dump` to print LeafKit syntax trees):

```sh
go run ./cmd/symbolic
```

Incomplete brackets or strings automatically continue onto the next line.

## Explore further

- [Inspect tokens and walk the tree](docs/reading.md) to find names and
  their positions.
- [Turn a bracketed sentence into XML-like text](docs/sentence.md).
- [Build a tree for your own grammar](docs/building-an-ast.md) or explore
  the [calculator](_example/calc).
- Browse the [guides](docs/README.md), [Go packages](https://pkg.go.dev/github.com/xiam/symbolic)
  and [upgrade notes](CHANGELOG.md).
