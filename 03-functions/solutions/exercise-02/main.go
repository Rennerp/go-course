package main

import (
	"fmt"
	"strings"
)

func splitEmail(email string) (string, string) {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return email, ""
	}

	return parts[0], parts[1]
}

func main() {
	user, domain := splitEmail("team@company.dev")
	fmt.Println(user, domain)
}
