package symbolic

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIncomplete(t *testing.T) {
	assert.False(t, Incomplete([]byte("(add 1 2)")))
	assert.False(t, Incomplete([]byte("(add 1 2}")))
	assert.True(t, Incomplete([]byte("(add 1")))
	assert.True(t, Incomplete([]byte("[1 [2")))
	assert.True(t, Incomplete([]byte(`(print "hello`)))
}

func TestRunREPLSingleAndMultiLine(t *testing.T) {
	input := strings.Join([]string{
		"(add 1 2)",
		"(mul",
		"  3",
		"  4)",
		`(say "hello`,
		`world")`,
		"(bad}",
	}, "\n") + "\n"

	var out bytes.Buffer
	err := RunREPL(strings.NewReader(input), &out, REPLOptions{})
	require.NoError(t, err)

	got := out.String()
	assert.Contains(t, got, "symbolic> (add 1 2)\n")
	assert.Contains(t, got, "symbolic> ... ... (mul 3 4)\n")
	assert.Contains(t, got, "symbolic> ... (say \"hello\\nworld\")\n")
	assert.Contains(t, got, "error: syntax error at byte 4..5: unexpected rbrace \"}\"\n")
}

func TestRunREPLDumpEval(t *testing.T) {
	var out bytes.Buffer
	err := RunREPL(strings.NewReader("(add 2 3)\n"), &out, REPLOptions{
		Prompt: "> ",
		Eval:   DumpEval,
	})
	require.NoError(t, err)
	assert.Contains(t, out.String(), "> File 0..9\n  Expr 0..9\n    Symbol add 1..4\n")
}

func TestRunREPLIncompleteAtEOF(t *testing.T) {
	var out bytes.Buffer
	err := RunREPL(strings.NewReader("(add 1\n"), &out, REPLOptions{})
	require.NoError(t, err)
	assert.Contains(t, out.String(), "error: syntax error at byte 6: unexpected EOF\n")
}

func TestRunREPLLongLineAndNBSP(t *testing.T) {
	longSym := strings.Repeat("a", 70_000)
	input := "(" + longSym + ")\n(add 1 2)\n\u00a0\n"

	var forms []*File
	var out bytes.Buffer
	err := RunREPL(strings.NewReader(input), &out, REPLOptions{
		Eval: func(_ io.Writer, file *File) error {
			forms = append(forms, file)
			return nil
		},
	})
	require.NoError(t, err)
	require.Len(t, forms, 3)
	assert.Equal(t, "("+longSym+")", string(Encode(forms[0])))
	assert.Equal(t, "(add 1 2)", string(Encode(forms[1])))
	sym, ok := forms[2].Items[0].(*Symbol)
	require.True(t, ok)
	assert.Equal(t, "\u00a0", sym.Name)
}

func TestRunREPLManyShortLines(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("(\n")
	for range 1000 {
		sb.WriteString("a\n")
	}
	sb.WriteString(")\n")

	var count int
	var out bytes.Buffer
	err := RunREPL(strings.NewReader(sb.String()), &out, REPLOptions{
		Eval: func(_ io.Writer, file *File) error {
			expr := file.Items[0].(*Expr)
			count = len(expr.Items)
			return nil
		},
	})
	require.NoError(t, err)
	assert.Equal(t, 1000, count)
}

func TestRunREPLHashInsideSymbolAndComments(t *testing.T) {
	input := strings.Join([]string{
		"( !#)",
		"!#(",
		"x)",
		"(a # comment with ) ] }",
		"b)",
	}, "\n") + "\n"

	var out bytes.Buffer
	err := RunREPL(strings.NewReader(input), &out, REPLOptions{})
	require.NoError(t, err)

	got := out.String()
	assert.Contains(t, got, "symbolic> (!#)\n")
	assert.Contains(t, got, "symbolic> ... !# (x)\n")
	assert.Contains(t, got, "symbolic> ... (a b)\n")
}

func TestRunREPLBOMAndInvalidTokenRecovery(t *testing.T) {
	assert.False(t, Incomplete([]byte("\ufeff# (\n(ok)\n")))
	assert.False(t, Incomplete([]byte("( :")))

	input := "\ufeff# (\n(ok)\n( :\n(ok)\n"
	var out bytes.Buffer
	err := RunREPL(strings.NewReader(input), &out, REPLOptions{})
	require.NoError(t, err)

	got := out.String()
	assert.Equal(t, 2, strings.Count(got, "symbolic> (ok)\n"))
	assert.Contains(t, got, `error: syntax error at byte 2..3: unexpected colon ":"`)

	// Double leading BOM strips only one BOM, matching Parse.
	doubleBOM := "\ufeff\ufeff(abc)"
	direct, err := Parse([]byte(doubleBOM))
	require.NoError(t, err)
	var out2 bytes.Buffer
	require.NoError(t, RunREPL(strings.NewReader(doubleBOM+"\n"), &out2, REPLOptions{}))
	assert.Contains(t, out2.String(), "symbolic> "+string(Encode(direct))+"\n")
}
