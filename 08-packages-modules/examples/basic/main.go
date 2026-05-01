package main

import (
	"fmt"

	"go-course/08-packages-modules/examples/basic/config"
	"go-course/08-packages-modules/examples/basic/report"
)

func main() {
	fmt.Println("App:", config.Name())
	fmt.Println(report.Build("orders processed", 24))
}
