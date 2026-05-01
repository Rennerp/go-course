package main

import (
	"errors"
	"fmt"
)

func loadConfig(path string) error {
	baseErr := errors.New("file not found")
	return fmt.Errorf("load config %s: %w", path, baseErr)
}

func main() {
	fmt.Println(loadConfig("config.json"))
}
