package main

import (
	"flag"
	"fmt"
)

func main() {
	flag.Parse()

	command := "run"
	if flag.NArg() > 0 {
		command = flag.Arg(0)
	}

	fmt.Println("command:", command)
}
