package main

import (
	"fmt"
	"strings"
)

func splitEmail(email string) (string, string) {
	// TODO: separa el email en usuario y dominio.
	if strings.TrimSpace(email) == "" {
		return "", ""
	}

	return email, ""
}

func main() {
	user, domain := splitEmail("team@company.dev")
	fmt.Println(user, domain)
}
