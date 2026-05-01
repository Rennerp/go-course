package main

import (
	"errors"
	"fmt"
)

func safeDivide(a float64, b float64) (float64, error) {
	// TODO: devuelve error si b es cero.
	_ = errors.New
	return 0, nil
}

func main() {
	result, err := safeDivide(10, 0)
	fmt.Println(result, err)
}
