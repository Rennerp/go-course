package main

import "fmt"

func main() {
	attempts := []bool{false, false, true, true}

	// TODO: corta el loop al primer intento exitoso.
	for index, ok := range attempts {
		fmt.Println(index, ok)
	}
}
