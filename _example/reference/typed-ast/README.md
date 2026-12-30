# Example reference outputs of the typed AST

These files hold the reference output for the LeafKit typed AST:

- `parser.txt`: `go run ./_example/parser`. The program prints the tree with
  `symbolic.Dump`: one line per node, with its kind, its value, and its byte
  range.

Other examples:

- `go run ./_example/xml_format` prints `../9d7e25c/xml_format.txt`.
- `go run ./_example/lexer` walks leaf nodes with `symbolic.Parse` and
  `leafkit/tree.Walk`, printing each leaf's kind, line, column, and source
  text (the historical pre-LeafKit token capture remains in `../9d7e25c/lexer.txt`).

Compare the parser example with its reference:

```sh
go run ./_example/parser | diff _example/reference/typed-ast/parser.txt -
```
