package main

import "fmt"

type User struct {
	Name string
	Role string
}

func (u User) Summary() string {
	// TODO: devuelve un resumen legible del usuario.
	return ""
}

func main() {
	user := User{Name: "Sara", Role: "admin"}
	fmt.Println(user.Summary())
}
