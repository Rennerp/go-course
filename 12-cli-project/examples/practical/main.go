package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	inputPath := flag.String("input", "./12-cli-project/examples/practical/orders.txt", "path to orders file")
	outputPath := flag.String("output", "./12-cli-project/examples/practical/report.txt", "path to report file")
	flag.Parse()

	if err := run(*inputPath, *outputPath); err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}

func run(inputPath string, outputPath string) error {
	content, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("read input: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	report := fmt.Sprintf("orders=%d\nsource=%s\n", len(lines), inputPath)
	if err := os.WriteFile(outputPath, []byte(report), 0o644); err != nil {
		return fmt.Errorf("write output: %w", err)
	}

	fmt.Println("report written to", outputPath)
	return nil
}
