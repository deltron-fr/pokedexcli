package main

import "fmt"

func commandHelp(config *paginationConfig, areaName string) error {
	fmt.Print("Welcome to the Pokedex!\nUsage:\n\n")
	commands := commands()
	for _, command := range commands {
		fmt.Printf("%s: %s\n", command.name, command.description)
	}

	return nil
}
