package main

import "fmt"

func loadConfig(path string) error {
	// TODO: envuelve un error con contexto usando fmt.Errorf.
	_ = path
	return nil
}

func main() {
	fmt.Println(loadConfig("config.json"))
}
