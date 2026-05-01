package main

import (
	"fmt"
	"os"
)

func main() {
	if err := os.WriteFile("./12-cli-project/solutions/exercise-04/report.txt", []byte("orders=3\n"), 0o644); err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println("report written")
}
