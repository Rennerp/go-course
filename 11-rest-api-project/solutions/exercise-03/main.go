package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type Order struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

func main() {
	orders := []Order{
		{ID: "ORD-1", Status: "paid"},
		{ID: "ORD-2", Status: "shipped"},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /orders", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(orders)
	})

	log.Println("orders API listening on :8092")
	log.Fatal(http.ListenAndServe(":8092", mux))
}
