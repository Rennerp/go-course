package main

import (
	"fmt"
	"strings"
)

func main() {
	products := []string{"laptop stand", "usb hub", "noise cancelling headset"}

	normalize := func(name string) string {
		words := strings.Fields(name)
		for index, word := range words {
			words[index] = strings.ToUpper(string(word[0])) + word[1:]
		}
		return strings.Join(words, " ")
	}

	for _, product := range products {
		fmt.Println(normalize(product))
	}
}
