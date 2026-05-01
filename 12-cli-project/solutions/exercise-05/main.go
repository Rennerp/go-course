package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	inputPath := flag.String("input", "./12-cli-project/examples/practical/orders.txt", "path to orders file")
	flag.Parse()

	if err := run(*inputPath); err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}

func run(inputPath string) error {
	content, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("read orders: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	fmt.Printf("source=%s orders=%d\n", inputPath, len(lines))
	return nil
}
