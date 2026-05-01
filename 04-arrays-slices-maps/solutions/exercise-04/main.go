package main

import "fmt"

func main() {
	userIDs := []string{"u1", "u2", "u1", "u3", "u2"}
	unique := make(map[string]bool)

	for _, userID := range userIDs {
		unique[userID] = true
	}

	for userID := range unique {
		fmt.Println(userID)
	}
}
