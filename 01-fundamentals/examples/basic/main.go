package main

import "fmt"

func main() {
	// Un programa ejecutable empieza en package main y corre desde main().
	const serviceName = "inventory-api"

	var port int
	host := "localhost"
	debug := false
	var averageLatency float64

	fmt.Println("Service:", serviceName)
	fmt.Println("Host:", host)
	fmt.Println("Port zero value:", port)
	fmt.Println("Debug mode:", debug)
	fmt.Println("Average latency zero value:", averageLatency)
}
