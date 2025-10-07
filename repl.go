package main

import (
	"strings"
	"fmt"
	"bufio"
	"os"
)

type commandFunc func(*paginationConfig) error

type Location struct {
	Area []Result `json:"results"`
	Next string `json:"next"`
	Previous string `json:"previous"`
}

type Result struct {
	Name string `json:"name"`
}


type cliCommand struct {
	name 		string
	description string
	callback	commandFunc
}

type paginationConfig struct {
	Next 		string
	Previous	string
}


func commands() map[string]cliCommand {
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
		"map": {
			name: 			"map",
			description: 	"Displays next 20 world locations",
			callback: 		commandMap,
		},
		"mapb": {
			name: 			"mapb",
			description: 	"Displays previous 20 locations",
			callback: 		commandMapB,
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

	cfg := &paginationConfig{} 
	
	for {
		fmt.Print("Pokedex >")

		if scanner.Scan() {
			userInput := scanner.Text()
			s := cleanInput(userInput)

			if len(s) == 0 {
				continue
			}

			commands := commands()
			if value, exists := commands[s[0]]; exists {
				value.callback(cfg)
			} else {
				fmt.Print("Unknown command")
			}

			fmt.Print("\n")
			
		}
	}
}


