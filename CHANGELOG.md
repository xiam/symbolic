# Changelog

All notable changes to this project are recorded in this file. The project
follows [Semantic Versioning](https://semver.org/). While the major version is
0, a minor release can change the API.

## v0.2.0 - 2026-12-29

Consolidates `symbolic`'s parsing and syntax trees onto
[LeafKit](https://github.com/xiam/leafkit) (`v0.2.0`),
[Prosa](https://github.com/xiam/prosa) (`v0.3.0`), and
[bytescan](https://github.com/xiam/bytescan) (`v0.7.0`), collapses the old
subpackages into root `package symbolic`, and adds an interactive REPL.

### Breaking changes and upgrade notes

`symbolic` now offloads scanning to `bytescan` and parsing/trees/walking to
`leafkit`. The `lexer/`, `parser/`, `ast/`, and `tree/` subpackages are
removed; import `github.com/xiam/symbolic` (and `github.com/xiam/leafkit/tree`
for tree traversal) instead:

```sh
go get github.com/xiam/symbolic@v0.2.0
```

| v0.1.x symbol / member | Status | v0.2.0 replacement |
| --- | --- | --- |
| `github.com/xiam/symbolic/parser.Parse` | Moved | `github.com/xiam/symbolic.Parse` |
| `parser.NewParser`, `parser.Parser`, `Parser.Parse`, `Parser.RootNode`, `Parser.SetOptions`, `Parser.Options`, `parser.EOF` | Removed | `symbolic.Parse` or `leafkit/parser.Engine` via `symbolic.Grammar()` + `symbolic.Builders()` |
| `parser.ParserOptions` (`AutoCloseOnEOF`) | Removed | No built-in auto-close on EOF; callers who need implicit bracket closure must implement it themselves, and interactive callers can use `symbolic.Incomplete` or `symbolic.RunREPL` to collect additional lines |
| `parser.Error` (`Err`, `Pos`, `Token`, `Opener`, `OpenerPos`, `Unwrap`), `parser.ErrUnexpectedEOF`, `parser.ErrUnexpectedToken`, `parser.ErrLexer` | Replaced | `symbolic.SyntaxError` (`Span`, `Kind`, `Text`, `EOF`, `Err`, `Unwrap`) and `symbolic.PositionAt(src, offset)`; or `leafkit/parser.ErrorNode` via `symbolic.Diagnostics` |
| `github.com/xiam/symbolic/ast.Node` (`Span()`, `Children()`) | Replaced | `github.com/xiam/leafkit/tree.Node` (`Info().Span`, `Child(index)`) |
| `ast.{File,Expr,List,Map,Int,Float,String,Symbol,Atom}` | Moved | `symbolic.{File,Expr,List,Map,Int,Float,String,Symbol,Atom}` (hand-constructed nodes use `symbolic.New{File,Expr,List,Map,Int,Float,String,Symbol,Atom}` for valid LeafKit kind and fresh ID) |
| `ast.{File,Expr,List,Map}.Items` (`[]ast.Node`) | Changed signature | `symbolic.{File,Expr,List,Map}.Items` (`[]tree.Node`) |
| `(*ast.Map).Pairs()` (`iter.Seq2[ast.Node, ast.Node]`) | Changed signature | `(*symbolic.Map).Pairs()` (`iter.Seq2[tree.Node, tree.Node]`) |
| `ast.{File,Expr,List,Map,Int,Float,String,Symbol,Atom}.Loc` (`cursor.Span`) | Removed | `n.Info().Span` (`tree.Span` byte range) + `symbolic.PositionAt(src, offset)` |
| `ast.{File,Expr,List,Map,Int,Float,String,Symbol,Atom}.Span()` | Removed | `n.Info().Span` |
| `ast.{File,Expr,List,Map,Int,Float,String,Symbol,Atom}.Children()` | Removed | `n.Child(index)` (or `n.Items` on containers) |
| `ast.{Fprint,Encode,Dump}` (taking `ast.Node`) | Moved / signature | `symbolic.{Fprint,Encode,Dump}` (taking `tree.Node`; `Fprint` returns an error on unsupported `tree.Node` types) |
| `ast.Walk` | Removed | `github.com/xiam/leafkit/tree.Walk` |
| `ast.All[T]` | Removed | `github.com/xiam/leafkit/tree.All[T]` (e.g. `tree.All[*symbolic.Symbol](root)`) |
| `ast.WalkPath` | Removed | `github.com/xiam/leafkit/tree.WalkPath` (yields borrowed `[]tree.Step` of parent/index steps instead of `[]ast.Node`) |
| `ast.Find` | Removed | Loop over `github.com/xiam/leafkit/tree.Walk` and break on first match |
| `github.com/xiam/symbolic/tree.*` (`Node`, `Walk`, `WalkPath`, `All`, `Find`) | Removed | `github.com/xiam/leafkit/tree` (`Node`, `Walk`, `WalkPath`, `All[T]`; replace `Find` with a `Walk` loop). Symbolic AST nodes already implement `leafkit/tree.Node`; custom ASTs must implement or adapt to `Info() tree.Envelope` and `Child(int) (tree.Node, bool)` |
| `lexer.Lexer`, `lexer.New`, `(*Lexer).Next`, `(*Lexer).Token`, `(*Lexer).Err`, `lexer.Tokenize` | Removed | No public pre-configured Symbolic token stream; use `symbolic.Parse` + `leafkit/tree` for parsed nodes, or `github.com/xiam/bytescan.Scanner` with your own rules |
| `lexer.Token`, `lexer.NewToken`, `lexer.NewTokenWithSpan`, `Token.Type`, `Token.Pos`, `Token.Span`, `Token.Text`, `Token.String` | Removed | `github.com/xiam/bytescan.Token` (`Type()`, `Span()`, `Span().Start()`, `Text()`) or `github.com/xiam/leafkit/parser.Token` (`Kind`, `Span`, `Text`) |
| `lexer.Rule`, `lexer.Rules`, `lexer.AddRules`, `lexer.TokenType`, `TokenType.String` | Removed | No public Symbolic rule set (rules are internal in `internal/lex`); raw `bytescan` callers define their own `bytescan.Rule`s with `Scanner.AddRule`, and token kinds use `leafkit/parser.TokenKind` |
| `lexer.TokenOpenExpression` / `TokenCloseExpression` | Replaced | `symbolic.LParenToken` / `symbolic.RParenToken` |
| `lexer.TokenOpenList` / `TokenCloseList` | Replaced | `symbolic.LBracketToken` / `symbolic.RBracketToken` |
| `lexer.TokenOpenMap` / `TokenCloseMap` | Replaced | `symbolic.LBraceToken` / `symbolic.RBraceToken` |
| `lexer.TokenWhitespace`, `lexer.TokenNewLine` | Replaced | `symbolic.SpaceToken` (trivia) |
| `lexer.TokenHash` | Replaced | `symbolic.CommentToken` (trivia) |
| `lexer.TokenDoubleQuote` | Replaced | `symbolic.StringToken` / `symbolic.UnterminatedStringToken` |
| `lexer.TokenWord` / `lexer.TokenSequence` | Replaced | `symbolic.WordToken` / `symbolic.SequenceToken` |
| `lexer.TokenInteger` | Replaced | `symbolic.IntToken` / `symbolic.FloatToken` |
| `lexer.TokenColon` | Replaced | `symbolic.AtomToken` / `symbolic.ColonToken` |
| `lexer.TokenDot`, `lexer.TokenBackslash` | Replaced | `symbolic.DotToken`, `symbolic.BackslashToken` |
| `lexer.TokenInvalid` | Removed | `bytescan.TokenTypeUnknown` in raw `bytescan` |
| `lexer.TokenEOF` | Removed | LeafKit end-of-input / `io.EOF` from `bytescan.Scanner.Next()` |

### New in v0.2.0

- **Prosa grammar + LeafKit parser:** `internal/lex/lex.prosa` and `grammar.prosa`
  with committed generated Go (`internal/lex/lex_gen.go`, `grammar_gen.go`).
- **Interactive REPL:** `symbolic.RunREPL`, `symbolic.Incomplete`,
  `symbolic.DumpEval`, and CLI `cmd/symbolic` (`go run ./cmd/symbolic`).
- **Examples and guides:** migrated `_example/calc`, `_example/lexer`,
  `_example/parser`, `_example/xml_format`, and `docs/` to root `package symbolic`
  and `github.com/xiam/leafkit/tree`.

## v0.1.1 - 2026-11-25

Upgrade bytescan to v0.7.0, which makes the lexer faster. The API and the
output of the lexer and the parser do not change.

- The dependency [bytescan](https://github.com/xiam/bytescan) moves from
  v0.6.0 to v0.7.0. bytescan v0.7.0 scans faster and keeps every token.
- In a parse benchmark of a 15 KB input on one machine, a parse took about
  26 % less time and about 30 % less memory than with bytescan v0.6.0. Your
  numbers can be different.

## v0.1.0 - 2026-11-25

First tagged release. The module path is now `github.com/xiam/symbolic`, the
lexer is built on bytescan, and the parser returns a typed syntax tree.

### Upgrade notes

- The module path changed from `github.com/xiam/s-expr` to
  `github.com/xiam/symbolic`. Code that imports the old path keeps the last
  untagged version of the old module. To upgrade, change the import paths and
  run `go get github.com/xiam/symbolic@v0.1.0`.
- The minimum Go version is 1.23.
- This release changes the API of the lexer, the parser and the syntax tree.
  The sections below list the changes.

### Lexer

- The lexer is built on [bytescan](https://github.com/xiam/bytescan) v0.6.0.
  Each kind of token is a bytescan rule. `lexer.Rules` returns the rules and
  `lexer.AddRules` registers them on a `bytescan.Scanner`.
- The lexer is a pull lexer: call `Next`, then `Token`. `Scan` and `Stop` are
  removed, and the lexer starts no goroutine.
- A token keeps the whole span of its text. `Token.Span` returns it, and
  `Token.Pos` returns its start as a bytescan `cursor.Pos`.
- A signed number such as `-12` is one integer token.

### Syntax tree

- Package `ast` has one type for each kind of node: `Int`, `Float`, `String`,
  `Symbol`, `Atom`, `Expr`, `List`, `Map` and `File`. The fields are exported,
  and every node has a span.
- `ast.Node` is a sealed interface: only package `ast` defines nodes.
- `ast.Walk`, `ast.WalkPath`, `ast.All` and `ast.Find` traverse a tree with Go
  iterators.
- `ast.Fprint` and `ast.Encode` write a tree as S-expression text, and
  `ast.Dump` writes one line for each node.

### Parser

- `parser.Parse` returns an `*ast.File`.
- A parse failure is a `*parser.Error` with the position of the error. Use
  `errors.Is` with `parser.ErrUnexpectedEOF`, `parser.ErrUnexpectedToken` or
  `parser.ErrLexer` to test the cause.
- A lexer failure, such as an error of the reader, is a `*parser.Error` that
  wraps `parser.ErrLexer` and the cause.

### New package: tree

- Package `tree` has the traversal functions `Walk`, `WalkPath`, `All` and
  `Find` for the syntax tree of any grammar. A node type needs one method,
  `Children`.

### Documentation and examples

- [Building an AST](docs/building-an-ast.md) is a guide to building a typed
  syntax tree for your own grammar.
- `_example/calc` is a calculator with its own lexer, parser and typed syntax
  tree, built with the same method.
