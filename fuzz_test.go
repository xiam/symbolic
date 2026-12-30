package symbolic

import (
	"bytes"
	"testing"

	"github.com/xiam/leafkit/tree"
)

func FuzzParse(f *testing.F) {
	for _, seed := range []string{
		``,
		`(fn_a (fn_b [89 :A :B [67 3.27]]) (fn_c 66 3 53 "Hello world!" 😊))`,
		"(a \"hi there\" # note\n  [é b {:c 1}])",
		`[+ -1 55 +6.3 +2 -3.23 4.01]`,
		`-123 +45.5 -1 +1abc a+b -.5 - 1`,
		`(a "")`,
		`"\"\\"`,
		`(((1 1 1`,
		`1 ](}`,
		"a\xffb\x00c",
		`:`,
		`1.`,
		`99999999999999999999999`,
	} {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, in []byte) {
		root, err := Parse(in)
		if err != nil {
			if root != nil {
				t.Fatalf("Parse returned a tree and an error: %v", err)
			}
			return
		}
		if root == nil {
			t.Fatal("Parse returned no tree and no error")
		}
		_ = Encode(root)
		checkSpans(t, in, root)
	})
}

func checkSpans(t *testing.T, in []byte, root *File) {
	t.Helper()
	src := bytes.TrimPrefix(in, []byte("\ufeff"))
	if got := root.Info().Span.End; got != len(src) {
		t.Fatalf("File ends at byte %d, want %d", got, len(src))
	}
	for path, n := range tree.WalkPath(root) {
		span := n.Info().Span
		if span.Start > span.End {
			t.Fatalf("%T: span %v ends before it starts", n, span)
		}
		if len(path) > 0 {
			parent := path[len(path)-1].Parent.Info().Span
			if span.Start < parent.Start || span.End > parent.End {
				t.Fatalf("%T: span %v is not in parent span %v", n, span, parent)
			}
		}

		var prev tree.Node
		for i := 0; ; i++ {
			c, ok := n.Child(i)
			if !ok {
				break
			}
			if prev != nil && prev.Info().Span.End > c.Info().Span.Start {
				t.Fatalf("%T: span %v overlaps its sibling %v", c, c.Info().Span, prev.Info().Span)
			}
			prev = c
		}
		if _, ok := n.(*File); ok {
			continue
		}
		text := src[span.Start:span.End]
		sub, err := Parse(text)
		if err != nil {
			t.Fatalf("%T: text %q of span %v does not parse: %v", n, text, span, err)
		}
		if len(sub.Items) != 1 || !bytes.Equal(Encode(sub.Items[0]), Encode(n)) {
			t.Fatalf("%T: text %q of span %v parses to %q, want %q", n, text, span, Encode(sub), Encode(n))
		}
	}
}
