package main

import (
	"fmt"

	"go-course/08-packages-modules/exercises/exercise-02/products"
)

func main() {
	fmt.Println(products.Count([]string{"dock", "mouse", "dock"}))
}
