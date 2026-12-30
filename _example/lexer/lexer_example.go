package main

import (
	"fmt"
	"log"

	"github.com/xiam/leafkit/tree"
	"github.com/xiam/symbolic"
)

func main() {
	input := `
		(fn_a # comment
			(fn_b [89 :A :B [67 3.27]])
			(fn_c 66 3 53 "Hello world!")
		)
	`

	src := []byte(input)
	root, err := symbolic.Parse(src)
	if err != nil {
		log.Fatal("symbolic.Parse:", err)
	}

	i := 0
	for n := range tree.Walk(root) {
		if _, hasChild := n.Child(0); hasChild {
			continue
		}

		span := n.Info().Span
		pos := symbolic.PositionAt(src, span.Start)
		text := string(src[span.Start:span.End])
		fmt.Printf("node[%d] (kind: %v, line: %d, col: %d)\n\t-> %q\n\n",
			i, n.Info().Kind, pos.Line, pos.Column, text)
		i++
	}
}
