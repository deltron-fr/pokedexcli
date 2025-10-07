package main

import (
	"strings"
	"fmt"
	"bufio"
	"os"
)

type cliCommand struct {
	name 		string
	description string
	callback	func() error
}


func commandMap() map[string]cliCommand {
	commands := map[string]cliCommand{
		"exit": {
			name:			"exit",
			description:	"Exit the Pokedex",
			callback:		commandExit,
		},
		"help": {
			name:			"help",
			description: 	"Displays a help message",
			callback: 		commandHelp,
		},
	}

	return commands
}



func cleanInput(text string) []string {
	var pokemons []string

	s := strings.TrimSpace(text)
	strParts := strings.Split(s, " ")

	for _, p := range strParts {
		pokemons = append(pokemons, strings.ToLower(p))
	}

	return pokemons
}

func startRepl() { 
	scanner := bufio.NewScanner(os.Stdin)
	
	for {
		fmt.Print("Pokedex >")

		if scanner.Scan() {
			userInput := scanner.Text()
			s := cleanInput(userInput)

			if len(s) == 0 {
				continue
			}

			commands := commandMap()
			if value, exists := commands[s[0]]; exists {
				value.callback()
			} else {
				fmt.Print("Unknown command")
			}

			fmt.Print("\n")
			
		}
	}
}


