package main

import (
	"fmt"
	"os"
)

func main() {
	content, err := os.ReadFile("./12-cli-project/examples/practical/orders.txt")
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println(string(content))
}
