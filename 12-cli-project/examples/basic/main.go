package main

import (
	"flag"
	"fmt"
)

func main() {
	name := flag.String("name", "developer", "name to greet")
	flag.Parse()

	command := "run"
	if flag.NArg() > 0 {
		command = flag.Arg(0)
	}

	fmt.Printf("Hello %s, command=%s\n", *name, command)
}
