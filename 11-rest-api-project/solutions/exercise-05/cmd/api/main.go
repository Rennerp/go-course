package main

import (
	"log"
	"net/http"

	"go-course/11-rest-api-project/solutions/exercise-05/internal/httpapi"
)

func main() {
	log.Println("solution API listening on :8093")
	log.Fatal(http.ListenAndServe(":8093", httpapi.Routes()))
}
