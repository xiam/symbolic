package main

import (
	"log"
	"os"

	"github.com/xiam/symbolic"
)

func main() {
	input := `(fn_a (fn_b [89 :A :B [67 3.27]]) (fn_c 66 3 53 "Hello world!" 😊))`

	root, err := symbolic.Parse([]byte(input))
	if err != nil {
		log.Fatal("symbolic.Parse:", err)
	}

	if err := symbolic.Dump(os.Stdout, root); err != nil {
		log.Fatal("symbolic.Dump:", err)
	}
}
