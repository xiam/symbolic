package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/xiam/symbolic"
)

func main() {
	dump := flag.Bool("dump", false, "dump the parsed LeafKit syntax tree for each form")
	flag.Parse()

	opts := symbolic.REPLOptions{}
	if *dump {
		opts.Eval = symbolic.DumpEval
	}
	if err := symbolic.RunREPL(os.Stdin, os.Stdout, opts); err != nil {
		fmt.Fprintf(os.Stderr, "symbolic: %v\n", err)
		os.Exit(1)
	}
}
