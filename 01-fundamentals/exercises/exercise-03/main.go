package main

import "fmt"

func main() {
	var host string
	var port int
	var useTLS bool
	var timeoutSeconds float64

	// TODO: imprime cada zero value con una etiqueta clara.
	fmt.Printf("Host %q\n", host)
	fmt.Printf("Port %v\n ", port)
	fmt.Printf("useTLS %v\n", useTLS)
	fmt.Printf("Timeout %v\n", timeoutSeconds)
}
