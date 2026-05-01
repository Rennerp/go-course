package main

import (
	"errors"
	"fmt"
)

func safeDivide(a float64, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

func main() {
	result, err := safeDivide(10, 0)
	fmt.Println(result, err)
}
