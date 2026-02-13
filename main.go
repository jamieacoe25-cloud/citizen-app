package main

import (
	"fmt"

	"citizen-app/model"
	"citizen-app/store"
)

func main() {
	s := store.NewCitizenStore()

	err := s.AddCitizen(model.Citizen{
		ID:    "1",
		Name:  "James",
		Email: "james@example.com",
	})

	if err != nil {
		panic(err)
	}

	c, err := s.GetCitizen("1")
	if err != nil {
		panic(err)
	}

	fmt.Println(c)

	err = s.DeleteCitizen("1")
	if err != nil {
		panic(err)
	}

	c, err = s.GetCitizen("1")
	if err != nil {
		panic(err)
	}

}
