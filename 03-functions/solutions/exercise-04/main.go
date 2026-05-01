package main

import "fmt"

func ticketGenerator(prefix string) func() string {
	counter := 0

	return func() string {
		counter++
		return fmt.Sprintf("%s-%03d", prefix, counter)
	}
}

func main() {
	next := ticketGenerator("SUP")
	fmt.Println(next())
	fmt.Println(next())
}
