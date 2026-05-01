package main

import (
	"fmt"

	"go-course/08-packages-modules/solutions/exercise-03/orders"
)

func main() {
	fmt.Println(orders.Summary("ORD-12", 3))
}
