package main

import "net/http"

func Logging(next http.Handler) http.Handler {
	// TODO: envuelve el handler con logging simple.
	return next
}

func main() {}
