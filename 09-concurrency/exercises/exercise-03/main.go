package main

import "fmt"

func main() {
	queue := make(chan string, 2)

	// TODO: usa el channel como cola con buffer.
	fmt.Println(queue)
}
