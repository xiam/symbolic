package symbolic

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xiam/leafkit/tree"
)

func TestParseBuildTree(t *testing.T) {
	testCases := []struct {
		In  string
		Out string
	}{
		{``, ``},
		{`[]`, `[]`},
		{`1`, `1`},
		{`1 3 3.4 5.6789`, `1 3 3.4 5.6789`},
		{`[1 2 3]`, `[1 2 3]`},
		{"[1\n\t 2\n\n3\n]", `[1 2 3]`},
		{`[1.2 2.4 3.44 5.678]`, `[1.2 2.4 3.44 5.678]`},
		{`[1.2 2.4 3.44 5.678 [1 1.2 1.3 [2] 1.4] 4 5 [6 [7] 8] [9 10] [] 11 12 13]`, `[1.2 2.4 3.44 5.678 [1 1.2 1.3 [2] 1.4] 4 5 [6 [7] 8] [9 10] [] 11 12 13]`},
		{`[1 [ 1 2 3 ] 3] 4 [5 6] 7 8`, `[1 [1 2 3] 3] 4 [5 6] 7 8`},
		{`[1 [ 1 2 3 ] 3]`, `[1 [1 2 3] 3]`},
		{`(1 2 3)`, `(1 2 3)`},
		{`() (1) ()`, `() (1) ()`},
		{`(1 2 [] [3[4[5]]] 6 (7))`, `(1 2 [] [3 [4 [5]]] 6 (7))`},
		{`[(1[2])]`, `[(1 [2])]`},
		{`([(1[2])]3)`, `([(1 [2])] 3)`},
		{"(a\t\tb c def GHIJ 1 1.23)", "(a b c def GHIJ 1 1.23)"},
		{"(a :b :cdef :GHI [jkl\t\t:hijk])", "(a :b :cdef :GHI [jkl :hijk])"},
		{":true\n\n\n\n:false\n:nil\na\nCBD", ":true :false :nil a CBD"},
		{`"ABC		DEF	[] GHI :jkl mno" :aBC def ghij "foo BAR" # extra`, `"ABC\t\tDEF\t[] GHI :jkl mno" :aBC def ghij "foo BAR"`},
		{"\"ABC\t\\n\tDEF\t[] GHI :jkl mno\" # AABBCBCC\n:aBC #def ghij\n \"foo\" # BAR", `"ABC\t\\n\tDEF\t[] GHI :jkl mno" :aBC "foo"`},
		{`{}`, `{}`},
		{`{:foo 1}`, `{:foo 1}`},
		{`[{:foo 1}]`, `[{:foo 1}]`},
		{"set {:foo 1\n:bar 2} {:baz {{{[(1)]}}}}", `set {:foo 1 :bar 2} {:baz {{{[(1)]}}}}`},
		{"(fn [a b c]\n\n\t [\n(print a\n\n b c)])", `(fn [a b c] [(print a b c)])`},
		{`{:a 1.11 :b "STRING VALUE"} ()`, `{:a 1.11 :b "STRING VALUE"} ()`},
		{`(fn word [] [(print "foo")]) (word "a" "b" "c")`, `(fn word [] [(print "foo")]) (word "a" "b" "c")`},
		{`(print "hello world" "beautiful world!") (echo :brave :new :world)`, `(print "hello world" "beautiful world!") (echo :brave :new :world)`},
		{`(+ 1 2 3 4)`, `(+ 1 2 3 4)`},
		{`{+ 1 2 3 4}`, `{+ 1 2 3 4}`},
		{`[+ 1 2 3 4]`, `[+ 1 2 3 4]`},
		{`[+ -1 55 +6.3 +2 -3.23 4.01]`, `[+ -1 55 6.3 2 -3.23 4.01]`},
		{"\ufeff", ``},
		{"\ufeffabc", `abc`},
		{"\ufeff(a 1)", `(a 1)`},
		{"(a \ufeffb)", "(a \ufeffb)"},
		{`""`, `""`},
		{`(a "")`, `(a "")`},
	}

	for i, tc := range testCases {
		t.Run(fmt.Sprintf("case_%02d", i), func(t *testing.T) {
			root, err := Parse([]byte(tc.In))
			require.NoError(t, err, "input %q", tc.In)
			require.NotNil(t, root)
			assert.Equal(t, tc.Out, string(Encode(root)))
		})
	}
}

func TestPositionsAndDump(t *testing.T) {
	const src = "(a \"hi there\" # note\n  [é b {:c 1}])"
	root, err := Parse([]byte(src))
	require.NoError(t, err)

	var b *Symbol
	for n := range tree.Walk(root) {
		if sym, ok := n.(*Symbol); ok && sym.Name == "b" {
			b = sym
			break
		}
	}
	require.NotNil(t, b)
	span := b.Info().Span
	assert.Equal(t, 27, span.Start)
	assert.Equal(t, 28, span.End)
	assert.Equal(t, Position{Line: 2, Column: 5, Offset: 27}, PositionAt([]byte(src), span.Start))
	assert.Equal(t, Position{Line: 2, Column: 6, Offset: 28}, PositionAt([]byte(src), span.End))

	var dump strings.Builder
	require.NoError(t, Dump(&dump, root))
	assert.Equal(t, `File 0..37
  Expr 0..37
    Symbol a 1..2
    String "hi there" 3..13
    List 23..36
      Symbol é 24..26
      Symbol b 27..28
      Map 29..35
        Atom :c 30..32
        Int 1 33..34
`, dump.String())

	dumpPos := func(input string, r tree.Node) string {
		var out strings.Builder
		for path, n := range tree.WalkPath(r) {
			kind, value := describe(n)
			if value != "" {
				value = " " + value
			}
			span := n.Info().Span
			start := PositionAt([]byte(input), span.Start)
			end := PositionAt([]byte(input), span.End)
			fmt.Fprintf(&out, "%s%s%s %s>%s\n", strings.Repeat("  ", len(path)), kind, value, start, end)
		}
		return out.String()
	}

	assert.Equal(t, `File 1:0>2:15
  Expr 1:0>2:15
    Symbol a 1:1>1:2
    String "hi there" 1:3>1:13
    List 2:2>2:14
      Symbol é 2:3>2:4
      Symbol b 2:5>2:6
      Map 2:7>2:13
        Atom :c 2:8>2:10
        Int 1 2:11>2:12
`, dumpPos(src, root))

	spanCases := []struct {
		in      string
		dump    string
		posDump string
	}{
		{`""`, "File 0..2\n  String \"\" 0..2\n", "File 1:0>1:2\n  String \"\" 1:0>1:2\n"},
		{`(a "")`, "File 0..6\n  Expr 0..6\n    Symbol a 1..2\n    String \"\" 3..5\n", "File 1:0>1:6\n  Expr 1:0>1:6\n    Symbol a 1:1>1:2\n    String \"\" 1:3>1:5\n"},
		{``, "File 0..0\n", "File 1:0>1:0\n"},
		{`-123 +45.5`, "File 0..10\n  Int -123 0..4\n  Float 45.5 5..10\n", "File 1:0>1:10\n  Int -123 1:0>1:4\n  Float 45.5 1:5>1:10\n"},
		{"\ufeff(a 1)\n", "File 0..6\n  Expr 0..5\n    Symbol a 1..2\n    Int 1 3..4\n", "File 1:0>2:0\n  Expr 1:0>1:5\n    Symbol a 1:1>1:2\n    Int 1 1:3>1:4\n"},
	}
	for _, tc := range spanCases {
		r, err := Parse([]byte(tc.in))
		require.NoError(t, err, "input %q", tc.in)
		var b strings.Builder
		require.NoError(t, Dump(&b, r))
		assert.Equal(t, tc.dump, b.String(), "input %q", tc.in)
		assert.Equal(t, tc.posDump, dumpPos(tc.in, r), "input %q", tc.in)
	}
}

func TestConstructedNodesUniqueIDs(t *testing.T) {
	a := NewInt(1)
	b := NewInt(1)
	assert.Equal(t, IntKind, a.Info().Kind)
	assert.NotEqual(t, a.Info().ID, b.Info().ID)

	f := NewFile(NewExpr(NewSymbol("+"), a, b))
	count := 0
	for n := range tree.WalkUnique(f) {
		if _, ok := n.(*Int); ok {
			count++
		}
	}
	assert.Equal(t, 2, count)
}

func TestDistinctSourceIDs(t *testing.T) {
	f1, err := Parse([]byte("one"))
	require.NoError(t, err)
	f2, err := Parse([]byte("\ntwo"))
	require.NoError(t, err)

	assert.NoError(t, tree.Validate(f1))
	assert.NoError(t, tree.Validate(f2))
	assert.NotEqual(t, f1.Info().Span.Source, f2.Info().Span.Source)
	assert.Equal(t, f1.Info().Span.Source, f1.Items[0].Info().Span.Source)
	assert.Equal(t, f2.Info().Span.Source, f2.Items[0].Info().Span.Source)
}

func TestFprintRejectsUnsupportedNode(t *testing.T) {
	foreign := tree.NewValue("foreign:leaf", tree.Span{}, "x")
	f := NewFile(NewInt(1), foreign, NewInt(2))
	var out strings.Builder
	err := Fprint(&out, f)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported node type")
}

func TestOddMap(t *testing.T) {
	root, err := Parse([]byte(`{+ 1 2 3 4}`))
	require.NoError(t, err)
	require.Len(t, root.Items, 1)

	m, ok := root.Items[0].(*Map)
	require.True(t, ok)
	assert.Len(t, m.Items, 5)
	assert.True(t, m.Odd())

	var keys []string
	for k := range m.Pairs() {
		keys = append(keys, string(Encode(k)))
	}
	assert.Equal(t, []string{"+", "2"}, keys)
}

func TestParseErrors(t *testing.T) {
	cases := []struct {
		in      string
		wantErr string
	}{
		{`(}`, `syntax error at byte 1..2: unexpected rbrace "}"`},
		{`[}`, `syntax error at byte 1..2: unexpected rbrace "}"`},
		{`[)`, `syntax error at byte 1..2: unexpected rparen ")"`},
		{`1 )}`, `syntax error at byte 2..3: unexpected rparen ")"`},
		{`1 ](}`, `syntax error at byte 2..3: unexpected rbracket "]"`},
		{`+}`, `syntax error at byte 1..2: unexpected rbrace "}"`},
		{`{)}`, `syntax error at byte 1..2: unexpected rparen ")"`},
		{"(1 2 3 4\n\t\t\t(5 6 7 8\n\t\t\t(4 6})\n\t\t\t)", `syntax error at byte 28..29: unexpected rbrace "}"`},
		{`(`, `syntax error at byte 1: unexpected EOF`},
		{`(a [b {`, `syntax error at byte 7: unexpected EOF`},
		{"(a\n  [b", `syntax error at byte 7: unexpected EOF`},
		{"(1 # c", `syntax error at byte 6: unexpected EOF`},
		{"(a)\n  }", `syntax error at byte 6..7: unexpected rbrace "}"`},
		{"(a\n \"bc d", `syntax error at byte 4..9: unexpected unterminated_string "\"bc d"`},
		{`:`, `syntax error at byte 0..1: unexpected colon ":"`},
		{`1.`, `syntax error at byte 1..2: unexpected dot "."`},
		{`1.+2`, `syntax error at byte 1..2: unexpected dot "."`},
		{`( 99999999999999999999999`, `syntax error at byte 25: unexpected EOF`},
		{`99999999999999999999999.`, `syntax error at byte 0..23:`},
	}

	for i, tc := range cases {
		t.Run(fmt.Sprintf("err_%02d", i), func(t *testing.T) {
			root, err := Parse([]byte(tc.in))
			require.Error(t, err, "input %q", tc.in)
			assert.Nil(t, root)
			assert.Contains(t, err.Error(), tc.wantErr)
		})
	}

	_, err := Parse([]byte("99999999999999999999999"))
	require.Error(t, err)
	var numErr *strconv.NumError
	require.ErrorAs(t, err, &numErr)
	var synErr *SyntaxError
	require.ErrorAs(t, err, &synErr)
	assert.Equal(t, 0, synErr.Span.Start)
	assert.Equal(t, 23, synErr.Span.End)
}

func TestDepthLimit(t *testing.T) {
	in := []byte(strings.Repeat("(", 8192) + "a" + strings.Repeat(")", 8192))
	root, err := Parse(in)
	require.Error(t, err)
	assert.Nil(t, root)
	assert.Contains(t, err.Error(), "exceeded depth limit")
}
