package main

import "fmt"

func main() {
	var host string
	var port int
	var useTLS bool
	var timeoutSeconds float64

	fmt.Println("host:", host)
	fmt.Println("port:", port)
	fmt.Println("useTLS:", useTLS)
	fmt.Println("timeoutSeconds:", timeoutSeconds)
}
