package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/xiam/leafkit/tree"
	"github.com/xiam/symbolic"
)

// printTree prints node and its children as XML-like text, one node per line.
func printTree(node tree.Node, level int) {
	indent := strings.Repeat("  ", level)

	// A leaf prints its value between its tags.
	leaf := func(tag string, value any) {
		fmt.Printf("%s<%s>%v</%s>\n", indent, tag, value, tag)
	}
	// A container prints its items between its tags.
	container := func(tag string, items []tree.Node) {
		fmt.Printf("%s<%s>\n", indent, tag)
		for _, item := range items {
			printTree(item, level+1)
		}
		fmt.Printf("%s</%s>\n", indent, tag)
	}

	switch n := node.(type) {
	case *symbolic.Int:
		leaf("int", n.Value)
	case *symbolic.Float:
		leaf("float", n.Value)
	case *symbolic.String:
		leaf("string", n.Value)
	case *symbolic.Symbol:
		leaf("symbol", n.Name)
	case *symbolic.Atom:
		leaf("atom", n.Name)
	case *symbolic.Expr:
		container("expression", n.Items)
	case *symbolic.List:
		container("list", n.Items)
	case *symbolic.Map:
		container("map", n.Items)
	case *symbolic.File:
		// The root prints as a list, as the synthetic root list did before.
		container("list", n.Items)
	}
}

func main() {
	input := `(fn_a (fn_b [89 :A :B [67 3.27]]) (fn_c 66 3 53 "Hello world!" 😊))`

	root, err := symbolic.Parse([]byte(input))
	if err != nil {
		log.Fatal("symbolic.Parse:", err)
	}

	printTree(root, 0)
}
