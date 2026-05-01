package main

import (
	"errors"
	"fmt"
)

func validateUsername(username string) error {
	// TODO: devuelve un error si el username está vacío.
	_ = errors.New
	return nil
}

func main() {
	fmt.Println(validateUsername(""))
}
