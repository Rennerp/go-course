package main

import (
	"fmt"

	"go-course/08-packages-modules/solutions/exercise-04/internal/validator"
)

func main() {
	fmt.Println(validator.Required("email"))
}
