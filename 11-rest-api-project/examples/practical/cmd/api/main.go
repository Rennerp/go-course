package main

import (
	"log"
	"net/http"

	"go-course/11-rest-api-project/examples/practical/internal/httpapi"
	"go-course/11-rest-api-project/examples/practical/internal/store"
)

func main() {
	productStore := store.NewMemoryProductStore()
	handler := httpapi.NewHandler(productStore)

	log.Println("practical API listening on :8081")
	log.Fatal(http.ListenAndServe(":8081", httpapi.Logging(handler.Routes())))
}
