package calc

import (
	"slices"
	"strings"
	"testing"

	"github.com/xiam/leafkit/tree"
)

// mustParse parses src or fails the test.
func mustParse(t *testing.T, src string) Node {
	t.Helper()
	root, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse(%q): %v", src, err)
	}
	return root
}

// kinds returns the kind and value of each node, as Dump writes them.
func kinds(nodes []tree.Node) string {
	var s []string
	for _, raw := range nodes {
		kind, value := describe(raw.(Node))
		s = append(s, strings.TrimSpace(kind+" "+value))
	}
	return strings.Join(s, ", ")
}

func stepKinds(steps []tree.Step) string {
	nodes := make([]tree.Node, len(steps))
	for i, st := range steps {
		nodes[i] = st.Parent
	}
	return kinds(nodes)
}

func TestWalk(t *testing.T) {
	root := mustParse(t, "-(1 + 2) * 3")
	got := kinds(slices.Collect(tree.Walk(root)))
	want := "Binary *, Unary -, Paren, Binary +, Number 1, Number 2, Number 3"
	if got != want {
		t.Errorf("Walk: %s, want %s", got, want)
	}

	simple := mustParse(t, "1 + 2")
	if err := tree.Validate(simple); err != nil {
		t.Fatalf("tree.Validate: %v", err)
	}
	if n := len(slices.Collect(tree.WalkUnique(simple))); n != 3 {
		t.Errorf("WalkUnique(1 + 2) = %d nodes, want 3", n)
	}

	other := mustParse(t, "\n3 + 4")
	if simple.Info().Span.Source == other.Info().Span.Source {
		t.Errorf("distinct inputs share source ID %q", simple.Info().Span.Source)
	}
	for n := range tree.Walk(simple) {
		if n.Info().Span.Source != simple.Info().Span.Source {
			t.Errorf("child source ID %q != root %q", n.Info().Span.Source, simple.Info().Span.Source)
		}
	}
}

func TestWalkPath(t *testing.T) {
	root := mustParse(t, "1 + 2 * 3")
	var got []string
	for path, n := range tree.WalkPath(root) {
		got = append(got, stepKinds(path)+" / "+kinds([]tree.Node{n}))
	}
	want := []string{
		" / Binary +",
		"Binary + / Number 1",
		"Binary + / Binary *",
		"Binary +, Binary * / Number 2",
		"Binary +, Binary * / Number 3",
	}
	if !slices.Equal(got, want) {
		t.Errorf("WalkPath:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestFindViaWalk(t *testing.T) {
	root := mustParse(t, "1 + 2 / 0")

	var found *Binary
	for n := range tree.Walk(root) {
		if b, ok := n.(*Binary); ok && b.Op == Div {
			found = b
			break
		}
	}
	if found == nil {
		t.Fatal("Walk: no division")
	}
	if got := found.Span().String(); got != "1:4>1:9" {
		t.Errorf("Walk: the division has span %s, want 1:4>1:9", got)
	}
}

func TestEarlyStop(t *testing.T) {
	root := mustParse(t, "(1 + 2) * (3 + 4)")

	count := 0
	for range tree.Walk(root) {
		count++
		if count == 2 {
			break
		}
	}
	if count != 2 {
		t.Errorf("Walk: %d nodes after break, want 2", count)
	}

	count = 0
	for range tree.WalkPath(root) {
		count++
		if count == 3 {
			break
		}
	}
	if count != 3 {
		t.Errorf("WalkPath: %d nodes after break, want 3", count)
	}

	// Children of a Binary stop after the first child.
	b := root.(*Binary)
	count = 0
	for range b.Children() {
		count++
		break
	}
	if count != 1 {
		t.Errorf("Binary.Children: %d children after break, want 1", count)
	}
}

// TestDeepTree walks a tree 100,000 levels deep.
func TestDeepTree(t *testing.T) {
	const depth = 100_000
	var root Node = &Number{Value: 1}
	for range depth {
		root = &Unary{Op: Sub, X: root}
	}

	if n := len(slices.Collect(tree.Walk(root))); n != depth+1 {
		t.Errorf("Walk: %d nodes, want %d", n, depth+1)
	}
	maxPath := 0
	for path := range tree.WalkPath(root) {
		maxPath = max(maxPath, len(path))
	}
	if maxPath != depth {
		t.Errorf("WalkPath: longest path %d, want %d", maxPath, depth)
	}
	if v, err := Eval(root); err != nil || v != 1 {
		t.Errorf("Eval = %v, %v, want 1", v, err)
	}
}
