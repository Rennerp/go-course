package main

import (
	"log"
	"net/http"

	"go-course/11-rest-api-project/exercises/exercise-05/internal/httpapi"
)

func main() {
	log.Println("exercise API listening on :8082")
	log.Fatal(http.ListenAndServe(":8082", httpapi.Routes()))
}
