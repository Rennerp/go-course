package main

import "fmt"

func main() {
	isAdmin := false
	isOwner := true

	if isAdmin || isOwner {
		fmt.Println("Access granted")
	} else {
		fmt.Println("Access denied")
	}
}
