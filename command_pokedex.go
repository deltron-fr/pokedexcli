package main

import (
	"fmt"
)


func commandPokedex(config *paginationConfig, args ...string) error {
	fmt.Print("Your Pokedex:\n")

	for k, _ := range m {
		fmt.Printf(" - %s\n", k)
	}

	return nil
}