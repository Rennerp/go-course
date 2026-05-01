package main

import (
	"flag"
	"fmt"
)

func main() {
	flag.Parse()

	// TODO: lee el primer argumento posicional.
	fmt.Println(flag.Args())
}
