package main

import "net/http"

func main() {
	mux := http.NewServeMux()

	// TODO: crea GET /health que responda JSON {"status":"ok"}.
	_ = mux
}
