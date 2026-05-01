package main

import "fmt"

func main() {
	attempts := []bool{false, false, true, true}

	for index, ok := range attempts {
		if ok {
			fmt.Println("Success on attempt", index+1)
			break
		}

		fmt.Println("Retry needed for attempt", index+1)
	}
}
