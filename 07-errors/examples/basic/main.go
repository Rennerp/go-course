package main

import (
	"errors"
	"fmt"
)

func validateEmail(email string) error {
	if email == "" {
		return errors.New("email is required")
	}
	return nil
}

func saveUser(email string) error {
	if err := validateEmail(email); err != nil {
		return fmt.Errorf("save user: %w", err)
	}
	return nil
}

func main() {
	if err := saveUser(""); err != nil {
		fmt.Println("error:", err)
	}
}
