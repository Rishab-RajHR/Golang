package main

import "fmt"

// struct groups related fields into one type

type User struct {
	ID    int
	Name  string
	Email string
	Age   int
}

func main() {

	u1 := User{
		ID:    1,
		Name:  "Alex",
		Email: "alex@gmail.com",
		Age:   24,
	}

	fmt.Println(u1, u1.ID, u1.Email)

	u1.Age = 32

	// structs are mutable by default
	fmt.Println(u1)

	u2 := User{
		Name:  "Tovino",
		Email: "tovino@gmail.com",
	}

	fmt.Println("partial user", u2)
}
