package main

import "fmt"

func ticketGenerator(prefix string) func() string {
	// TODO: devuelve una closure que incremente un contador.
	return func() string {
		return prefix
	}
}

func main() {
	next := ticketGenerator("SUP")
	fmt.Println(next())
	fmt.Println(next())
}
