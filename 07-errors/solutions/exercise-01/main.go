package main

import (
	"errors"
	"fmt"
)

func validateUsername(username string) error {
	if username == "" {
		return errors.New("username is required")
	}
	return nil
}

func main() {
	fmt.Println(validateUsername(""))
}
