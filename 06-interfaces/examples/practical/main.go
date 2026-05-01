package main

import "fmt"

type UserStore interface {
	Save(email string) error
}

type MemoryUserStore struct {
	emails []string
}

func (s *MemoryUserStore) Save(email string) error {
	s.emails = append(s.emails, email)
	return nil
}

func registerUser(store UserStore, email string) error {
	return store.Save(email)
}

func main() {
	store := &MemoryUserStore{}
	_ = registerUser(store, "team@service.dev")
	fmt.Println("saved users:", store.emails)
}
