package main

import (
	"fmt"

	"go-course/08-packages-modules/exercises/exercise-04/internal/validator"
)

func main() {
	fmt.Println(validator.Required("email"))
}
