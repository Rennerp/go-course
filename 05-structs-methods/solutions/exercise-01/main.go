package main

import "fmt"

type User struct {
	Name string
	Role string
}

func (u User) Summary() string {
	return fmt.Sprintf("user=%s role=%s", u.Name, u.Role)
}

func main() {
	user := User{Name: "Sara", Role: "admin"}
	fmt.Println(user.Summary())
}
