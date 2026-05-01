package main

import (
	"fmt"
	"strings"
)

func applyDiscount(total float64, percent float64) float64 {
	return total - (total * percent)
}

func splitEmail(email string) (string, string) {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return email, ""
	}

	return parts[0], parts[1]
}

func nextTicketGenerator(prefix string) func() string {
	counter := 0

	return func() string {
		counter++
		return fmt.Sprintf("%s-%03d", prefix, counter)
	}
}

func main() {
	fmt.Println("Discounted total:", applyDiscount(100, 0.10))

	user, domain := splitEmail("ops@example.com")
	fmt.Println("User:", user, "Domain:", domain)

	nextTicket := nextTicketGenerator("INC")
	fmt.Println(nextTicket())
	fmt.Println(nextTicket())
}
